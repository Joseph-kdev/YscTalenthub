package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type memorySessionStore struct {
	sessions map[string]*Session
}

func (s *memorySessionStore) readSession(_ context.Context, id string) (*Session, error) {
	session, ok := s.sessions[id]
	if !ok {
		return nil, ErrSessionNotFound
	}
	return session, nil
}

func (s *memorySessionStore) writeSession(_ context.Context, session *Session) error {
	s.sessions[session.id] = session
	return nil
}

func (s *memorySessionStore) destroySession(_ context.Context, id string) error {
	delete(s.sessions, id)
	return nil
}

func (s *memorySessionStore) gcSession(context.Context, time.Duration, time.Duration) error {
	return nil
}

func TestSessionMiddlewarePersistsSessionAcrossRequests(t *testing.T) {
	store := &memorySessionStore{sessions: make(map[string]*Session)}
	manager, err := NewSessionManagerWithCookieOptions(
		store,
		time.Hour,
		time.Hour,
		24*time.Hour,
		"session_id",
		false,
	)
	if err != nil {
		t.Fatal(err)
	}

	handler := manager.Handle(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session := GetSession(r)
		visits, _ := session.GetSessionData("visits").(int)
		session.PutSessionData("visits", visits+1)
		w.WriteHeader(http.StatusNoContent)
	}))

	firstResponse := httptest.NewRecorder()
	handler.ServeHTTP(firstResponse, httptest.NewRequest(http.MethodGet, "/", nil))
	firstCookie := firstResponse.Result().Cookies()
	if len(firstCookie) != 1 {
		t.Fatalf("expected one session cookie, got %d", len(firstCookie))
	}

	secondRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	secondRequest.AddCookie(firstCookie[0])
	secondResponse := httptest.NewRecorder()
	handler.ServeHTTP(secondResponse, secondRequest)

	if got := store.sessions[firstCookie[0].Value].GetSessionData("visits"); got != 2 {
		t.Errorf("expected persisted visit count 2, got %v", got)
	}
	secondCookies := secondResponse.Result().Cookies()
	if len(secondCookies) != 1 {
		t.Fatalf("expected one session cookie on the second request, got %d", len(secondCookies))
	}
	if got := secondCookies[0].Value; got != firstCookie[0].Value {
		t.Errorf("expected session ID %q to persist, got %q", firstCookie[0].Value, got)
	}
}
