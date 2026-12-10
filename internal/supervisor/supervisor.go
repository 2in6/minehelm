package supervisor

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"minehelm/internal/store"
)

type Message struct {
	Type    string `json:"type"`
	Status  string `json:"status,omitempty"`
	PID     int    `json:"pid,omitempty"`
	Line    string `json:"line,omitempty"`
	Time    int64  `json:"time,omitempty"`
	Message string `json:"message,omitempty"`
}

type Request struct {
	Type string `json:"type"`
	Line string `json:"line,omitempty"`
}

type subscriber struct {
	ch   chan Message
	done chan struct{}
}

type Supervisor struct {
	dataDir  string
	serverID string
	store    *store.Store

	mu       sync.Mutex
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	status   string
	pid      int
	stopping bool
	subs     map[*subscriber]struct{}
	ring     []Message
	logFile  *os.File
}

func Run(dataDir, serverID string) error {
	st, err := store.Open(dataDir)
	if err != nil {
		return err
	}
	defer st.Close()

	runDir := filepath.Join(dataDir, "run")
	if err := os.MkdirAll(runDir, 0o700); err != nil {
		return err
	}
	socketPath := filepath.Join(runDir, serverID+".sock")
	if c, err := net.Dial("unix", socketPath); err == nil {
		_ = c.Close()
		return nil
	}
	_ = os.Remove(socketPath)

	ln, err := net.Listen("unix", socketPath)
	if err != nil {
		return err
	}
	defer ln.Close()
	_ = os.Chmod(socketPath, 0o600)

	s := &Supervisor{
		dataDir:  dataDir,
		serverID: serverID,
		store:    st,
		status:   "stopped",
		subs:     make(map[*subscriber]struct{}),
		ring:     make([]Message, 0, 500),
	}
	slog.Info("supervisor listening", "server", serverID, "socket", socketPath)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() {
		<-ctx.Done()
		s.shutdown()
		_ = ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		go s.handle(conn)
	}
}

type connWriter struct {
	mu   sync.Mutex
	enc  *json.Encoder
	conn net.Conn
}

func (w *connWriter) send(m Message) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.enc.Encode(m)
}

func (s *Supervisor) handle(conn net.Conn) {
	defer conn.Close()
	w := &connWriter{enc: json.NewEncoder(conn), conn: conn}
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	var sub *subscriber

	defer func() {
		if sub != nil {
			s.removeSub(sub)
		}
	}()

	for sc.Scan() {
		var req Request
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			_ = w.send(Message{Type: "error", Message: "bad request"})
			continue
		}
		switch req.Type {
		case "status":
			_ = w.send(s.statusMessage())
		case "subscribe":
			if sub == nil {
				sub = &subscriber{ch: make(chan Message, 256), done: make(chan struct{})}
				go func() {
					for {
						select {
						case m := <-sub.ch:
							if err := w.send(m); err != nil {
								return
							}
						case <-sub.done:
							return
						}
					}
				}()
				s.addSub(sub)
				_ = w.send(s.statusMessage())
			}
		case "shutdown":
			go func() {
				s.shutdown()
				os.Exit(0)
			}()
		case "start":
			_ = w.send(s.statusMessage())
			go s.start()
		case "stop":
			_ = w.send(s.statusMessage())
			go s.stop()
		case "restart":
			_ = w.send(s.statusMessage())
			go func() {
				s.stop()
				for i := 0; i < 100; i++ {
					if s.currentStatus() != "running" && s.currentStatus() != "stopping" {
						break
					}
					time.Sleep(200 * time.Millisecond)
				}
				s.start()
			}()
		case "kill":
			_ = w.send(s.statusMessage())
			s.kill()
		case "command":
			if err := s.command(req.Line); err != nil {
				_ = w.send(Message{Type: "error", Message: err.Error()})
			} else {
				_ = w.send(Message{Type: "ok"})
			}
		default:
			_ = w.send(Message{Type: "error", Message: "unknown request"})
		}
	}
}

