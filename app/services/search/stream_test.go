package search

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/services/search/searcher"
)

type fakeSearcher struct {
	items datagraph.ItemList
	err   error
}

func (f *fakeSearcher) Search(ctx context.Context, q string, p pagination.Parameters, opts searcher.Options) (*pagination.Result[datagraph.Item], error) {
	if f.err != nil {
		return nil, f.err
	}
	return &pagination.Result[datagraph.Item]{Items: f.items, Results: len(f.items)}, nil
}

func (f *fakeSearcher) MatchFast(ctx context.Context, q string, limit int, opts searcher.Options) (datagraph.MatchList, error) {
	return nil, searcher.ErrFastMatchesUnavailable
}

func TestStreamFallsBackToOneSnapshot(t *testing.T) {
	var got [][]string
	for r, err := range searcher.Stream(t.Context(), &fakeSearcher{items: datagraph.ItemList{th("a")}}, "x", pagination.NewPageParams(1, 50), searcher.Options{}) {
		require.NoError(t, err)
		got = append(got, titles(r.Items))
	}
	assert.Equal(t, [][]string{{"a"}}, got)
}

func TestHybridStreamPassesErrorsOnce(t *testing.T) {
	failure := errors.New("broken index")
	h := &hybridSearcher{next: &fakeSearcher{err: failure}}

	calls := 0
	for r, err := range h.SearchStream(t.Context(), "ab", pagination.NewPageParams(1, 50), searcher.Options{}) {
		calls++
		assert.Nil(t, r)
		assert.ErrorIs(t, err, failure)
	}
	assert.Equal(t, 1, calls)
}
