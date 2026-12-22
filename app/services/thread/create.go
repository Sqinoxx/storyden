package thread

import (
	"context"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/datagraph"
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

func (s *service) Create(ctx context.Context,
	title string,
	authorID account.AccountID,
	meta map[string]any,
	partial Partial,
) (*thread.Thread, error) {
	if err := authoriseMutation(ctx, partial); err != nil {
		return nil, err
	}

	if err := s.authoriseCategoryForCreate(ctx, partial); err != nil {
		return nil, err
	}

	if err := s.authoriseCategoryAccess(ctx, partial.Category); err != nil {
		return nil, err
	}

	if content, ok := partial.Content.Get(); ok {
		stable, err := datagraph.NewRichTextWithNewBlocks(content)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		partial.Content = opt.New(stable.Content)
	}

	partial, err := s.resolveExplicitAssets(ctx, partial)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	opts := partial.Opts()
	opts = append(opts,
		thread_writer.WithMeta(meta),
	)
	opts = s.appendDerivedAssetOpts(ctx, opts, partial)

	// Small hack: default to zero-value of content, which is actually not zero
	// it's <body></body>. Why? who knows... oh, me, yes I should know. I don't.
	if !partial.Content.Ok() {
		c, _ := datagraph.NewRichText("")
		opts = append(opts, thread_writer.WithContent(c))
	}

	if c, ok := partial.Content.Get(); ok && !partial.URL.Ok() {
		partial.URL = firstCardURL(c)
	}

	if u, ok := partial.URL.Get(); ok {
		ln, err := s.fetcher.Fetch(ctx, u)
		if err == nil {
			opts = append(opts, thread_writer.WithLink(xid.ID(ln.ID)))
		}
	}

	if tags, ok := partial.Tags.Get(); ok {
		newTags, err := s.tagWriter.Add(ctx, tags...)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		tagIDs := dt.Map(newTags, func(t *tag_ref.Tag) tag_ref.ID { return t.ID })

		opts = append(opts, thread_writer.WithTagsAdd(tagIDs...))
	}

	thr, err := s.threadWriter.Create(ctx,
		title,
		authorID,
		opts...,
	)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), fmsg.With("failed to create thread"))
	}

	if thr.Visibility != visibility.VisibilityDraft {
		result, err := s.cpm.CheckContent(ctx, xid.ID(thr.ID), datagraph.KindThread, title, thr.Content)
		if err != nil {
			if derr := s.threadWriter.Delete(ctx, thr.ID, opt.NewEmpty[account.AccountID]()); derr != nil {
				return nil, fault.Wrap(derr, fctx.With(ctx))
			}
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		if result.Action == checker.ActionReport {
			thr, err = s.threadWriter.Update(ctx, thr.ID, thread_writer.WithVisibility(visibility.VisibilityReview))
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
		}
	}

	if err := s.cache.Invalidate(ctx, xid.ID(thr.ID)); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if thr.Visibility == visibility.VisibilityPublished {
		s.bus.Publish(ctx, &rpc.EventThreadPublished{
			ID: thr.ID,
		})
	}

	// TODO: Do this using event consumer.
	s.mentioner.Send(ctx, authorID, *datagraph.NewRef(thr), thr.Content.References()...)

	return thr, nil
}

func authoriseMutation(ctx context.Context, partial Partial) error {
	if partial.Pinned.Ok() {
		err := session.Authorise(ctx, nil, rbac.PermissionPinPosts)
		if err != nil {
			return fault.Wrap(err,
				fctx.With(ctx),
				fmsg.WithDesc("pinned state", "You do not have permission to create a pinned thread."),
			)
		}
	}

	return nil
}

// isPinOnlyMutation reports whether the only field being changed is the
// pinned state, so that PermissionPinPosts alone can authorise it without
// also granting the broader PermissionManagePosts requirement.
func isPinOnlyMutation(partial Partial) bool {
	return partial.Pinned.Ok() &&
		!partial.Title.Ok() &&
		!partial.Content.Ok() &&
		!partial.Category.Ok() &&
		!partial.Tags.Ok() &&
		!partial.Visibility.Ok() &&
		!partial.URL.Ok() &&
		!partial.Meta.Ok() &&
		!partial.Assets.Ok()
}

// authoriseCategoryForCreate enforces the category rule for normal users:
//   - Users with PostInAnyCategory permission may post in any category
//     (including parent categories) or without a category.
//   - All other authenticated users MUST supply a category, and that category
//     must be a leaf or sit at least category.MemberPostableDepth levels deep.
func (s *service) authoriseCategoryForCreate(ctx context.Context, partial Partial) error {
	if err := session.Authorise(ctx, nil, rbac.PermissionPostInAnyCategory); err == nil {
		return nil
	}

	// Normal users must provide a category.
	catID, ok := partial.Category.Get()
	if !ok {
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

// authoriseCategoryAccess stops members from posting into a category behind
// an access pass they do not hold.
func (s *service) authoriseCategoryAccess(ctx context.Context, catID opt.Optional[xid.ID]) error {
	id, ok := catID.Get()
	if !ok {
		return nil
	}

	decision, err := s.access.Resolve(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return decision.RequireCategory(ctx, id)
}
