package app

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nxrmqlly/district/app/httpx"
)

type UserPageData struct {
	UserID    uuid.UUID
	Username  string
	Karma     int
	CreatedAt time.Time
	Bio       *string
}

func (ro *Router) handleUserView(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	user, err := ro.queries.GetUserByUsername(r.Context(), username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("err getting user: %v", err)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}
	ro.RenderPage(w, r, "user", fmt.Sprintf("user: %s", username), UserPageData{
		UserID:   user.ID,
		Username: *user.Username,
		Karma:    int(user.Karma),
		CreatedAt: user.CreatedAt,
		Bio:      user.Bio,
	})
}
