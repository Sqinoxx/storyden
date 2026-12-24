package bindings

import (
	"context"
	"errors"
	"iter"
	"log/slog"
	"maps"
	"net/http"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"
	"github.com/labstack/echo/v4"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_querier"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/library"
	"github.com/Southclaws/storyden/app/resources/listing"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/post"
	"github.com/Southclaws/storyden/app/resources/post/category"
	"github.com/Southclaws/storyden/app/resources/post/reply"
	"github.com/Southclaws/storyden/app/resources/post/thread"
	"github.com/Southclaws/storyden/app/resources/profile"
	"github.com/Southclaws/storyden/app/resources/tag/tag_ref"
	"github.com/Southclaws/storyden/app/services/analytics"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/services/reqinfo"
	"github.com/Southclaws/storyden/app/services/search"
	"github.com/Southclaws/storyden/app/services/search/asset_match"
	"github.com/Southclaws/storyden/app/services/search/searcher"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
)

type Datagraph struct {
	searcher       searcher.Searcher
	accountQuerier *account_querier.Querier
	assetMatches   *asset_match.Annotator
	usage          *analytics.Collector
}

func NewDatagraph(
	searcher searcher.Searcher,
	accountQuerier *account_querier.Querier,
	assetMatches *asset_match.Annotator,
	usage *analytics.Collector,
	router *echo.Echo,
) Datagraph {
	d := Datagraph{
		searcher:       searcher,
		accountQuerier: accountQuerier,
		assetMatches:   assetMatches,
		usage:          usage,
	}

	_ = router

	return d
}

const (
	datagraphSearchPageSize = 50
	datagraphMatchesLimit   = 20
)

func (d Datagraph) DatagraphSearch(ctx context.Context, request openapi.DatagraphSearchRequestObject) (openapi.DatagraphSearchResponseObject, error) {
	q, pp, opts, err := d.deserialiseSearch(ctx, request.Params)
	if err != nil {
		return nil, err
	}

	sctx, semantic := search.WithSemanticMatches(ctx)
	r, err := d.searcher.Search(sctx, q, pp, opts)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	d.countSearch(ctx, "search", q, r.Results)

	matches := d.annotate(ctx, q, r.Items)

	return openapi.DatagraphSearch200JSONResponse{
		DatagraphSearchOKJSONResponse: openapi.DatagraphSearchOKJSONResponse(serialiseSearchResult(r, semantic, matches)),
	}, nil
}

