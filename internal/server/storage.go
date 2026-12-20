package server

import (
	"context"
	"database/sql"
	"errors"
)

// Leave space for normal library edits, the WAL, active history and a
// transaction that copies a staged archive to its final location. SQLite can
// reuse free pages; a previous deletion does not permanently reduce the budget.
const uploadHighWater int64 = 1536 << 20

var errCapacity = errors.New("storage_limit")

func fitUpload(tx *sql.Tx, incoming, budget int64) error {
	var occupied int64
	if e := tx.QueryRow(`SELECT (page_count-freelist_count)*page_size
  FROM pragma_page_count(),pragma_freelist_count(),pragma_page_size()`).Scan(&occupied); e != nil {
		return e
	}
	if occupied+incoming > budget {
		return errCapacity
	}
	return nil
}

// Camera originals can decode to many times their encoded size. Bound
// concurrent decodes independently of database and normal read requests.
func (s *Server) pictureSlot(ctx context.Context) (func(), error) {
	if s.pictureSlots == nil {
		return func() {}, nil
	}
	select {
	case s.pictureSlots <- struct{}{}:
		return func() { <-s.pictureSlots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
