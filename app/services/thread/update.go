package thread

import (
	"context"
	"maps"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"
	"github.com/samber/lo"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/post"
	"github.com/Southclaws/storyden/app/resources/post/category"
	"github.com/Southclaws/storyden/app/resources/post/thread"
	"github.com/Southclaws/storyden/app/resources/post/thread_writer"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/resources/tag/tag_ref"
	"github.com/Southclaws/storyden/app/resources/visibility"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/services/moderation/checker"
	"github.com/Southclaws/storyden/lib/plugin/rpc"
)

func (s *service) Update(ctx context.Context, threadID post.ID, partial Partial) (*thread.Thread, error) {
	aid, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	thr, err := s.threadQuerier.Get(ctx, threadID, pagination.Parameters{}, opt.NewEmpty[account.AccountID]())
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	decision, err := s.access.Resolve(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if err := decision.RequireVisibleThread(ctx, thr); err != nil {
		return nil, err
	}

	if err := session.Authorise(ctx, func() error {
		if thr.Author.ID != aid {
			if isPinOnlyMutation(partial) && session.Authorise(ctx, nil, rbac.PermissionPinPosts) == nil {
				return nil
			}

			return fault.Wrap(rbac.ErrPermissions,
				fctx.With(ctx),
				fmsg.WithDesc("not author", "You are not the author of the thread and do not have the Manage Posts permission."))
		}
		return nil
	}, rbac.PermissionManagePosts); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := authoriseMutation(ctx, partial); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	isManager := session.Authorise(ctx, nil, rbac.PermissionManagePosts) == nil

	if err := authoriseVisibilityChange(ctx, thr.Visibility, partial, isManager); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := s.authoriseCategoryForUpdate(ctx, thr, partial); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := s.authoriseCategoryAccess(ctx, partial.Category); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if c, ok := partial.Content.Get(); ok {
		prev := thr.Content
		stable, err := datagraph.NewRichTextWithChangedBlocks(prev, c)
		if err != nil {
			s.logger.Warn("block ID assignment failed", "error", err.Error())
		} else {
			partial.Content = opt.New(stable.Content)
		}
	}

	if v, ok := partial.Meta.Get(); ok {
		merged := make(map[string]any, len(thr.Meta)+len(v))
		maps.Copy(merged, thr.Meta)
		maps.Copy(merged, v)
		partial.Meta = opt.New(merged)
	}

	partial, err = s.resolveExplicitAssets(ctx, partial)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	oldVisibility := thr.Visibility
	opts := partial.Opts()
	opts = s.appendDerivedAssetOpts(ctx, opts, partial)

	targetVisibility := partial.Visibility.Or(oldVisibility)
	publishing := targetVisibility == visibility.VisibilityPublished && oldVisibility != visibility.VisibilityPublished
	moderatorDecision := isManager && partial.Visibility.Ok() && (oldVisibility == visibility.VisibilityReview || thr.Author.ID != aid)
	contentChanged := partial.Content.Ok() || partial.Title.Ok()

	if targetVisibility != visibility.VisibilityDraft && !moderatorDecision && (contentChanged || publishing) {
		title := partial.Title.Or(thr.Title)
		content := partial.Content.Or(thr.Content)

		result, err := s.cpm.CheckContent(ctx, xid.ID(threadID), datagraph.KindThread, title, content)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		if result.Action == checker.ActionReport {
			opts = append(opts, thread_writer.WithVisibility(visibility.VisibilityReview))
		}
	}

	if tags, ok := partial.Tags.Get(); ok {
		currentTagNames := thr.Tags.Names()

		toCreate, toRemove := lo.Difference(tags, currentTagNames)

		newTags, err := s.tagWriter.Add(ctx, toCreate...)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		addIDs := dt.Map(newTags, func(t *tag_ref.Tag) tag_ref.ID { return t.ID })
		removeIDs := dt.Reduce(thr.Tags, func(acc []tag_ref.ID, prev *tag_ref.Tag) []tag_ref.ID {
			if lo.Contains(toRemove, prev.Name) {
				acc = append(acc, prev.ID)
			}
			return acc
		}, []tag_ref.ID{})

		opts = append(opts, thread_writer.WithTagsAdd(addIDs...))
		opts = append(opts, thread_writer.WithTagsRemove(removeIDs...))
	}

	if c, ok := partial.Content.Get(); ok && !partial.URL.Ok() {
		partial.URL = firstCardURL(c)
		if !partial.URL.Ok() && isStaleCardLink(thr, c) {
			opts = append(opts, thread_writer.WithoutLink())
		}
	}

	if u, ok := partial.URL.Get(); ok {
		ln, err := s.fetcher.Fetch(ctx, u)
		if err == nil {
			opts = append(opts, thread_writer.WithLink(xid.ID(ln.ID)))
		}
	}

	thr, err = s.threadWriter.Update(ctx, threadID, opts...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := s.cache.Invalidate(ctx, xid.ID(threadID)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	// Always emit a general update event
	s.bus.Publish(ctx, &rpc.EventThreadUpdated{
		ID: thr.ID,
	})

	// Emit visibility-specific events when visibility changes
	if oldVisibility != thr.Visibility {
		if thr.Visibility == visibility.VisibilityPublished {
			s.bus.Publish(ctx, &rpc.EventThreadPublished{
				ID: thr.ID,
			})
		} else {
			s.bus.Publish(ctx, &rpc.EventThreadUnpublished{
				ID: thr.ID,
			})
		}
	}

	return thr, nil
}

func authoriseVisibilityChange(ctx context.Context, current visibility.Visibility, partial Partial, isManager bool) error {
	v, ok := partial.Visibility.Get()
	if !ok || isManager || v == current {
		return nil
	}

	if current == visibility.VisibilityReview {
		return fault.Wrap(rbac.ErrPermissions,
			fctx.With(ctx),
			fmsg.WithDesc("visibility change denied", "This thread is awaiting review. Only users with Manage Posts permission can change its visibility."))
	}

	if v != visibility.VisibilityDraft && v != visibility.VisibilityPublished {
		return fault.Wrap(rbac.ErrPermissions,
			fctx.With(ctx),
			fmsg.WithDesc("visibility change denied", "Only users with Manage Posts permission can set this visibility."))
	}

	return nil
}

// authoriseCategoryForUpdate enforces the same category rule as thread
// creation (see authoriseCategoryForCreate) so that a non-privileged user
// cannot bypass the "category required" rule by removing the category from
// an already-created thread during an update.
func (s *service) authoriseCategoryForUpdate(ctx context.Context, thr *thread.Thread, partial Partial) error {
	if err := session.Authorise(ctx, nil, rbac.PermissionPostInAnyCategory); err == nil {
		return nil
	}

	catID, ok := partial.Category.Get()
	if !ok {
		catID = thr.GetCategory()
	}

	if catID == xid.NilID() {
		return fault.New(
			"a category is required",
			fctx.With(ctx),
			ftag.With(ftag.InvalidArgument),
			fmsg.WithDesc("category required", "You must select a category before creating a thread."),
		)
	}

	allowed, err := s.categoryRepo.AllowsMemberThreads(ctx, category.CategoryID(catID))
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	if !allowed {
		return fault.New(
			"category does not allow member threads",
			fctx.With(ctx),
			ftag.With(ftag.InvalidArgument),
			fmsg.WithDesc("category not postable", "Threads cannot be created in this top-level category. Please select a more specific subcategory."),
		)
	}

	return nil
}
