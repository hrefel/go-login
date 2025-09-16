package validator

import (
	"regexp"
	"unicode"

	"login/pkg/errors"
)

type PasswordValidator struct{}

func NewPasswordValidator() *PasswordValidator {
	return &PasswordValidator{}
}

func (pv *PasswordValidator) ValidatePassword(password string) error {
	if len(password) < 8 {
		return errors.NewValidationError("password", "Password must be at least 8 characters long")
	}

	if len(password) > 128 {
		return errors.NewValidationError("password", "Password must not exceed 128 characters")
	}

	var (
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return errors.NewValidationError("password", "Password must contain at least one uppercase letter")
	}

	if !hasLower {
		return errors.NewValidationError("password", "Password must contain at least one lowercase letter")
	}

	if !hasNumber {
		return errors.NewValidationError("password", "Password must contain at least one number")
	}

	if !hasSpecial {
		return errors.NewValidationError("password", "Password must contain at least one special character")
	}

	return nil
}

func (pv *PasswordValidator) ValidateEmail(email string) error {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	
	if !emailRegex.MatchString(email) {
		return errors.NewValidationError("email", "Invalid email format")
	}

	if len(email) > 254 {
		return errors.NewValidationError("email", "Email must not exceed 254 characters")
	}

	return nil
}

func (pv *PasswordValidator) ValidateUsername(username string) error {
	if len(username) < 3 {
		return errors.NewValidationError("username", "Username must be at least 3 characters long")
	}

	if len(username) > 50 {
		return errors.NewValidationError("username", "Username must not exceed 50 characters")
	}

	usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !usernameRegex.MatchString(username) {
		return errors.NewValidationError("username", "Username can only contain letters, numbers, underscores, and hyphens")
	}

	return nil
}

func (pv *PasswordValidator) ValidateUserRegistration(username, email, password string) []error {
	var validationErrors []error

	if err := pv.ValidateUsername(username); err != nil {
		validationErrors = append(validationErrors, err)
	}

	if err := pv.ValidateEmail(email); err != nil {
		validationErrors = append(validationErrors, err)
	}

	if err := pv.ValidatePassword(password); err != nil {
		validationErrors = append(validationErrors, err)
	}

	return validationErrors
}