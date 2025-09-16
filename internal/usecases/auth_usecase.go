package usecases

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
	"login/internal/entities"
	"login/internal/interfaces"
	"login/pkg/errors"
	"login/pkg/validator"
)

type AuthUseCase struct {
	userRepo         interfaces.UserRepository
	refreshTokenRepo interfaces.RefreshTokenRepository
	passwordService  interfaces.PasswordService
	tokenService     interfaces.TokenService
	validator        *validator.PasswordValidator
}

func NewAuthUseCase(
	userRepo interfaces.UserRepository,
	refreshTokenRepo interfaces.RefreshTokenRepository,
	passwordService interfaces.PasswordService,
	tokenService interfaces.TokenService,
	validator *validator.PasswordValidator,
) *AuthUseCase {
	return &AuthUseCase{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		passwordService:  passwordService,
		tokenService:     tokenService,
		validator:        validator,
	}
}

func (uc *AuthUseCase) Register(ctx context.Context, req *entities.CreateUserRequest) (*entities.AuthTokens, error) {
	validationErrors := uc.validator.ValidateUserRegistration(req.Username, req.Email, req.Password)
	if len(validationErrors) > 0 {
		return nil, validationErrors[0]
	}

	exists, err := uc.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return nil, errors.ErrInternalServer
	}
	if exists {
		return nil, errors.ErrUserAlreadyExists
	}

	exists, err = uc.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.ErrInternalServer
	}
	if exists {
		return nil, errors.ErrEmailAlreadyExists
	}

	hashedPassword, err := uc.passwordService.HashPassword(req.Password)
	if err != nil {
		return nil, errors.ErrInternalServer
	}

	user := &entities.User{
		ID:        uuid.New(),
		Username:  req.Username,
		Email:     req.Email,
		Password:  hashedPassword,
		Role:      entities.RoleUser,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, errors.ErrInternalServer
	}

	return uc.generateAuthResponse(ctx, user)
}

func (uc *AuthUseCase) Login(ctx context.Context, req *entities.LoginRequest) (*entities.AuthTokens, error) {
	user, err := uc.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, errors.ErrInvalidCredentials
	}

	if err := uc.passwordService.ComparePassword(user.Password, req.Password); err != nil {
		return nil, errors.ErrInvalidCredentials
	}

	return uc.generateAuthResponse(ctx, user)
}

func (uc *AuthUseCase) RefreshToken(ctx context.Context, req *entities.RefreshTokenRequest) (*entities.AuthTokens, error) {
	userID, err := uc.tokenService.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, errors.ErrInvalidToken
	}

	tokenHash := uc.hashToken(req.RefreshToken)
	storedUserID, err := uc.refreshTokenRepo.GetByToken(ctx, tokenHash)
	if err != nil {
		return nil, errors.ErrInvalidToken
	}

	if storedUserID != userID {
		return nil, errors.ErrInvalidToken
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.ErrUserNotFound
	}

	if err := uc.refreshTokenRepo.DeleteByUserID(ctx, userID); err != nil {
		return nil, errors.ErrInternalServer
	}

	return uc.generateAuthResponse(ctx, user)
}

func (uc *AuthUseCase) ValidateToken(ctx context.Context, token string) (uuid.UUID, error) {
	userID, _, err := uc.tokenService.ValidateAccessToken(token)
	if err != nil {
		return uuid.Nil, errors.ErrInvalidToken
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return uuid.Nil, errors.ErrUserNotFound
	}

	return user.ID, nil
}

func (uc *AuthUseCase) Logout(ctx context.Context, userID uuid.UUID) error {
	return uc.refreshTokenRepo.DeleteByUserID(ctx, userID)
}

func (uc *AuthUseCase) generateAuthResponse(ctx context.Context, user *entities.User) (*entities.AuthTokens, error) {
	accessToken, accessExpiresIn, err := uc.tokenService.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, errors.ErrInternalServer
	}

	refreshToken, refreshExpiresAt, err := uc.tokenService.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, errors.ErrInternalServer
	}

	tokenHash := uc.hashToken(refreshToken)
	if err := uc.refreshTokenRepo.Store(ctx, user.ID, tokenHash, refreshExpiresAt); err != nil {
		return nil, errors.ErrInternalServer
	}

	userResponse := *user
	userResponse.Password = ""

	authResponse := &entities.AuthResponse{
		User:      userResponse,
		ExpiresIn: accessExpiresIn,
	}

	return &entities.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Response:     authResponse,
	}, nil
}

func (uc *AuthUseCase) hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}