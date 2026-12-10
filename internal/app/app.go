package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"minehelm/internal/api"
	"minehelm/internal/netutil"
	"minehelm/internal/server"
	"minehelm/internal/store"
	"minehelm/internal/web"
)

type App struct {
	dataDir string
	addr    string
	store   *store.Store
	manager *server.Manager
	api     *api.API
}

func New(dataDir, addr string) (*App, error) {
	if dataDir == "" {
		return nil, errors.New("data directory is required")
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	for _, dir := range []string{"media/users", "servers", "run", "trash"} {
		if err := os.MkdirAll(filepath.Join(dataDir, dir), 0o700); err != nil {
			return nil, err
		}
	}
	st, err := store.Open(dataDir)
	if err != nil {
		return nil, err
	}
	if _, err := st.EnsureLocalUser(); err != nil {
		return nil, err
	}
	mgr := server.NewManager(dataDir, st)
	a := &App{
		dataDir: dataDir,
		addr:    addr,
		store:   st,
		manager: mgr,
		api:     api.New(dataDir, st, mgr),
	}
	return a, nil
}

func (a *App) Run() error {
	handler := a.handler()
	basePort := "8787"
	if a.addr != "" {
		if _, p, err := net.SplitHostPort(a.addr); err == nil && p != "" {
			basePort = p
		}
	}

	type bind struct {
		addr string
		url  string
	}
	binds := []bind{{addr: "127.0.0.1:" + basePort, url: "http://localhost:" + basePort}}
	var lanIP string
	if a.addr == "" {
		for _, ip := range netutil.PrivateIPv4s() {
			if lanIP == "" {
				lanIP = ip
			}
			binds = append(binds, bind{addr: net.JoinHostPort(ip, basePort), url: "http://" + net.JoinHostPort(ip, basePort)})
		}
	} else {
		host, _, err := net.SplitHostPort(a.addr)
		if err != nil {
			return fmt.Errorf("invalid MINEHELM_ADDR: %w", err)
		}
		ip := net.ParseIP(host)
		if ip == nil || (!ip.IsLoopback() && !ip.IsPrivate()) {
			return errors.New("minehelm only listens on localhost or private home-network addresses")
		}
		binds = []bind{{addr: a.addr, url: "http://" + a.addr}}
		if ip.IsPrivate() {
			lanIP = host
		}
	}
	urls := make([]string, 0, len(binds))
	for _, b := range binds {
		urls = append(urls, b.url)
	}
	a.api.SetAddresses(urls, lanIP)

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	var listeners []net.Listener
	for _, b := range binds {
		ln, err := net.Listen("tcp", b.addr)
		if err != nil {
			if strings.HasPrefix(b.addr, "127.0.0.1:") {
				return fmt.Errorf("listen %s: %w", b.addr, err)
			}
			slog.Warn("could not listen on home network address", "addr", b.addr, "err", err)
			continue
		}
		listeners = append(listeners, ln)
		slog.Info("listening", "url", b.url)
	}
	if len(listeners) == 0 {
		return errors.New("no listeners started")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	errCh := make(chan error, len(listeners))
	for _, ln := range listeners {
		ln := ln
		go func() {
			if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- err
			}
		}()
	}

	go func() {
		time.Sleep(time.Second)
		a.manager.StartAllAutoStart(context.Background())
	}()
	go a.sessionCleaner(ctx)

	select {
	case err := <-errCh:
		cancel()
		return err
	case <-ctx.Done():
	}
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
	a.store.Close()
	return nil
}

func (a *App) sessionCleaner(ctx context.Context) {
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.store.DeleteExpiredSessions()
		}
	}
}

func (a *App) handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", a.api.Router())
	mux.Handle("/", a.static())
	return mux
}

func (a *App) static() http.Handler {
	sub, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self' ws: wss:; font-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		clean := path.Clean("/" + r.URL.Path)
		if clean != "/" {
			if f, err := sub.Open(strings.TrimPrefix(clean, "/")); err == nil {
				_ = f.Close()
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		index, err := fs.ReadFile(sub, "index.html")
		if err != nil {
			http.Error(w, "minehelm frontend is not built", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(index)
	})
}
