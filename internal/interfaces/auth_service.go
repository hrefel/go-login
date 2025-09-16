package interfaces

import (
	"context"

	"github.com/google/uuid"
	"login/internal/entities"
)

type AuthService interface {
	Register(ctx context.Context, req *entities.CreateUserRequest) (*entities.AuthTokens, error)
	Login(ctx context.Context, req *entities.LoginRequest) (*entities.AuthTokens, error)
	RefreshToken(ctx context.Context, req *entities.RefreshTokenRequest) (*entities.AuthTokens, error)
	ValidateToken(ctx context.Context, token string) (uuid.UUID, error)
	Logout(ctx context.Context, userID uuid.UUID) error
}

type PasswordService interface {
	HashPassword(password string) (string, error)
	ComparePassword(hashedPassword, password string) error
}

type TokenService interface {
	GenerateAccessToken(userID uuid.UUID, role entities.Role) (string, int64, error)
	GenerateRefreshToken(userID uuid.UUID) (string, int64, error)
	ValidateAccessToken(token string) (uuid.UUID, entities.Role, error)
	ValidateRefreshToken(token string) (uuid.UUID, error)
}