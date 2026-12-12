package app

import (
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nxrmqlly/district/app/httpx"
	"github.com/nxrmqlly/district/config"
	"github.com/nxrmqlly/district/store"
)

type SubmitPageData struct {
	Title string
	Body  string
	Error string
}

func (ro *Router) handleSubmitView(w http.ResponseWriter, r *http.Request) {
	ro.RenderPage(w, r, "submit", "new post", SubmitPageData{})
}

func (ro *Router) handleSubmitCreate(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())
	if err := r.ParseForm(); err != nil {
		httpx.ErrorJSON(w, http.StatusBadRequest, "invalid form")
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	body := strings.TrimSpace(r.FormValue("body"))

	if title == "" || body == "" {
		ro.RenderPage(w, r, "submit", "new post", SubmitPageData{
			Title: title,
			Body:  body,
			Error: "title and body are required",
		})
		return
	}

	post, err := ro.queries.NewPost(r.Context(), store.NewPostParams{
		AuthorID: sess.UserID,
		Title:    new(title),
		Body:     new(body),
		EmbedUrl: new(""),
	})

	if err != nil {
		httpx.ErrorJSON(w, http.StatusInternalServerError, "could not create post")
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/p/%d", post.ID), http.StatusSeeOther)
}

type PostPageData struct {
	store.GetPostRow
	BodyHTML template.HTML

	Comments []*CommentTree
}

func (ro *Router) handlePostView(w http.ResponseWriter, r *http.Request) {
	sess, ok := SessionFromContext(r.Context())
	if !ok {
		sess = nil
	}

	var sessUID *uuid.UUID
	if sess != nil {
		sessUID = &sess.UserID
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		log.Println(err)
		http.NotFound(w, r)
		return
	}

	post, err := ro.queries.GetPost(r.Context(), store.GetPostParams{
		PostID:  id,
		VoterID: sessUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	comments, err := ro.queries.GetCommentsByPost(r.Context(), store.GetCommentsByPostParams{
		PostID:  post.ID,
		VoterID: sessUID,
	})
	if err != nil {
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	ct := buildCommentTree(comments, sess)

	title := "[deleted]"
	if post.Title != nil {
		title = *post.Title
	}

	body := ""
	if post.Body != nil {
		body = *post.Body
	}

	if config.Get().Rendering.EnableMarkdown {
		rendered, err := RenderMarkdownSan(body)
		if err != nil {
			log.Printf("view post %d: markdown render failed, falling back to plaintext: %v", post.ID, err)
			rendered = San(body)
		}
		body = rendered
	} else {
		body = San(body)
	}

	ro.RenderPage(w, r, "post", title, PostPageData{
		GetPostRow: post,
		Comments:   ct,
		BodyHTML:   template.HTML(body),
	})
}

type PostEditPageData struct {
	store.GetPostRow
	Error string
}

func (ro *Router) handlePostEditView(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		log.Println(err)
		http.NotFound(w, r)
		return
	}

	row, err := ro.queries.GetPost(r.Context(), store.GetPostParams{
		PostID:  id,
		VoterID: &sess.UserID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("get post: %s", err.Error())
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if sess.UserID != row.AuthorID && !sess.UserRole.CanModerate() {
		httpx.ErrorJSON(w, http.StatusForbidden, "only the author can edit this post.")
		return
	}

	ro.RenderPage(w, r, "edit", "edit post", PostEditPageData{
		row,
		"",
	})
}

func (ro *Router) handlePostEdit(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		log.Println(err)
		http.NotFound(w, r)
		return
	}

	if err := r.ParseForm(); err != nil {
		httpx.ErrorJSON(w, http.StatusBadRequest, "invalid form")
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	body := strings.TrimSpace(r.FormValue("body"))

	if title == "" || body == "" {
		row, err := ro.queries.GetPost(r.Context(), store.GetPostParams{PostID: id})
		if err != nil {
			log.Printf("get post for edit: %v", err)
			if errors.Is(err, pgx.ErrNoRows) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		// not matching user id to author
		log.Printf("handlepostedit: %v", sess.UserRole.CanModerate())
		if row.AuthorID != sess.UserID && !sess.UserRole.CanModerate() {
			http.NotFound(w, r)
			return
		}
		ro.RenderPage(w, r, "edit", "edit post", PostEditPageData{
			GetPostRow: row,
			Error:      "title and body are required",
		})
		return
	}

	post, err := ro.queries.EditPost(r.Context(), store.EditPostParams{
		PostID:   id,
		AuthorID: sess.UserID,
		Title:    new(title),
		Body:     new(body),
		EmbedUrl: new(""),
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("edit post: %v", err)
		http.Error(w, "could not edit post", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/p/%d", post.ID), http.StatusSeeOther)
}

func (ro *Router) handlePostDelete(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		log.Println(err)
		http.NotFound(w, r)
		return
	}

	tx, err := ro.pool.Begin(r.Context())
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(r.Context())

	qtx := ro.queries.WithTx(tx)

	post, err := qtx.LockPost(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	// not matching user id to author
	if post.AuthorID != sess.UserID && !sess.UserRole.CanModerate() {
		http.NotFound(w, r)
		return
	}

	has, err := qtx.HasPostComments(r.Context(), post.ID)
	if err != nil {
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if has {
		_, err = qtx.SoftDeletePost(r.Context(), store.SoftDeletePostParams{
			PostID:   post.ID,
			AuthorID: sess.UserID,
		})
	} else {
		_, err = qtx.HardDeletePost(r.Context(), store.HardDeletePostParams{
			PostID:   post.ID,
			AuthorID: sess.UserID,
		})
	}

	if err != nil {
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if has {
		http.Redirect(w, r, fmt.Sprintf("/p/%d", post.ID), http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (ro *Router) handlePostVote(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		log.Println(err)
		http.NotFound(w, r)
		return
	}

	post, err := ro.queries.GetPost(r.Context(), store.GetPostParams{PostID: id})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("get post: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := r.ParseForm(); err != nil {
		httpx.ErrorJSON(w, http.StatusBadRequest, "bad request")
		return
	}

	action := r.FormValue("action")
	tx, err := ro.pool.Begin(r.Context())
	if err != nil {
		log.Printf("post vote txn: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(r.Context())
	qtx := ro.queries.WithTx(tx)

	_, err = qtx.LockPost(r.Context(), post.ID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("lock post: %v", err)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	var (
		value int16
		delta int16
		verr  error
		vote  VoteControlData
	)

	switch action {
	case "up":
		value = 1
	case "down":
		value = -1
	case "remove":
		value = 0
	default:
		httpx.ErrorJSON(w, http.StatusBadRequest, "invalid vote action")
		return
	}

	if value == 0 {
		row, err := qtx.DeletePostVote(r.Context(), store.DeletePostVoteParams{
			PostID:  post.ID,
			VoterID: sess.UserID,
		})
		verr = err
		if verr == nil {
			delta = row.AppliedDelta
			vote = VoteControlData{
				ItemID: post.ID,
				Score:  row.NewPostScore,
			}
		}
	} else {
		row, err := qtx.UpsertPostVote(r.Context(), store.UpsertPostVoteParams{
			PostID:  post.ID,
			VoterID: sess.UserID,
			Value:   value,
		})
		verr = err
		if verr == nil {
			delta = row.AppliedDelta
			vote = VoteControlData{
				ItemID:   post.ID,
				Score:    row.NewPostScore,
				UserVote: value,
			}
		}
	}

	if verr != nil {
		log.Printf("err: update post vote: %v", verr)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if delta != 0 {
		if _, err := qtx.CreateKarmaEvent(r.Context(), store.CreateKarmaEventParams{
			UserID: post.AuthorID,
			Delta:  delta,
		}); err != nil {
			log.Printf("err: create karma event: %v", err)
			httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
			return
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		log.Printf("err: update post vote: %v", err)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		// render fragment if htmx wants to do its replacing
		ro.RenderFragment(w, r, "vote_control", vote)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/p/%d", post.ID), http.StatusSeeOther)
}
