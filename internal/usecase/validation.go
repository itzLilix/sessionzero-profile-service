package usecase

import (
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	
	"github.com/itzLilix/sessionzero-shared/validation"
)

const (
	minUsernameLen    = 2
	maxUsernameLen    = 32
	maxEmailLen       = 355
	maxDisplayNameLen = 100
	maxBioLen         = 500
	maxURLLen         = 2048
	maxLinks          = 10
	minPasswordLen    = 8
	maxPasswordLen    = 72 // bytes; bcrypt rejects anything longer

	passwordSpecials = `!@#$%.,/\*+-()[]{}`
)

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_.\-]+$`)

func validateEmail(email string) error {
	if email == "" {
		return invalidField("email", validation.Required)
	}
	if len(email) > maxEmailLen {
		return invalidField("email", validation.TooLong, validation.Params{"max": maxEmailLen})
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return invalidField("email", validation.InvalidFormat)
	}
	return nil
}

func validateUsername(username string) error {
	var fields validation.Fields
	switch {
	case username != "" && !usernameRegex.MatchString(username):
		fields.Add("username", validation.InvalidChars)
	// "me" addresses the current user in /users/me and followedBy=me, and @all
	// mentions everyone in a chat.
	case strings.EqualFold(username, "me"), strings.EqualFold(username, "all"):
		fields.Add("username", validation.Reserved)
	default:
		fields.Length("username", username, minUsernameLen, maxUsernameLen)
	}
	return invalid(fields)
}

func validateDisplayName(displayName string) error {
	var fields validation.Fields
	fields.Length("displayName", displayName, 1, maxDisplayNameLen)
	return invalid(fields)
}

// validatePassword mirrors PASSWORD_CHECKS in the frontend's formRules.ts and
// reports every unmet requirement at once.
func validatePassword(password string) error {
	var fields validation.Fields
	switch {
	case password == "":
		return invalidField("password", validation.Required)
	case len(password) < minPasswordLen:
		fields.Add("password", validation.TooShort, validation.Params{"min": minPasswordLen})
	case len(password) > maxPasswordLen:
		fields.Add("password", validation.TooLong, validation.Params{"max": maxPasswordLen})
	}

	var lower, upper, digit, special, other bool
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
			other = true
		}
	}
	for _, check := range []struct {
		failed bool
		code   string
	}{
		{other, validation.InvalidChars},
		{!lower, validation.NoLowercase},
		{!upper, validation.NoUppercase},
		{!digit, validation.NoDigit},
		{!special, validation.NoSpecial},
	} {
		if check.failed {
			fields.Add("password", check.code)
		}
	}
	return invalid(fields)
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
	var fields validation.Fields
	fields.Length("bio", bio, 0, maxBioLen)
	return invalid(fields)
}
