package usecase

import (
	"errors"
	"fmt"

	"github.com/itzLilix/sessionzero-profile-service/internal/infrastructure"
	"github.com/itzLilix/sessionzero-shared/cursor"
	"github.com/itzLilix/sessionzero-shared/validation"
)

var (
	ErrUserNotFound   = errors.New("user not found")
	ErrWrongPassword  = errors.New("wrong password")
	ErrEmailExists    = errors.New("email already registered")
	ErrUsernameExists = errors.New("username already taken")
	ErrInvalidToken   = errors.New("invalid token")
	ErrInvalidData    = errors.New("invalid data")
	ErrInternal       = errors.New("internal server error")

	ErrCannotFollowSelf = errors.New("cannot follow yourself")
	ErrInvalidCursor    = errors.New("invalid cursor")
	ErrFileTooLarge     = errors.New("file too large")
	ErrInvalidFileType  = errors.New("invalid file type")
)

// invalid is ErrInvalidData naming the rejected fields, or nil if there are none.
func invalid(fields validation.Fields) error {
	if len(fields) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %w", ErrInvalidData, fields)
}

func invalidField(field, code string, params ...validation.Params) error {
	var fields validation.Fields
	fields.Add(field, code, params...)
	return invalid(fields)
}

// joinInvalid merges the fields of several validation errors into one.
func joinInvalid(errs ...error) error {
	var fields validation.Fields
	for _, err := range errs {
		fields = append(fields, validation.From(err)...)
	}
	return invalid(fields)
}

func mapRepoErr(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, infrastructure.ErrUserNotFound) {
		return ErrUserNotFound
	}
	if errors.Is(err, infrastructure.ErrDuplicateUsername) {
		return ErrUsernameExists
	}
	if errors.Is(err, infrastructure.ErrDuplicateEmail) {
		return ErrEmailExists
	}
	if errors.Is(err, infrastructure.ErrCannotFollowSelf) {
		return ErrCannotFollowSelf
	}
	if errors.Is(err, infrastructure.ErrNoNewData) || infrastructure.IsMalformedInput(err) {
		return ErrInvalidData
	}
	if errors.Is(err, cursor.ErrInvalidCursor) {
		return ErrInvalidCursor
	}
	return fmt.Errorf("%s: %w", op, ErrInternal)
}
