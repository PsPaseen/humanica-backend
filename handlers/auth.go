package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"humanica-back/entities"
	"humanica-back/repositories"

	"golang.org/x/crypto/bcrypt"
)

// POST /api/auth/login  { email, password } -> { token, employee }
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req entities.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "ข้อมูลไม่ถูกต้อง")
		return
	}

	emp, err := h.employees.FindByEmail(r.Context(), strings.TrimSpace(req.Email))
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		serverError(w, err)
		return
	}
	if emp == nil || bcrypt.CompareHashAndPassword([]byte(emp.PasswordHash), []byte(req.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "อีเมลหรือรหัสผ่านไม่ถูกต้อง")
		return
	}

	token, err := h.newToken(emp.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, entities.LoginResponse{
		Token:    token,
		Employee: entities.LoggedInEmployee{ID: emp.ID, FirstName: emp.FirstName, LastName: emp.LastName},
	})
}
