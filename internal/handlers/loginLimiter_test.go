package handlers

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/itzLilix/sessionzero-profile-service/internal/config"
	"github.com/itzLilix/sessionzero-profile-service/internal/usecase"
	"github.com/itzLilix/sessionzero-shared/dtos"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubAuth accepts one password; the other methods are never called.
type stubAuth struct{ AuthUsecase }

func (stubAuth) Login(_ context.Context, _, password string) (*dtos.PrivateProfileData, string, string, error) {
	if password != "right" {
		return nil, "", "", usecase.ErrWrongPassword
	}
	return &dtos.PrivateProfileData{}, "access", "refresh", nil
}

func TestLogin_LimitsFailedAttemptsPerEmail(t *testing.T) {
	const maxFailedLogins = 3
	app := fiber.New()
	NewAuthHandler(stubAuth{}, zerolog.Nop(), &config.Config{
		MaxFailedLogins:   maxFailedLogins,
		FailedLoginWindow: time.Minute,
	}).RegisterRoutes(app)

	login := func(email, password string) int {
		body := `{"email":"` + email + `","password":"` + password + `"}`
		req, err := http.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		return resp.StatusCode
	}

	for range maxFailedLogins + 5 {
		require.Equal(t, fiber.StatusOK, login("a@b.co", "right"), "successful logins are not counted")
	}
	for range maxFailedLogins {
		require.Equal(t, fiber.StatusUnauthorized, login("a@b.co", "wrong"))
	}
	assert.Equal(t, fiber.StatusTooManyRequests, login("A@b.co", "wrong"), "email case must not bypass the limit")
	assert.Equal(t, fiber.StatusTooManyRequests, login("a@b.co", "right"))
	assert.Equal(t, fiber.StatusOK, login("other@b.co", "right"), "other accounts are unaffected")
}
