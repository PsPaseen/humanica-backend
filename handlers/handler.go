package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"humanica-back/repositories"

	"github.com/golang-jwt/jwt/v5"
)

type Handler struct {
	employees *repositories.EmployeeRepository
	photos    *repositories.PhotoStorage
	jwtSecret []byte
}

func New(employees *repositories.EmployeeRepository, photos *repositories.PhotoStorage, jwtSecret string) *Handler {
	return &Handler{employees: employees, photos: photos, jwtSecret: []byte(jwtSecret)}
}

// Routes wires every endpoint. Everything except login needs a bearer token.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/login", h.Login)
	mux.HandleFunc("GET /api/profile/{id}", h.auth(h.GetProfile))
	mux.HandleFunc("GET /api/profile/{id}/history", h.auth(h.GetHistory))
	mux.HandleFunc("GET /api/skills/options", h.auth(h.GetSkillOptions))
	mux.HandleFunc("POST /api/upload/photo", h.auth(h.UploadPhoto))
	mux.HandleFunc("POST /api/profile/update", h.auth(h.UpdateProfile))
	return mux
}

const tokenTTL = 24 * time.Hour

type ctxKey struct{}

func (h *Handler) newToken(employeeID int) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(employeeID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenTTL)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(h.jwtSecret)
}

func (h *Handler) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			writeError(w, http.StatusUnauthorized, "กรุณาเข้าสู่ระบบ")
			return
		}
		var claims jwt.RegisteredClaims
		_, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return h.jwtSecret, nil },
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
		id, convErr := strconv.Atoi(claims.Subject)
		if err != nil || convErr != nil {
			writeError(w, http.StatusUnauthorized, "เซสชันหมดอายุ เข้าสู่ระบบใหม่")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	}
}

// ownID returns the logged-in employee id if it equals id; otherwise it writes 403.
func ownID(w http.ResponseWriter, r *http.Request, id int) bool {
	if r.Context().Value(ctxKey{}).(int) != id {
		writeError(w, http.StatusForbidden, "ไม่มีสิทธิ์เข้าถึงโปรไฟล์นี้")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"message": message})
}

func serverError(w http.ResponseWriter, err error) {
	log.Println("error:", err)
	writeError(w, http.StatusInternalServerError, "เกิดข้อผิดพลาด ลองใหม่อีกครั้ง")
}
