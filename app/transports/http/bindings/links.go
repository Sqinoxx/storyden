package bindings

import (
	"context"
	"net/url"
	"strconv"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/link"
	"github.com/Southclaws/storyden/app/resources/link/link_querier"
	"github.com/Southclaws/storyden/app/resources/link/link_ref"
	"github.com/Southclaws/storyden/app/resources/link/link_writer"
	"github.com/Southclaws/storyden/app/resources/post"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/services/access/access_check"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/services/link/fetcher"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

type Links struct {
	fetcher     *fetcher.Fetcher
	linkWriter  *link_writer.LinkWriter
	linkQuerier *link_querier.LinkQuerier
	access      *access_check.Checker
}

func NewLinks(
	fetcher *fetcher.Fetcher,
	linkWriter *link_writer.LinkWriter,
	linkQuerier *link_querier.LinkQuerier,
	access *access_check.Checker,
) Links {
	return Links{
		fetcher:     fetcher,
		linkWriter:  linkWriter,
		linkQuerier: linkQuerier,
		access:      access,
	}
}

var errLinkNotFound = fault.New("link not found", ftag.With(ftag.NotFound))

func (i *Links) LinkCreate(ctx context.Context, request openapi.LinkCreateRequestObject) (openapi.LinkCreateResponseObject, error) {
	u, err := url.Parse(request.Body.Url)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	link, err := i.fetcher.Fetch(ctx, *u)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx),
			fmsg.WithDesc("failed to fetch link",
				"The URL could not be fetched. It may be invalid or the server may be unreachable.",
			), ftag.With(ftag.InvalidArgument))
	}

	return openapi.LinkCreate200JSONResponse{
		LinkCreateOKJSONResponse: openapi.LinkCreateOKJSONResponse(serialiseLinkRef(*link)),
	}, nil
}

func (i *Links) LinkList(ctx context.Context, request openapi.LinkListRequestObject) (openapi.LinkListResponseObject, error) {
	pageSize := 50

	page := opt.NewPtrMap(request.Params.Page, func(s string) int {
		v, err := strconv.ParseInt(s, 10, 32)
		if err != nil {
			return 0
		}

		return max(1, int(v))
	}).Or(1)

	opts := []link_querier.Filter{}

	if v := request.Params.Q; v != nil {
		opts = append(opts, link_querier.WithKeyword(*v))
	}

	// API is 1-indexed, internally it's 0-indexed.
	page = max(0, page-1)

	result, err := i.linkQuerier.Search(ctx, page, pageSize, opts...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	locked, err := i.access.LockedLinks(ctx, dt.Map(result.Links, func(l *link_ref.LinkRef) xid.ID { return l.ID })...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	result.Links = dt.Filter(result.Links, func(l *link_ref.LinkRef) bool {
		_, hidden := locked[l.ID]
		return !hidden
	})

	// API is 1-indexed, internally it's 0-indexed.
	page = result.CurrentPage + 1

	return openapi.LinkList200JSONResponse{
		LinkListOKJSONResponse: openapi.LinkListOKJSONResponse{
			PageSize:    pageSize,
			Results:     result.Results,
			TotalPages:  result.TotalPages,
			CurrentPage: page,
			NextPage:    result.NextPage.Ptr(),
			Links:       serialiseLinkRefs(result.Links),
		},
	}, nil
}

func (i *Links) LinkGet(ctx context.Context, request openapi.LinkGetRequestObject) (openapi.LinkGetResponseObject, error) {
	l, err := i.linkQuerier.Get(ctx, request.LinkSlug, linkViewer(ctx))
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := i.withhold(ctx, l); err != nil {
		return nil, err
	}

	return openapi.LinkGet200JSONResponse{
		LinkGetOKJSONResponse: openapi.LinkGetOKJSONResponse(serialiseLink(l)),
	}, nil
}

func linkViewer(ctx context.Context) link_querier.Viewer {
	accountID := session.GetOptAccountID(ctx)
	if !accountID.Ok() {
		return link_querier.Viewer{}
	}

	return link_querier.Viewer{
		AccountID:      accountID,
		CanReviewNodes: session.Authorise(ctx, nil, rbac.PermissionManageLibrary) == nil,
		CanReviewPosts: session.Authorise(ctx, nil, rbac.PermissionManagePosts) == nil,
	}
}

// withhold hides links found only in locked posts and drops locked posts from
// the list of places a link appears in.
func (i *Links) withhold(ctx context.Context, l *link.Link) error {
	id := xid.ID(l.ID)

	locked, err := i.access.LockedLinks(ctx, id)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	if _, hidden := locked[id]; hidden {
		return fault.Wrap(errLinkNotFound, fctx.With(ctx))
	}

	lockedPosts, err := i.access.LockedPosts(ctx, dt.Map(l.Posts, func(p *post.Post) xid.ID { return xid.ID(p.ID) })...)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	l.Posts = dt.Filter(l.Posts, func(p *post.Post) bool {
		_, hidden := lockedPosts[xid.ID(p.ID)]
		return !hidden
	})

	l.Related, err = i.access.FilterItems(ctx, l.Related)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return nil
}

func serialiseLink(in *link.Link) openapi.Link {
	return openapi.Link{
		Id:             in.ID.String(),
		CreatedAt:      in.CreatedAt,
		UpdatedAt:      in.UpdatedAt,
		Url:            in.URL,
		Slug:           in.Slug,
		Domain:         in.Domain,
		Title:          in.Title.Ptr(),
		Description:    in.Description.Ptr(),
		FaviconImage:   opt.Map(in.FaviconImage, serialiseAsset).Ptr(),
		PrimaryImage:   opt.Map(in.PrimaryImage, serialiseAsset).Ptr(),
		Assets:         dt.Map(in.Assets, serialiseAssetPtr),
		Nodes:          dt.Map(in.Nodes, serialiseNode),
		Posts:          dt.Map(in.Posts, serialisePostRef),
		Recomentations: dt.Map(in.Related, serialiseDatagraphItem),
	}
}

func serialiseLinkRef(in link_ref.LinkRef) openapi.LinkReference {
	return openapi.LinkReference{
		Id:           in.ID.String(),
		CreatedAt:    in.CreatedAt,
		UpdatedAt:    in.UpdatedAt,
		Slug:         in.Slug,
		Url:          in.URL,
		Domain:       in.Domain,
		Title:        in.Title.Ptr(),
		Description:  in.Description.Ptr(),
		FaviconImage: opt.Map(in.FaviconImage, serialiseAsset).Ptr(),
		PrimaryImage: opt.Map(in.PrimaryImage, serialiseAsset).Ptr(),
	}
}

func serialiseLinkRefPtr(in *link_ref.LinkRef) openapi.LinkReference {
	return serialiseLinkRef(*in)
}

func serialiseLinkRefs(in link_ref.LinkRefs) []openapi.LinkReference {
	return dt.Map(in, serialiseLinkRefPtr)
}
