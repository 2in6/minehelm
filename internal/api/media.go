package api

import (
	"bytes"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

func (a *API) serveUserMedia(w http.ResponseWriter, r *http.Request, kind string) {
	u, err := a.store.GetUser(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	name := u.Avatar
	if kind == "banner" {
		name = u.Banner
	}
	if name == "" {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join(a.dataDir, "media", "users", u.ID, filepath.Base(name))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, path)
}

func (a *API) uploadAvatar(w http.ResponseWriter, r *http.Request) {
	a.uploadMedia(w, r, "avatar", 512, 512)
}

func (a *API) uploadBanner(w http.ResponseWriter, r *http.Request) {
	a.uploadMedia(w, r, "banner", 1600, 400)
}

func (a *API) uploadMedia(w http.ResponseWriter, r *http.Request, kind string, width, height int) {
	u := userFrom(r)
	r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "image is too large")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing image")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 8<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "could not read image")
		return
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		writeError(w, http.StatusBadRequest, "unsupported image")
		return
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > 40_000_000 {
		writeError(w, http.StatusBadRequest, "image dimensions are too large")
		return
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		writeError(w, http.StatusBadRequest, "unsupported image")
		return
	}
	out := cropResize(img, width, height)
	dir := filepath.Join(a.dataDir, "media", "users", u.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	name := kind + ".jpg"
	path := filepath.Join(dir, name)
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := jpeg.Encode(f, out, &jpeg.Options{Quality: 88}); err != nil {
		f.Close()
		os.Remove(tmp)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := a.store.SetUserMedia(u.ID, kind, name); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.store.AddAudit(u.ID, "profile.media", kind, "updated "+kind)
	updated, _ := a.store.GetUser(u.ID)
	writeJSON(w, http.StatusOK, a.userJSON(updated, baseURL(r)))
}

func cropResize(src image.Image, width, height int) image.Image {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	targetAspect := float64(width) / float64(height)
	srcAspect := float64(sw) / float64(sh)
	var crop image.Rectangle
	if srcAspect > targetAspect {
		newW := int(float64(sh) * targetAspect)
		x0 := b.Min.X + (sw-newW)/2
		crop = image.Rect(x0, b.Min.Y, x0+newW, b.Max.Y)
	} else {
		newH := int(float64(sw) / targetAspect)
		y0 := b.Min.Y + (sh-newH)/2
		crop = image.Rect(b.Min.X, y0, b.Max.X, y0+newH)
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, crop, draw.Over, nil)
	return dst
}
