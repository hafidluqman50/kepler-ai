package auth

import (
    "fmt"
    "strconv"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

type Config struct {
    Issuer string
    AccessSecret []byte
    AccessTTL time.Duration
}

type Claims struct {
    UserID int64 `json:"user_id"`
    Username string `json:"username"`
    jwt.RegisteredClaims
}

func NewAccessToken(config Config, userID int64, username string) (string, error) {
    now := time.Now()
    claims := Claims{
        UserID: userID,
        Username: username,
        RegisteredClaims: jwt.RegisteredClaims{
            Issuer: config.Issuer,
            Subject: strconv.FormatInt(userID, 10),
            ExpiresAt: jwt.NewNumericDate(now.Add(config.AccessTTL)),
            IssuedAt: jwt.NewNumericDate(now),
        },
    }

    signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(config.AccessSecret)
    if err != nil {
        return "", fmt.Errorf("sign token: %w", err)
    }

    return signed, nil
}

func ParseAccessToken(config Config, tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(parsedToken *jwt.Token) (any, error) {
        if _, ok := parsedToken.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", parsedToken.Header["alg"])
        }

        return config.AccessSecret, nil
    }, jwt.WithIssuer(config.Issuer))
    if err != nil {
        return nil, fmt.Errorf("parse token: %w", err)
    }

    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, fmt.Errorf("invalid token claims")
    }

    return claims, nil
}
