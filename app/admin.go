package app

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/nxrmqlly/district/app/httpx"
)

type moderator struct {
	ID   uuid.UUID
	Name string
}

type AdminPageData struct {
	Moderators []moderator
	Error      string
}

func (ro *Router) handleAdminView(w http.ResponseWriter, r *http.Request) {
	SessionFromContext(r.Context())

	mods, err := ro.queries.GetModerators(r.Context())
	if err != nil {
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error: can't fetch moderators")
		return
	}

	data := AdminPageData{}
	for _, m := range mods {
		data.Moderators = append(data.Moderators, moderator{
			ID:   m.ID,
			Name: *m.Username,
		})
	}

	ro.RenderPage(w, r, "admin", "admin", data)
}
