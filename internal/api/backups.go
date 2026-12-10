package api

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"minehelm/internal/id"
	"minehelm/internal/store"
)

func (a *API) listBackups(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	items, err := a.store.ListBackups(sv.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []store.Backup{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (a *API) createBackup(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	backup, err := a.makeBackup(sv)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.audit(r, "backup.create", sv.Name, backup.File)
	writeJSON(w, http.StatusCreated, backup)
}

func (a *API) makeBackup(sv *store.Server) (*store.Backup, error) {
	backupsDir := a.manager.BackupsDir(sv.ID)
	if err := os.MkdirAll(backupsDir, 0o755); err != nil {
		return nil, err
	}
	name := "backup-" + time.Now().Format("20060102-150405") + ".tar.gz"
	path := filepath.Join(backupsDir, name)
	tmp := path + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return nil, err
	}
	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)
	root := a.manager.WorldDir(sv.ID)
	walkErr := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		if d.IsDir() {
			header.Name += "/"
		}
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		_, err = io.Copy(tw, f)
		f.Close()
		return err
	})
	if walkErr == nil {
		walkErr = tw.Close()
	} else {
		_ = tw.Close()
	}
	if walkErr == nil {
		walkErr = gz.Close()
	} else {
		_ = gz.Close()
	}
	if walkErr == nil {
		walkErr = out.Close()
	} else {
		_ = out.Close()
	}
	if walkErr != nil {
		_ = os.Remove(tmp)
		return nil, walkErr
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	b := &store.Backup{
		ID:        id.New(),
		ServerID:  sv.ID,
		File:      name,
		Size:      info.Size(),
		CreatedAt: time.Now().Unix(),
	}
	if err := a.store.AddBackup(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (a *API) downloadBackup(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	b, err := a.store.GetBackup(r.PathValue("backupID"))
	if err != nil || b.ServerID != sv.ID {
		writeError(w, http.StatusNotFound, "backup not found")
		return
	}
	path := filepath.Join(a.manager.BackupsDir(sv.ID), filepath.Base(b.File))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filepath.Base(b.File)))
	http.ServeFile(w, r, path)
}

func (a *API) deleteBackup(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	b, err := a.store.GetBackup(r.PathValue("backupID"))
	if err != nil || b.ServerID != sv.ID {
		writeError(w, http.StatusNotFound, "backup not found")
		return
	}
	_ = os.Remove(filepath.Join(a.manager.BackupsDir(sv.ID), filepath.Base(b.File)))
	_ = a.store.DeleteBackup(b.ID)
	a.audit(r, "backup.delete", sv.Name, b.File)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) restoreBackup(w http.ResponseWriter, r *http.Request) {
	sv, ok := a.serverOr404(w, r)
	if !ok {
		return
	}
	b, err := a.store.GetBackup(r.PathValue("backupID"))
	if err != nil || b.ServerID != sv.ID {
		writeError(w, http.StatusNotFound, "backup not found")
		return
	}
	_ = a.manager.Power(r.Context(), sv.ID, "stop")
	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		status, _, err := a.manager.Status(r.Context(), sv.ID)
		if err != nil || status == "stopped" || status == "error" {
			break
		}
		time.Sleep(300 * time.Millisecond)
	}
	root := a.manager.WorldDir(sv.ID)
	safe := filepath.Join(a.manager.ServerDir(sv.ID), "server.before-restore-"+time.Now().Format("20060102-150405"))
	if _, err := os.Stat(root); err == nil {
		if err := os.Rename(root, safe); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := extractTarGz(filepath.Join(a.manager.BackupsDir(sv.ID), filepath.Base(b.File)), root); err != nil {
		_ = os.RemoveAll(root)
		_ = os.Rename(safe, root)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.audit(r, "backup.restore", sv.Name, b.File)
	writeJSON(w, http.StatusOK, map[string]string{"status": "restored", "safety_copy": filepath.Base(safe)})
}

func extractTarGz(path, target string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	absTarget, _ := filepath.Abs(target)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(filepath.FromSlash(header.Name))
		if name == "." || strings.HasPrefix(name, ".."+string(os.PathSeparator)) || filepath.IsAbs(name) {
			continue
		}
		if header.FileInfo().Mode()&os.ModeSymlink != 0 {
			continue
		}
		dest := filepath.Join(target, name)
		absDest, _ := filepath.Abs(dest)
		if absDest != absTarget && !strings.HasPrefix(absDest, absTarget+string(os.PathSeparator)) {
			continue
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode)&0o777)
			if err != nil {
				return err
			}
			_, err = io.Copy(out, tr)
			out.Close()
			if err != nil {
				return err
			}
		}
	}
	return nil
}
