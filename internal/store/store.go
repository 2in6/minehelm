package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"minehelm/internal/id"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	db      *sql.DB
	dataDir string
}

type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	DisplayName  string `json:"display_name"`
	PasswordHash string `json:"-"`
	Avatar       string `json:"avatar"`
	Banner       string `json:"banner"`
	Prefs        string `json:"prefs"`
	CreatedAt    int64  `json:"created_at"`
	Disabled     bool   `json:"disabled"`
}

type Server struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	OwnerID      string `json:"owner_id"`
	Provider     string `json:"provider"`
	Version      string `json:"version"`
	RamMB        int    `json:"ram_mb"`
	Port         int    `json:"port"`
	JavaPath     string `json:"java_path"`
	JarFile      string `json:"jar_file"`
	StartupMode  string `json:"startup_mode"`
	ScriptFile   string `json:"script_file"`
	NetworkMode  string `json:"network_mode"`
	Status       string `json:"status"`
	PID          int    `json:"pid"`
	AutoStart    bool   `json:"auto_start"`
	SettingsJSON string `json:"settings_json"`
	CreatedAt    int64  `json:"created_at"`
	UpdatedAt    int64  `json:"updated_at"`
	OwnerName    string `json:"owner_name,omitempty"`
	OwnerAvatar  string `json:"owner_avatar,omitempty"`
}

type Audit struct {
	ID        int64  `json:"id"`
	UserID    string `json:"user_id"`
	Username  string `json:"username,omitempty"`
	Action    string `json:"action"`
	Target    string `json:"target"`
	Detail    string `json:"detail"`
	CreatedAt int64  `json:"created_at"`
}

type Backup struct {
	ID        string `json:"id"`
	ServerID  string `json:"server_id"`
	File      string `json:"file"`
	Size      int64  `json:"size"`
	CreatedAt int64  `json:"created_at"`
}

type Schedule struct {
	ID              string `json:"id"`
	ServerID        string `json:"server_id"`
	Action          string `json:"action"`
	IntervalMinutes int    `json:"interval_minutes"`
	Command         string `json:"command"`
	Enabled         bool   `json:"enabled"`
	LastRun         int64  `json:"last_run"`
}