func (s *Supervisor) statusMessage() Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Message{Type: "status", Status: s.status, PID: s.pid, Time: time.Now().Unix()}
}

func (s *Supervisor) currentStatus() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

func (s *Supervisor) addSub(sub *subscriber) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subs[sub] = struct{}{}
}

func (s *Supervisor) removeSub(sub *subscriber) {
	s.mu.Lock()
	if _, ok := s.subs[sub]; ok {
		delete(s.subs, sub)
		close(sub.done)
	}
	s.mu.Unlock()
}

func (s *Supervisor) broadcast(m Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for sub := range s.subs {
		select {
		case sub.ch <- m:
		default:
		}
	}
}

func (s *Supervisor) appendLog(line string) {
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return
	}
	msg := Message{Type: "log", Line: line, Time: time.Now().Unix()}
	s.mu.Lock()
	s.ring = append(s.ring, msg)
	if len(s.ring) > 500 {
		s.ring = s.ring[len(s.ring)-500:]
	}
	if s.logFile != nil {
		_, _ = fmt.Fprintln(s.logFile, line)
	}
	s.mu.Unlock()
	s.broadcast(msg)
}

func (s *Supervisor) setStatus(status string, pid int) {
	s.mu.Lock()
	s.status = status
	s.pid = pid
	s.mu.Unlock()
	_ = s.store.SetServerStatus(s.serverID, status, pid)
	s.broadcast(Message{Type: "status", Status: status, PID: pid, Time: time.Now().Unix()})
}

func (s *Supervisor) serverDir() string {
	return filepath.Join(s.dataDir, "servers", s.serverID, "server")
}

func (s *Supervisor) logDir() string {
	return filepath.Join(s.dataDir, "servers", s.serverID, "logs")
}

func (s *Supervisor) start() {
	s.mu.Lock()
	if s.status == "running" || s.status == "starting" || s.status == "stopping" {
		s.mu.Unlock()
		return
	}
	sv, err := s.store.GetServer(s.serverID)
	if err != nil {
		s.mu.Unlock()
		s.broadcast(Message{Type: "error", Message: err.Error()})
		return
	}
	s.mu.Unlock()

	dir := s.serverDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		s.fail("create server directory", err)
		return
	}
	if err := os.MkdirAll(s.logDir(), 0o755); err != nil {
		s.fail("create log directory", err)
		return
	}
	logFile, err := os.OpenFile(filepath.Join(s.logDir(), "console.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		s.fail("open console log", err)
		return
	}

	var cmd *exec.Cmd
	if sv.StartupMode == "script" {
		script := sv.ScriptFile
		if script == "" {
			script = "run.sh"
		}
		cmd = exec.Command("bash", filepath.Join(dir, script), "nogui")
		_ = writeJVMArgs(dir, sv.RamMB)
	} else {
		java := sv.JavaPath
		if java == "" {
			java = "java"
		}
		jar := sv.JarFile
		if jar == "" {
			jar = "server.jar"
		}
		if _, err := os.Stat(filepath.Join(dir, jar)); err != nil {
			_ = logFile.Close()
			s.fail("server jar not found: "+jar, err)
			return
		}
		xms := sv.RamMB / 2
		if xms < 512 {
			xms = 512
		}
		args := []string{fmt.Sprintf("-Xms%dM", xms), fmt.Sprintf("-Xmx%dM", sv.RamMB)}
		if sv.SettingsJSON != "" {
			var settings struct {
				JVMArgs string `json:"jvm_args"`
			}
			if json.Unmarshal([]byte(sv.SettingsJSON), &settings) == nil && strings.TrimSpace(settings.JVMArgs) != "" {
				args = append(args, strings.Fields(settings.JVMArgs)...)
			}
		}
		args = append(args, "-jar", jar, "nogui")
		cmd = exec.Command(java, args...)
	}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "MINEHELM_SERVER_ID="+s.serverID)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGTERM}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		_ = logFile.Close()
		s.fail("open stdin", err)
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = logFile.Close()
		s.fail("open stdout", err)
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		_ = logFile.Close()
		s.fail("open stderr", err)
		return
	}

	s.mu.Lock()
	s.cmd = cmd
	s.stdin = stdin
	s.logFile = logFile
	s.stopping = false
	s.status = "starting"
	s.pid = 0
	s.mu.Unlock()
	_ = s.store.SetServerStatus(s.serverID, "starting", 0)
	s.broadcast(Message{Type: "status", Status: "starting", PID: 0, Time: time.Now().Unix()})
	s.appendLog("starting " + strings.Join(cmd.Args, " "))

	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		s.mu.Lock()
		s.logFile = nil
		s.cmd = nil
		s.stdin = nil
		s.mu.Unlock()
		s.fail("start server", err)
		return
	}

	s.setStatus("running", cmd.Process.Pid)
	go s.readPipe(stdout)
	go s.readPipe(stderr)
	go func() {
		err := cmd.Wait()
		s.mu.Lock()
		s.cmd = nil
		s.stdin = nil
		stopping := s.stopping
		s.stopping = false
		if s.logFile != nil {
			_ = s.logFile.Close()
			s.logFile = nil
		}
		s.mu.Unlock()
		if err != nil && !stopping {
			s.appendLog(fmt.Sprintf("process exited: %v", err))
		} else {
			s.appendLog("process stopped")
		}
		s.setStatus("stopped", 0)
	}()
}

