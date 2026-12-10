package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"minehelm/internal/auth"
	"minehelm/internal/id"
	"minehelm/internal/server"
	"minehelm/internal/store"
)

const sessionCookie = "minehelm_session"

type API struct {
	dataDir  string
	store    *store.Store
	manager  *server.Manager
	version  string
	urls     []string
	lanIP    string
	upgrader websocket.Upgrader
}

func New(dataDir string, st *store.Store, mgr *server.Manager) *API {
	a := &API{
		dataDir: dataDir,
		store:   st,
		manager: mgr,
		version: "0.1.0",
		upgrader: websocket.Upgrader{
			ReadBufferSize:  32 * 1024,
			WriteBufferSize: 32 * 1024,
			CheckOrigin:     allowedOrigin,
		},
	}
	return a
}

func (a *API) SetAddresses(urls []string, lanIP string) {
	a.urls = urls
	a.lanIP = lanIP
}

func (a *API) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/status", a.status)
	mux.HandleFunc("POST /api/auth/signup", a.signup)
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.HandleFunc("POST /api/auth/logout", a.logout)

	mux.HandleFunc("GET /api/me", a.withUser(a.me))
	mux.HandleFunc("PATCH /api/me", a.withUser(a.updateMe))
	mux.HandleFunc("POST /api/me/avatar", a.withUser(a.uploadAvatar))
	mux.HandleFunc("POST /api/me/banner", a.withUser(a.uploadBanner))
	mux.HandleFunc("GET /api/users", a.withUser(a.listUsers))
	mux.HandleFunc("GET /api/users/{id}/avatar", a.withUser(a.userAvatar))
	mux.HandleFunc("GET /api/users/{id}/banner", a.withUser(a.userBanner))

	mux.HandleFunc("GET /api/providers", a.withUser(a.providers))
	mux.HandleFunc("GET /api/metrics", a.withUser(a.metrics))
	mux.HandleFunc("GET /api/audit", a.withUser(a.auditList))

	mux.HandleFunc("GET /api/servers", a.withUser(a.listServers))
	mux.HandleFunc("POST /api/servers", a.withUser(a.createServer))
	mux.HandleFunc("GET /api/servers/{id}", a.withUser(a.getServer))
	mux.HandleFunc("PATCH /api/servers/{id}", a.withUser(a.updateServer))
	mux.HandleFunc("DELETE /api/servers/{id}", a.withUser(a.deleteServer))
	mux.HandleFunc("POST /api/servers/{id}/power", a.withUser(a.power))
	mux.HandleFunc("POST /api/servers/{id}/command", a.withUser(a.command))
	mux.HandleFunc("GET /api/servers/{id}/console", a.withUser(a.console))
	mux.HandleFunc("GET /api/servers/{id}/console/ws", a.withUser(a.consoleWS))
	mux.HandleFunc("GET /api/servers/{id}/metrics", a.withUser(a.serverMetrics))

	mux.HandleFunc("GET /api/servers/{id}/files", a.withUser(a.listFiles))
	mux.HandleFunc("GET /api/servers/{id}/files/content", a.withUser(a.readFile))
	mux.HandleFunc("PUT /api/servers/{id}/files/content", a.withUser(a.writeFile))
	mux.HandleFunc("GET /api/servers/{id}/files/download", a.withUser(a.downloadFile))
	mux.HandleFunc("POST /api/servers/{id}/files/mkdir", a.withUser(a.mkdir))
	mux.HandleFunc("POST /api/servers/{id}/files/rename", a.withUser(a.renameFile))
	mux.HandleFunc("POST /api/servers/{id}/files/delete", a.withUser(a.deleteFile))
	mux.HandleFunc("POST /api/servers/{id}/files/upload", a.withUser(a.uploadFile))
	mux.HandleFunc("POST /api/servers/{id}/files/archive", a.withUser(a.archiveFiles))
	mux.HandleFunc("POST /api/servers/{id}/files/extract", a.withUser(a.extractFile))

	mux.HandleFunc("GET /api/servers/{id}/backups", a.withUser(a.listBackups))
	mux.HandleFunc("POST /api/servers/{id}/backups", a.withUser(a.createBackup))
	mux.HandleFunc("POST /api/servers/{id}/backups/{backupID}/restore", a.withUser(a.restoreBackup))
	mux.HandleFunc("GET /api/servers/{id}/backups/{backupID}/download", a.withUser(a.downloadBackup))
	mux.HandleFunc("DELETE /api/servers/{id}/backups/{backupID}", a.withUser(a.deleteBackup))

	mux.HandleFunc("GET /api/settings", a.withUser(a.getSettings))
	mux.HandleFunc("PATCH /api/settings", a.withUser(a.updateSettings))

	return a.security(mux)
}

