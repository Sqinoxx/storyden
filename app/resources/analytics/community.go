package analytics

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/ent/session"
)

type Answer struct {
	AuthorID xid.ID
	At       time.Time
}

type Thread struct {
	ID         xid.ID
	AuthorID   xid.ID
	CategoryID string
	CreatedAt  time.Time
	Tags       []string
	// Answers are in the order they were written.
	Answers []Answer
}

// Threads lists every thread with who answered it and when.
func (r *Repository) Threads(ctx context.Context) ([]Thread, error) {
	var roots []struct {
		ID           xid.ID    `json:"id"`
		CreatedAt    time.Time `json:"created_at"`
		AccountPosts xid.ID    `json:"account_posts"`
		CategoryID   *xid.ID   `json:"category_id"`
	}
	err := r.db.Post.Query().
		Where(post.RootPostIDIsNil(), post.DeletedAtIsNil(), post.VisibilityNEQ(post.VisibilityDraft)).
		Order(post.ByID()).
		Select(post.FieldID, post.FieldCreatedAt, post.FieldAccountPosts, post.FieldCategoryID).
		Scan(ctx, &roots)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	var replies []struct {
		CreatedAt    time.Time `json:"created_at"`
		AccountPosts xid.ID    `json:"account_posts"`
		RootPostID   xid.ID    `json:"root_post_id"`
	}
	err = r.db.Post.Query().
		Where(post.RootPostIDNotNil(), post.DeletedAtIsNil()).
		Order(post.ByCreatedAt()).
		Select(post.FieldCreatedAt, post.FieldAccountPosts, post.FieldRootPostID).
		Scan(ctx, &replies)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	tags, err := r.db.Tag.Query().
		WithPosts(func(q *ent.PostQuery) { q.Select(post.FieldID) }).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]Thread, len(roots))
	index := make(map[xid.ID]*Thread, len(roots))
	for i, v := range roots {
		out[i] = Thread{ID: v.ID, AuthorID: v.AccountPosts, CategoryID: idString(v.CategoryID), CreatedAt: v.CreatedAt}
		index[v.ID] = &out[i]
	}
	for _, v := range replies {
		if t := index[v.RootPostID]; t != nil {
			t.Answers = append(t.Answers, Answer{AuthorID: v.AccountPosts, At: v.CreatedAt})
		}
	}
	for _, tag := range tags {
		for _, p := range tag.Edges.Posts {
			if t := index[p.ID]; t != nil {
				t.Tags = append(t.Tags, tag.Name)
			}
		}
	}
	return out, nil
}

// LastLogins is when each member last signed in, as far as that is still known.
func (r *Repository) LastLogins(ctx context.Context) (map[xid.ID]time.Time, error) {
	var rows []sourceRow
	err := r.db.Session.Query().
		Select(session.FieldCreatedAt, session.FieldAccountID).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := map[xid.ID]time.Time{}
	for _, row := range rows {
		id := deref(row.AccountID)
		if row.CreatedAt.After(out[id]) {
			out[id] = row.CreatedAt
		}
	}
	return out, nil
}
