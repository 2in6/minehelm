package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"

	"minehelm/internal/id"
	"minehelm/internal/server"
	"minehelm/internal/store"
)

type serverView struct {
	store.Server
	JoinAddress string `json:"join_address"`
}

var validProviders = map[string]bool{
	"paper": true, "vanilla": true, "fabric": true, "purpur": true,
	"forge": true, "neoforge": true, "custom": true,
}

func (a *API) listServers(w http.ResponseWriter, r *http.Request) {
	servers, err := a.store.ListServers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]serverView, 0, len(servers))
	for i := range servers {
		sv := &servers[i]
		a.reconcileStatus(sv)
		out = append(out, serverView{Server: *sv, JoinAddress: a.joinAddress(*sv)})
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) getServer(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	a.reconcileStatus(sv)
	writeJSON(w, http.StatusOK, serverView{Server: *sv, JoinAddress: a.joinAddress(*sv)})
}

func (a *API) reconcileStatus(sv *store.Server) {
	if sv.PID <= 0 || (sv.Status != "running" && sv.Status != "starting" && sv.Status != "stopping") {
		return
	}
	if err := syscall.Kill(sv.PID, 0); err != nil {
		sv.Status = "stopped"
		sv.PID = 0
		_ = a.store.SetServerStatus(sv.ID, "stopped", 0)
	}
}

func (a *API) joinAddress(sv store.Server) string {
	switch sv.NetworkMode {
	case "local":
		return fmt.Sprintf("127.0.0.1:%d", sv.Port)
	case "public":
		return fmt.Sprintf("your-public-ip:%d", sv.Port)
	default:
		if a.lanIP != "" {
			return fmt.Sprintf("%s:%d", a.lanIP, sv.Port)
		}
		return fmt.Sprintf("your-lan-ip:%d", sv.Port)
	}
}

func (a *API) providers(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 50*time.Second)
	defer cancel()
	providers, err := server.Catalog(ctx)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, providers)
}

