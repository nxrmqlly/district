package app

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nxrmqlly/district/app/httpx"
	"github.com/nxrmqlly/district/auth"
	"github.com/nxrmqlly/district/store"
)

// returns a HTML fragment.
func (ro *Router) handleCommentCreate(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())
	postID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		log.Println(err)
		http.Error(w, "error parsing post id", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		httpx.ErrorJSON(w, http.StatusBadRequest, "invalid form")
		return
	}

	var parentID *int64

	rawPID := strings.TrimSpace(r.Form.Get("parent_id"))
	log.Printf("raw parent id: %q", rawPID)
	// parent id is nil = top lvl comment
	if rawPID != "" {
		pid, err := strconv.ParseInt(rawPID, 10, 64)
		if err != nil {
			log.Printf("parse parent id: %v", err)
			http.Error(w, "error parsing parent_id", http.StatusBadRequest)
			return
		}
		parentID = &pid
	} else {
		parentID = nil
	}

	body := strings.TrimSpace(r.FormValue("body"))
	if body == "" {
		http.Error(w, "body must not be empty", http.StatusBadRequest)
		return
	}

	tx, err := ro.pool.Begin(r.Context())
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(r.Context())
	qtx := ro.queries.WithTx(tx)

	_, err = qtx.LockPost(r.Context(), postID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("lock post: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// if it is a reply
	if parentID != nil {
		_, err := qtx.LockComment(r.Context(), store.LockCommentParams{
			ID:     *parentID,
			PostID: postID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				httpx.ErrorJSON(w, http.StatusBadRequest, "invalid parent comment")
				return
			}
			log.Printf("lock parent comment: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	c, err := qtx.CreateComment(r.Context(), store.CreateCommentParams{
		PostID:   postID,
		ParentID: parentID,
		AuthorID: sess.UserID,
		Body:     new(body),
	})

	if err != nil {
		log.Println(err)

		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			httpx.ErrorJSON(w, http.StatusBadRequest, "invalid parent comment")
			return
		}

		httpx.ErrorJSON(w, http.StatusInternalServerError, "could not create comment")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		log.Printf("commit comment: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		// render fragment if htmx wants to do its replacing
		ro.RenderFragment(w, r, "comment", &CommentTree{
			ID:             c.ID,
			PostID:         c.PostID,
			ParentID:       c.ParentID,
			Body:           *c.Body,
			AuthorUsername: sess.Username,
			AuthorID:       c.AuthorID,
			CreatedAt:      c.CreatedAt,
			DeletedAt:      c.DeletedAt,
			UserVote:       0,

			Session: sess,

			Children: nil, // a fresh comment will have no children anyways.
		})
		return
	}

	// if javascript is off or bot-user, redirect them
	http.Redirect(w, r, fmt.Sprintf("/p/%d#comment-%d", postID, c.ID), http.StatusSeeOther)
}

type CommentTree struct {
	ID             int64
	PostID         int64
	ParentID       *int64 // nil for root
	Body           string
	AuthorUsername string
	AuthorID       uuid.UUID
	CreatedAt      time.Time
	DeletedAt      *time.Time
	EditedAt       *time.Time
	Score          int64
	UserVote       int16

	Session *auth.AuthSession // convinience for ui

	Children []*CommentTree
}

func buildCommentTree(comments []store.GetCommentsByPostRow, sess *auth.AuthSession) []*CommentTree {
	byID := make(map[int64]*CommentTree, len(comments))
	for _, c := range comments {
		body := "[deleted]"
		if c.Body != nil {
			body = *c.Body
		}
		athr := "[deleted]"
		if c.AuthorUsername != nil {
			athr = *c.AuthorUsername
		}
		byID[c.ID] = &CommentTree{
			ID:             c.ID,
			PostID:         c.PostID,
			ParentID:       c.ParentID,
			Body:           body,
			AuthorUsername: athr,
			AuthorID:       c.AuthorID,
			CreatedAt:      c.CreatedAt,
			DeletedAt:      c.DeletedAt,
			EditedAt:       c.EditedAt,
			Score:          c.Score,
			UserVote:       c.UserVote,

			Session: sess,
		}
	}

	var roots []*CommentTree

	for _, c := range comments {
		tree := byID[c.ID]

		// root comment
		if c.ParentID == nil {
			roots = append(roots, tree)
			continue
		}

		parent, ok := byID[*c.ParentID]
		if !ok {
			// parent hard deleted or missing = put into root
			roots = append(roots, tree)
			continue
		}

		parent.Children = append(parent.Children, tree)
	}

	return roots
}

type CommentEditPageData struct {
	store.GetCommentRow
	Error string
}

func (ro *Router) handleCommentEditView(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		log.Println(err)
		http.NotFound(w, r)
		return
	}

	c, err := ro.queries.GetComment(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("%s", err.Error())
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if sess.UserID != c.AuthorID && !sess.UserRole.CanModerate() {
		httpx.ErrorJSON(w, http.StatusForbidden, "only the author can edit this comment.")
		return
	}

	ro.RenderPage(w, r, "comment_edit", "edit comment", CommentEditPageData{
		c,
		"",
	})
}

func (ro *Router) handleCommentEdit(w http.ResponseWriter, r *http.Request) {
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

	body := strings.TrimSpace(r.FormValue("body"))

	if body == "" {
		c, err := ro.queries.GetComment(r.Context(), id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				http.NotFound(w, r)
				return
			}
			log.Printf("%s", err.Error())
			httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
			return
		}

		if c.AuthorID != sess.UserID && !sess.UserRole.CanModerate() {
			http.NotFound(w, r)
			return
		}

		ro.RenderPage(w, r, "comment_edit", "edit comment", CommentEditPageData{
			GetCommentRow: c,
			Error:         "body is required",
		})
		return
	}

	ec, err := ro.queries.EditComment(r.Context(), store.EditCommentParams{
		CommentID: id,
		AuthorID:  sess.UserID,
		Body:      new(body),
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("edit comment: %v", err)
		http.Error(w, "could not edit comment", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/p/%d", ec.PostID), http.StatusSeeOther)
}

func (ro *Router) handleCommentDelete(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		log.Println(err)
		http.NotFound(w, r)
		return
	}

	comment, err := ro.queries.GetComment(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("get comment post id %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	tx, err := ro.pool.Begin(r.Context())
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(r.Context())

	qtx := ro.queries.WithTx(tx)
	_, err = qtx.LockPost(r.Context(), comment.PostID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("lp: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	row, err := qtx.LockComment(r.Context(), store.LockCommentParams{
		ID:     comment.ID,
		PostID: comment.PostID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("lc4d: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if row.AuthorID != sess.UserID && !sess.UserRole.CanModerate() {
		httpx.ErrorJSON(w, http.StatusForbidden, "forbidden")
		// http.NotFound(w, r)
		return
	}

	has, err := qtx.HasCommentReplies(r.Context(), &comment.ID)
	if err != nil {
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if has {
		_, err = qtx.SoftDeleteComment(r.Context(), store.SoftDeleteCommentParams{
			CommentID: comment.ID,
			AuthorID:  sess.UserID,
		})
	} else {
		_, err = qtx.HardDeleteComment(r.Context(), store.HardDeleteCommentParams{
			CommentID: comment.ID,
			AuthorID:  sess.UserID,
		})
	}

	if err != nil {
		log.Printf("delete comment: %v", err)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		log.Printf("commit delete comment tx: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/p/%d", comment.PostID), http.StatusSeeOther)
}

type VoteControlData struct {
	ItemID   int64
	Score    int64
	UserVote int16
}

func (ro *Router) handleCommentVote(w http.ResponseWriter, r *http.Request) {
	sess, _ := SessionFromContext(r.Context())

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		log.Println(err)
		http.NotFound(w, r)
		return
	}

	comment, err := ro.queries.GetComment(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("get comment post id: %v", err)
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
		log.Printf("cmt vote txn: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(r.Context())
	qtx := ro.queries.WithTx(tx)

	_, err = qtx.LockComment(r.Context(), store.LockCommentParams{
		ID:     comment.ID,
		PostID: comment.PostID,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		log.Printf("lock comment: %v", err)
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
		row, err := qtx.DeleteCommentVote(r.Context(), store.DeleteCommentVoteParams{
			CommentID: comment.ID,
			VoterID:   sess.UserID,
		})
		verr = err
		if verr == nil {
			delta = row.AppliedDelta
			vote = VoteControlData{
				ItemID: comment.ID,
				Score:  row.NewCommentScore,
			}
		}
	} else {
		row, err := qtx.UpsertCommentVote(r.Context(), store.UpsertCommentVoteParams{
			CommentID: comment.ID,
			VoterID:   sess.UserID,
			Value:     value,
		})
		verr = err
		if verr == nil {
			delta = row.AppliedDelta
			vote = VoteControlData{
				ItemID:   comment.ID,
				Score:    row.NewCommentScore,
				UserVote: value,
			}
		}
	}

	if verr != nil {
		log.Printf("err: update comment vote: %v", verr)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if delta != 0 {
		if _, err := qtx.CreateKarmaEvent(r.Context(), store.CreateKarmaEventParams{
			UserID: comment.AuthorID,
			Delta:  delta,
		}); err != nil {
			log.Printf("err: create karma event: %v", err)
			httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
			return
		}
	}

	if err := tx.Commit(r.Context()); err != nil {
		log.Printf("err: update comment vote: %v", err)
		httpx.ErrorJSON(w, http.StatusInternalServerError, "internal server error")
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		// render fragment if htmx wants to do its replacing
		ro.RenderFragment(w, r, "vote_control", vote)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/p/%d#comment-%d", comment.PostID, comment.ID), http.StatusSeeOther)
}
