package validator

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode"

	"github.com/google/uuid"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

var slugPattern = regexp.MustCompile(`^[a-z0-9_-]+$`)

func RequiredString(value string, field string) error {
	if Trim(value) == "" {
		return fmt.Errorf("%s is required", field)
	}

	return nil
}

func RequiredUUID(value uuid.UUID, field string) error {
	if value == uuid.Nil {
		return fmt.Errorf("%s is required", field)
	}

	return nil
}

func ParseUUID(value string, field string) (uuid.UUID, error) {
	value = Trim(value)
	if value == "" {
		return uuid.Nil, fmt.Errorf("%s is required", field)
	}

	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s is invalid", field)
	}

	return id, nil
}

func Email(value string) error {
	value = Trim(value)
	if value == "" {
		return fmt.Errorf("email is invalid")
	}

	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value {
		return fmt.Errorf("email is invalid")
	}

	return nil
}

func OptionalEmail(value string) error {
	if Trim(value) == "" {
		return nil
	}

	return Email(value)
}

func Slug(value string, field string) error {
	value = Trim(value)
	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	if !slugPattern.MatchString(value) {
		return fmt.Errorf("%s is invalid", field)
	}

	return nil
}

func OptionalSlug(value string, field string) error {
	if Trim(value) == "" {
		return nil
	}

	return Slug(value, field)
}

func Password(value string) error {
	if len(value) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}

	hasLetter := false
	hasNumber := false
	for _, r := range value {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasNumber = true
		}
	}

	if !hasLetter || !hasNumber {
		return fmt.Errorf("password must contain at least one letter and one number")
	}

	return nil
}

func Pagination(limit int, offset int) (int, int) {
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	if offset < 0 {
		offset = 0
	}

	return limit, offset
}

func NormalizeKey(value string) string {
	return strings.ToLower(Trim(value))
}

func Trim(value string) string {
	return strings.TrimSpace(value)
}
