package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"minehelm/internal/store"
)

type Manager struct {
	dataDir string
	store   *store.Store
}

type supervisorMessage struct {
	Type    string `json:"type"`
	Status  string `json:"status,omitempty"`
	PID     int    `json:"pid,omitempty"`
	Line    string `json:"line,omitempty"`
	Message string `json:"message,omitempty"`
}

type supervisorRequest struct {
	Type string `json:"type"`
	Line string `json:"line,omitempty"`
}

func NewManager(dataDir string, st *store.Store) *Manager {
	return &Manager{dataDir: dataDir, store: st}
}

func (m *Manager) DataDir() string { return m.dataDir }

func (m *Manager) ServerDir(serverID string) string {
	return filepath.Join(m.dataDir, "servers", serverID)
}

func (m *Manager) WorldDir(serverID string) string {
	return filepath.Join(m.ServerDir(serverID), "server")
}

func (m *Manager) BackupsDir(serverID string) string {
	return filepath.Join(m.ServerDir(serverID), "backups")
}

func (m *Manager) LogsDir(serverID string) string {
	return filepath.Join(m.ServerDir(serverID), "logs")
}

func (m *Manager) SocketPath(serverID string) string {
	return filepath.Join(m.dataDir, "run", serverID+".sock")
}

func (m *Manager) EnsureSupervisor(ctx context.Context, serverID string) error {
	if c, err := m.dial(ctx, serverID); err == nil {
		_ = c.Close()
		return nil
	}
	if err := os.MkdirAll(filepath.Join(m.dataDir, "run"), 0o700); err != nil {
		return err
	}
	if err := os.MkdirAll(m.LogsDir(serverID), 0o755); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	logPath := filepath.Join(m.LogsDir(serverID), "supervisor.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer logFile.Close()

	cmd := exec.Command(exe, "supervise", serverID)
	cmd.Env = append(os.Environ(), "MINEHELM_DATA="+m.dataDir)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if c, err := m.dial(ctx, serverID); err == nil {
			_ = c.Close()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("server supervisor did not start")
}

func (m *Manager) dial(ctx context.Context, serverID string) (net.Conn, error) {
	d := net.Dialer{Timeout: 2 * time.Second}
	return d.DialContext(ctx, "unix", m.SocketPath(serverID))
}

func (m *Manager) call(ctx context.Context, serverID string, req supervisorRequest) (*supervisorMessage, error) {
	if err := m.EnsureSupervisor(ctx, serverID); err != nil {
		return nil, err
	}
	conn, err := m.dial(ctx, serverID)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return nil, err
	}
	var msg supervisorMessage
	if err := json.NewDecoder(conn).Decode(&msg); err != nil {
		return nil, err
	}
	if msg.Type == "error" {
		return nil, errors.New(msg.Message)
	}
	return &msg, nil
}

func (m *Manager) Status(ctx context.Context, serverID string) (string, int, error) {
	msg, err := m.call(ctx, serverID, supervisorRequest{Type: "status"})
	if err != nil {
		return "stopped", 0, err
	}
	return msg.Status, msg.PID, nil
}

func (m *Manager) Power(ctx context.Context, serverID, action string) error {
	switch action {
	case "start", "stop", "restart", "kill":
	default:
		return errors.New("unknown power action")
	}
	_, err := m.call(ctx, serverID, supervisorRequest{Type: action})
	return err
}

func (m *Manager) Command(ctx context.Context, serverID, line string) error {
	_, err := m.call(ctx, serverID, supervisorRequest{Type: "command", Line: line})
	return err
}

func (m *Manager) Subscribe(ctx context.Context, serverID string) (net.Conn, error) {
	if err := m.EnsureSupervisor(ctx, serverID); err != nil {
		return nil, err
	}
	conn, err := m.dial(ctx, serverID)
	if err != nil {
		return nil, err
	}
	if err := json.NewEncoder(conn).Encode(supervisorRequest{Type: "subscribe"}); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}

func (m *Manager) TailLog(serverID string, n int) ([]string, error) {
	if n <= 0 {
		n = 200
	}
	path := filepath.Join(m.LogsDir(serverID), "console.log")
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	lines := make([]string, 0, n)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
		if len(lines) > n {
			lines = lines[1:]
		}
	}
	return lines, sc.Err()
}

func (m *Manager) WriteProperties(serverID string) error {
	sv, err := m.store.GetServer(serverID)
	if err != nil {
		return err
	}
	return writeProperties(m.WorldDir(serverID), sv)
}

func (m *Manager) StartAllAutoStart(ctx context.Context) {
	servers, err := m.store.ListServers()
	if err != nil {
		return
	}
	for _, sv := range servers {
		if !sv.AutoStart {
			continue
		}
		_ = m.Power(ctx, sv.ID, "start")
	}
}

func (m *Manager) Cleanup(serverID string) {
	if conn, err := m.dial(context.Background(), serverID); err == nil {
		_ = json.NewEncoder(conn).Encode(supervisorRequest{Type: "shutdown"})
		_ = conn.Close()
		for i := 0; i < 450; i++ {
			if c, err := m.dial(context.Background(), serverID); err != nil {
				break
			} else {
				_ = c.Close()
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	_ = os.Remove(m.SocketPath(serverID))
}

func Describe(sv store.Server) string {
	return fmt.Sprintf("%s %s", sv.Provider, sv.Version)
}

func ValidateRAM(ram int) error {
	if ram < 512 {
		return errors.New("ram must be at least 512 mb")
	}
	if ram > 65536 {
		return errors.New("ram is too high")
	}
	return nil
}

func ValidatePort(port int) error {
	if port < 1024 || port > 65535 {
		return errors.New("port must be between 1024 and 65535")
	}
	return nil
}

func NormalizeJavaPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return "java"
	}
	return p
}
