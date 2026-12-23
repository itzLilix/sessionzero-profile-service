package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

const (
	maxFailedLogins   = 10
	failedLoginWindow = 5 * time.Minute
)

// newLoginLimiter caps failed logins per client IP and email. The email is part
// of the key because behind the reverse proxy every client may share one IP, and
// an IP-only limit would lock everybody out at once. Counters live in memory, so
// they are per process and reset on restart.
func newLoginLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:                    maxFailedLogins,
		Expiration:             failedLoginWindow,
		SkipSuccessfulRequests: true,
		KeyGenerator: func(c fiber.Ctx) string {
			var req LoginRequest
			_ = c.Bind().Body(&req) // a malformed body is rejected by the handler
			// Hashed to keep keys short and emails out of the store.
			sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(req.Email))))
			return c.IP() + ":" + hex.EncodeToString(sum[:])
		},
		LimitReached: func(c fiber.Ctx) error {
			return handleErr(c, ErrTooManyAttempts)
		},
	})
}
