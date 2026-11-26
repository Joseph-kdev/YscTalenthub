package auth

import (
	"log"
	"net/http"
	"time"
	"ysc-talenthub/internal/response"
)

type sessionResponseWriter struct {
	http.ResponseWriter
	sessionManager *SessionManager
	request        *http.Request
	done           bool
}

// deferred cookie trick
func (s *SessionManager) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, requestWithSession, err := s.start(r)
		if err != nil {
			log.Printf("Failed to start session: %v", err)
			response.RespondWithError(w, 500, "Failed to start session")
			return
		}

		sw := &sessionResponseWriter{
			ResponseWriter: w,
			sessionManager: s,
			request:        requestWithSession,
		}

		w.Header().Add("Vary", "Cookie")
		w.Header().Add("Cache-Control", `no-cache="Set-Cookie"`)

		next.ServeHTTP(sw, requestWithSession)

		if err := s.save(r.Context(), session); err != nil {
			log.Printf("Failed to save session: %v", err)
			response.RespondWithError(w, 500, "Failed to save session")
			return 
		}

		writeCookieIfNecessary(sw)
	})
}

func (w *sessionResponseWriter) Write(b []byte) (int, error) {
	writeCookieIfNecessary(w)
	return w.ResponseWriter.Write(b)
}

func (w *sessionResponseWriter) WriteHeader(code int) {
	writeCookieIfNecessary(w)
	w.ResponseWriter.WriteHeader(code)
}

func (w *sessionResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func writeCookieIfNecessary(w *sessionResponseWriter) {
	if w.done {
		return
	}

	session := GetSession(w.request)

	cookie := &http.Cookie{
		Name:     w.sessionManager.cookieName,
		Value:    session.id,
		HttpOnly: true,
		Path:     "/",
		Secure:   w.sessionManager.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  session.lastActivityAt.Add(w.sessionManager.idleExpiration),
		MaxAge:   int(w.sessionManager.idleExpiration / time.Second),
	}

	http.SetCookie(w.ResponseWriter, cookie)

	w.done = true
}

// to simplify getting a session from the request context
func GetSession(r *http.Request) *Session {
	session, ok := r.Context().Value(sessionContextKey{}).(*Session)
	if !ok {
		panic("session not found in request context")
	}
	return session
}
