package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"ysc-talenthub/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type PostgresSessionStore struct {
	queries *db.Queries
}

func NewPostgresSessionStore(queries *db.Queries) *PostgresSessionStore {
	return &PostgresSessionStore{queries: queries}
}

func (s *PostgresSessionStore) readSession(ctx context.Context, id string) (*Session, error) {
	record, err := s.queries.GetSession(ctx, hashSessionId(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}

	// Retrieve what was stored in data column as json object
	data := make(map[string]any)
	if err := json.Unmarshal(record.Data, &data); err != nil {
		return nil, err
	}

	session := &Session{
		id:             record.ID,
		data:           data,
		createdAt:      record.CreatedAt.Time,
		lastActivityAt: record.LastActivityAt.Time,
	}

	if record.UserID.Valid {
		userID := record.UserID
		session.userID = &userID
	}
	return session, nil
}

func (s *PostgresSessionStore) writeSession(ctx context.Context, session *Session) error {
	data, err := json.Marshal(session.data)
	if err != nil {
		return err
	}

	userID := pgtype.UUID{}
	if session.userID != nil {
		userID = *session.userID
	}

	err = s.queries.AddToSessions(ctx, db.AddToSessionsParams{
		ID:             hashSessionId(session.id),
		UserID:         userID,
		Data:           data,
		CreatedAt:   pgtype.Timestamptz{Time: session.createdAt, Valid: true},
		LastActivityAt: pgtype.Timestamptz{Time: session.lastActivityAt, Valid: true},
	})

	return err
}

func (s *PostgresSessionStore) destroySession(ctx context.Context, id string) error {
	return s.queries.DeleteSession(ctx, hashSessionId(id))
}

func (s *PostgresSessionStore) gcSession(ctx context.Context, idleExpiration, absoluteExpiration time.Duration) error {
	now := time.Now()
	return s.queries.DeleteExpiredSessions(ctx, db.DeleteExpiredSessionsParams{
		IdleCutoff:     pgtype.Timestamptz{Time: now.Add(-idleExpiration), Valid: true},
		AbsoluteCutoff: pgtype.Timestamptz{Time: now.Add(-absoluteExpiration), Valid: true},
	})
}

func hashSessionId(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
}
