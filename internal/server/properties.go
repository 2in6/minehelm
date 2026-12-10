package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"minehelm/internal/netutil"
	"minehelm/internal/store"
)

func UpdateProperties(dataDir string, sv *store.Server) error {
	dir := filepath.Join(dataDir, "servers", sv.ID, "server")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	ip := ""
	switch sv.NetworkMode {
	case "local":
		ip = "127.0.0.1"
	case "lan":
		ip = netutil.FirstPrivateIPv4()
	}
	return updatePropertiesFile(filepath.Join(dir, "server.properties"), map[string]string{
		"server-port": fmt.Sprint(sv.Port),
		"server-ip":   ip,
		"motd":        sv.Name,
	})
}

func updatePropertiesFile(path string, updates map[string]string) error {
	existing := map[string]int{}
	var lines []string
	if data, err := os.ReadFile(path); err == nil {
		lines = strings.Split(string(data), "\n")
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			if idx := strings.IndexByte(trimmed, '='); idx > 0 {
				existing[trimmed[:idx]] = i
			}
		}
	}
	for k, v := range updates {
		if i, ok := existing[k]; ok {
			lines[i] = k + "=" + v
		} else {
			lines = append(lines, k+"="+v)
		}
	}
	if len(lines) == 0 || lines[len(lines)-1] != "" {
		lines = append(lines, "")
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
}

func UpdateJVMArgs(dataDir string, sv *store.Server) error {
	if sv.StartupMode != "script" {
		return nil
	}
	dir := filepath.Join(dataDir, "servers", sv.ID, "server")
	return WriteJVMArgs(dir, sv.RamMB)
}

func WriteJVMArgs(dir string, ramMB int) error {
	xms := ramMB / 2
	if xms < 512 {
		xms = 512
	}
	content := fmt.Sprintf("# managed by minehelm\n-Xms%dM\n-Xmx%dM\n", xms, ramMB)
	return os.WriteFile(filepath.Join(dir, "user_jvm_args.txt"), []byte(content), 0o644)
}
