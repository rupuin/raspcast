package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

type Handler struct {
	token string
	pin   string
}

func NewHandler(pin string) *Handler {
	return &Handler{
		token: sessionToken(pin),
		pin:   pin,
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Pin string `json:"pin"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "could not decode body", http.StatusBadRequest)
		return
	}

	if body.Pin != h.pin {
		http.Error(w, "incorrect pin", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    h.token,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   365 * 24 * 3600,
		Path:     "/",
	})
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func (h *Handler) Check(w http.ResponseWriter, r *http.Request) {
	authenticated := h.hasValidToken(r)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"authenticated": authenticated})
}

func (h *Handler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !h.hasValidToken(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (h *Handler) hasValidToken(r *http.Request) bool {
	cookie, err := r.Cookie("session")
	return err == nil && hmac.Equal([]byte(cookie.Value), []byte(h.token))
}

func sessionToken(pin string) string {
	mac := hmac.New(sha256.New, []byte(pin))
	mac.Write([]byte("raspcast-session"))
	return hex.EncodeToString(mac.Sum(nil))
}
