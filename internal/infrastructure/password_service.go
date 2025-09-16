package infrastructure

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"login/internal/interfaces"
)

type passwordService struct {
	cost int
}

func NewPasswordService() interfaces.PasswordService {
	return &passwordService{
		cost: bcrypt.DefaultCost,
	}
}

func (s *passwordService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), s.cost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(bytes), nil
}

func (s *passwordService) ComparePassword(hashedPassword, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return fmt.Errorf("password comparison failed: %w", err)
	}
	return nil
}