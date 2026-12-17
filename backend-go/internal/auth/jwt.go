package auth

import (
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"os"
	"time"
)

type claims struct {
	UserID int `json:"user_id"`
	jwt.RegisteredClaims
}

func secret() ([]byte, error) {
	key := []byte(os.Getenv("JWT_SECRET"))
	if len(key) < 32 {
		return nil, errors.New("JWT secret is not configured")
	}
	return key, nil
}

func GenerateJWT(userID int) (string, error) {
	key, err := secret()
	if err != nil {
		return "", err
	}
	if userID <= 0 {
		return "", errors.New("invalid user ID")
	}
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
		},
	}).SignedString(key)
}

func ParseToken(raw string) (int, error) {
	key, err := secret()
	if err != nil {
		return 0, err
	}
	c := &claims{}
	token, err := jwt.ParseWithClaims(raw, c, func(_ *jwt.Token) (any, error) { return key, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid || c.UserID <= 0 {
		return 0, errors.New("invalid token")
	}
	return c.UserID, nil
}
