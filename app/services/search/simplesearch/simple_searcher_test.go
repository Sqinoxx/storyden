package simplesearch

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rs/xid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/post"
	"github.com/Southclaws/storyden/app/resources/post/thread"
	"github.com/Southclaws/storyden/app/services/search/searcher"
)

type gatedSearcher struct {
	gate  chan struct{}
	title string
	err   error
}

func (g *gatedSearcher) Search(ctx context.Context, q string, p pagination.Parameters, opts searcher.Options) (*pagination.Result[datagraph.Item], error) {
	select {
	case <-g.gate:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if g.err != nil {
		return nil, g.err
	}
	return &pagination.Result[datagraph.Item]{
		Results: 1,
		Items:   datagraph.ItemList{&thread.Thread{Post: post.Post{ID: post.ID(xid.New()), CreatedAt: time.Now()}, Title: g.title}},
	}, nil
}

func (g *gatedSearcher) MatchFast(ctx context.Context, q string, limit int, opts searcher.Options) (datagraph.MatchList, error) {
	return nil, searcher.ErrFastMatchesUnavailable
}

func open() chan struct{} {
	c := make(chan struct{})
	close(c)
	return c
}

func parallel(threads, nodes searcher.Searcher) *ParallelSearcher {
	return &ParallelSearcher{searchers: map[datagraph.Kind]searcher.Searcher{
		datagraph.KindThread: threads,
		datagraph.KindReply:  threads,
		datagraph.KindNode:   nodes,
	}}
}

func TestParallelSearcherYieldsFastResultsBeforeSlowOnes(t *testing.T) {
	slow := &gatedSearcher{gate: make(chan struct{}), title: "slow"}
	s := parallel(&gatedSearcher{gate: open(), title: "fast"}, slow)

	var sizes []int
	for r, err := range s.SearchStream(t.Context(), "x", pagination.NewPageParams(1, 50), searcher.Options{}) {
		require.NoError(t, err)
		sizes = append(sizes, len(r.Items))
		if len(sizes) == 1 {
			assert.Equal(t, "fast", r.Items[0].GetName())
			close(slow.gate)
		}
	}
	assert.Equal(t, []int{1, 2}, sizes)
}

func TestParallelSearcherSearchWaitsForAll(t *testing.T) {
	s := parallel(&gatedSearcher{gate: open(), title: "a"}, &gatedSearcher{gate: open(), title: "b"})

	r, err := s.Search(t.Context(), "x", pagination.NewPageParams(1, 50), searcher.Options{})
	require.NoError(t, err)
	assert.Len(t, r.Items, 2)
	assert.Equal(t, 2, r.Results)
}

func TestParallelSearcherReturnsErrors(t *testing.T) {
	failure := errors.New("database is gone")
	s := parallel(&gatedSearcher{gate: open(), title: "a"}, &gatedSearcher{gate: open(), err: failure})

	_, err := s.Search(t.Context(), "x", pagination.NewPageParams(1, 50), searcher.Options{})
	assert.ErrorIs(t, err, failure)
}
