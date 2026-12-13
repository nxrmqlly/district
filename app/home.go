package app

import (
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/nxrmqlly/district/config"
	"github.com/nxrmqlly/district/store"
)

type HomePageData struct {
	Error string
	Posts []store.GetFrontPageRow
	Sort  string
}

func (ro *Router) handleHome(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())
	sort := r.URL.Query().Get("sort")
	switch sort {
	case "top", "new":
	default:
		sort = "top"
	}

	var uid *uuid.UUID
	if sess == nil {
		uid = nil
	} else {
		uid = &sess.UserID
	}

	feed := config.Get().Feed
	posts, err := ro.queries.GetFrontPage(r.Context(), store.GetFrontPageParams{
		Sort:     sort,
		PageSize: 30,

		TopWindow:      feed.TopWindow,
		TopScoreFactor: feed.TopScoreFactor,
		TopOffset:      feed.TopOffset,
		TopGravity:     feed.TopGravity,

		VoterID: uid,
	})

	if err != nil {
		log.Printf("home: err fetching posts: %v", err)
		ro.RenderPage(w, r, "home", "", HomePageData{
			Error: "error fetching posts",
			Sort:  sort,
		})
		return
	}
	ro.RenderPage(w, r, "home", "", HomePageData{
		Posts: posts,
		Sort:  sort,
	})
}

func (ro *Router) NotFound(w http.ResponseWriter, r *http.Request) {
	ro.RenderError(w, r, http.StatusNotFound, "the page you're looking for doesn't exist.")
}

func (ro *Router) handleTeapot(w http.ResponseWriter, r *http.Request) {
	ro.RenderError(w, r, http.StatusTeapot, "coffee is better anyways.")
}