func writeJVMArgs(dir string, ramMB int) error {
	path := filepath.Join(dir, "user_jvm_args.txt")
	xms := ramMB / 2
	if xms < 512 {
		xms = 512
	}
	content := fmt.Sprintf("# managed by minehelm\n-Xms%dM\n-Xmx%dM\n", xms, ramMB)
	return os.WriteFile(path, []byte(content), 0o644)
}

func (s *Supervisor) readPipe(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		s.appendLog(sc.Text())
	}
}

func (s *Supervisor) fail(prefix string, err error) {
	msg := prefix
	if err != nil {
		msg += ": " + err.Error()
	}
	s.appendLog(msg)
	s.setStatus("error", 0)
}

func (s *Supervisor) command(line string) error {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stdin == nil || s.status != "running" {
		return errors.New("server is not running")
	}
	_, err := io.WriteString(s.stdin, line+"\n")
	return err
}

func (s *Supervisor) stop() {
	s.mu.Lock()
	if s.cmd == nil || s.cmd.Process == nil {
		s.mu.Unlock()
		return
	}
	s.stopping = true
	s.status = "stopping"
	stdin := s.stdin
	pid := s.cmd.Process.Pid
	s.mu.Unlock()

	_ = s.store.SetServerStatus(s.serverID, "stopping", pid)
	s.broadcast(Message{Type: "status", Status: "stopping", PID: pid, Time: time.Now().Unix()})
	s.appendLog("sending stop command")
	if stdin != nil {
		_, _ = io.WriteString(stdin, "stop\n")
	}
	for i := 0; i < 150; i++ {
		if s.currentStatus() == "stopped" || s.currentStatus() == "error" {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	s.appendLog("graceful stop timed out, sending term")
	_ = syscall.Kill(-pid, syscall.SIGTERM)
	for i := 0; i < 50; i++ {
		if s.currentStatus() == "stopped" || s.currentStatus() == "error" {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	s.appendLog("term timed out, sending kill")
	s.kill()
}

func (s *Supervisor) kill() {
	s.mu.Lock()
	if s.cmd == nil || s.cmd.Process == nil {
		s.mu.Unlock()
		return
	}
	pid := s.cmd.Process.Pid
	s.stopping = true
	s.mu.Unlock()
	s.appendLog("sending kill")
	_ = syscall.Kill(-pid, syscall.SIGKILL)
}

func (s *Supervisor) shutdown() {
	s.mu.Lock()
	running := s.cmd != nil && s.cmd.Process != nil
	s.mu.Unlock()
	if running {
		s.stop()
	}
}
