package trash

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/library"
	"github.com/Southclaws/storyden/internal/ent"
	ent_listing "github.com/Southclaws/storyden/internal/ent/listing"
	ent_node "github.com/Southclaws/storyden/internal/ent/node"
	ent_post "github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/infrastructure/db/softdelete"
)

// RestoreThread also brings back the replies that went to the trash along with
// the thread, and returns them. Replies deleted earlier stay deleted.
func (r *Repository) RestoreThread(ctx context.Context, id xid.ID) ([]xid.ID, error) {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	defer func() { _ = tx.Rollback() }()

	thread, err := tx.Post.Query().Where(ent_post.ID(id), ent_post.DeletedAtNotNil()).Only(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	deleted, err := tx.Post.Query().
		Where(ent_post.RootPostID(id), ent_post.DeletedAtNotNil()).
		Select(ent_post.FieldID, ent_post.FieldDeletedAt).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	replies := []xid.ID{}
	for _, reply := range deleted {
		if reply.DeletedAt.Equal(*thread.DeletedAt) {
			replies = append(replies, reply.ID)
		}
	}

	err = tx.Post.Update().
		Where(ent_post.Or(ent_post.ID(id), ent_post.IDIn(replies...))).
		ClearDeletedAt().
		ClearDeletedBy().
		Exec(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := tx.Commit(); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return replies, nil
}

func (r *Repository) RestoreReply(ctx context.Context, id xid.ID) error {
	err := r.db.Post.UpdateOneID(id).ClearDeletedAt().ClearDeletedBy().Exec(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

func (r *Repository) RestoreListing(ctx context.Context, id xid.ID) error {
	err := r.db.Listing.Update().
		Where(ent_listing.ID(id)).
		ClearDeletedAt().
		ClearDeletedBy().
		Exec(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

// RestoreNode puts a page back where it was, including the children it had, as
// long as nobody has moved them elsewhere since. It returns the page's slug,
// which differs from the original one if that has been taken in the meantime.
func (r *Repository) RestoreNode(ctx context.Context, id xid.ID) (string, error) {
	ctx = softdelete.Include(ctx)

	tx, err := r.db.Tx(ctx)
	if err != nil {
		return "", fault.Wrap(err, fctx.With(ctx))
	}
	defer func() { _ = tx.Rollback() }()

	n, err := tx.Node.Query().Where(ent_node.ID(id), ent_node.DeletedAtNotNil()).Only(ctx)
	if err != nil {
		return "", fault.Wrap(err, fctx.With(ctx))
	}

	slug := library.OriginalSlug(n.ID, n.Slug)
	taken, err := tx.Node.Query().Where(ent_node.Slug(slug), ent_node.IDNEQ(n.ID)).Exist(ctx)
	if err != nil {
		return "", fault.Wrap(err, fctx.With(ctx))
	}
	if taken {
		slug = slug + "-" + n.ID.String()
	}

	ancestors, parentTrashed, err := ancestry(ctx, tx, n)
	if err != nil {
		return "", err
	}

	update := tx.Node.UpdateOneID(n.ID).
		ClearDeletedAt().
		ClearDeletedBy().
		ClearTrashState().
		ClearIndexedAt().
		SetSlug(slug)
	if parentTrashed {
		update.ClearParent()
	}
	if err := update.Exec(ctx); err != nil {
		return "", fault.Wrap(err, fctx.With(ctx))
	}

	if state := n.TrashState; state != nil && len(state.Children) > 0 {
		unmoved := ent_node.ParentNodeIDIsNil()
		if state.MovedTo != nil {
			unmoved = ent_node.Or(unmoved, ent_node.ParentNodeID(*state.MovedTo))
		}

		err := tx.Node.Update().
			Where(
				ent_node.IDIn(state.Children...),
				ent_node.IDNotIn(ancestors...),
				ent_node.DeletedAtIsNil(),
				unmoved,
			).
			SetParentID(n.ID).
			Exec(ctx)
		if err != nil {
			return "", fault.Wrap(err, fctx.With(ctx))
		}
	}

	if err := tx.Commit(); err != nil {
		return "", fault.Wrap(err, fctx.With(ctx))
	}

	return slug, nil
}

func ancestry(ctx context.Context, tx *ent.Tx, n *ent.Node) (ids []xid.ID, parentTrashed bool, err error) {
	seen := map[xid.ID]struct{}{n.ID: {}}

	for next := n.ParentNodeID; !next.IsNil(); {
		if _, ok := seen[next]; ok {
			break
		}
		seen[next] = struct{}{}

		parent, err := tx.Node.Get(ctx, next)
		if err != nil {
			return nil, false, fault.Wrap(err, fctx.With(ctx))
		}
		if parent.DeletedAt != nil {
			return ids, len(ids) == 0, nil
		}

		ids = append(ids, parent.ID)
		next = parent.ParentNodeID
	}

	return ids, false, nil
}

func (r *Repository) ExpiredNodes(ctx context.Context, now time.Time) ([]xid.ID, error) {
	ids, err := r.db.Node.Query().
		Where(ent_node.DeletedByNotNil(), ent_node.DeletedAtLTE(now.Add(-Retention))).
		IDs(softdelete.Include(ctx))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return ids, nil
}
