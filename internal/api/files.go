package api

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type fileEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Dir     bool   `json:"dir"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"mod_time"`
	Mode    string `json:"mode"`
}

func (a *API) listFiles(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	root := a.manager.WorldDir(sv.ID)
	full, rel, err := safePath(root, r.URL.Query().Get("path"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	entries, err := os.ReadDir(full)
	if err != nil {
		if os.IsNotExist(err) {
			writeError(w, http.StatusNotFound, "folder not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]fileEntry, 0, len(entries))
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}
		child := filepath.ToSlash(filepath.Join(rel, e.Name()))
		if rel == "" {
			child = e.Name()
		}
		out = append(out, fileEntry{
			Name:    e.Name(),
			Path:    child,
			Dir:     e.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime().Unix(),
			Mode:    info.Mode().String(),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Dir != out[j].Dir {
			return out[i].Dir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	writeJSON(w, http.StatusOK, map[string]any{"path": rel, "entries": out})
}

func (a *API) readFile(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	full, rel, err := safePath(a.manager.WorldDir(sv.ID), r.URL.Query().Get("path"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	info, err := os.Stat(full)
	if err != nil {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}
	if info.IsDir() {
		writeError(w, http.StatusBadRequest, "that is a folder")
		return
	}
	if info.Size() > 10<<20 {
		writeError(w, http.StatusRequestEntityTooLarge, "file is larger than 10 mb")
		return
	}
	data, err := os.ReadFile(full)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if isBinary(data) {
		writeError(w, http.StatusUnsupportedMediaType, "binary file, download it instead")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"path": rel, "content": string(data)})
}

func (a *API) writeFile(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	var body struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if len(body.Content) > 5<<20 {
		writeError(w, http.StatusRequestEntityTooLarge, "file is too large to edit here")
		return
	}
	full, _, err := safePath(a.manager.WorldDir(sv.ID), body.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.WriteFile(full, []byte(body.Content), 0o644); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.audit(r, "file.write", sv.Name, body.Path)
	writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
}

func (a *API) downloadFile(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	full, rel, err := safePath(a.manager.WorldDir(sv.ID), r.URL.Query().Get("path"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(rel)))
	http.ServeFile(w, r, full)
}

func (a *API) mkdir(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	var body struct {
		Path string `json:"path"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	full, _, err := safePath(a.manager.WorldDir(sv.ID), body.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := os.MkdirAll(full, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.audit(r, "file.mkdir", sv.Name, body.Path)
	writeJSON(w, http.StatusOK, map[string]string{"status": "created"})
}

func (a *API) renameFile(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	var body struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	root := a.manager.WorldDir(sv.ID)
	from, _, err := safePath(root, body.From)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	to, _, err := safePath(root, body.To)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := os.Stat(to); err == nil {
		writeError(w, http.StatusConflict, "target already exists")
		return
	}
	if err := os.Rename(from, to); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.audit(r, "file.rename", sv.Name, body.From+" -> "+body.To)
	writeJSON(w, http.StatusOK, map[string]string{"status": "renamed"})
}

func (a *API) deleteFile(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	var body struct {
		Path string `json:"path"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	full, rel, err := safePath(a.manager.WorldDir(sv.ID), body.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if rel == "" {
		writeError(w, http.StatusBadRequest, "cannot delete the server root")
		return
	}
	if err := os.RemoveAll(full); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.audit(r, "file.delete", sv.Name, body.Path)
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (a *API) uploadFile(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 512<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "upload is too large")
		return
	}
	dir, _, err := safePath(a.manager.WorldDir(sv.ID), r.FormValue("path"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		files = r.MultipartForm.File["file"]
	}
	if len(files) == 0 {
		writeError(w, http.StatusBadRequest, "no files uploaded")
		return
	}
	for _, header := range files {
		name := filepath.Base(header.Filename)
		if name == "." || name == "/" || name == "" {
			continue
		}
		in, err := header.Open()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		out, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			in.Close()
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		_, copyErr := io.Copy(out, in)
		in.Close()
		out.Close()
		if copyErr != nil {
			writeError(w, http.StatusInternalServerError, copyErr.Error())
			return
		}
	}
	a.audit(r, "file.upload", sv.Name, fmt.Sprint(len(files))+" file(s)")
	writeJSON(w, http.StatusOK, map[string]string{"status": "uploaded"})
}

func (a *API) archiveFiles(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	var body struct {
		Path string `json:"path"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	full, rel, err := safePath(a.manager.WorldDir(sv.ID), body.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	info, err := os.Stat(full)
	if err != nil {
		writeError(w, http.StatusNotFound, "file not found")
		return
	}
	if !info.IsDir() {
		writeError(w, http.StatusBadRequest, "only folders can be archived here")
		return
	}
	if rel == "" {
		writeError(w, http.StatusBadRequest, "cannot archive the server root")
		return
	}
	parent := filepath.Dir(full)
	name := filepath.Base(full) + ".zip"
	target := filepath.Join(parent, name)
	if _, err := os.Stat(target); err == nil {
		writeError(w, http.StatusConflict, name+" already exists")
		return
	}
	out, err := os.Create(target)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	zw := zip.NewWriter(out)
	walkErr := filepath.WalkDir(full, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		relPath, err := filepath.Rel(full, path)
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(infoFor(path))
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(filepath.Join(filepath.Base(full), relPath))
		header.Method = zip.Deflate
		w, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, f)
		f.Close()
		return err
	})
	if walkErr == nil {
		walkErr = zw.Close()
	} else {
		_ = zw.Close()
	}
	_ = out.Close()
	if walkErr != nil {
		_ = os.Remove(target)
		writeError(w, http.StatusInternalServerError, walkErr.Error())
		return
	}
	a.audit(r, "file.archive", sv.Name, rel)
	writeJSON(w, http.StatusCreated, map[string]string{"file": filepath.ToSlash(filepath.Join(filepath.Dir(rel), name))})
}

func (a *API) extractFile(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	var body struct {
		Path string `json:"path"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	full, rel, err := safePath(a.manager.WorldDir(sv.ID), body.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !strings.HasSuffix(strings.ToLower(full), ".zip") {
		writeError(w, http.StatusBadRequest, "only .zip files can be extracted")
		return
	}
	zr, err := zip.OpenReader(full)
	if err != nil {
		writeError(w, http.StatusBadRequest, "could not open zip")
		return
	}
	defer zr.Close()
	target := strings.TrimSuffix(full, filepath.Ext(full))
	if _, err := os.Stat(target); err == nil {
		target = target + "-" + time.Now().Format("20060102-150405")
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var total int64
	for _, f := range zr.File {
		name := filepath.Clean(filepath.FromSlash(f.Name))
		if name == "." || strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			continue
		}
		total += int64(f.UncompressedSize64)
		if total > 2<<30 {
			writeError(w, http.StatusBadRequest, "zip expands to more than 2 gb")
			return
		}
		dest := filepath.Join(target, name)
		absTarget, _ := filepath.Abs(target)
		absDest, _ := filepath.Abs(dest)
		if absDest != absTarget && !strings.HasPrefix(absDest, absTarget+string(os.PathSeparator)) {
			continue
		}
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(dest, 0o755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		rc, err := f.Open()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode())
		if err != nil {
			rc.Close()
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		_, copyErr := io.Copy(out, rc)
		rc.Close()
		out.Close()
		if copyErr != nil {
			writeError(w, http.StatusInternalServerError, copyErr.Error())
			return
		}
	}
	a.audit(r, "file.extract", sv.Name, rel)
	writeJSON(w, http.StatusOK, map[string]string{"path": filepath.ToSlash(filepath.Join(filepath.Dir(rel), filepath.Base(target)))})
}

func safePath(root, rel string) (string, string, error) {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", "", err
	}
	rel = strings.TrimSpace(filepath.ToSlash(rel))
	if filepath.IsAbs(filepath.FromSlash(rel)) {
		return "", "", fmt.Errorf("absolute paths are not allowed")
	}
	rel = strings.TrimPrefix(rel, "/")
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." {
		clean = ""
	}
	if clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", "", fmt.Errorf("path escapes server folder")
	}
	full := filepath.Join(rootAbs, clean)
	abs, err := filepath.Abs(full)
	if err != nil {
		return "", "", err
	}
	if abs != rootAbs && !strings.HasPrefix(abs, rootAbs+string(os.PathSeparator)) {
		return "", "", fmt.Errorf("path escapes server folder")
	}
	check := abs
	for {
		if _, err := os.Lstat(check); err == nil {
			real, err := filepath.EvalSymlinks(check)
			if err == nil {
				realAbs, _ := filepath.Abs(real)
				if realAbs != rootAbs && !strings.HasPrefix(realAbs, rootAbs+string(os.PathSeparator)) {
					return "", "", fmt.Errorf("path escapes server folder")
				}
			}
			break
		}
		parent := filepath.Dir(check)
		if parent == check {
			break
		}
		check = parent
	}
	return abs, filepath.ToSlash(clean), nil
}

func isBinary(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	limit := len(data)
	if limit > 8000 {
		limit = 8000
	}
	for _, b := range data[:limit] {
		if b == 0 {
			return true
		}
	}
	return false
}

func infoFor(path string) os.FileInfo {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	return info
}
