package simplesearch

import (
	"context"
	"sort"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/opt"
	"github.com/samber/lo"

	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/library/node_search"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/post/post_search"
	"github.com/Southclaws/storyden/app/services/search/searcher"
)

type ParallelSearcher struct {
	searchers map[datagraph.Kind]searcher.Searcher
}

func NewParallelSearcher(
	post_searcher post_search.Repository,
	node_searcher node_search.Search,
) *ParallelSearcher {
	// NOTE: We use the same postSearcher instance for Post, Thread, and Reply.
	// Post is an abstract type over thread and reply, searcher returns both.
	ps := &postSearcher{post_searcher}
	return &ParallelSearcher{
		searchers: map[datagraph.Kind]searcher.Searcher{
			datagraph.KindPost:   ps, // Same instance
			datagraph.KindThread: ps, // Same instance
			datagraph.KindReply:  ps, // Same instance
			datagraph.KindNode:   &nodeSearcher{node_searcher},
		},
	}
}

func (s *ParallelSearcher) Search(ctx context.Context, q string, p pagination.Parameters, opts searcher.Options) (*pagination.Result[datagraph.Item], error) {
	var last *pagination.Result[datagraph.Item]
	for r, err := range s.SearchStream(ctx, q, p, opts) {
		if err != nil {
			return nil, err
		}
		last = r
	}

	return last, nil
}

// SearchStream yields a merged snapshot every time one of the searchers is
// finished, so a slow one does not hold back the others.
func (s *ParallelSearcher) SearchStream(ctx context.Context, q string, p pagination.Parameters, opts searcher.Options) searcher.Snapshots {
	return func(yield func(*pagination.Result[datagraph.Item], error) bool) {
		searchers := s.forKinds(opts)

		if len(searchers) == 0 {
			empty := pagination.NewPageResult(p, 0, []datagraph.Item{})
			yield(&empty, nil)
			return
		}

		// Earch searcher receives a smaller page size
		subsearchPageSize := uint(p.Size() / len(searchers))
		subsearchParams := pagination.NewPageParams(uint(p.PageOneIndexed()), subsearchPageSize)

		sctx, cancel := context.WithCancel(ctx)
		defer cancel()

		type outcome struct {
			result *pagination.Result[datagraph.Item]
			err    error
		}
		outcomes := make(chan outcome, len(searchers))

		for _, v := range searchers {
			go func() {
				r, err := v.Search(sctx, q, subsearchParams, opts)
				outcomes <- outcome{r, err}
			}()
		}

		results := []*pagination.Result[datagraph.Item]{}
		for range searchers {
			o := <-outcomes
			if o.err != nil {
				yield(nil, fault.Wrap(o.err, fctx.With(ctx)))
				return
			}

			results = append(results, o.result)
			if !yield(mergeResults(p, results), nil) {
				return
			}
		}
	}
}

func (s *ParallelSearcher) forKinds(opts searcher.Options) []searcher.Searcher {
	kinds, ok := opts.Kinds.Get()
	if !ok {
		return lo.Uniq(lo.Values(s.searchers))
	}

	// TRICK: Deduplicate searchers by pointer identity. Post/Thread/Reply
	// all use the same postSearcher instance, this will prevent running
	// the same searcher multiple times when searching multiple post kinds.
	var searchers []searcher.Searcher
	for _, k := range kinds {
		if v, ok := s.searchers[k]; ok {
			searchers = append(searchers, v)
		}
	}

	return lo.Uniq(searchers)
}

func mergeResults(p pagination.Parameters, results []*pagination.Result[datagraph.Item]) *pagination.Result[datagraph.Item] {
	merged := &pagination.Result[datagraph.Item]{
		Size:        p.Size(),
		CurrentPage: p.PageOneIndexed(),
		NextPage:    opt.NewEmpty[int](),
		Items:       []datagraph.Item{},
	}

	for _, r := range results {
		if !merged.NextPage.Ok() {
			merged.NextPage = r.NextPage
		}
		merged.TotalPages = max(merged.TotalPages, r.TotalPages)
		merged.Results += r.Results
		merged.Items = append(merged.Items, r.Items...)
	}

	sort.Sort(datagraph.ByCreatedDesc(merged.Items))

	return merged
}

func (s *ParallelSearcher) MatchFast(ctx context.Context, q string, limit int, opts searcher.Options) (datagraph.MatchList, error) {
	return nil, searcher.ErrFastMatchesUnavailable
}
