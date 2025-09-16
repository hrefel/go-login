package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"login/internal/entities"
	"login/internal/interfaces"
)

type tokenService struct {
	accessTokenSecret  string
	refreshTokenSecret string
	accessTokenTTL     time.Duration
	refreshTokenTTL    time.Duration
}

type AccessTokenClaims struct {
	UserID uuid.UUID     `json:"user_id"`
	Role   entities.Role `json:"role"`
	jwt.RegisteredClaims
}

type RefreshTokenClaims struct {
	UserID uuid.UUID `json:"user_id"`
	jwt.RegisteredClaims
}

func NewTokenService(accessTokenSecret, refreshTokenSecret string, accessTokenTTL, refreshTokenTTL time.Duration) interfaces.TokenService {
	return &tokenService{
		accessTokenSecret:  accessTokenSecret,
		refreshTokenSecret: refreshTokenSecret,
		accessTokenTTL:     accessTokenTTL,
		refreshTokenTTL:    refreshTokenTTL,
	}
}

func (s *tokenService) GenerateAccessToken(userID uuid.UUID, role entities.Role) (string, int64, error) {
	now := time.Now()
	expirationTime := now.Add(s.accessTokenTTL)

	claims := &AccessTokenClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.accessTokenSecret))
	if err != nil {
		return "", 0, fmt.Errorf("failed to sign access token: %w", err)
	}

	return tokenString, expirationTime.Unix(), nil
}

func (s *tokenService) GenerateRefreshToken(userID uuid.UUID) (string, int64, error) {
	now := time.Now()
	expirationTime := now.Add(s.refreshTokenTTL)

	claims := &RefreshTokenClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.refreshTokenSecret))
	if err != nil {
		return "", 0, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return tokenString, expirationTime.Unix(), nil
}

func (s *tokenService) ValidateAccessToken(tokenString string) (uuid.UUID, entities.Role, error) {
	claims := &AccessTokenClaims{}
	
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.accessTokenSecret), nil
	})

	if err != nil {
		return uuid.Nil, "", fmt.Errorf("failed to parse access token: %w", err)
	}

	if !token.Valid {
		return uuid.Nil, "", fmt.Errorf("invalid access token")
	}

	return claims.UserID, claims.Role, nil
}

func (s *tokenService) ValidateRefreshToken(tokenString string) (uuid.UUID, error) {
	claims := &RefreshTokenClaims{}
	
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.refreshTokenSecret), nil
	})

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to parse refresh token: %w", err)
	}

	if !token.Valid {
		return uuid.Nil, fmt.Errorf("invalid refresh token")
	}

	return claims.UserID, nil
}