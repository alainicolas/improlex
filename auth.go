// Mot de passe d'accès : toutes les pages sauf /public (rien n'y est modifiable).
// Activé par défaut avec « improlex », modifiable ou désactivable dans la Régie (Réglages › Accès).
// Les montres (WebSocket role=watch, /firmware.bin) ne sont jamais bloquées.
package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultPassword = "improlex"
	sessionCookie   = "improlex_session"
)

type AuthCfg struct {
	Disabled bool   `json:"disabled,omitempty"`
	Salt     string `json:"salt,omitempty"`
	Hash     string `json:"hash,omitempty"`   // sha256(sel + mot de passe)
	Secret   string `json:"secret,omitempty"` // clé des jetons de session (cookie)
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func hashPass(salt, pass string) string {
	s := sha256.Sum256([]byte(salt + pass))
	return hex.EncodeToString(s[:])
}

// Premier lancement : mot de passe par défaut
func (h *Hub) ensureAuth() {
	changed := false
	if h.cfg.Auth.Hash == "" {
		h.cfg.Auth.Salt = randHex(16)
		h.cfg.Auth.Hash = hashPass(h.cfg.Auth.Salt, defaultPassword)
		changed = true
	}
	if h.cfg.Auth.Secret == "" {
		h.cfg.Auth.Secret = randHex(32)
		changed = true
	}
	if changed {
		h.saveCfg()
	}
}

// Jeton de session : change quand le mot de passe change (toutes les sessions sont alors fermées)
func (h *Hub) sessionToken() string {
	m := hmac.New(sha256.New, []byte(h.cfg.Auth.Secret))
	m.Write([]byte(h.cfg.Auth.Hash))
	return hex.EncodeToString(m.Sum(nil))
}

func (h *Hub) authed(r *http.Request) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.cfg.Auth.Disabled {
		return true
	}
	c, err := r.Cookie(sessionCookie)
	return err == nil && hmac.Equal([]byte(c.Value), []byte(h.sessionToken()))
}

func (h *Hub) setSession(w http.ResponseWriter) {
	h.mu.Lock()
	tok := h.sessionToken()
	h.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: tok, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: 90 * 24 * 3600})
}

// sameOrigin : la requête vient d'une page servie par Improlex, ou d'un client sans navigateur (pas d'en-tête Origin).
// Sinon, mot de passe désactivé, n'importe quelle page web ouverte sur le laptop pourrait piloter la Régie.
func sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	u, err := url.Parse(o)
	return err == nil && u.Host == r.Host
}

// protect : page → redirection vers /login ; API → 401. Modification venue d'un autre site → 403.
func (h *Hub) protect(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !sameOrigin(r) {
			http.Error(w, `{"error":"requête venue d'un autre site"}`, http.StatusForbidden)
			return
		}
		if h.authed(r) {
			next(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.Error(w, `{"error":"mot de passe requis"}`, http.StatusUnauthorized)
			return
		}
		http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.Path), http.StatusFound)
	}
}

// POST /login (formulaire) ; GET est servi par la page login.html
func (h *Hub) serveLogin(page http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next := r.FormValue("next")
		if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.Contains(next, `\`) { // « /\site » = « //site »
			next = "/admin"
		}
		if r.Method != http.MethodPost {
			if h.authed(r) {
				http.Redirect(w, r, next, http.StatusFound)
				return
			}
			page(w, r)
			return
		}
		h.mu.Lock()
		ok := hmac.Equal([]byte(hashPass(h.cfg.Auth.Salt, r.FormValue("password"))), []byte(h.cfg.Auth.Hash))
		if !ok {
			h.logf("ACCÈS refusé depuis %s (mauvais mot de passe)", r.RemoteAddr)
		}
		h.mu.Unlock()
		if !ok {
			time.Sleep(700 * time.Millisecond) // freine les essais en série
			http.Redirect(w, r, "/login?err=1&next="+url.QueryEscape(next), http.StatusFound)
			return
		}
		h.setSession(w)
		http.Redirect(w, r, next, http.StatusFound)
	}
}

// GET : état ; POST {enabled, password} : active/désactive, change le mot de passe (vide = inchangé)
func (h *Hub) servePasswordAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method == http.MethodPost {
		var in struct {
			Enabled  bool   `json:"enabled"`
			Password string `json:"password"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			http.Error(w, `{"error":"requête invalide"}`, 400)
			return
		}
		if in.Password != "" && len([]rune(in.Password)) < 4 {
			http.Error(w, `{"error":"4 caractères minimum"}`, 400)
			return
		}
		h.mu.Lock()
		h.cfg.Auth.Disabled = !in.Enabled
		if in.Password != "" {
			h.cfg.Auth.Salt = randHex(16)
			h.cfg.Auth.Hash = hashPass(h.cfg.Auth.Salt, in.Password)
		}
		h.saveCfg()
		h.logf("ACCÈS : mot de passe %s%s", ifs(in.Enabled, "activé", "désactivé"), ifs(in.Password != "", ", nouveau mot de passe enregistré", ""))
		h.mu.Unlock()
		h.setSession(w) // la session en cours reste ouverte avec le nouveau mot de passe
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	w.Write(enc(map[string]any{"enabled": !h.cfg.Auth.Disabled}))
}

func (h *Hub) serveLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusFound)
}
