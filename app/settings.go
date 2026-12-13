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

	BioFormError        string
	EmailFormError      string
	DeactivateFormError string

	TimeToDelete string
}

func (ro *Router) loadSettingsPageData(r *http.Request) SettingsPageData {
	sess, _ := SessionFromContext(r.Context())
	data := SettingsPageData{}
	row, err := ro.queries.GetUser(r.Context(), sess.UserID)
	if err != nil {
		log.Printf("settings: load user: %v", err)
		return data
	}
	data.UserBio = row.Bio
	return data
}

func (ro *Router) handleSettingsView(w http.ResponseWriter, r *http.Request) {
	ro.RenderPage(w, r, "settings", "settings", ro.loadSettingsPageData(r))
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
		data := ro.loadSettingsPageData(r)
		data.EmailFormError = "invalid email"
		ro.RenderPage(w, r, "settings", "settings", data)
		return
	}

	if err := ro.auth.UpdateUserEmail(r.Context(), sess.UserID, email, password); err != nil {
		switch {
		case errors.Is(err, auth.ErrInvalidCredentials):
			data := ro.loadSettingsPageData(r)
			data.EmailFormError = "incorrect password"
			ro.RenderPage(w, r, "settings", "settings", data)
			return
		case errors.Is(err, auth.ErrEmailInUse):
			data := ro.loadSettingsPageData(r)
			data.EmailFormError = "email already in use"
			ro.RenderPage(w, r, "settings", "settings", data)
			return
		default:
			log.Printf("set user bio: %v", err)
			httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
			return
		}
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

func (ro *Router) handleSettingsDeactivate(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())

	if err := r.ParseForm(); err != nil {
		httpx.ErrorJSON(w, http.StatusBadRequest, "invalid form")
		return
	}

	password := r.FormValue("password")
	if password == "" {
		data := ro.loadSettingsPageData(r)
		data.DeactivateFormError = "password is required"
		ro.RenderPage(w, r, "settings", "settings", data)
		return
	}

	user, err := ro.queries.GetUser(r.Context(), sess.UserID)
	if err != nil {
		log.Printf("deactivate: get user: %v", err)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	ok, err := auth.VerifyPassword(password, *user.PasswdHash)
	if err != nil {
		log.Printf("deactivate: verify password: %v", err)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if !ok {
		data := ro.loadSettingsPageData(r)
		data.DeactivateFormError = "incorrect password"
		ro.RenderPage(w, r, "settings", "settings", data)
		return
	}

	tx, err := ro.pool.Begin(r.Context())
	if err != nil {
		log.Printf("deactivate: begin tx: %v", err)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}
	defer tx.Rollback(r.Context())

	qtx := ro.queries.WithTx(tx)
	rows, err := qtx.DeactivateUser(r.Context(), sess.UserID)
	if err != nil {
		log.Printf("deactivate: %v", err)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}
	if rows == 0 {
		// already deactivated/deleted; just revoke sessions and sign out
		if err := qtx.RevokeAllUserSessions(r.Context(), sess.UserID); err != nil {
			log.Printf("deactivate: revoke sessions: %v", err)
			httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
			return
		}
	} else {
		if err := qtx.RevokeAllUserSessions(r.Context(), sess.UserID); err != nil {
			log.Printf("deactivate: revoke sessions: %v", err)
			httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
			return
		}
	}

	if err := tx.Commit(r.Context()); err != nil {
		log.Printf("deactivate: commit: %v", err)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	ro.setSessionCookie(w, "")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