func (a *API) security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		if r.URL.Path != "/api/status" {
			w.Header().Set("Cache-Control", "no-store")
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			if !sameOrigin(r) {
				writeError(w, http.StatusForbidden, "origin not allowed")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func allowedOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	host := u.Hostname()
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsPrivate()
}

func sameOrigin(r *http.Request) bool {
	return allowedOrigin(r)
}

func (a *API) withUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := a.currentUser(r)
		if u == nil {
			writeError(w, http.StatusUnauthorized, "login required")
			return
		}
		next(w, r.WithContext(withUser(r.Context(), u)))
	}
}

type userKey struct{}

func withUser(ctx context.Context, u *store.User) context.Context {
	return context.WithValue(ctx, userKey{}, u)
}

func userFrom(r *http.Request) *store.User {
	u, _ := r.Context().Value(userKey{}).(*store.User)
	return u
}

func (a *API) currentUser(r *http.Request) *store.User {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return nil
	}
	u, err := a.store.UserBySession(auth.TokenHash(c.Value))
	if err != nil || u.Disabled {
		return nil
	}
	return u
}

func (a *API) setSession(w http.ResponseWriter, userID string) error {
	token := id.Token(32)
	expires := time.Now().Add(30 * 24 * time.Hour)
	if err := a.store.CreateSession(userID, auth.TokenHash(token), expires.Unix()); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Expires:  expires,
		MaxAge:   int((30 * 24 * time.Hour).Seconds()),
	})
	return nil
}

func (a *API) clearSession(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		_ = a.store.DeleteSession(auth.TokenHash(c.Value))
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
}

func (a *API) status(w http.ResponseWriter, r *http.Request) {
	n, _ := a.store.CountUsers()
	signup := n == 0 || a.store.GetSetting("signup_enabled", "1") == "1"
	javaPath, _ := exec.LookPath("java")
	writeJSON(w, http.StatusOK, map[string]any{
		"setup":      n == 0,
		"signup":     signup,
		"users":      n,
		"version":    a.version,
		"urls":       a.urls,
		"lan_ip":     a.lanIP,
		"data_dir":   a.dataDir,
		"java":       javaPath,
		"server_now": time.Now().Unix(),
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 2<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func (a *API) audit(r *http.Request, action, target, detail string) {
	u := userFrom(r)
	uid := ""
	if u != nil {
		uid = u.ID
	}
	a.store.AddAudit(uid, action, target, detail)
}

func (a *API) serverOr404(w http.ResponseWriter, r *http.Request) (*store.Server, bool) {
	sv, err := a.store.GetServer(r.PathValue("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "server not found")
		} else {
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return nil, false
	}
	return sv, true
}

func (a *API) settingBool(key string, def bool) bool {
	v := a.store.GetSetting(key, "")
	if v == "" {
		return def
	}
	return v == "1" || strings.EqualFold(v, "true")
}

func (a *API) userJSON(u *store.User, base string) map[string]any {
	avatar := ""
	if u.Avatar != "" {
		avatar = base + "/api/users/" + u.ID + "/avatar"
	}
	banner := ""
	if u.Banner != "" {
		banner = base + "/api/users/" + u.ID + "/banner"
	}
	return map[string]any{
		"id":           u.ID,
		"username":     u.Username,
		"display_name": u.DisplayName,
		"avatar":       avatar,
		"banner":       banner,
		"prefs":        u.Prefs,
		"created_at":   u.CreatedAt,
		"disabled":     u.Disabled,
	}
}

func baseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}