func Open(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dataDir, "minehelm.db")
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, dataDir: dataDir}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) DataDir() string { return s.dataDir }

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			username TEXT NOT NULL UNIQUE COLLATE NOCASE,
			display_name TEXT NOT NULL,
			password_hash TEXT NOT NULL,
			avatar TEXT NOT NULL DEFAULT '',
			banner TEXT NOT NULL DEFAULT '',
			prefs TEXT NOT NULL DEFAULT '{}',
			created_at INTEGER NOT NULL,
			disabled INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			token_hash TEXT NOT NULL UNIQUE,
			created_at INTEGER NOT NULL,
			expires_at INTEGER NOT NULL,
			last_seen INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS servers (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			owner_id TEXT NOT NULL REFERENCES users(id),
			provider TEXT NOT NULL,
			version TEXT NOT NULL,
			ram_mb INTEGER NOT NULL DEFAULT 2048,
			port INTEGER NOT NULL DEFAULT 25565,
			java_path TEXT NOT NULL DEFAULT 'java',
			jar_file TEXT NOT NULL DEFAULT 'server.jar',
			startup_mode TEXT NOT NULL DEFAULT 'jar',
			script_file TEXT NOT NULL DEFAULT '',
			network_mode TEXT NOT NULL DEFAULT 'lan',
			status TEXT NOT NULL DEFAULT 'creating',
			pid INTEGER NOT NULL DEFAULT 0,
			auto_start INTEGER NOT NULL DEFAULT 0,
			settings_json TEXT NOT NULL DEFAULT '{}',
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS audit (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id TEXT NOT NULL DEFAULT '',
			action TEXT NOT NULL,
			target TEXT NOT NULL DEFAULT '',
			detail TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS backups (
			id TEXT PRIMARY KEY,
			server_id TEXT NOT NULL,
			file TEXT NOT NULL,
			size INTEGER NOT NULL,
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS schedules (
			id TEXT PRIMARY KEY,
			server_id TEXT NOT NULL,
			action TEXT NOT NULL,
			interval_minutes INTEGER NOT NULL DEFAULT 60,
			command TEXT NOT NULL DEFAULT '',
			enabled INTEGER NOT NULL DEFAULT 1,
			last_run INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_token ON sessions(token_hash)`,
		`CREATE INDEX IF NOT EXISTS idx_servers_owner ON servers(owner_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_created ON audit(created_at DESC)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}

func (s *Store) CountUsers() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (s *Store) EnsureLocalUser() (*User, error) {
	u, err := s.GetUserByUsername("local")
	if err == nil {
		return u, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	return s.CreateUser("local", "local", "!")
}

func (s *Store) CreateUser(username, displayName, passwordHash string) (*User, error) {
	now := time.Now().Unix()
	u := &User{
		ID:           id.New(),
		Username:     username,
		DisplayName:  displayName,
		PasswordHash: passwordHash,
		Prefs:        `{"theme":"dark","accent":"emerald","density":"comfortable"}`,
		CreatedAt:    now,
	}
	if u.DisplayName == "" {
		u.DisplayName = username
	}
	_, err := s.db.Exec(`INSERT INTO users(id, username, display_name, password_hash, prefs, created_at) VALUES(?,?,?,?,?,?)`,
		u.ID, u.Username, u.DisplayName, u.PasswordHash, u.Prefs, u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func scanUser(row interface{ Scan(...any) error }) (*User, error) {
	var u User
	var disabled int
	err := row.Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &u.Avatar, &u.Banner, &u.Prefs, &u.CreatedAt, &disabled)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	u.Disabled = disabled != 0
	return &u, nil
}

func (s *Store) GetUser(id string) (*User, error) {
	return scanUser(s.db.QueryRow(`SELECT id, username, display_name, password_hash, avatar, banner, prefs, created_at, disabled FROM users WHERE id=?`, id))
}

func (s *Store) GetUserByUsername(username string) (*User, error) {
	return scanUser(s.db.QueryRow(`SELECT id, username, display_name, password_hash, avatar, banner, prefs, created_at, disabled FROM users WHERE username=?`, username))
}

func (s *Store) ListUsers() ([]User, error) {
	rows, err := s.db.Query(`SELECT id, username, display_name, password_hash, avatar, banner, prefs, created_at, disabled FROM users ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

func (s *Store) UpdateProfile(id, displayName, prefs string) error {
	_, err := s.db.Exec(`UPDATE users SET display_name=?, prefs=? WHERE id=?`, displayName, prefs, id)
	return err
}

func (s *Store) UpdatePassword(id, hash string) error {
	_, err := s.db.Exec(`UPDATE users SET password_hash=? WHERE id=?`, hash, id)
	return err
}

func (s *Store) SetUserDisabled(id string, disabled bool) error {
	_, err := s.db.Exec(`UPDATE users SET disabled=? WHERE id=?`, boolInt(disabled), id)
	return err
}

func (s *Store) DeleteSessionsForUser(id string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE user_id=?`, id)
	return err
}

func (s *Store) TransferServers(from, to string) error {
	_, err := s.db.Exec(`UPDATE servers SET owner_id=? WHERE owner_id=?`, to, from)
	return err
}

func (s *Store) SetUserMedia(id, kind, filename string) error {
	if kind == "avatar" {
		_, err := s.db.Exec(`UPDATE users SET avatar=? WHERE id=?`, filename, id)
		return err
	}
	_, err := s.db.Exec(`UPDATE users SET banner=? WHERE id=?`, filename, id)
	return err
}

func (s *Store) DeleteUser(id string) error {
	_, err := s.db.Exec(`DELETE FROM users WHERE id=?`, id)
	return err
}

func (s *Store) CreateSession(userID, tokenHash string, expiresAt int64) error {
	now := time.Now().Unix()
	_, err := s.db.Exec(`INSERT INTO sessions(id,user_id,token_hash,created_at,expires_at,last_seen) VALUES(?,?,?,?,?,?)`,
		id.New(), userID, tokenHash, now, expiresAt, now)
	return err
}

func (s *Store) UserBySession(tokenHash string) (*User, error) {
	u, err := scanUser(s.db.QueryRow(`
		SELECT u.id, u.username, u.display_name, u.password_hash, u.avatar, u.banner, u.prefs, u.created_at, u.disabled
		FROM sessions s JOIN users u ON u.id=s.user_id
		WHERE s.token_hash=? AND s.expires_at>?`, tokenHash, time.Now().Unix()))
	if err != nil {
		return nil, err
	}
	_, _ = s.db.Exec(`UPDATE sessions SET last_seen=? WHERE token_hash=?`, time.Now().Unix(), tokenHash)
	return u, nil
}

func (s *Store) DeleteSession(tokenHash string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash=?`, tokenHash)
	return err
}

func (s *Store) DeleteExpiredSessions() {
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE expires_at<?`, time.Now().Unix())
}

func (s *Store) CreateServer(sv *Server) error {
	now := time.Now().Unix()
	sv.CreatedAt = now
	sv.UpdatedAt = now
	if sv.Status == "" {
		sv.Status = "creating"
	}
	if sv.JavaPath == "" {
		sv.JavaPath = "java"
	}
	if sv.JarFile == "" {
		sv.JarFile = "server.jar"
	}
	if sv.StartupMode == "" {
		sv.StartupMode = "jar"
	}
	if sv.NetworkMode == "" {
		sv.NetworkMode = "lan"
	}
	_, err := s.db.Exec(`INSERT INTO servers
		(id,name,owner_id,provider,version,ram_mb,port,java_path,jar_file,startup_mode,script_file,network_mode,status,pid,auto_start,settings_json,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		sv.ID, sv.Name, sv.OwnerID, sv.Provider, sv.Version, sv.RamMB, sv.Port, sv.JavaPath, sv.JarFile,
		sv.StartupMode, sv.ScriptFile, sv.NetworkMode, sv.Status, sv.PID, boolInt(sv.AutoStart), sv.SettingsJSON, sv.CreatedAt, sv.UpdatedAt)
	return err
}

func (s *Store) GetServer(id string) (*Server, error) {
	return s.getServerWhere(`s.id=?`, id)
}

func (s *Store) getServerWhere(where string, args ...any) (*Server, error) {
	sv := &Server{}
	var autoStart int
	err := s.db.QueryRow(`SELECT s.id,s.name,s.owner_id,s.provider,s.version,s.ram_mb,s.port,s.java_path,s.jar_file,
		s.startup_mode,s.script_file,s.network_mode,s.status,s.pid,s.auto_start,s.settings_json,s.created_at,s.updated_at,
		COALESCE(u.display_name,u.username,''), COALESCE(u.avatar,'')
		FROM servers s LEFT JOIN users u ON u.id=s.owner_id WHERE `+where, args...).Scan(
		&sv.ID, &sv.Name, &sv.OwnerID, &sv.Provider, &sv.Version, &sv.RamMB, &sv.Port, &sv.JavaPath, &sv.JarFile,
		&sv.StartupMode, &sv.ScriptFile, &sv.NetworkMode, &sv.Status, &sv.PID, &autoStart, &sv.SettingsJSON,
		&sv.CreatedAt, &sv.UpdatedAt, &sv.OwnerName, &sv.OwnerAvatar)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	sv.AutoStart = autoStart != 0
	return sv, nil
}

func (s *Store) ListServers() ([]Server, error) {
	rows, err := s.db.Query(`SELECT s.id,s.name,s.owner_id,s.provider,s.version,s.ram_mb,s.port,s.java_path,s.jar_file,
		s.startup_mode,s.script_file,s.network_mode,s.status,s.pid,s.auto_start,s.settings_json,s.created_at,s.updated_at,
		COALESCE(u.display_name,u.username,''), COALESCE(u.avatar,'')
		FROM servers s LEFT JOIN users u ON u.id=s.owner_id ORDER BY s.created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Server
	for rows.Next() {
		sv := Server{}
		var autoStart int
		if err := rows.Scan(&sv.ID, &sv.Name, &sv.OwnerID, &sv.Provider, &sv.Version, &sv.RamMB, &sv.Port, &sv.JavaPath, &sv.JarFile,
			&sv.StartupMode, &sv.ScriptFile, &sv.NetworkMode, &sv.Status, &sv.PID, &autoStart, &sv.SettingsJSON,
			&sv.CreatedAt, &sv.UpdatedAt, &sv.OwnerName, &sv.OwnerAvatar); err != nil {
			return nil, err
		}
		sv.AutoStart = autoStart != 0
		out = append(out, sv)
	}
	return out, rows.Err()
}

func (s *Store) UpdateServer(sv *Server) error {
	sv.UpdatedAt = time.Now().Unix()
	_, err := s.db.Exec(`UPDATE servers SET name=?,provider=?,version=?,ram_mb=?,port=?,java_path=?,jar_file=?,
		startup_mode=?,script_file=?,network_mode=?,auto_start=?,settings_json=?,updated_at=? WHERE id=?`,
		sv.Name, sv.Provider, sv.Version, sv.RamMB, sv.Port, sv.JavaPath, sv.JarFile,
		sv.StartupMode, sv.ScriptFile, sv.NetworkMode, boolInt(sv.AutoStart), sv.SettingsJSON, sv.UpdatedAt, sv.ID)
	return err
}

func (s *Store) SetServerStatus(id, status string, pid int) error {
	_, err := s.db.Exec(`UPDATE servers SET status=?,pid=?,updated_at=? WHERE id=?`, status, pid, time.Now().Unix(), id)
	return err
}

func (s *Store) DeleteServer(id string) error {
	_, err := s.db.Exec(`DELETE FROM servers WHERE id=?`, id)
	return err
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

func (s *Store) GetSetting(key, def string) string {
	var v string
	if err := s.db.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v); err != nil {
		return def
	}
	return v
}

func (s *Store) AddAudit(userID, action, target, detail string) {
	_, _ = s.db.Exec(`INSERT INTO audit(user_id,action,target,detail,created_at) VALUES(?,?,?,?,?)`,
		userID, action, target, detail, time.Now().Unix())
}

func (s *Store) ListAudit(limit int) ([]Audit, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.Query(`SELECT a.id,a.user_id,COALESCE(u.display_name,u.username,''),a.action,a.target,a.detail,a.created_at
		FROM audit a LEFT JOIN users u ON u.id=a.user_id ORDER BY a.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Audit
	for rows.Next() {
		var a Audit
		if err := rows.Scan(&a.ID, &a.UserID, &a.Username, &a.Action, &a.Target, &a.Detail, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) AddBackup(b *Backup) error {
	_, err := s.db.Exec(`INSERT INTO backups(id,server_id,file,size,created_at) VALUES(?,?,?,?,?)`,
		b.ID, b.ServerID, b.File, b.Size, b.CreatedAt)
	return err
}

func (s *Store) ListBackups(serverID string) ([]Backup, error) {
	rows, err := s.db.Query(`SELECT id,server_id,file,size,created_at FROM backups WHERE server_id=? ORDER BY created_at DESC`, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Backup
	for rows.Next() {
		var b Backup
		if err := rows.Scan(&b.ID, &b.ServerID, &b.File, &b.Size, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Store) GetBackup(id string) (*Backup, error) {
	var b Backup
	err := s.db.QueryRow(`SELECT id,server_id,file,size,created_at FROM backups WHERE id=?`, id).
		Scan(&b.ID, &b.ServerID, &b.File, &b.Size, &b.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &b, err
}

func (s *Store) DeleteBackup(id string) error {
	_, err := s.db.Exec(`DELETE FROM backups WHERE id=?`, id)
	return err
}

func (s *Store) ListSchedules(serverID string) ([]Schedule, error) {
	rows, err := s.db.Query(`SELECT id,server_id,action,interval_minutes,command,enabled,last_run FROM schedules WHERE server_id=? ORDER BY action`, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Schedule
	for rows.Next() {
		var sc Schedule
		var enabled int
		if err := rows.Scan(&sc.ID, &sc.ServerID, &sc.Action, &sc.IntervalMinutes, &sc.Command, &enabled, &sc.LastRun); err != nil {
			return nil, err
		}
		sc.Enabled = enabled != 0
		out = append(out, sc)
	}
	return out, rows.Err()
}

func (s *Store) AllSchedules() ([]Schedule, error) {
	rows, err := s.db.Query(`SELECT id,server_id,action,interval_minutes,command,enabled,last_run FROM schedules WHERE enabled=1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Schedule
	for rows.Next() {
		var sc Schedule
		var enabled int
		if err := rows.Scan(&sc.ID, &sc.ServerID, &sc.Action, &sc.IntervalMinutes, &sc.Command, &enabled, &sc.LastRun); err != nil {
			return nil, err
		}
		sc.Enabled = enabled != 0
		out = append(out, sc)
	}
	return out, rows.Err()
}

func (s *Store) UpsertSchedule(sc *Schedule) error {
	if sc.ID == "" {
		sc.ID = id.New()
	}
	_, err := s.db.Exec(`INSERT INTO schedules(id,server_id,action,interval_minutes,command,enabled,last_run)
		VALUES(?,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET action=excluded.action,interval_minutes=excluded.interval_minutes,
		command=excluded.command,enabled=excluded.enabled,last_run=excluded.last_run`,
		sc.ID, sc.ServerID, sc.Action, sc.IntervalMinutes, sc.Command, boolInt(sc.Enabled), sc.LastRun)
	return err
}

func (s *Store) DeleteSchedule(serverID, id string) error {
	_, err := s.db.Exec(`DELETE FROM schedules WHERE id=? AND server_id=?`, id, serverID)
	return err
}

func (s *Store) MarkScheduleRun(id string) {
	_, _ = s.db.Exec(`UPDATE schedules SET last_run=? WHERE id=?`, time.Now().Unix(), id)
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
