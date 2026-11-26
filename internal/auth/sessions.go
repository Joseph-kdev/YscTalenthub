package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

var ErrSessionNotFound = errors.New("session not found")

type Session struct {
	id             string
	userID         *pgtype.UUID
	data           map[string]any
	createdAt      time.Time
	lastActivityAt time.Time
}

type sessionContextKey struct{}

type SessionStore interface {
	readSession(ctx context.Context, id string) (*Session, error)
	writeSession(ctx context.Context, session *Session) error
	destroySession(ctx context.Context, id string) error
	gcSession(ctx context.Context, idleExpiration, absoluteExpiration time.Duration) error
}

type SessionManager struct {
	store              SessionStore
	idleExpiration     time.Duration
	absoluteExpiration time.Duration
	cookieName         string
	cookieSecure       bool
}

func generateSessionId() (string, error) {
	id := make([]byte, 32)

	_, err := io.ReadFull(rand.Reader, id)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(id), nil
}

func newSession() (*Session, error) {
	id, err := generateSessionId()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	return &Session{
		id:             id,
		data:           make(map[string]any),
		createdAt:      now,
		lastActivityAt: now,
	}, nil
}

// define 3 methods to manipulate session data
func (s *Session) GetSessionData(key string) any {
	return s.data[key]
}

func (s *Session) PutSessionData(key string, value any) {
	s.data[key] = value
}

func (s *Session) DeleteSessionData(key string) {
	delete(s.data, key)
}

// A constructor function to create a new session manager
func NewSessionManager(
	store SessionStore,
	gcInterval,
	idleExpiration,
	absoluteExpiration time.Duration,
	cookieName string,
) (*SessionManager, error) {
	return NewSessionManagerWithCookieOptions(
		store,
		gcInterval,
		idleExpiration,
		absoluteExpiration,
		cookieName,
		true,
	)
}

func NewSessionManagerWithCookieOptions(
	store SessionStore,
	gcInterval,
	idleExpiration,
	absoluteExpiration time.Duration,
	cookieName string,
	cookieSecure bool,
) (*SessionManager, error) {
	if store == nil {
		return nil, errors.New("session store is required")
	}
	if gcInterval <= 0 || idleExpiration <= 0 || absoluteExpiration <= 0 {
		return nil, errors.New("session expiration durations must be positive")
	}
	if cookieName == "" {
		return nil, errors.New("session cookie name is required")
	}

	m := &SessionManager{
		store:              store,
		idleExpiration:     idleExpiration,
		absoluteExpiration: absoluteExpiration,
		cookieName:         cookieName,
		cookieSecure:       cookieSecure,
	}

	go m.gcSession(gcInterval)

	return m, nil
}

func (m *SessionManager) gcSession(d time.Duration) {
	ticker := time.NewTicker(d)

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), d)
		if err := m.store.gcSession(ctx, m.idleExpiration, m.absoluteExpiration); err != nil {
			log.Printf("Failed to clean up expired sessions: %v", err)
		}
		cancel()
	}
}

// validate ensures a session is valid for use
func (m *SessionManager) validate(ctx context.Context, session *Session) (bool, error) {
	if time.Since(session.createdAt) > m.absoluteExpiration ||
		time.Since(session.lastActivityAt) > m.idleExpiration {
		if err := m.store.destroySession(ctx, session.id); err != nil {
			return false, err
		}
		return false, nil
	}

	return true, nil
}

// start method retrieves a session by reading the session cookie or generates one if needed
func (m *SessionManager) start(r *http.Request) (*Session, *http.Request, error) {
	var session *Session

	cookie, err := r.Cookie(m.cookieName)
	if err == nil {
		session, err = m.store.readSession(r.Context(), cookie.Value)
		if err != nil && !errors.Is(err, ErrSessionNotFound) {
			return nil, nil, err
		}
	}

	if session != nil {
		valid, err := m.validate(r.Context(), session)
		if err != nil {
			return nil, nil, err
		}
		if !valid {
			session = nil
		}
	}
	if session == nil {
		session, err = newSession()
		if err != nil {
			return nil, nil, err
		}
	}

	ctx := context.WithValue(r.Context(), sessionContextKey{}, session)
	r = r.WithContext(ctx)

	return session, r, nil
}

func (m *SessionManager) save(ctx context.Context, session *Session) error {
	session.lastActivityAt = time.Now()
	return m.store.writeSession(ctx, session)
}

// migrate deletes an existing session and creates a new one with a fresh ID
func (m *SessionManager) migrate(ctx context.Context, session *Session) error {
	err := m.store.destroySession(ctx, session.id)
	if err != nil {
		return err
	}

	session.id, err = generateSessionId()
	if err != nil {
		return err
	}
	session.createdAt = time.Now()
	session.lastActivityAt = session.createdAt
	return nil
}

func (m *SessionManager) RenewSession(r *http.Request) error {
	return m.migrate(r.Context(), GetSession(r))
}

func (s *Session) SetUserID(id pgtype.UUID) {
	id.Valid = true
	s.userID = &id
}

func (s *Session) UserID() (pgtype.UUID, bool) {
	if s.userID == nil {
		return pgtype.UUID{}, false
	}
	return *s.userID, true
}

func (s *Session) ClearUserID() {
	s.userID = nil
}
