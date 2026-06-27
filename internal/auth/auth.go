package auth

import (
	"crypto/subtle"
	"net/http"
)

// Middleware provides HTTP basic authentication
type Middleware struct {
	username string
	password string
	realm    string
}

// NewMiddleware creates a new auth middleware
func NewMiddleware(username, password, realm string) *Middleware {
	if realm == "" {
		realm = "Restricted"
	}
	return &Middleware{
		username: username,
		password: password,
		realm:    realm,
	}
}

// Handler wraps an http.Handler with basic auth
func (m *Middleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip auth if credentials not configured
		if m.username == "" {
			next.ServeHTTP(w, r)
			return
		}

		username, password, ok := r.BasicAuth()
		if !ok {
			m.unauthorized(w)
			return
		}

		// Constant time comparison to prevent timing attacks
		usernameMatch := subtle.ConstantTimeCompare([]byte(username), []byte(m.username)) == 1
		passwordMatch := subtle.ConstantTimeCompare([]byte(password), []byte(m.password)) == 1

		if !usernameMatch || !passwordMatch {
			m.unauthorized(w)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (m *Middleware) unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Basic realm="`+m.realm+`"`)
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte("Unauthorized\n"))
}
