package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"back-end/internal/domain"
	"back-end/internal/infrastructure/logger"
	"back-end/internal/usecase"
)

type UserHandler struct {
	userUC *usecase.UserUsecase
	log    *logger.Logger
}

func NewUserHandler(uc *usecase.UserUsecase, log *logger.Logger) *UserHandler {
	return &UserHandler{
		userUC: uc,
		log:    log,
	}
}

// --- Handlers ---

// GET /api/v1/users/{id}
// GET /api/v1/users/{id}
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	idStr := parts[len(parts)-1]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.log.Warn("invalid user id: %s", idStr)
		writeError(w, "invalid user id", http.StatusBadRequest)
		return
	}

	user, err := h.userUC.GetByID(id)
	if err != nil {
		if err == usecase.ErrUserNotFound {
			h.log.Warn("user not found: id=%d", id)
			writeError(w, "user not found", http.StatusNotFound)
		} else {
			h.log.Error("GetByID failed: " + err.Error())
			writeError(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	h.log.Info("user retrieved: id=%d username=%s", user.AgentID, user.Username)
	writeJSON(w, user, http.StatusOK)
}

// GET /api/v1/users
func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	users, err := h.userUC.GetAll()
	if err != nil {
		h.log.Error("GetAll users failed: " + err.Error())
		writeError(w, "failed to retrieve users", http.StatusInternalServerError)
		return
	}

	h.log.Info("retrieved %d users", len(users))
	writeJSON(w, users, http.StatusOK)
}

type CreateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	RoleID   int    `json:"role_id"`
	DeptID   string `json:"department_id"`
	Shift    string `json:"shift"`
}

// POST /api/v1/users
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.log.Warn("invalid json body for CreateUser")
		writeError(w, "invalid json body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	user := domain.User{
		Username:     req.Username,
		PasswordHash: req.Password,
		FullName:     req.FullName,
		Email:        req.Email,
		Phone:        req.Phone,
		RoleID:       req.RoleID,
		DepartmentID: req.DeptID,
		Shift:        req.Shift,
	}

	if err := h.userUC.Create(&user); err != nil {
		h.log.Warn("failed to create user: %v", err)
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.log.Info("user created: id=%d username=%s", user.AgentID, user.Username)

	writeJSON(w, map[string]any{
		"message": "user created",
		"user_id": user.AgentID,
	}, http.StatusCreated)
}
