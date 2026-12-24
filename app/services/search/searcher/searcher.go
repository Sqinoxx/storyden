package searcher

import (
	"context"
	"iter"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/post/category"
	"github.com/Southclaws/storyden/app/resources/tag/tag_ref"
)

type Options struct {
	Kinds      opt.Optional[[]datagraph.Kind]
	Authors    opt.Optional[[]account.AccountID]
	Categories opt.Optional[[]category.CategoryID]
	Tags       opt.Optional[[]tag_ref.Name]
}

var ErrFastMatchesUnavailable = fault.New("datagraph matches are not enabled", ftag.With(ftag.InvalidArgument))

type Searcher interface {
	Search(ctx context.Context, q string, p pagination.Parameters, opts Options) (*pagination.Result[datagraph.Item], error)
	MatchFast(ctx context.Context, q string, limit int, opts Options) (datagraph.MatchList, error)
}

// Snapshots yields the results of one search as they grow. Every snapshot
// replaces the previous one and the last one is the complete result.
type Snapshots = iter.Seq2[*pagination.Result[datagraph.Item], error]

// Streamer is implemented by searchers which have results to show before the
// whole search is finished.
type Streamer interface {
	SearchStream(ctx context.Context, q string, p pagination.Parameters, opts Options) Snapshots
}

func Stream(ctx context.Context, s Searcher, q string, p pagination.Parameters, opts Options) Snapshots {
	if streamer, ok := s.(Streamer); ok {
		return streamer.SearchStream(ctx, q, p, opts)
	}

	return func(yield func(*pagination.Result[datagraph.Item], error) bool) {
		yield(s.Search(ctx, q, p, opts))
	}
}

type Indexer interface {
	Index(ctx context.Context, item datagraph.Item) error
	Deindex(ctx context.Context, ir datagraph.ItemRef) error
}
