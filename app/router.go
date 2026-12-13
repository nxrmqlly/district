package app

import (
	"embed"
	"html/template"
	"io/fs"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nxrmqlly/district/auth"
	"github.com/nxrmqlly/district/store"
)

// Router handles routes and templates. It implements http.Handler
type Router struct {
	mux       *http.ServeMux
	queries   *store.Queries
	pool      *pgxpool.Pool
	templates *template.Template
	auth      *auth.Service
	ratelimit *RateLimiters

	GlobalMws []Middleware
}

func NewRouter(pool *pgxpool.Pool) (*Router, error) {
	tmpl, err := parseTemplates()
	if err != nil {
		return nil, err
	}
	queries := store.New(pool)
	ro := Router{
		mux:       http.NewServeMux(),
		queries:   queries,
		pool:      pool,
		templates: tmpl,
		auth:      auth.New(queries),
		ratelimit: NewRateLimiters(),
	}

	err = ro.routes()
	if err != nil {
		return nil, err
	}

	return &ro, nil
}

const themeDir = "./themes"

//go:embed static
var staticFS embed.FS

func (ro *Router) routes() error {
	csrf := http.NewCrossOriginProtection()
	ro.GlobalMws = append(ro.GlobalMws,
		ro.Logging,        // the csrf handler should ideally go after logging,
		csrf.Handler,      //     so caught 403s are logged.
		ro.Authentication, // generic auth
	)

	staticFS, err := fs.Sub(staticFS, "static")
	if err != nil {
		return err
	}

	ro.mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticFS)))
	ro.mux.Handle("GET /themes/", http.StripPrefix("/themes/", http.FileServer(http.Dir(themeDir))))

	ro.Handle("GET  /{$}", ro.handleHome)

	ro.Handle("GET  /submit", ro.handleSubmitView, ro.RequireAuthRedirect)
	ro.Handle("POST /submit", ro.handleSubmitCreate, ro.RequireAuth, ro.ratelimit.Create)

	ro.Handle("GET  /p/{id}", ro.handlePostView)
	ro.Handle("GET  /p/{id}/edit", ro.handlePostEditView, ro.RequireAuthRedirect)
	ro.Handle("POST /p/{id}/edit", ro.handlePostEdit, ro.RequireAuth, ro.ratelimit.Edit)
	ro.Handle("POST /p/{id}/delete", ro.handlePostDelete, ro.RequireAuth, ro.ratelimit.Delete)
	ro.Handle("POST /p/{id}/comment", ro.handleCommentCreate, ro.RequireAuth, ro.ratelimit.Create)
	ro.Handle("POST /p/{id}/vote", ro.handlePostVote, ro.RequireAuth, ro.ratelimit.Vote)

	ro.Handle("GET  /u/{username}", ro.handleUserView)

	ro.Handle("GET  /comments/{id}/edit", ro.handleCommentEditView, ro.RequireAuthRedirect)
	ro.Handle("POST /comments/{id}/edit", ro.handleCommentEdit, ro.RequireAuth, ro.ratelimit.Edit)
	ro.Handle("POST /comments/{id}/delete", ro.handleCommentDelete, ro.RequireAuth, ro.ratelimit.Delete)
	ro.Handle("POST /comments/{id}/vote", ro.handleCommentVote, ro.RequireAuth, ro.ratelimit.Vote)

	ro.Handle("GET  /login", ro.handleLoginView)
	ro.Handle("POST /login", ro.handleLogin, ro.ratelimit.Auth)
	ro.Handle("GET  /register", ro.handleRegisterView)
	ro.Handle("POST /register", ro.handleRegister, ro.ratelimit.Auth)
	ro.Handle("POST /logout", ro.handleLogout, ro.RequireAuth)

	ro.Handle("GET  /settings", ro.handleSettingsView, ro.RequireAuthRedirect)
	ro.Handle("POST /settings/email", ro.handleSettingsEmail, ro.RequireAuth, ro.ratelimit.Profile)
	ro.Handle("POST /settings/bio", ro.handleSettingsBio, ro.RequireAuth, ro.ratelimit.Profile)
	ro.Handle("POST /settings/deactivate", ro.handleSettingsDeactivate, ro.RequireAuth, ro.ratelimit.Profile)

	ro.Handle("GET  /admin", ro.handleAdminView, ro.RequireAuthRedirect, ro.RequireAdmin)
	ro.Handle("POST /admin/promote", ro.handleAdminPromote, ro.RequireAuth, ro.RequireAdmin)
	ro.Handle("POST /admin/demote", ro.handleAdminDemote, ro.RequireAuth, ro.RequireAdmin)

	ro.Handle("/", ro.NotFound) // "/" is a catchall for routes not registered above
	ro.Handle("GET  /404", ro.NotFound)
	ro.Handle("GET  /teapot", ro.handleTeapot)

	return nil
}

func (ro *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ro.mux.ServeHTTP(w, r)
}

func (ro *Router) Handle(pattern string, f http.HandlerFunc, mws ...Middleware) {
	ro.mux.Handle(pattern, Chain(f, append(ro.GlobalMws, mws...)...))
}
