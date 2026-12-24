package infrastructure

import (
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/itzLilix/sessionzero-shared/cursor"
	"github.com/itzLilix/sessionzero-shared/dtos"
)

type catalogCursor struct {
	Sort           dtos.UserListSort `json:"s"`
	SortOrder      dtos.SortOrder    `json:"o"`
	Rating         *float64          `json:"r,omitempty"`
	CreatedAt      *time.Time        `json:"c,omitempty"`
	FollowedAt     *time.Time        `json:"fa,omitempty"`
	ReviewsCount   *int              `json:"rc,omitempty"`
	SessionsHosted *int              `json:"sh,omitempty"`
	ID             string            `json:"id"`
}

func applyCursor(q sq.SelectBuilder, c *catalogCursor, sort dtos.UserListSort, order dtos.SortOrder) (sq.SelectBuilder, error) {
	if c == nil {
		return q, nil
	}
	if c.Sort != sort || c.SortOrder != order {
		return q, cursor.ErrInvalidCursor
	}

	op := "<"
	if order == dtos.SortAsc {
		op = ">"
	}

	switch sort {
	case dtos.SortRating:
		if c.Rating == nil || c.ReviewsCount == nil {
			return q, cursor.ErrInvalidCursor
		}
		return q.Where(fmt.Sprintf("(u.rating, u.reviews_count, u.id) %s (?, ?, ?)", op), *c.Rating, *c.ReviewsCount, c.ID), nil
	case dtos.SortRecent:
		if c.CreatedAt == nil {
			return q, cursor.ErrInvalidCursor
		}
		return q.Where(fmt.Sprintf("(u.created_at, u.id) %s (?, ?)", op), *c.CreatedAt, c.ID), nil
	case dtos.SortFollowedAt:
		if c.FollowedAt == nil {
			return q, cursor.ErrInvalidCursor
		}
		return q.Where(fmt.Sprintf("(fb.created_at, u.id) %s (?, ?)", op), *c.FollowedAt, c.ID), nil
	case dtos.SortReviewsCount:
		if c.ReviewsCount == nil {
			return q, cursor.ErrInvalidCursor
		}
		return q.Where(fmt.Sprintf("(u.reviews_count, u.id) %s (?, ?)", op), *c.ReviewsCount, c.ID), nil
	case dtos.SortSessionsCount:
		if c.SessionsHosted == nil {
			return q, cursor.ErrInvalidCursor
		}
		return q.Where(fmt.Sprintf("(u.sessions_hosted, u.id) %s (?, ?)", op), *c.SessionsHosted, c.ID), nil
	default:
		return q.Where(fmt.Sprintf("u.id %s ?", op), c.ID), nil
	}
}

func buildNextCursor(last UserCardRow, sort dtos.UserListSort, order dtos.SortOrder) (string, error) {
	c := catalogCursor{
		Sort:      sort,
		SortOrder: order,
		ID:        last.ID,
	}
	switch sort {
	case dtos.SortRating:
		v := last.Rating
		c.Rating = &v
		rc := last.ReviewsCount
		c.ReviewsCount = &rc
	case dtos.SortRecent:
		v := last.CreatedAt
		c.CreatedAt = &v
	case dtos.SortFollowedAt:
		if last.FollowedAt == nil {
			return "", errors.New("build next cursor: SortFollowedAt requires non-null FollowedAt")
		}
		v := *last.FollowedAt
		c.FollowedAt = &v
	case dtos.SortReviewsCount:
		v := last.ReviewsCount
		c.ReviewsCount = &v
	case dtos.SortSessionsCount:
		v := last.SessionsHosted
		c.SessionsHosted = &v
	}
	return cursor.EncodeCursor(c)
}
