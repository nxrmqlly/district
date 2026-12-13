package app

import (
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/nxrmqlly/district/auth"
)

type moderator struct {
	ID   uuid.UUID
	Name string
	Role auth.Role
}

type AdminPageData struct {
	Moderators []moderator
	Error      string
}

func (ro *Router) loadAdminPageData(r *http.Request) (AdminPageData, error) {
	mods, err := ro.queries.GetModerators(r.Context())
	if err != nil {
		return AdminPageData{}, err
	}

	data := AdminPageData{}
	for _, m := range mods {
		data.Moderators = append(data.Moderators, moderator{
			ID:   m.ID,
			Name: *m.Username,
			Role: auth.Role(m.Role),
		})
	}
	return data, nil
}

func (ro *Router) handleAdminView(w http.ResponseWriter, r *http.Request) {
	data, err := ro.loadAdminPageData(r)
	if err != nil {
		ro.RenderError(w, r, http.StatusInternalServerError, "internal server error: can't fetch moderators")
		return
	}
	ro.RenderPage(w, r, "admin", "admin", data)
}

func (ro *Router) handleAdminPromote(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		ro.RenderError(w, r, http.StatusBadRequest, "bad request")
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	if username == "" {
		data, err := ro.loadAdminPageData(r)
		if err != nil {
			ro.RenderError(w, r, http.StatusInternalServerError, "internal server error")
			return
		}
		data.Error = "username is required"
		ro.RenderPage(w, r, "admin", "admin", data)
		return
	}

	rows, err := ro.queries.PromoteUserByUsername(r.Context(), username)
	if err != nil {
		log.Printf("promote moderator: %v", err)
		ro.RenderError(w, r, http.StatusInternalServerError, "internal server error")
		return
	}

	if rows == 0 {
		data, err := ro.loadAdminPageData(r)
		if err != nil {
			ro.RenderError(w, r, http.StatusInternalServerError, "internal server error: can't fetch moderators")
			return
		}
		data.Error = "user not found or cannot be promoted"
		ro.RenderPage(w, r, "admin", "admin", data)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (ro *Router) handleAdminDemote(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		ro.RenderError(w, r, http.StatusBadRequest, "bad request")
		return
	}

	modID, err := uuid.Parse(r.FormValue("modid"))
	if err != nil {
		ro.RenderError(w, r, http.StatusBadRequest, "invalid moderator ID")
		return
	}

	rows, err := ro.queries.DemoteUser(r.Context(), modID)
	if err != nil {
		log.Printf("demote moderator: %v", err)
		ro.RenderError(w, r, http.StatusInternalServerError, "internal server error")
		return
	}

	if rows == 0 {
		data, err := ro.loadAdminPageData(r)
		if err != nil {
			ro.RenderError(w, r, http.StatusInternalServerError, "internal server error: can't fetch moderators")
			return
		}
		data.Error = "user not found or cannot be promoted"
		ro.RenderPage(w, r, "admin", "admin", data)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}
