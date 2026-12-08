// Package publish HOLDS THE RULES THAT SONGS, LITERATURE AND POSTS SHARE WHEN THEY MOVE BETWEEN DRAFT AND PUBLISHED
package publish

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nerinejaponica/api/internal/constant"
)

// At RETURNS THE PUBLISHED TIME TO SAVE, SET ONLY ON FIRST PUBLISH AND KEPT BY UNPUBLISH AND RE-PUBLISH, current IS NIL FOR A NEW ROW
func At(current *time.Time, status string) *time.Time {
	if current != nil || status != constant.StatusPublished {
		return current
	}
	now := time.Now().UTC()
	return &now
}

// SlugLocked TELLS IF A SLUG CAN NO LONGER CHANGE, PUBLIC LINKS USE IT ONCE THE ROW HAS BEEN PUBLISHED
func SlugLocked(current *time.Time, currentSlug, newSlug string) bool {
	return current != nil && newSlug != currentSlug
}

// DeleteDraft REMOVES A ROW THAT IS NOT PUBLISHED, del MUST CHECK THE STATUS ITSELF AND name IS USED IN ERROR MESSAGES
func DeleteDraft[T any](
	ctx context.Context,
	id int64,
	name string,
	del func(context.Context, int64) (int64, error),
	get func(context.Context, int64) (T, error),
	notFound, published error,
) error {
	// DELETE IN ONE STATEMENT
	deleted, err := del(ctx, id)
	if err != nil {
		return fmt.Errorf("delete %s: %w", name, err)
	}
	if deleted > 0 {
		return nil
	}

	// NOTHING WAS DELETED, FIND OUT WHETHER THE ROW IS MISSING OR PUBLISHED
	_, err = get(ctx, id)
	// TREAT NO ROWS AS NOT FOUND
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound
	}
	if err != nil {
		return fmt.Errorf("get %s after delete: %w", name, err)
	}
	return published
}
