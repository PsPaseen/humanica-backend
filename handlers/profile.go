package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"humanica-back/entities"
	"humanica-back/repositories"
)

// Same rules as the frontend (src/service/userService/rules.ts).
var (
	phonePattern = regexp.MustCompile(`^0\d{9}$`)
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
)

const (
	addressMaxLength = 500
	photoMaxBytes    = 2 << 20
)

// GET /api/profile/{id}
func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id ไม่ถูกต้อง")
		return
	}
	if !ownID(w, r, id) {
		return
	}
	emp, err := h.employees.FindByID(r.Context(), id)
	if errors.Is(err, repositories.ErrNotFound) {
		writeError(w, http.StatusNotFound, "ไม่พบข้อมูลพนักงาน")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.toProfile(emp))
}

// GET /api/skills/options
func (h *Handler) GetSkillOptions(w http.ResponseWriter, r *http.Request) {
	options, err := h.employees.SkillOptions(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, options)
}

// GET /api/profile/{id}/history?days=7
func (h *Handler) GetHistory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "id ไม่ถูกต้อง")
		return
	}
	if !ownID(w, r, id) {
		return
	}
	days := 7
	if v := r.URL.Query().Get("days"); v != "" {
		days, err = strconv.Atoi(v)
		if err != nil || days < 1 || days > 365 {
			writeError(w, http.StatusBadRequest, "days ต้องอยู่ระหว่าง 1-365")
			return
		}
	}
	history, err := h.employees.History(r.Context(), id, time.Now().AddDate(0, 0, -days))
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, history)
}

// POST /api/upload/photo  multipart: id, file
// Only uploads the file; the profile points to it after /api/profile/update.
func (h *Handler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, photoMaxBytes+64<<10)
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "ไฟล์ใหญ่เกิน 2 MB หรือข้อมูลไม่ถูกต้อง")
		return
	}
	if !ownID(w, r, id) {
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "ไม่พบไฟล์")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, photoMaxBytes+1))
	if err != nil {
		serverError(w, err)
		return
	}
	if len(data) > photoMaxBytes {
		writeError(w, http.StatusBadRequest, "ไฟล์ใหญ่เกิน 2 MB")
		return
	}
	// Check the real content, not the name or the header the client sent.
	contentType := http.DetectContentType(data)
	ext := map[string]string{"image/jpeg": "jpg", "image/png": "png"}[contentType]
	if ext == "" {
		writeError(w, http.StatusBadRequest, "รองรับเฉพาะไฟล์ JPG หรือ PNG")
		return
	}

	random := make([]byte, 4)
	rand.Read(random)
	path := fmt.Sprintf("employees/%d/%s_%s.%s", id, time.Now().Format("20060102150405"), hex.EncodeToString(random), ext)
	if err := h.photos.Upload(r.Context(), path, contentType, data); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, entities.UploadPhotoResponse{PhotoPath: path, PhotoURL: h.photos.PublicURL(path)})
}

// POST /api/profile/update
// Compares each field with the current row, updates only what changed and logs
// one profile_changes row per changed field, all in one transaction.
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	var req entities.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "ข้อมูลไม่ถูกต้อง")
		return
	}
	if !ownID(w, r, req.ID) {
		return
	}

	phone := strings.TrimSpace(req.Phone)
	email := strings.TrimSpace(req.Email)
	address := strings.TrimSpace(req.Address)
	switch {
	case !phonePattern.MatchString(phone):
		writeError(w, http.StatusBadRequest, "เบอร์มือถือไม่ถูกต้อง")
		return
	case !emailPattern.MatchString(email):
		writeError(w, http.StatusBadRequest, "อีเมลไม่ถูกต้อง")
		return
	case address == "" || utf8.RuneCountInString(address) > addressMaxLength:
		writeError(w, http.StatusBadRequest, "ที่อยู่ไม่ถูกต้อง")
		return
	}

	options, err := h.employees.SkillOptions(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	names := map[int]string{}
	for _, o := range options {
		names[o.ID] = o.Name
	}
	skills := slices.Compact(slices.Sorted(slices.Values(req.Skills)))
	for _, s := range skills {
		if _, ok := names[s]; !ok {
			writeError(w, http.StatusBadRequest, "มีทักษะที่ไม่อยู่ในรายการ")
			return
		}
	}
	skillNames := func(ids []int) *string {
		list := make([]string, len(ids))
		for i, id := range ids {
			list[i] = names[id]
		}
		s := strings.Join(list, ", ")
		return &s
	}

	photoPrefix := fmt.Sprintf("employees/%d/", req.ID)
	errBadPhoto := errors.New("bad photo")

	updated, changes, err := h.employees.Update(r.Context(), req.ID, func(cur entities.Employee) (entities.Employee, []entities.Change, error) {
		var changes []entities.Change
		add := func(field string, oldV, newV *string) {
			changes = append(changes, entities.Change{Field: field, OldValue: oldV, NewValue: newV})
		}
		if phone != cur.Phone {
			add("phone", &cur.Phone, &phone)
		}
		if email != cur.Email {
			add("email", &cur.Email, &email)
		}
		if address != cur.Address {
			add("address", &cur.Address, &address)
		}
		if !slices.Equal(skills, cur.Skills) {
			add("skills", skillNames(cur.Skills), skillNames(skills))
		}
		if !equalPtr(req.PhotoPath, cur.PhotoPath) {
			// Only a file this employee uploaded (removing the photo is not supported).
			if req.PhotoPath == nil || !strings.HasPrefix(*req.PhotoPath, photoPrefix) || strings.Contains(*req.PhotoPath, "..") {
				return cur, nil, errBadPhoto
			}
			add("photo", cur.PhotoPath, req.PhotoPath)
		}

		next := cur
		next.Phone, next.Email, next.Address, next.Skills, next.PhotoPath = phone, email, address, skills, req.PhotoPath
		return next, changes, nil
	})
	switch {
	case errors.Is(err, errBadPhoto):
		writeError(w, http.StatusBadRequest, "รูปโปรไฟล์ไม่ถูกต้อง")
		return
	case errors.Is(err, repositories.ErrEmailTaken):
		writeError(w, http.StatusConflict, "อีเมลนี้ถูกใช้แล้ว")
		return
	case errors.Is(err, repositories.ErrNotFound):
		writeError(w, http.StatusNotFound, "ไม่พบข้อมูลพนักงาน")
		return
	case err != nil:
		serverError(w, err)
		return
	}

	changed := []string{}
	for _, c := range changes {
		changed = append(changed, c.Field)
	}
	writeJSON(w, http.StatusOK, entities.UpdateProfileResponse{Profile: h.toProfile(updated), Changed: changed})
}

func (h *Handler) toProfile(e *entities.Employee) entities.Profile {
	p := entities.Profile{
		ID: e.ID, FirstName: e.FirstName, LastName: e.LastName, PhotoPath: e.PhotoPath,
		Phone: e.Phone, Email: e.Email, Address: e.Address, Skills: e.Skills,
	}
	if p.Skills == nil {
		p.Skills = []int{}
	}
	if e.PhotoPath != nil {
		url := h.photos.PublicURL(*e.PhotoPath)
		p.PhotoURL = &url
	}
	return p
}

func equalPtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
