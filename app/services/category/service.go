package category

import (
	"context"
	"fmt"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_querier"
	"github.com/Southclaws/storyden/app/resources/mark"
	"github.com/Southclaws/storyden/app/resources/post/category"
	"github.com/Southclaws/storyden/app/resources/post/category_cache"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/services/access/access_check"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/internal/deletable"
	"github.com/Southclaws/storyden/internal/infrastructure/pubsub"
	"github.com/Southclaws/storyden/lib/plugin/rpc"
)

var errInvalidCategoryCreate = fault.New("invalid create args", ftag.With(ftag.InvalidArgument))

type Service interface {
	Create(ctx context.Context, partial Partial) (*category.Category, error)
	Update(ctx context.Context, slug string, partial Partial) (*category.Category, error)
	Move(ctx context.Context, slug string, move Move) ([]*category.Category, error)
	Delete(ctx context.Context, slug string, moveToID category.CategoryID) (*category.Category, error)
}

type Partial struct {
	Name              opt.Optional[string]
	Slug              opt.Optional[string]
	Description       opt.Optional[string]
	Colour            opt.Optional[string]
	Parent            opt.Optional[category.CategoryID]
	CoverImageAssetID deletable.Value[*xid.ID]
	Related           opt.Optional[[]category.CategoryID]
	Hidden            opt.Optional[bool]
	Meta              opt.Optional[map[string]any]
}

type Move struct {
	Parent deletable.Value[category.CategoryID]
	Before opt.Optional[category.CategoryID]
	After  opt.Optional[category.CategoryID]
}

func Build() fx.Option {
	return fx.Provide(New)
}

type service struct {
	accountQuery  *account_querier.Querier
	category_repo *category.Repository
	cache         *category_cache.Cache
	access        *access_check.Checker
	bus           *pubsub.Bus
}

func New(
	accountQuery *account_querier.Querier,
	category_repo *category.Repository,
	cache *category_cache.Cache,
	access *access_check.Checker,
	bus *pubsub.Bus,
) Service {
	return &service{
		accountQuery:  accountQuery,
		category_repo: category_repo,
		cache:         cache,
		access:        access,
		bus:           bus,
	}
}

