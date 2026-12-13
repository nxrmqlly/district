package app

import (
	"context"
	"log"
	"net"
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/httprate"
	"github.com/nxrmqlly/district/auth"
	"github.com/nxrmqlly/district/config"
)

type contextKey struct{}

var (
	sessionKey contextKey
)

type Middleware func(http.Handler) http.Handler

func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for _, mw := range slices.Backward(mws) {
		h = mw(h)
	}
	return h
}

type logResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *logResponseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (ro *Router) Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &logResponseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK, // go defaults to 200 OK
		}
		next.ServeHTTP(rw, r)
		elapsed := time.Since(start)

		log.Printf("%d %s %s %s", rw.statusCode, elapsed, r.Method, r.URL.Path)
	})
}

// Authentication is a middleware that injects an AuthSession into the request context
func (ro *Router) Authentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("district_session")
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		se, err := ro.auth.GetSession(r.Context(), cookie.Value)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), sessionKey, se)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAuthRedirect is a middleware that redirects anonymous users to the login page
// Useful for browser facing GET and non mutating requests.
func (ro *Router) RequireAuthRedirect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, ok := SessionFromContext(r.Context())
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// RequireAuth is a middleware that returns 401 Unauthorized for anonymous requests.
// Useful for POST on forms, PUT and PATCH requests.
func (ro *Router) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, ok := SessionFromContext(r.Context())
		if !ok {
			ro.RenderError(w,r, http.StatusUnauthorized, "you need to be logged in")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (ro *Router) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, ok := SessionFromContext(r.Context())
		if !ok || sess.UserRole != auth.RoleAdmin {
			ro.RenderError(w,r, http.StatusForbidden, "you cannot access this page")
			return
		}

		next.ServeHTTP(w, r)
	})
}

type RateLimiters struct {
	Auth    Middleware
	Create  Middleware
	Edit    Middleware
	Delete  Middleware
	Vote    Middleware
	Profile Middleware
}

func NewRateLimiters() *RateLimiters {
	limits := config.Get().Ratelimits
	return &RateLimiters{
		Auth:    newRL(limits.Auth),
		Create:  newRL(limits.Create),
		Edit:    newRL(limits.Edit),
		Delete:  newRL(limits.Delete),
		Vote:    newRL(limits.Vote),
		Profile: newRL(limits.Profile),
	}
}

func newRL(cfg config.RateLimit) Middleware {
	var mws []Middleware

	if cfg.UserLimit > 0 {
		mws = append(mws, httprate.LimitBy(
			cfg.UserLimit,
			cfg.UserWindow,
			userKey,
		))
	}
	if cfg.IPLimit > 0 {
		mws = append(mws, httprate.LimitBy(
			cfg.IPLimit,
			cfg.IPWindow,
			ipKey,
		))
	}
	return func(next http.Handler) http.Handler {
		return Chain(next, mws...)
	}
}

func ipKey(r *http.Request) (string, error) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}

	return httprate.CanonicalizeIP(host), nil
}

func userKey(r *http.Request) (string, error) {
	sess, ok := SessionFromContext(r.Context())
	if !ok {
		return ipKey(r) // fallback
	}
	return "user:" + sess.UserID.String(), nil
}