func (a *API) createServer(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	var body struct {
		Name        string `json:"name"`
		Provider    string `json:"provider"`
		Version     string `json:"version"`
		RamMB       int    `json:"ram_mb"`
		Port        int    `json:"port"`
		JavaPath    string `json:"java_path"`
		NetworkMode string `json:"network_mode"`
		EULA        bool   `json:"eula"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if len(body.Name) < 1 || len(body.Name) > 48 {
		writeError(w, http.StatusBadRequest, "server name must be 1-48 characters")
		return
	}
	if !validProviders[body.Provider] {
		writeError(w, http.StatusBadRequest, "unsupported server type")
		return
	}
	if body.Provider != "custom" && strings.TrimSpace(body.Version) == "" {
		writeError(w, http.StatusBadRequest, "pick a version")
		return
	}
	if err := server.ValidateRAM(body.RamMB); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.Port == 0 {
		body.Port = freePort()
	}
	if err := server.ValidatePort(body.Port); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !portFree(body.Port) {
		writeError(w, http.StatusConflict, "that port is already in use")
		return
	}
	if body.NetworkMode == "" {
		body.NetworkMode = "lan"
	}
	if body.NetworkMode != "lan" && body.NetworkMode != "local" && body.NetworkMode != "public" {
		writeError(w, http.StatusBadRequest, "invalid network mode")
		return
	}
	if !body.EULA {
		writeError(w, http.StatusBadRequest, "you must accept the minecraft eula")
		return
	}
	javaPath := server.NormalizeJavaPath(body.JavaPath)
	sv := &store.Server{
		ID:           id.New(),
		Name:         body.Name,
		OwnerID:      u.ID,
		Provider:     body.Provider,
		Version:      body.Version,
		RamMB:        body.RamMB,
		Port:         body.Port,
		JavaPath:     javaPath,
		JarFile:      "server.jar",
		StartupMode:  "jar",
		NetworkMode:  body.NetworkMode,
		Status:       "creating",
		SettingsJSON: "{}",
	}
	if body.Provider == "custom" {
		sv.Version = "custom"
	}
	if err := a.store.CreateServer(sv); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.store.AddAudit(u.ID, "server.create", sv.Name, sv.Provider+" "+sv.Version)
	a.startInstall(sv)
	writeJSON(w, http.StatusCreated, serverView{Server: *sv, JoinAddress: a.joinAddress(*sv)})
}

func (a *API) startInstall(sv *store.Server) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		logf, closeLog := a.installLogger(sv.ID)
		defer closeLog()
		logf("installing " + sv.Provider + " " + sv.Version)
		err := server.Install(ctx, a.dataDir, sv, logf)
		if err != nil {
			logf("install failed: " + err.Error())
			_ = a.store.SetServerStatus(sv.ID, "error", 0)
			a.store.AddAudit(sv.OwnerID, "server.install_failed", sv.Name, err.Error())
			return
		}
		if sv.Provider == "forge" || sv.Provider == "neoforge" {
			sv.StartupMode = "script"
			sv.ScriptFile = "run.sh"
			sv.JarFile = ""
			sv.RamMB = max(sv.RamMB, 1024)
			_ = a.store.UpdateServer(sv)
			_ = server.UpdateJVMArgs(a.dataDir, sv)
		}
		logf("install complete")
		_ = a.store.SetServerStatus(sv.ID, "stopped", 0)
		a.store.AddAudit(sv.OwnerID, "server.install", sv.Name, sv.Provider+" "+sv.Version)
	}()
}

func (a *API) installLogger(serverID string) (func(string), func()) {
	dir := filepath.Join(a.dataDir, "servers", serverID, "logs")
	_ = os.MkdirAll(dir, 0o755)
	installLog, err := os.OpenFile(filepath.Join(dir, "install.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return func(string) {}, func() {}
	}
	consoleLog, _ := os.OpenFile(filepath.Join(dir, "console.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	return func(line string) {
			_, _ = fmt.Fprintln(installLog, line)
			if consoleLog != nil {
				_, _ = fmt.Fprintln(consoleLog, line)
				_ = consoleLog.Sync()
			}
		}, func() {
			_ = installLog.Close()
			if consoleLog != nil {
				_ = consoleLog.Close()
			}
		}
}

func (a *API) updateServer(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	var body struct {
		Name         string `json:"name"`
		RamMB        int    `json:"ram_mb"`
		Port         int    `json:"port"`
		JavaPath     string `json:"java_path"`
		NetworkMode  string `json:"network_mode"`
		AutoStart    bool   `json:"auto_start"`
		SettingsJSON string `json:"settings_json"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if len(body.Name) < 1 || len(body.Name) > 48 {
		writeError(w, http.StatusBadRequest, "server name must be 1-48 characters")
		return
	}
	if err := server.ValidateRAM(body.RamMB); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := server.ValidatePort(body.Port); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.Port != sv.Port && !portFree(body.Port) {
		writeError(w, http.StatusConflict, "that port is already in use")
		return
	}
	if body.NetworkMode != "lan" && body.NetworkMode != "local" && body.NetworkMode != "public" {
		writeError(w, http.StatusBadRequest, "invalid network mode")
		return
	}
	if body.SettingsJSON == "" {
		body.SettingsJSON = "{}"
	}
	if !json.Valid([]byte(body.SettingsJSON)) {
		writeError(w, http.StatusBadRequest, "invalid server settings")
		return
	}
	sv.Name = body.Name
	sv.RamMB = body.RamMB
	sv.Port = body.Port
	sv.JavaPath = server.NormalizeJavaPath(body.JavaPath)
	sv.NetworkMode = body.NetworkMode
	sv.AutoStart = body.AutoStart
	sv.SettingsJSON = body.SettingsJSON
	if err := a.store.UpdateServer(sv); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = server.UpdateProperties(a.dataDir, sv)
	_ = server.UpdateJVMArgs(a.dataDir, sv)
	a.audit(r, "server.update", sv.Name, "updated settings")
	writeJSON(w, http.StatusOK, serverView{Server: *sv, JoinAddress: a.joinAddress(*sv)})
}

func (a *API) deleteServer(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	a.manager.Cleanup(sv.ID)
	_ = os.RemoveAll(a.manager.ServerDir(sv.ID))
	_ = a.store.DeleteServer(sv.ID)
	a.audit(r, "server.delete", sv.Name, "deleted server and files")
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) power(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	var body struct {
		Action string `json:"action"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if err := a.manager.Power(r.Context(), sv.ID, body.Action); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	a.audit(r, "server."+body.Action, sv.Name, body.Action)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) command(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	var body struct {
		Line string `json:"line"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if err := a.manager.Command(r.Context(), sv.ID, body.Line); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	a.audit(r, "server.command", sv.Name, body.Line)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) console(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	lines, err := a.manager.TailLog(sv.ID, 300)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"lines": lines})
}

