package infrastructure

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
    ErrDuplicateEmail         = errors.New("duplicate email")
    ErrDuplicateUsername      = errors.New("duplicate username")
    ErrUserNotFound           = errors.New("user not found")
    ErrRefreshTokenNotFound   = errors.New("refresh token not found")
    ErrCannotFollowSelf       = errors.New("cannot follow yourself")
	ErrNoNewData			  = errors.New("no new data in request")
)

// IsMalformedInput reports whether Postgres rejected a value that cannot be
// parsed as the column's type, e.g. a path parameter that is not a UUID.
func IsMalformedInput(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "22P02"
}
