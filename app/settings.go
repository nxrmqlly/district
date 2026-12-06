package app

import (
	"log"
	"net/http"
	"strings"

	"github.com/nxrmqlly/district/app/httpx"
	"github.com/nxrmqlly/district/store"
)

type SettingsPageData struct {
	UserEmail string
	UserBio   string

	BioFormError string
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
		UserEmail: *row.Email,
		UserBio:   row.Bio,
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
		ro.RenderPage(w, r, "login", "login", SettingsPageData{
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
	httpx.ErrorJSON(w, http.StatusNotImplemented, "not implemented")
}
