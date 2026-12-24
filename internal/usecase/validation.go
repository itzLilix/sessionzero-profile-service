package usecase

import (
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxUsernameLen    = 32
	maxEmailLen       = 355
	maxDisplayNameLen = 100
	maxBioLen         = 500
	maxURLLen         = 2048
	minPasswordLen    = 8
	maxPasswordLen    = 72 // bytes; bcrypt rejects anything longer

	passwordSpecials = `!@#$%.,/\*+-()[]{}`
)

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_.\-]+$`)

func validateEmail(email string) error {
	if email == "" || len(email) > maxEmailLen {
		return ErrInvalidData
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return ErrInvalidData
	}
	return nil
}

func validateUsername(username string) error {
	if username == "" || len(username) > maxUsernameLen {
		return ErrInvalidData
	}
	if !usernameRegex.MatchString(username) {
		return ErrInvalidData
	}
	// "me" addresses the current user in /users/me and followedBy=me.
	if strings.EqualFold(username, "me") {
		return ErrInvalidData
	}
	return nil
}

func validateDisplayName(displayName string) error {
	if displayName == "" || utf8.RuneCountInString(displayName) > maxDisplayNameLen {
		return ErrInvalidData
	}
	return nil
}

// validatePassword mirrors PWD_REGEX in the frontend's formRules.ts.
func validatePassword(password string) error {
	if len(password) < minPasswordLen || len(password) > maxPasswordLen {
		return ErrInvalidData
	}
	var lower, upper, digit, special bool
	for _, r := range password {
		switch {
		case r >= 'a' && r <= 'z':
			lower = true
		case r >= 'A' && r <= 'Z':
			upper = true
		case r >= '0' && r <= '9':
			digit = true
		case strings.ContainsRune(passwordSpecials, r):
			special = true
		default:
			return ErrInvalidData
		}
	}
	if !lower || !upper || !digit || !special {
		return ErrInvalidData
	}
	return nil
}

func validateURL(inputUrl string) error {
	if len(inputUrl) > maxURLLen {
		return ErrInvalidData
	}
	parsed, err := url.Parse(inputUrl)
	if err != nil {
		return ErrInvalidData
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ErrInvalidData
	}
	if parsed.Host == "" {
		return ErrInvalidData
	}
	return nil
}

func validateBio(bio string) error {
	if utf8.RuneCountInString(bio) > maxBioLen {
		return ErrInvalidData
	}
	return nil
}