func (a *API) consoleWS(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	sup, err := a.manager.Subscribe(r.Context(), sv.ID)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	ws, err := a.upgrader.Upgrade(w, r, nil)
	if err != nil {
		_ = sup.Close()
		return
	}
	defer ws.Close()
	defer sup.Close()

	go func() {
		for {
			_, data, err := ws.ReadMessage()
			if err != nil {
				_ = sup.Close()
				return
			}
			var msg struct {
				Type string `json:"type"`
				Line string `json:"line"`
			}
			if json.Unmarshal(data, &msg) != nil {
				continue
			}
			if msg.Type == "command" {
				req, _ := json.Marshal(map[string]string{"type": "command", "line": msg.Line})
				if _, err := sup.Write(append(req, '\n')); err != nil {
					return
				}
			}
		}
	}()

	sc := bufio.NewScanner(sup)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		if err := ws.WriteMessage(websocket.TextMessage, sc.Bytes()); err != nil {
			return
		}
	}
}

func (a *API) metrics(w http.ResponseWriter, r *http.Request) {
	cpuPct, _ := cpu.Percent(0, false)
	vm, _ := mem.VirtualMemory()
	du, _ := disk.Usage("/")
	writeJSON(w, http.StatusOK, map[string]any{
		"cpu":        first(cpuPct),
		"mem_used":   vm.Used,
		"mem_total":  vm.Total,
		"mem_pct":    vm.UsedPercent,
		"disk_used":  du.Used,
		"disk_total": du.Total,
		"disk_pct":   du.UsedPercent,
		"time":       time.Now().Unix(),
	})
}

func (a *API) serverMetrics(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	if sv.PID <= 0 {
		writeJSON(w, http.StatusOK, map[string]any{"cpu": 0, "mem": 0, "running": false})
		return
	}
	p, err := process.NewProcess(int32(sv.PID))
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"cpu": 0, "mem": 0, "running": false})
		return
	}
	mi, _ := p.MemoryInfo()
	cp, _ := p.CPUPercent()
	outMem := uint64(0)
	if mi != nil {
		outMem = mi.RSS
	}
	writeJSON(w, http.StatusOK, map[string]any{"cpu": cp, "mem": outMem, "running": true})
}

func (a *API) auditList(w http.ResponseWriter, r *http.Request) {
	items, err := a.store.ListAudit(100)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) getSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"signup_enabled": a.settingBool("signup_enabled", true),
		"panel_name":     a.store.GetSetting("panel_name", "minehelm"),
		"urls":           a.urls,
		"lan_ip":         a.lanIP,
		"data_dir":       a.dataDir,
		"version":        a.version,
	})
}

func (a *API) updateSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SignupEnabled *bool  `json:"signup_enabled"`
		PanelName     string `json:"panel_name"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if body.SignupEnabled != nil {
		v := "0"
		if *body.SignupEnabled {
			v = "1"
		}
		_ = a.store.SetSetting("signup_enabled", v)
	}
	if strings.TrimSpace(body.PanelName) != "" {
		_ = a.store.SetSetting("panel_name", strings.TrimSpace(body.PanelName))
	}
	a.audit(r, "settings.update", "host", "updated host settings")
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func freePort() int {
	l, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		return 25565
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func portFree(port int) bool {
	l, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		return false
	}
	_ = l.Close()
	return true
}

func first(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	return v[0]
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
