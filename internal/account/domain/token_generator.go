package domain

import (
	"Bozon/internal/infrastructure/cfg"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(id int64) (string, error) {
	localConfig := cfg.Load()

	claims := &jwt.MapClaims{
		"user_id": id,
		"exp":     time.Now().UTC().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(localConfig.JWTSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
