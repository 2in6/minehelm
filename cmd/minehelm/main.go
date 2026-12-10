package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"minehelm/internal/app"
	"minehelm/internal/supervisor"
)

func main() {
	dataDir := os.Getenv("MINEHELM_DATA")
	if dataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "could not find home directory:", err)
			os.Exit(1)
		}
		dataDir = filepath.Join(home, ".local", "share", "minehelm")
	}
	if len(os.Args) > 1 && os.Args[1] == "supervise" {
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "missing server id")
			os.Exit(1)
		}
		if err := supervisor.Run(dataDir, os.Args[2]); err != nil {
			slog.Error("supervisor stopped", "err", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "user" {
		userCommand(dataDir, os.Args[2:])
		return
	}
	addr := os.Getenv("MINEHELM_ADDR")
	a, err := app.New(dataDir, addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "startup failed:", err)
		os.Exit(1)
	}
	if err := a.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "server stopped:", err)
		os.Exit(1)
	}
}
