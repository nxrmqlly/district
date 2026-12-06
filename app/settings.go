package app

import (
	"log"
	"net/http"

	"github.com/nxrmqlly/district/app/httpx"
)

type SettingsPageData struct {
	UserEmail string
	UserBio   *string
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
func (ro *Router) handleSettingsEmail(w http.ResponseWriter, r *http.Request) {
	httpx.ErrorJSON(w, http.StatusNotImplemented, "not implemented")
}
