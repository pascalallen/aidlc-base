package database

import (
	"context"
	"database/sql"
	"errors"

	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/application/query"
	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

const (
	readPositionSQL = `SELECT CASE WHEN e.id IS NULL THEN NULL ELSE (
			SELECT count(*) + 1 FROM entries earlier
			WHERE earlier.waitlist_id = w.id AND earlier.status = 'waiting'
			AND (earlier.joined_at < e.joined_at
				OR (earlier.joined_at = e.joined_at AND earlier.id COLLATE "C" < e.id COLLATE "C"))
		) END
		FROM waitlists w
		LEFT JOIN entries e ON e.waitlist_id = w.id AND e.email = $2 AND e.status = 'waiting'
		WHERE w.id = $1`

	readSummarySQL = `SELECT w.id, w.name, w.capacity,
			(SELECT count(*) FROM entries e WHERE e.waitlist_id = w.id AND e.status = 'waiting')
		FROM waitlists w WHERE w.id = $1`
)

type PostgresWaitlistReader struct {
	db *sql.DB
}

func NewPostgresWaitlistReader(db *sql.DB) *PostgresWaitlistReader {
	return &PostgresWaitlistReader{db: db}
}

func (r *PostgresWaitlistReader) ReadPosition(ctx context.Context, waitlistID ulid.ULID, email domain.Email) (query.PositionReading, error) {
	var position sql.NullInt64
	err := r.db.QueryRowContext(ctx, readPositionSQL, waitlistID.String(), email.String()).Scan(&position)
	if errors.Is(err, sql.ErrNoRows) {
		return query.PositionReading{}, nil
	}
	if err != nil {
		return query.PositionReading{}, err
	}
	return query.PositionReading{WaitlistFound: true, Position: int(position.Int64)}, nil
}

func (r *PostgresWaitlistReader) ReadSummary(ctx context.Context, waitlistID ulid.ULID) (*query.WaitlistSummary, error) {
	var (
		id       string
		name     string
		capacity int
		waiting  int
	)
	err := r.db.QueryRowContext(ctx, readSummarySQL, waitlistID.String()).Scan(&id, &name, &capacity, &waiting)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &query.WaitlistSummary{ID: id, Name: name, Capacity: capacity, WaitingCount: waiting}, nil
}
