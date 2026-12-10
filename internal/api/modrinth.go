package api

import (
	"context"
	"crypto/sha1"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type modrinthHit struct {
	ProjectID   string `json:"project_id"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Downloads   int64  `json:"downloads"`
	ProjectType string `json:"project_type"`
}

type modrinthFile struct {
	URL      string            `json:"url"`
	Filename string            `json:"filename"`
	Primary  bool              `json:"primary"`
	Size     int64             `json:"size"`
	Hashes   map[string]string `json:"hashes"`
}

type modrinthVersion struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	VersionNumber string         `json:"version_number"`
	GameVersions  []string       `json:"game_versions"`
	Loaders       []string       `json:"loaders"`
	Files         []modrinthFile `json:"files"`
}

var projectIDRE = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

var modrinthClient = &http.Client{Timeout: 2 * time.Minute}

func modrinthKind(provider string) string {
	switch provider {
	case "paper", "purpur":
		return "plugin"
	case "fabric", "forge", "neoforge":
		return "mod"
	default:
		return ""
	}
}

func modrinthDir(provider string) string {
	if modrinthKind(provider) == "plugin" {
		return "plugins"
	}
	return "mods"
}

func (a *API) modrinthSearch(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	kind := modrinthKind(sv.Provider)
	if kind == "" {
		writeError(w, http.StatusBadRequest, "this server type does not support mods or plugins")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	facets := fmt.Sprintf(`[["project_type:%s"]]`, kind)
	u := "https://api.modrinth.com/v2/search?limit=20&query=" + url.QueryEscape(q) + "&facets=" + url.QueryEscape(facets)
	var data struct {
		Hits []modrinthHit `json:"hits"`
	}
	if err := getModrinthJSON(r.Context(), u, &data); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	if data.Hits == nil {
		data.Hits = []modrinthHit{}
	}
	writeJSON(w, http.StatusOK, data.Hits)
}

func (a *API) modrinthInstall(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	kind := modrinthKind(sv.Provider)
	if kind == "" {
		writeError(w, http.StatusBadRequest, "this server type does not support mods or plugins")
		return
	}
	var body struct {
		ProjectID string `json:"project_id"`
	}
	if err := readJSON(r, &body); err != nil || !projectIDRE.MatchString(body.ProjectID) {
		writeError(w, http.StatusBadRequest, "invalid project")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	var versions []modrinthVersion
	if err := getModrinthJSON(ctx, "https://api.modrinth.com/v2/project/"+body.ProjectID+"/version", &versions); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	picked, file, err := pickModrinthVersion(versions, sv.Version, kind)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if file.Size > 300<<20 {
		writeError(w, http.StatusRequestEntityTooLarge, "file is larger than 300 mb")
		return
	}
	name := filepath.Base(file.Filename)
	if !strings.HasSuffix(strings.ToLower(name), ".jar") {
		writeError(w, http.StatusBadRequest, "modrinth file is not a jar")
		return
	}
	dir := filepath.Join(a.manager.WorldDir(sv.ID), modrinthDir(sv.Provider))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	path := filepath.Join(dir, name)
	if err := downloadModrinth(ctx, file.URL, path, file.Hashes); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	a.audit(r, "modrinth.install", sv.Name, body.ProjectID+" -> "+name)
	writeJSON(w, http.StatusCreated, map[string]any{
		"file":             name,
		"version":          picked.VersionNumber,
		"restart_required": sv.Status == "running",
	})
}

func (a *API) listMods(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	kind := modrinthKind(sv.Provider)
	if kind == "" {
		writeError(w, http.StatusBadRequest, "this server type does not support mods or plugins")
		return
	}
	dir := filepath.Join(a.manager.WorldDir(sv.ID), modrinthDir(sv.Provider))
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, http.StatusOK, []any{})
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]map[string]any, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".jar") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		out = append(out, map[string]any{
			"name":     entry.Name(),
			"size":     info.Size(),
			"mod_time": info.ModTime().Unix(),
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) deleteMod(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	kind := modrinthKind(sv.Provider)
	if kind == "" {
		writeError(w, http.StatusBadRequest, "this server type does not support mods or plugins")
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	name := filepath.Base(body.Name)
	if name != body.Name || !strings.HasSuffix(strings.ToLower(name), ".jar") {
		writeError(w, http.StatusBadRequest, "invalid file")
		return
	}
	path := filepath.Join(a.manager.WorldDir(sv.ID), modrinthDir(sv.Provider), name)
	if err := os.Remove(path); err != nil {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}
	a.audit(r, "modrinth.delete", sv.Name, name)
	w.WriteHeader(http.StatusNoContent)
}

func pickModrinthVersion(versions []modrinthVersion, gameVersion, kind string) (modrinthVersion, modrinthFile, error) {
	allowed := map[string]bool{}
	if kind == "plugin" {
		for _, l := range []string{"paper", "purpur", "spigot", "bukkit"} {
			allowed[l] = true
		}
	} else {
		for _, l := range []string{"fabric", "forge", "neoforge"} {
			allowed[l] = true
		}
	}
	for _, v := range versions {
		if !containsString(v.GameVersions, gameVersion) {
			continue
		}
		loaderOK := false
		for _, l := range v.Loaders {
			if allowed[strings.ToLower(l)] {
				loaderOK = true
				break
			}
		}
		if !loaderOK {
			continue
		}
		for _, f := range v.Files {
			if strings.HasSuffix(strings.ToLower(f.Filename), ".jar") && f.Primary {
				return v, f, nil
			}
		}
		for _, f := range v.Files {
			if strings.HasSuffix(strings.ToLower(f.Filename), ".jar") {
				return v, f, nil
			}
		}
	}
	return modrinthVersion{}, modrinthFile{}, fmt.Errorf("no compatible version for %s", gameVersion)
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if strings.EqualFold(item, value) {
			return true
		}
	}
	return false
}

func getModrinthJSON(ctx context.Context, u string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "minehelm/0.1 (local minecraft panel)")
	resp, err := modrinthClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("modrinth returned %s", resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(out)
}

func downloadModrinth(ctx context.Context, u, path string, hashes map[string]string) error {
	parsed, err := url.Parse(u)
	if err != nil || parsed.Scheme != "https" || (parsed.Hostname() != "modrinth.com" && !strings.HasSuffix(parsed.Hostname(), ".modrinth.com")) {
		return errors.New("invalid download url")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "minehelm/0.1 (local minecraft panel)")
	resp, err := modrinthClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned %s", resp.Status)
	}
	tmp := path + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	h512 := sha512.New()
	h1 := sha1.New()
	_, copyErr := io.Copy(io.MultiWriter(f, h512, h1), io.LimitReader(resp.Body, 300<<20))
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(tmp)
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	}
	got512 := hex.EncodeToString(h512.Sum(nil))
	got1 := hex.EncodeToString(h1.Sum(nil))
	if want := hashes["sha512"]; want != "" && !strings.EqualFold(want, got512) {
		_ = os.Remove(tmp)
		return errors.New("download checksum did not match")
	}
	if want := hashes["sha1"]; want != "" && !strings.EqualFold(want, got1) {
		_ = os.Remove(tmp)
		return errors.New("download checksum did not match")
	}
	return os.Rename(tmp, path)
}
