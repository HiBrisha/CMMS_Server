package http

import (
	"encoding/json"
	"net/http"
	"time"

	"back-end/internal/infrastructure/logger"
	"back-end/internal/usecase"
)

type AuthHandler struct {
	authUC *usecase.AuthUsecase
	log    *logger.Logger
}

func NewAuthHandler(uc *usecase.AuthUsecase, log *logger.Logger) *AuthHandler {
	return &AuthHandler{
		authUC: uc,
		log:    log,
	}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Warn("invalid login JSON")
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	tokens, user, err := h.authUC.Login(req.Username, req.Password)
	if err != nil {
		switch err {
		case usecase.ErrInvalidCredentials:
			h.log.Warn("failed login for user=%s: invalid credentials", req.Username)
			http.Error(w, "Invalid username or password", http.StatusUnauthorized)
			return

		case usecase.ErrAccountLocked:
			h.log.Warn("login attempt to locked account: user=%s", req.Username)
			http.Error(w, "Account is locked", http.StatusForbidden)
			return

		case usecase.ErrAccountInactive:
			h.log.Warn("login attempt to inactive account: user=%s", req.Username)
			http.Error(w, "Account is inactive", http.StatusForbidden)
			return

		default:
			h.log.Error("unexpected error in Login: " + err.Error())
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}

	// Access Token (15 phút)
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    tokens.AccessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(15 * time.Minute / time.Second),
	})

	// Refresh Token (7 ngày)
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    tokens.RefreshToken,
		Path:     "/auth/refresh",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(7 * 24 * time.Hour / time.Second),
	})

	h.log.Info("user login successful: username=%s id=%d", user.Username, user.AgentID)

	resp := map[string]interface{}{
		"success": true,
		"user":    user,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
