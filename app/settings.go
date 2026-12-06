package app

import (
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"

	"github.com/nxrmqlly/district/app/httpx"
	"github.com/nxrmqlly/district/auth"
	"github.com/nxrmqlly/district/store"
)

type SettingsPageData struct {
	UserBio string

	BioFormError   string
	EmailFormError string
}

func (ro *Router) handleSettingsView(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())
	row, err := ro.queries.GetUser(r.Context(), sess.UserID)
	if err != nil {
		log.Printf("%v", err)
		// guaranteed to find user in db
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}
	ro.RenderPage(w, r, "settings", "settings", SettingsPageData{
		UserBio: row.Bio,
	})
}
func (ro *Router) handleSettingsBio(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())

	if err := r.ParseForm(); err != nil {
		httpx.ErrorJSON(w, http.StatusBadRequest, "malformed form data")
		return
	}

	bio := strings.TrimSpace(r.FormValue("bio"))
	if len([]rune(bio)) > 312 {
		ro.RenderPage(w, r, "settings", "settings", SettingsPageData{
			UserBio:      bio,
			BioFormError: "bio too long, maximum 312 characters.",
		})
		return
	}
	if err := ro.queries.SetUserBio(r.Context(), store.SetUserBioParams{
		Bio: bio,
		ID:  sess.UserID,
	}); err != nil {
		log.Printf("set user bio: %v", err)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

func (ro *Router) handleSettingsEmail(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())
	if err := r.ParseForm(); err != nil {
		httpx.ErrorJSON(w, http.StatusBadRequest, "invalid form")
		return
	}
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	verrs := ""

	if len(email) > 254 {
		verrs += "invalid email\n"
	}

	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		verrs += "invalid email\n"
	}

	if password == "" {
		verrs += "password is required\n"
	}

	if verrs != "" {
		ro.RenderPage(w, r, "settings", "settings", SettingsPageData{
			EmailFormError: "invalid email",
		})
		return
	}

	if err := ro.auth.UpdateUserEmail(r.Context(), sess.UserID, email, password); err != nil {
		switch {
		case errors.Is(err, auth.ErrInvalidCredentials):
			ro.RenderPage(w, r, "settings", "settings", SettingsPageData{
				EmailFormError: "incorrect password",
			})
			return
		case errors.Is(err, auth.ErrEmailInUse):
			ro.RenderPage(w, r, "settings", "settings", SettingsPageData{
				EmailFormError: "email already in use",
			})
			return
		default:
			log.Printf("set user bio: %v", err)
			httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
			return
		}
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}
