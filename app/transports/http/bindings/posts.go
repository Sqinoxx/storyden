package bindings

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/post"
	"github.com/Southclaws/storyden/app/resources/post/post_search"
	post_reply "github.com/Southclaws/storyden/app/resources/post/reply"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/resources/visibility"
	"github.com/Southclaws/storyden/app/services/access/access_check"
	"github.com/Southclaws/storyden/app/services/reply"
	"github.com/Southclaws/storyden/app/services/thread_mark"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

type Posts struct {
	post_repo       post_search.Repository
	replyMutator    *reply.Mutator
	thread_mark_svc thread_mark.Service
	settings        *settings.SettingsRepository
	access          *access_check.Checker
}

func NewPosts(
	post_repo post_search.Repository,
	replyMutator *reply.Mutator,
	thread_mark_svc thread_mark.Service,
	settings *settings.SettingsRepository,
	access *access_check.Checker,
) Posts {
	return Posts{
		post_repo:       post_repo,
		replyMutator:    replyMutator,
		thread_mark_svc: thread_mark_svc,
		settings:        settings,
		access:          access,
	}
}

func (p *Posts) PostUpdate(ctx context.Context, request openapi.PostUpdateRequestObject) (openapi.PostUpdateResponseObject, error) {
	postID, err := p.thread_mark_svc.Lookup(ctx, string(request.PostId))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	richContent, err := opt.MapErr(opt.NewPtr(request.Body.Body), datagraph.NewRichText)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	vis, err := opt.MapErr(opt.NewPtr(request.Body.Visibility), func(v openapi.Visibility) (visibility.Visibility, error) {
		return visibility.NewVisibility(string(v))
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	partial := reply.Partial{
		Content:    richContent,
		Visibility: vis,
		Meta:       opt.NewPtr((*map[string]any)(request.Body.Meta)),
		Assets:     opt.NewPtrMap(request.Body.AssetIds, deserialiseAssetIDs),
	}

	post, err := p.replyMutator.Update(ctx, postID, partial)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.PostUpdate200JSONResponse{
		PostUpdateOKJSONResponse: openapi.PostUpdateOKJSONResponse(serialisePost(&post.Post)),
	}, nil
}

func (p *Posts) PostDelete(ctx context.Context, request openapi.PostDeleteRequestObject) (openapi.PostDeleteResponseObject, error) {
	postID, err := p.thread_mark_svc.Lookup(ctx, string(request.PostId))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	err = p.replyMutator.Delete(ctx, postID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.PostDelete200Response{}, nil
}

func (p *Posts) PostLocationGet(ctx context.Context, request openapi.PostLocationGetRequestObject) (openapi.PostLocationGetResponseObject, error) {
	id, err := xid.FromString(string(request.Params.Id))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	hidden, err := p.access.HiddenPosts(ctx, id)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if _, ok := hidden[id]; ok {
		return nil, fault.Wrap(access_check.ErrHidden, fctx.With(ctx))
	}

	// The page a reply lives on depends on the configured page size, so the
	// permalink and the thread view must agree on the same value.
	repliesPerPage := post_reply.DefaultRepliesPerPage
	if set, err := p.settings.Get(ctx); err == nil {
		repliesPerPage = set.RepliesPerPage()
	}

	location, err := p.post_repo.Locate(ctx, post.ID(id), repliesPerPage)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return openapi.PostLocationGet200JSONResponse{
		PostLocationGetOKJSONResponse: openapi.PostLocationGetOKJSONResponse{
			Slug:     location.Slug,
			Kind:     openapi.PostLocationKind(location.Kind.String()),
			Index:    location.Index.Ptr(),
			Page:     location.Page.Ptr(),
			Position: location.Position.Ptr(),
		},
	}, nil
}
