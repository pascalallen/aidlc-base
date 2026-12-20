package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/lib/pq"
	"github.com/oklog/ulid/v2"

	"github.com/pascalallen/aidlc-base/examples/waitlist/internal/waitlist/domain"
)

const (
	lockWaitlistSQL = `SELECT id, name, capacity, created_at, modified_at FROM waitlists WHERE id = $1 FOR UPDATE`

	selectEntriesSQL = `SELECT id, email, status, joined_at, promoted_at, created_at, modified_at
		FROM entries WHERE waitlist_id = $1 ORDER BY joined_at ASC, id COLLATE "C" ASC`

	upsertWaitlistSQL = `INSERT INTO waitlists (id, name, capacity, created_at, modified_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET modified_at = EXCLUDED.modified_at`

	upsertEntrySQL = `INSERT INTO entries (id, waitlist_id, email, status, joined_at, promoted_at, created_at, modified_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET status = EXCLUDED.status, promoted_at = EXCLUDED.promoted_at, modified_at = EXCLUDED.modified_at`

	emailIndexName  = "entries_waitlist_email_key"
	uniqueViolation = "23505"
)

var errNoTransaction = errors.New("no transaction in the context")

type PostgresWaitlistRepository struct {
	logger *slog.Logger
}

func NewPostgresWaitlistRepository(logger *slog.Logger) *PostgresWaitlistRepository {
	return &PostgresWaitlistRepository{logger: logger}
}

func (r *PostgresWaitlistRepository) GetByID(ctx context.Context, id ulid.ULID) (*domain.Waitlist, error) {
	executor, ok := ExecutorFromContext(ctx)
	if !ok {
		return nil, errNoTransaction
	}

	var (
		name       string
		capacity   int64
		createdAt  time.Time
		modifiedAt sql.NullTime
		storedID   string
	)
	err := executor.QueryRowContext(ctx, lockWaitlistSQL, id.String()).Scan(&storedID, &name, &capacity, &createdAt, &modifiedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	entries, err := r.readEntries(ctx, executor, id)
	if err != nil {
		return nil, err
	}

	waitlistName, err := domain.NewWaitlistName(name)
	if err != nil {
		return nil, fmt.Errorf("stored waitlist name: %w", err)
	}
	waitlistCapacity, err := domain.NewCapacity(capacity)
	if err != nil {
		return nil, fmt.Errorf("stored waitlist capacity: %w", err)
	}
	return domain.RestoreWaitlist(id, waitlistName, waitlistCapacity, createdAt.UTC(), utcPointer(modifiedAt), entries), nil
}

func (r *PostgresWaitlistRepository) readEntries(ctx context.Context, executor Executor, waitlistID ulid.ULID) ([]domain.Entry, error) {
	rows, err := executor.QueryContext(ctx, selectEntriesSQL, waitlistID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []domain.Entry
	for rows.Next() {
		var (
			entryID    string
			email      string
			status     string
			joinedAt   time.Time
			promotedAt sql.NullTime
			createdAt  time.Time
			modifiedAt sql.NullTime
		)
		if err := rows.Scan(&entryID, &email, &status, &joinedAt, &promotedAt, &createdAt, &modifiedAt); err != nil {
			return nil, err
		}
		parsedID, err := ulid.ParseStrict(entryID)
		if err != nil {
			return nil, fmt.Errorf("stored entry identity: %w", err)
		}
		parsedEmail, err := domain.NewEmail(email)
		if err != nil {
			return nil, fmt.Errorf("stored entry email: %w", err)
		}
		entries = append(entries, domain.RestoreEntry(
			parsedID, waitlistID, parsedEmail, domain.EntryStatus(status),
			joinedAt.UTC(), utcPointer(promotedAt), createdAt.UTC(), utcPointer(modifiedAt),
		))
	}
	return entries, rows.Err()
}

func (r *PostgresWaitlistRepository) Save(ctx context.Context, waitlist *domain.Waitlist) error {
	executor, ok := ExecutorFromContext(ctx)
	if !ok {
		return errNoTransaction
	}
	if _, err := executor.ExecContext(ctx, upsertWaitlistSQL,
		waitlist.ID().String(), waitlist.Name().String(), waitlist.Capacity().Int(),
		waitlist.CreatedAt(), nullTime(waitlist.ModifiedAt()),
	); err != nil {
		return r.translate(err)
	}
	for _, entry := range waitlist.ChangedEntries() {
		if _, err := executor.ExecContext(ctx, upsertEntrySQL,
			entry.ID().String(), entry.WaitlistID().String(), entry.Email().String(), string(entry.Status()),
			entry.JoinedAt(), nullTime(entry.PromotedAt()), entry.CreatedAt(), nullTime(entry.ModifiedAt()),
		); err != nil {
			return r.translate(err)
		}
	}
	return nil
}

func (r *PostgresWaitlistRepository) translate(err error) error {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return err
	}
	if pqErr.Code != uniqueViolation {
		return err
	}
	r.logger.Error("unique violation", "code", string(pqErr.Code), "constraint", pqErr.Constraint)
	if pqErr.Constraint == emailIndexName {
		return domain.ErrRepeatedEmail
	}
	return fmt.Errorf("unique violation on %s", pqErr.Constraint)
}

func utcPointer(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	utc := value.Time.UTC()
	return &utc
}

func nullTime(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value.UTC(), Valid: true}
}
