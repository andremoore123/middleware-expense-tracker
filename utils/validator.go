package utils

import (
	"fmt"
	"regexp"

	"github.com/go-playground/validator/v10"
)

var Validate *validator.Validate

type ValidationError struct {
	Errors map[string]string
}

func (v *ValidationError) Error() string {
	return fmt.Sprintf("%v", v.Errors)
}

func InitValidator() {
	Validate = validator.New(validator.WithRequiredStructEnabled())

	Validate.RegisterValidation("username", func(fl validator.FieldLevel) bool {
		return regexp.MustCompile(`^[a-zA-Z0-9]+$`).MatchString(fl.Field().String())
	})

	Validate.RegisterValidation("password", func(fl validator.FieldLevel) bool {
		password := fl.Field().String()
		hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
		hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
		hasDigit := regexp.MustCompile(`\d`).MatchString(password)
		hasSpecial := regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(password)
		hasLength := len(password) >= 8
		return hasLower && hasUpper && hasDigit && hasSpecial && hasLength
	})
}