func (s *service) Create(ctx context.Context, partial Partial) (*category.Category, error) {
	opts := []category.Option{}

	var parentID *category.CategoryID

	if v, ok := partial.Parent.Get(); ok {
		if err := s.requireVisibleID(ctx, v); err != nil {
			return nil, err
		}

		if err := s.category_repo.ValidateParentDepth(ctx, v); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		pid := v
		parentID = &pid
		opts = append(opts, category.WithParent(&pid))
	}

	name, ok := partial.Name.Get()
	if !ok || mark.Slugify(name) == "" {
		return nil, fault.Wrap(errInvalidCategoryCreate, fctx.With(ctx), fmsg.WithDesc("missing name", "Category name is required."))
	}

	slug, err := s.uniqueSlug(ctx, mark.Slugify(partial.Slug.OrZero()), name, parentID, nil)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	opts = append(opts, category.WithSlug(slug))

	coverImage, _ := partial.CoverImageAssetID.Get()
	if v, ok := coverImage.Get(); ok {
		opts = append(opts, category.WithCoverImageAssetID(v))
	}

	if v, ok := partial.Meta.Get(); ok {
		opts = append(opts, category.WithMeta(v))
	}

	description := partial.Description.OrZero()

	colour, ok := partial.Colour.Get()
	if !ok {
		return nil, fault.Wrap(errInvalidCategoryCreate, fctx.With(ctx), fmsg.WithDesc("missing colour", "Category colour is required."))
	}

	cat, err := s.category_repo.CreateCategory(ctx, name, description, colour, 0, false, opts...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := s.cache.Store(ctx, cat.Slug, cat.UpdatedAt); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if parentID != nil {
		parentSlug, err := s.category_repo.GetSlug(ctx, *parentID)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		if err := s.cache.Invalidate(ctx, parentSlug); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	s.bus.Publish(ctx, &rpc.EventCategoryUpdated{Slug: cat.Slug})

	return cat, nil
}

func (s *service) Update(ctx context.Context, slug string, partial Partial) (*category.Category, error) {
	if partial.Hidden.Ok() {
		if err := session.Authorise(ctx, nil, rbac.PermissionAdministrator); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx),
				fmsg.WithDesc("hidden state", "Only administrators can hide or show categories."))
		}
	}

	current, decision, err := s.requireVisible(ctx, slug)
	if err != nil {
		return nil, err
	}

	if err := s.cache.Invalidate(ctx, slug); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	opts := []category.Option{}

	if v, ok := partial.Name.Get(); ok {
		opts = append(opts, category.WithName(v))
	}
	if v, ok := partial.Slug.Get(); ok && mark.Slugify(v) != slug {
		name := partial.Name.Or(current.Name)
		next, err := s.uniqueSlug(ctx, mark.Slugify(v), name, current.ParentID, &current.ID)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		if next != slug {
			opts = append(opts, category.WithSlug(next))
		}
	}
	if v, ok := partial.Description.Get(); ok {
		opts = append(opts, category.WithDescription(v))
	}
	if v, ok := partial.Colour.Get(); ok {
		opts = append(opts, category.WithColour(v))
	}
	coverImageOpt, shouldDelete := partial.CoverImageAssetID.Get()
	if shouldDelete {
		opts = append(opts, category.WithCoverImageAssetID(nil))
	} else if v, ok := coverImageOpt.Get(); ok {
		opts = append(opts, category.WithCoverImageAssetID(v))
	}
	if v, ok := partial.Related.Get(); ok {
		for _, id := range v {
			if _, err := s.category_repo.GetSlug(ctx, id); err != nil {
				if ftag.Get(err) == ftag.NotFound {
					return nil, fault.New("related category not found", fctx.With(ctx), ftag.With(ftag.InvalidArgument),
						fmsg.WithDesc("related category not found", "One of the linked categories does not exist."))
				}
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
		}
		// The editor cannot see hidden links, so carry them over rather than
		// silently dropping them.
		for _, rel := range current.Related {
			if decision.CategoryHidden(rel.ID) {
				v = append(v, rel.ID)
			}
		}
		opts = append(opts, category.WithRelated(v))
	}
	if v, ok := partial.Hidden.Get(); ok {
		opts = append(opts, category.WithHidden(v))
	}
	if v, ok := partial.Meta.Get(); ok {
		opts = append(opts, category.WithMeta(v))
	}

	cat, err := s.category_repo.UpdateCategory(ctx, slug, opts...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	s.bus.Publish(ctx, &rpc.EventCategoryUpdated{Slug: cat.Slug})

	return cat, nil
}

func (s *service) Move(ctx context.Context, slug string, move Move) ([]*category.Category, error) {
	existing, decision, err := s.requireVisible(ctx, slug)
	if err != nil {
		return nil, err
	}

	if err := s.cache.Invalidate(ctx, slug); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	parentOpt, deleteParent := move.Parent.Get()
	parentProvided := deleteParent
	var parentID *category.CategoryID

	if !deleteParent {
		if v, ok := parentOpt.Get(); ok {
			parentProvided = true
			if err := decision.RequireVisibleCategory(ctx, v); err != nil {
				return nil, err
			}
			pv := v
			parentID = &pv
		}
	}

	var beforeID *category.CategoryID
	if v, ok := move.Before.Get(); ok {
		pv := v
		beforeID = &pv
	}

	var afterID *category.CategoryID
	if v, ok := move.After.Get(); ok {
		pv := v
		afterID = &pv
	}

	cats, err := s.category_repo.MoveCategory(ctx, slug, category.MoveOptions{
		ParentProvided: parentProvided,
		ParentID:       parentID,
		Before:         beforeID,
		After:          afterID,
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	affectedParents := []*category.CategoryID{existing.ParentID, parentID}
	for _, pid := range affectedParents {
		if pid == nil {
			continue
		}
		if err := s.invalidateByID(ctx, *pid); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	s.bus.Publish(ctx, &rpc.EventCategoryUpdated{Slug: slug})

	return cats, nil
}

func (s *service) Delete(ctx context.Context, slug string, moveToID category.CategoryID) (*category.Category, error) {
	_, decision, err := s.requireVisible(ctx, slug)
	if err != nil {
		return nil, err
	}
	if err := decision.RequireVisibleCategory(ctx, moveToID); err != nil {
		return nil, err
	}

	cat, err := s.category_repo.DeleteCategory(ctx, slug, moveToID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if cat.ParentID != nil {
		if err := s.invalidateByID(ctx, *cat.ParentID); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	if err := s.invalidateByID(ctx, moveToID); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	s.bus.Publish(ctx, &rpc.EventCategoryDeleted{Slug: slug})

	return cat, nil
}

func (s *service) requireVisible(ctx context.Context, slug string) (*category.Category, *access_check.Decision, error) {
	decision, err := s.access.Resolve(ctx)
	if err != nil {
		return nil, nil, fault.Wrap(err, fctx.With(ctx))
	}

	cat, err := s.category_repo.Get(ctx, slug)
	if err != nil {
		return nil, nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := decision.RequireVisibleCategory(ctx, cat.ID); err != nil {
		return nil, nil, err
	}

	return cat, decision, nil
}

func (s *service) requireVisibleID(ctx context.Context, id category.CategoryID) error {
	decision, err := s.access.Resolve(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return decision.RequireVisibleCategory(ctx, id)
}

func (s *service) invalidateByID(ctx context.Context, id category.CategoryID) error {
	slug, err := s.category_repo.GetSlug(ctx, id)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return s.cache.Invalidate(ctx, slug)
}

func (s *service) uniqueSlug(ctx context.Context, base, name string, parentID *category.CategoryID, self *category.CategoryID) (string, error) {
	if base == "" {
		base = mark.Slugify(name)
	}

	candidates := []string{base}
	if parentID != nil {
		parentSlug, err := s.category_repo.GetSlug(ctx, *parentID)
		if err != nil {
			return "", fault.Wrap(err, fctx.With(ctx))
		}
		candidates = append(candidates, parentSlug+"-"+base)
	}

	last := candidates[len(candidates)-1]
	for i := 2; ; i++ {
		for _, c := range candidates {
			taken, err := s.category_repo.SlugTaken(ctx, c, self)
			if err != nil {
				return "", fault.Wrap(err, fctx.With(ctx))
			}
			if !taken {
				return c, nil
			}
		}
		candidates = []string{fmt.Sprintf("%s-%d", last, i)}
	}
}