func (d Datagraph) DatagraphSearchStream(ctx context.Context, request openapi.DatagraphSearchStreamRequestObject) (openapi.DatagraphSearchStreamResponseObject, error) {
	q, pp, opts, err := d.deserialiseSearch(ctx, openapi.DatagraphSearchParams(request.Params))
	if err != nil {
		return nil, err
	}

	sctx, semantic := search.WithSemanticMatches(ctx)
	next, stop := iter.Pull2(searcher.Stream(sctx, d.searcher, q, pp, opts))

	// Waiting for the first results before the response starts means a search
	// that fails right away is still answered with a regular error status.
	first, err, ok := next()
	if err != nil {
		stop()
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if !ok {
		stop()
		return nil, fault.New("search yielded no results", fctx.With(ctx))
	}

	return searchStream{ctx: ctx, d: d, q: q, semantic: semantic, first: first, next: next, stop: stop}, nil
}

type searchStream struct {
	ctx      context.Context
	d        Datagraph
	q        string
	semantic *search.SemanticMatches
	first    *pagination.Result[datagraph.Item]
	next     func() (*pagination.Result[datagraph.Item], error, bool)
	stop     func()
}

func (s searchStream) VisitDatagraphSearchStreamResponse(w http.ResponseWriter) error {
	defer s.stop()

	out := newEventWriter(s.ctx, w)
	matches := map[xid.ID][]asset_match.Match{}
	annotated := map[xid.ID]bool{}

	r := s.first
	defer func() {
		s.d.countSearch(context.WithoutCancel(s.ctx), "search", s.q, r.Results)
	}()

	for {
		if !out.send("results", serialiseSearchResult(r, s.semantic, matches)) {
			return nil
		}

		var fresh datagraph.ItemList
		for _, item := range r.Items {
			if !annotated[item.GetID()] {
				annotated[item.GetID()] = true
				fresh = append(fresh, item)
			}
		}
		if found := s.d.annotate(s.ctx, s.q, fresh); len(found) > 0 {
			maps.Copy(matches, found)
			if !out.send("results", serialiseSearchResult(r, s.semantic, matches)) {
				return nil
			}
		}

		following, err, ok := s.next()
		if err != nil {
			if s.ctx.Err() == nil {
				slog.Error("search failed while streaming results", slog.String("error", err.Error()))
				out.send("error", map[string]string{"message": "search failed"})
			}
			return nil
		}
		if !ok {
			out.send("done", struct{}{})
			return nil
		}
		r = following
	}
}

func (d Datagraph) deserialiseSearch(ctx context.Context, params openapi.DatagraphSearchParams) (string, pagination.Parameters, searcher.Options, error) {
	pp := deserialisePageParams(params.Page, datagraphSearchPageSize)

	invalid := func(err error) (string, pagination.Parameters, searcher.Options, error) {
		return "", pp, searcher.Options{}, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	kindFilter, err := opt.MapErr(opt.NewPtr(params.Kind), deserialiseDatagraphKindList)
	if err != nil {
		return invalid(err)
	}

	authorFilter, err := opt.MapErr(opt.NewPtr(params.Authors), func(ids []openapi.Identifier) ([]account.AccountID, error) {
		return d.resolveAuthorFilter(ctx, ids)
	})
	if err != nil {
		return invalid(err)
	}

	categoryFilter, err := opt.MapErr(opt.NewPtr(params.Categories), deserialiseCategoryList)
	if err != nil {
		return invalid(err)
	}

	tagFilter, err := opt.MapErr(opt.NewPtr(params.Tags), deserialiseTagList)
	if err != nil {
		return invalid(err)
	}

	return opt.NewPtr(params.Q).Or(""), pp, searcher.Options{
		Kinds:      kindFilter,
		Authors:    authorFilter,
		Categories: categoryFilter,
		Tags:       tagFilter,
	}, nil
}

// A failure to annotate matches must never break search itself.
func (d Datagraph) annotate(ctx context.Context, q string, items datagraph.ItemList) map[xid.ID][]asset_match.Match {
	matches, err := d.assetMatches.Annotate(ctx, q, items)
	if err != nil {
		if ctx.Err() == nil {
			slog.Error("failed to annotate asset matches for search results", slog.String("error", err.Error()))
		}
		return nil
	}
	return matches
}

func serialiseSearchResult(r *pagination.Result[datagraph.Item], semantic *search.SemanticMatches, matches map[xid.ID][]asset_match.Match) openapi.DatagraphSearchResult {
	var semanticIDs *[]openapi.Identifier
	if ids := semantic.IDs(); len(ids) > 0 {
		visible := map[xid.ID]bool{}
		for _, item := range r.Items {
			visible[item.GetID()] = true
		}
		list := []openapi.Identifier{}
		for _, id := range ids {
			if visible[id] {
				list = append(list, openapi.Identifier(id.String()))
			}
		}
		semanticIDs = &list
	}

	return openapi.DatagraphSearchResult{
		CurrentPage: r.CurrentPage,
		Items: dt.Map(r.Items, func(item datagraph.Item) openapi.DatagraphItem {
			return serialiseDatagraphItemWithMatches(item, matches[item.GetID()])
		}),
		SemanticMatches: semanticIDs,
		NextPage:        r.NextPage.Ptr(),
		PageSize:        r.Size,
		Results:         r.Results,
		TotalPages:      r.TotalPages,
	}
}

func (d Datagraph) DatagraphMatches(ctx context.Context, request openapi.DatagraphMatchesRequestObject) (openapi.DatagraphMatchesResponseObject, error) {
	kindFilter, err := opt.MapErr(opt.NewPtr(request.Params.Kind), deserialiseDatagraphKindList)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	opts := searcher.Options{Kinds: kindFilter}

	matches, err := d.searcher.MatchFast(ctx, request.Params.Q, datagraphMatchesLimit, opts)
	if err != nil {
		if errors.Is(err, searcher.ErrFastMatchesUnavailable) {
			return nil, fault.Wrap(err, fctx.With(ctx), fmsg.With("datagraph matches are not enabled"))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	d.countSearch(ctx, "quick", request.Params.Q, len(matches))

	return openapi.DatagraphMatches200JSONResponse{
		DatagraphMatchesOKJSONResponse: openapi.DatagraphMatchesOKJSONResponse{
			Items: serialiseDatagraphMatchList(matches),
		},
	}, nil
}

func (d Datagraph) countSearch(ctx context.Context, source, q string, results int) {
	d.usage.Search(ctx, session.GetOptAccountID(ctx), reqinfo.GetClientAddress(ctx), reqinfo.GetUserAgent(ctx), source, q, results)
}

func deserialiseDatagraphKindList(ks []openapi.DatagraphItemKind) ([]datagraph.Kind, error) {
	return dt.MapErr(ks, deserialiseDatagraphKind)
}

func deserialiseDatagraphKind(v openapi.DatagraphItemKind) (datagraph.Kind, error) {
	return datagraph.NewKind(string(v))
}

func (d *Datagraph) resolveAuthorFilter(ctx context.Context, identifiers []openapi.Identifier) ([]account.AccountID, error) {
	if len(identifiers) == 0 {
		return []account.AccountID{}, nil
	}

	var ids []account.AccountID
	var handles []string

	for _, identifier := range identifiers {
		idStr := string(identifier)
		if parsed, err := xid.FromString(idStr); err == nil {
			ids = append(ids, account.AccountID(parsed))
		} else {
			handles = append(handles, idStr)
		}
	}

	if len(handles) > 0 {
		accounts, err := d.accountQuerier.ProbeMany(ctx, handles...)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		for _, acc := range accounts {
			ids = append(ids, acc.ID)
		}
	}

	return ids, nil
}

func deserialiseCategoryList(ids []openapi.Identifier) ([]category.CategoryID, error) {
	return dt.MapErr(ids, func(id openapi.Identifier) (category.CategoryID, error) {
		parsed, err := xid.FromString(string(id))
		if err != nil {
			return category.CategoryID(xid.NilID()), err
		}
		return category.CategoryID(parsed), nil
	})
}

func deserialiseTagList(names []openapi.TagName) ([]tag_ref.Name, error) {
	return dt.Map(names, func(name openapi.TagName) tag_ref.Name {
		return tag_ref.NewName(string(name))
	}), nil
}

func serialiseDatagraphItem(v datagraph.Item) openapi.DatagraphItem {
	return serialiseDatagraphItemWithMatches(v, nil)
}

func serialiseDatagraphItemWithMatches(v datagraph.Item, matches []asset_match.Match) openapi.DatagraphItem {
	out := openapi.DatagraphItem{}
	var err error

	assetMatches := serialiseDatagraphAssetMatchList(matches)

	switch in := v.(type) {
	case *post.Post:
		item := serialiseDatagraphItemPost(in)
		item.AssetMatches = assetMatches
		err = out.FromDatagraphItemPost(item)

	case *thread.Thread:
		item := serialiseDatagraphItemPostThread(in)
		item.AssetMatches = assetMatches
		err = out.FromDatagraphItemThread(item)

	case *reply.Reply:
		item := serialiseDatagraphItemPostReply(in)
		item.AssetMatches = assetMatches
		err = out.FromDatagraphItemReply(item)

	case *library.Node:
		item := serialiseDatagraphItemNode(in)
		item.AssetMatches = assetMatches
		err = out.FromDatagraphItemNode(item)

	case *profile.Public:
		err = out.FromDatagraphItemProfile(serialiseDatagraphItemProfile(in))

	case *listing.Listing:
		err = out.FromDatagraphItemListing(openapi.DatagraphItemListing{
			Kind: openapi.DatagraphItemKindListing,
			Ref: openapi.ListingReference{
				Id:    in.ID.String(),
				Slug:  in.Slug,
				Title: in.Title,
			},
		})

	default:
		err = fault.Newf("invalid datagraph item type: %T", v)
	}

	if err != nil {
		slog.Error("failed to serialise datagraph item", slog.String("error", err.Error()))
	}

	return out
}

func serialiseDatagraphAssetMatchList(matches []asset_match.Match) *openapi.DatagraphAssetMatchList {
	if len(matches) == 0 {
		return nil
	}

	out := dt.Map(matches, func(m asset_match.Match) openapi.DatagraphAssetMatch {
		return openapi.DatagraphAssetMatch{
			Asset:   serialiseAssetPtr(m.Asset),
			Excerpt: m.Excerpt,
			Page:    opt.NewIf(m.Page, func(p int) bool { return p > 0 }).Ptr(),
		}
	})

	return &out
}

func serialiseDatagraphItemPost(in *post.Post) openapi.DatagraphItemPost {
	return openapi.DatagraphItemPost{
		Kind: openapi.DatagraphItemKindPost,
		Ref:  serialisePost(in),
	}
}

func serialiseDatagraphItemPostThread(in *thread.Thread) openapi.DatagraphItemThread {
	return openapi.DatagraphItemThread{
		Kind: openapi.DatagraphItemKindThread,
		Ref:  serialiseThread(in),
	}
}

func serialiseDatagraphItemPostReply(in *reply.Reply) openapi.DatagraphItemReply {
	return openapi.DatagraphItemReply{
		Kind: openapi.DatagraphItemKindReply,
		Ref:  serialiseReplyPtr(in),
	}
}

func serialiseDatagraphItemNode(in *library.Node) openapi.DatagraphItemNode {
	return openapi.DatagraphItemNode{
		Kind: openapi.DatagraphItemKindNode,
		Ref:  serialiseNode(in),
	}
}

func serialiseDatagraphItemProfile(in *profile.Public) openapi.DatagraphItemProfile {
	return openapi.DatagraphItemProfile{
		Kind: openapi.DatagraphItemKindProfile,
		Ref:  serialiseProfile(in),
	}
}

func serialiseDatagraphItemList(in datagraph.ItemList) openapi.DatagraphItemList {
	return dt.Map(in, serialiseDatagraphItem)
}

func serialiseDatagraphMatchList(in datagraph.MatchList) openapi.DatagraphMatchList {
	return dt.Map(in, serialiseDatagraphMatch)
}

func serialiseDatagraphMatch(in datagraph.Match) openapi.DatagraphMatch {
	description := opt.NewIf(in.Description, func(s string) bool { return s != "" }).Ptr()

	return openapi.DatagraphMatch{
		Id:          openapi.Identifier(in.ID.String()),
		Kind:        openapi.DatagraphItemKind(in.Kind.String()),
		Slug:        in.Slug,
		Name:        in.Name,
		Description: description,
	}
}
