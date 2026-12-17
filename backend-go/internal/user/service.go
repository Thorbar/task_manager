package user

import (
	"context"
	"database/sql"
	"errors"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"task-manager/backend-go/internal/auth"
	"task-manager/backend-go/models"
)

var (
	ErrDuplicate   = errors.New("user or email already exists")
	ErrCredentials = errors.New("invalid credentials")
)

type Service struct{ DB *sql.DB }

func NewService(db *sql.DB) *Service { return &Service{DB: db} }

func (s *Service) RegisterUser(ctx context.Context, req *models.RegisterRequest) error {
	var exists bool
	if err := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE username=? OR email=?)`, req.Username, req.Email).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return ErrDuplicate
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO users (name,surname,username,email,password) VALUES (?,?,?,?,?)`, req.Name, req.Surname, req.Username, req.Email, hash)
	var mysqlError *mysql.MySQLError
	if errors.As(err, &mysqlError) && mysqlError.Number == 1062 {
		return ErrDuplicate
	}
	return err
}

func (s *Service) LoginUser(ctx context.Context, req *models.LoginRequest) (string, error) {
	var id int
	var hash string
	err := s.DB.QueryRowContext(ctx, "SELECT id,password FROM users WHERE username=?", req.Username).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrCredentials
	}
	if err != nil {
		return "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		return "", ErrCredentials
	}
	return auth.GenerateJWT(id)
}

func (s *Service) UpdateUser(ctx context.Context, id int, name, surname string) error {
	_, err := s.DB.ExecContext(ctx, "UPDATE users SET name=?,surname=? WHERE id=?", name, surname, id)
	return err
}
