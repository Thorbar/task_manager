package user

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"log"
	"net"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"strings"
	"task-manager/backend-go/internal/httpx"
	"time"
)

func digest(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// SMTP is optional. Gmail requires an app password, not a regular password.
func smtpCredentials() (string, string) {
	return os.Getenv("SMTP_USER"), os.Getenv("SMTP_PASSWORD")
}
func sendResetEmail(email, link string) error {
	from, password := smtpCredentials()
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		host = "smtp.gmail.com"
	}
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	if !validEmail(from) || !validEmail(email) {
		return errors.New("invalid email address")
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 8*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err = client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
		return err
	}
	if err = client.Auth(smtp.PlainAuth("", from, password, host)); err != nil {
		return err
	}
	if err = client.Mail(from); err != nil {
		return err
	}
	if err = client.Rcpt(email); err != nil {
		return err
	}
	data, err := client.Data()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(data, "From: %s\r\nTo: %s\r\nSubject: Task Manager - Password reset\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nRestablece tu contrasena / Reset your password (15 min):\r\n%s\r\n\r\nSi no lo solicitaste, ignora este mensaje. / If you did not request this, ignore this email.\r\n", from, email, link)
	closeErr := data.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return client.Quit()
}

func (h Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if httpx.Decode(w, r, &req) != nil {
		httpx.Error(w, 400, "invalidData")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if !validEmail(req.Email) {
		httpx.Error(w, 400, "invalidEmail")
		return
	}
	from, password := smtpCredentials()
	if from == "" || password == "" {
		httpx.Error(w, 503, "emailUnavailable")
		return
	}
	var id int
	var email string
	err := h.Service.DB.QueryRowContext(r.Context(), "SELECT id,email FROM users WHERE email=?", req.Email).Scan(&id, &email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		httpx.Error(w, 500, "serverError")
		return
	}
	// Same outward response for known and unknown addresses, including SMTP failure.
	if err == nil {
		raw := make([]byte, 32)
		if _, err = rand.Read(raw); err != nil {
			httpx.Error(w, 500, "serverError")
			return
		}
		token := hex.EncodeToString(raw)
		link := strings.TrimRight(h.FrontendURL, "/") + "/resetPasswordRequest?token=" + url.QueryEscape(token)
		_, err = h.Service.DB.ExecContext(r.Context(), "UPDATE users SET password_reset_token=?,password_reset_expiration=? WHERE id=?", digest(token), time.Now().UTC().Add(15*time.Minute), id)
		if err != nil {
			httpx.Error(w, 500, "serverError")
			return
		}
		if err = sendResetEmail(email, link); err != nil {
			log.Printf("password reset email failed: %v", err)
		}
	}
	httpx.JSON(w, 200, map[string]string{"message": "resetPwdSuccess"})
}

func (h Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if httpx.Decode(w, r, &req) != nil {
		httpx.Error(w, 400, "invalidData")
		return
	}
	if len(req.Token) != 64 {
		httpx.Error(w, 400, "pwdError")
		return
	}
	if !validPassword(req.Password) {
		httpx.Error(w, 400, "wrongPassword")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.Error(w, 500, "serverError")
		return
	}
	// Atomic single-use reset. Only the digest is stored in MySQL.
	res, err := h.Service.DB.ExecContext(r.Context(), `UPDATE users SET password=?,password_reset_token=NULL,password_reset_expiration=NULL
		WHERE password_reset_token=? AND password_reset_expiration>?`, hash, digest(req.Token), time.Now().UTC())
	if err != nil {
		httpx.Error(w, 500, "serverError")
		return
	}
	n, err := res.RowsAffected()
	if err != nil {
		httpx.Error(w, 500, "serverError")
		return
	}
	if n != 1 {
		httpx.Error(w, 400, "pwdError")
		return
	}
	httpx.JSON(w, 200, map[string]string{"message": "updatedPassword"})
}
