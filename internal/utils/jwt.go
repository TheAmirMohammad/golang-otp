package utils

import (
    "time"
    "otp-service/internal/config"
    "github.com/golang-jwt/jwt/v5"
)

func GenerateJWT(userID uint, phone string, cfg *config.Config) (string, error) {
    claims := jwt.MapClaims{
        "sub": userID,
        "phone": phone,
        "exp": time.Now().Add(time.Duration(cfg.JWT_EXPIRY_HOURS) * time.Hour).Unix(),
        "iat": time.Now().Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(cfg.JWTSecret))
}
