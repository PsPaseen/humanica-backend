package entities

import "time"

// Employee is a row of the employees table.
type Employee struct {
	ID           int
	FirstName    string
	LastName     string
	Email        string
	PasswordHash string
	Phone        string
	Address      string
	PhotoPath    *string
	Skills       []int // skill_options ids, sorted
}

type SkillOption struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// HistoryEntry is a row of profile_changes.
type HistoryEntry struct {
	ID        int       `json:"id"`
	Field     string    `json:"field"` // phone | email | address | skills | photo
	OldValue  *string   `json:"oldValue"`
	NewValue  *string   `json:"newValue"`
	ChangedAt time.Time `json:"changedAt"`
}

// Profile is what the API returns for an employee.
type Profile struct {
	ID        int     `json:"id"`
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	PhotoPath *string `json:"photoPath"`
	PhotoURL  *string `json:"photoUrl"`
	Phone     string  `json:"phone"`
	Email     string  `json:"email"`
	Address   string  `json:"address"`
	Skills    []int   `json:"skills"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoggedInEmployee struct {
	ID        int    `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type LoginResponse struct {
	Token    string           `json:"token"`
	Employee LoggedInEmployee `json:"employee"`
}

type UpdateProfileRequest struct {
	ID        int     `json:"id"`
	Phone     string  `json:"phone"`
	Email     string  `json:"email"`
	Address   string  `json:"address"`
	Skills    []int   `json:"skills"`
	PhotoPath *string `json:"photoPath"`
}

type UpdateProfileResponse struct {
	Profile Profile  `json:"profile"`
	Changed []string `json:"changed"`
}

type UploadPhotoResponse struct {
	PhotoPath string `json:"photoPath"`
	PhotoURL  string `json:"photoUrl"`
}

// Change is one changed field, written to profile_changes.
type Change struct {
	Field    string
	OldValue *string
	NewValue *string
}
