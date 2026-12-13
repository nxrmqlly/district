package app

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/nxrmqlly/district/auth"
	"github.com/nxrmqlly/district/config"
)

//go:embed templates
var templatesFS embed.FS

type PageContext struct {
	Page    string
	Title   string
	Session *auth.AuthSession
	Themes  []config.Theme
	Site    config.Site
	Data    any
}

// for the custom {{ render .Name .Data }} directive
func renderFunc(root *template.Template) func(string, any) (template.HTML, error) {
	return func(name string, data any) (template.HTML, error) {
		var buf bytes.Buffer
		tmpl := root.Lookup(name)

		if tmpl == nil {
			return "", fmt.Errorf("template %q not found", name)
		}
		if err := tmpl.Execute(&buf, data); err != nil {
			return "", err
		}
		return template.HTML(buf.String()), nil
	}
}

func timeagoFunc(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return t.Format("2 Jan 2006")
	}
}

func addFunc(a, b int) int {
	return a + b
}

func canmodFunc(sess *auth.AuthSession) bool {
	return sess != nil && sess.UserRole.CanModerate()
}

func parseTemplates() (*template.Template, error) {
	root := template.New("")

	root.Funcs(template.FuncMap{
		"render":  renderFunc(root),
		"timeago": timeagoFunc,
		"lower":   strings.ToLower,
		"upper":   strings.ToUpper,
		"add":     addFunc,
		"canmod":  canmodFunc,
	})

	if err := fs.WalkDir(templatesFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() || !strings.HasSuffix(path, ".html") {
			return nil
		}

		_, err = root.ParseFS(templatesFS, path)
		return err

	}); err != nil {
		return nil, err
	}

	return root, nil
}

type ErrorPageData struct {
	Status     int
	StatusText string
	Message    string
}

func (ro *Router) RenderPage(w http.ResponseWriter, r *http.Request, page, title string, data any) {
	sess, _ := SessionFromContext(r.Context())
	if err := ro.templates.ExecuteTemplate(w, "layout", PageContext{
		Page:    page,
		Title:   title,
		Themes:  config.Get().Themes.All(),
		Site:    config.Get().Site,
		Session: sess,
		Data:    data,
	}); err != nil {
		ro.RenderError(w, r, http.StatusInternalServerError, "internal server error")
		return
	}
}

func (ro *Router) RenderError(w http.ResponseWriter, r *http.Request, status int, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if r.Header.Get("HX-Request") == "true" {
		_ = ro.templates.ExecuteTemplate(w, "error_fragment", ErrorPageData{Status: status, Message: msg})
		return
	}

	ro.RenderPage(w, r, "error", http.StatusText(status), ErrorPageData{
		Status: status, StatusText: http.StatusText(status), Message: msg,
	})
}

func (ro *Router) RenderFragment(w http.ResponseWriter, r *http.Request, component string, data any) {
	if err := ro.templates.ExecuteTemplate(w, component, data); err != nil {
		ro.RenderError(w, r, http.StatusInternalServerError, "internal server error")
		return
	}
}
