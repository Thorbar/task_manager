package user

import (
	"database/sql"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"task-manager/backend-go/internal/auth"
	"task-manager/backend-go/internal/httpx"
	"task-manager/backend-go/models"
	"unicode"
	"unicode/utf8"
)

type Handler struct {
	Service     *Service
	FrontendURL string
}

func validText(value string, max int) bool {
	return value != "" && utf8.RuneCountInString(value) <= max
}
func validPassword(value string) bool {
	if utf8.RuneCountInString(value) < 8 || len(value) > 72 {
		return false
	}
	var upper, lower, digit, special bool
	for _, c := range value {
		upper = upper || unicode.IsUpper(c)
		lower = lower || unicode.IsLower(c)
		digit = digit || unicode.IsDigit(c)
		special = special || unicode.IsPunct(c) || unicode.IsSymbol(c)
	}
	return upper && lower && digit && special
}
func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email && len(email) <= 254
}

func (h Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if httpx.Decode(w, r, &req) != nil {
		httpx.Error(w, 400, "invalidData")
		return
	}
	req.Username, req.Name, req.Surname, req.Email = strings.TrimSpace(req.Username), strings.TrimSpace(req.Name), strings.TrimSpace(req.Surname), strings.ToLower(strings.TrimSpace(req.Email))
	if !validText(req.Username, 50) || !validText(req.Name, 20) || !validText(req.Surname, 50) || !validEmail(req.Email) {
		httpx.Error(w, 400, "invalidData")
		return
	}
	if !validPassword(req.Password) {
		httpx.Error(w, 400, "wrongPassword")
		return
	}
	err := h.Service.RegisterUser(r.Context(), &req)
	if errors.Is(err, ErrDuplicate) {
		httpx.Error(w, 409, "registerFailed")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "serverError")
		return
	}
	httpx.JSON(w, 201, map[string]string{"message": "registerSuccess"})
}

func (h Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if httpx.Decode(w, r, &req) != nil {
		httpx.Error(w, 400, "invalidData")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	token, err := h.Service.LoginUser(r.Context(), &req)
	if errors.Is(err, ErrCredentials) {
		httpx.Error(w, 401, "wrongData")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "serverError")
		return
	}
	httpx.JSON(w, 200, map[string]string{"token": token})
}

func (h Handler) Profile(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.UserIDFromContext(r.Context())
	var u models.UserSummary
	err := h.Service.DB.QueryRowContext(r.Context(), "SELECT username,email,name,surname,created_at FROM users WHERE id=?", id).Scan(&u.Username, &u.Email, &u.Name, &u.Surname, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 404, "notLoggedIn")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "serverError")
		return
	}
	httpx.JSON(w, 200, u)
}

func (h Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := auth.UserIDFromContext(r.Context())
	var req models.UpdateUserRequest
	if httpx.Decode(w, r, &req) != nil {
		httpx.Error(w, 400, "invalidData")
		return
	}
	req.Name, req.Surname = strings.TrimSpace(req.Name), strings.TrimSpace(req.Surname)
	if !validText(req.Name, 20) || !validText(req.Surname, 50) {
		httpx.Error(w, 400, "invalidData")
		return
	}
	if h.Service.UpdateUser(r.Context(), id, req.Name, req.Surname) != nil {
		httpx.Error(w, 500, "serverError")
		return
	}
	h.Profile(w, r)
}
