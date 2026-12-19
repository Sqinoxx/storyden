package listing_repo

import (
	"context"
	"strings"
	"unicode"

	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"
	"golang.org/x/text/unicode/norm"

	"github.com/Southclaws/storyden/app/resources/listing"
	"github.com/Southclaws/storyden/internal/ent"
	ent_listing "github.com/Southclaws/storyden/internal/ent/listing"
)

func WithIDs(ids []listing.ID) Filter {
	return func(lq *ent.ListingQuery) {
		lq.Where(ent_listing.IDIn(dt.Map(ids, func(id listing.ID) xid.ID { return xid.ID(id) })...))
	}
}

func (r *Repository) SearchIDs(ctx context.Context, q string, filters ...Filter) ([]listing.ID, error) {
	terms := searchTerms(q)
	if len(terms) == 0 {
		return nil, nil
	}

	lq := r.db.Listing.Query().Where(ent_listing.DeletedAtIsNil())
	for _, fn := range filters {
		fn(lq)
	}

	rows, err := lq.All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	exact := []listing.ID{}
	fuzzy := []listing.ID{}
	for _, row := range rows {
		parts := []string{row.Title, row.Description}
		if row.Location != nil {
			parts = append(parts, *row.Location)
		}

		switch matchText(terms, normaliseSearch(strings.Join(parts, " "))) {
		case matchExact:
			exact = append(exact, listing.ID(row.ID))
		case matchFuzzy:
			fuzzy = append(fuzzy, listing.ID(row.ID))
		}
	}

	if len(exact) > 0 {
		return exact, nil
	}
	return fuzzy, nil
}

type matchKind int

const (
	matchNone matchKind = iota
	matchFuzzy
	matchExact
)

func matchText(terms []string, text string) matchKind {
	result := matchExact
	for _, t := range terms {
		if strings.Contains(text, t) {
			continue
		}
		if approxContains(t, text, typoBudget(t)) {
			result = matchFuzzy
			continue
		}
		return matchNone
	}
	return result
}

func searchTerms(q string) []string {
	return strings.Fields(normaliseSearch(q))
}

func typoBudget(term string) int {
	n := len([]rune(term))
	switch {
	case n < 4:
		return 0
	case n < 8:
		return 1
	default:
		return 2
	}
}

var searchFolds = strings.NewReplacer("ß", "ss", "ẞ", "ss", "æ", "ae", "œ", "oe", "ø", "o", "ł", "l")

func normaliseSearch(s string) string {
	s = searchFolds.Replace(strings.ToLower(s))

	var b strings.Builder
	b.Grow(len(s))
	space := true
	for _, r := range norm.NFD.String(s) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			space = false
		case !space:
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

func approxContains(term, text string, max int) bool {
	if max == 0 {
		return false
	}

	p := []rune(term)
	t := []rune(text)
	m := len(p)

	prev2 := make([]int, m+1)
	prev := make([]int, m+1)
	cur := make([]int, m+1)
	for i := range prev {
		prev[i] = i
	}

	for j := 1; j <= len(t); j++ {
		cur[0] = 0
		for i := 1; i <= m; i++ {
			cost := 1
			if p[i-1] == t[j-1] {
				cost = 0
			}
			v := min(prev[i]+1, cur[i-1]+1, prev[i-1]+cost)
			if i > 1 && j > 1 && p[i-1] == t[j-2] && p[i-2] == t[j-1] {
				v = min(v, prev2[i-2]+1)
			}
			cur[i] = v
		}
		if cur[m] <= max {
			return true
		}
		prev2, prev, cur = prev, cur, prev2
	}

	return false
}
