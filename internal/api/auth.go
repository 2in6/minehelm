package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"minehelm/internal/auth"
	"minehelm/internal/store"
)

func (a *API) signup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	body.Username = strings.TrimSpace(body.Username)
	body.DisplayName = strings.TrimSpace(body.DisplayName)
	if err := auth.ValidateUsername(body.Username); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := auth.ValidatePassword(body.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	n, _ := a.store.CountUsers()
	if n > 0 && !a.settingBool("signup_enabled", true) {
		writeError(w, http.StatusForbidden, "signup is disabled")
		return
	}
	hash, err := auth.HashPassword(body.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	u, err := a.store.CreateUser(body.Username, body.DisplayName, hash)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			writeError(w, http.StatusConflict, "that username is taken")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := a.setSession(w, u.ID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.store.AddAudit(u.ID, "account.create", u.Username, "created account")
	writeJSON(w, http.StatusCreated, a.userJSON(u, baseURL(r)))
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	u, err := a.store.GetUserByUsername(strings.TrimSpace(body.Username))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "wrong username or password")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if u.Disabled || !auth.VerifyPassword(u.PasswordHash, body.Password) {
		writeError(w, http.StatusUnauthorized, "wrong username or password")
		return
	}
	if err := a.setSession(w, u.ID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.store.AddAudit(u.ID, "account.login", u.Username, "signed in")
	writeJSON(w, http.StatusOK, a.userJSON(u, baseURL(r)))
}

func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	a.clearSession(w, r)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	writeJSON(w, http.StatusOK, a.userJSON(u, baseURL(r)))
}

func (a *API) updateMe(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	var body struct {
		DisplayName string `json:"display_name"`
		Prefs       string `json:"prefs"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	display := strings.TrimSpace(body.DisplayName)
	if display == "" {
		display = u.Username
	}
	if len(display) > 48 {
		writeError(w, http.StatusBadRequest, "display name is too long")
		return
	}
	prefs := strings.TrimSpace(body.Prefs)
	if prefs == "" {
		prefs = u.Prefs
	}
	if !json.Valid([]byte(prefs)) {
		writeError(w, http.StatusBadRequest, "invalid preferences")
		return
	}
	if err := a.store.UpdateProfile(u.ID, display, prefs); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	updated, err := a.store.GetUser(u.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.store.AddAudit(u.ID, "account.update", u.Username, "updated profile")
	writeJSON(w, http.StatusOK, a.userJSON(updated, baseURL(r)))
}

func (a *API) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := a.store.ListUsers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]map[string]any, 0, len(users))
	for i := range users {
		out = append(out, a.userJSON(&users[i], baseURL(r)))
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) userAvatar(w http.ResponseWriter, r *http.Request) {
	a.serveUserMedia(w, r, "avatar")
}

func (a *API) userBanner(w http.ResponseWriter, r *http.Request) {
	a.serveUserMedia(w, r, "banner")
}
