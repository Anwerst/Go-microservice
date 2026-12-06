package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"go-microservice/models"
	"go-microservice/services"
	"go-microservice/utils"

	"github.com/gorilla/mux"
)

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

type UserHandler struct {
	users  *services.UserService
	audit  *services.AuditService
	notify *services.NotificationService
	logger utils.Logger
}

func NewUserHandler(users *services.UserService, audit *services.AuditService, notify *services.NotificationService, logger utils.Logger) *UserHandler {
	return &UserHandler{
		users:  users,
		audit:  audit,
		notify: notify,
		logger: logger,
	}
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.users.List())
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	u, err := h.users.Get(id)
	if err == services.ErrNotFound {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var u models.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := validateUser(u); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	saved := h.users.Create(u)

	reqID := utils.GetRequestID(r.Context())
	h.audit.Emit(services.AuditEvent{
		Timestamp: time.Now(),
		Action:    "CREATE",
		UserID:    saved.ID,
		RequestID: reqID,
		Details:   map[string]any{"email": saved.Email},
	})
	h.notify.Send(services.Notification{
		Timestamp: time.Now(),
		Channel:   "email",
		Message:   "User created: " + saved.Email,
		RequestID: reqID,
	})

	writeJSON(w, http.StatusCreated, saved)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	var u models.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := validateUser(u); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updated, err := h.users.Update(id, u)
	if err == services.ErrNotFound {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	reqID := utils.GetRequestID(r.Context())
	h.audit.Emit(services.AuditEvent{
		Timestamp: time.Now(),
		Action:    "UPDATE",
		UserID:    updated.ID,
		RequestID: reqID,
		Details:   map[string]any{"email": updated.Email},
	})
	h.notify.Send(services.Notification{
		Timestamp: time.Now(),
		Channel:   "email",
		Message:   "User updated: " + updated.Email,
		RequestID: reqID,
	})

	writeJSON(w, http.StatusOK, updated)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	if err := h.users.Delete(id); err == services.ErrNotFound {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	reqID := utils.GetRequestID(r.Context())
	h.audit.Emit(services.AuditEvent{
		Timestamp: time.Now(),
		Action:    "DELETE",
		UserID:    id,
		RequestID: reqID,
	})
	h.notify.Send(services.Notification{
		Timestamp: time.Now(),
		Channel:   "email",
		Message:   "User deleted: id=" + strconv.Itoa(id),
		RequestID: reqID,
	})

	w.WriteHeader(http.StatusNoContent)
}

func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := mux.Vars(r)["id"]
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func validateUser(u models.User) error {
	if u.Name == "" {
		return utils.Err("name is required")
	}
	if u.Email == "" {
		return utils.Err("email is required")
	}
	if !emailRe.MatchString(u.Email) {
		return utils.Err("email is invalid")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
