package notification

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func declaredEvents(t *testing.T) []string {
	t.Helper()

	f, err := parser.ParseFile(token.NewFileSet(), "event.go", nil, 0)
	require.NoError(t, err)

	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		vs, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		if id, ok := vs.Type.(*ast.Ident); !ok || id.Name != "eventEnum" {
			return true
		}
		for _, v := range vs.Values {
			lit, ok := v.(*ast.BasicLit)
			require.True(t, ok)
			s, err := strconv.Unquote(lit.Value)
			require.NoError(t, err)
			out = append(out, s)
		}
		return true
	})
	return out
}

func TestPushCatalogCoversEveryEvent(t *testing.T) {
	events := declaredEvents(t)
	require.NotEmpty(t, events)

	for _, raw := range events {
		e, err := NewEvent(raw)
		require.NoError(t, err)
		_, ok := LookupPushCatalog(e)
		if slices.Contains(PushExcluded, e) {
			assert.False(t, ok, "excluded event %q listed in push catalog", raw)
			continue
		}
		assert.True(t, ok, "event %q missing from push catalog", raw)
	}

	seen := map[Event]bool{}
	for _, c := range PushCatalog {
		assert.False(t, seen[c.Event], "event %q listed twice", c.Event)
		seen[c.Event] = true
	}
	assert.Len(t, PushCatalog, len(events)-len(PushExcluded))
}

func TestPushPreferencesEnabled(t *testing.T) {
	requested, _ := LookupPushCatalog(EventAccessRequested)
	offer, _ := LookupPushCatalog(EventListingOfferReceived)
	warning, _ := LookupPushCatalog(EventWarningIssued)

	empty := PushPreferences{}
	assert.False(t, empty.Enabled(requested))
	assert.True(t, empty.Enabled(offer))

	expiring, _ := LookupPushCatalog(EventListingExpiring)
	priceDropped, _ := LookupPushCatalog(EventListingPriceDropped)
	reply, _ := LookupPushCatalog(EventThreadReply)
	assert.False(t, empty.Enabled(expiring))
	assert.False(t, empty.Enabled(priceDropped))
	assert.True(t, empty.Enabled(reply))

	custom := PushPreferences{
		EventAccessRequested.String():      true,
		EventListingOfferReceived.String(): false,
		EventWarningIssued.String():        false,
	}
	assert.True(t, custom.Enabled(requested))
	assert.False(t, custom.Enabled(offer))
	assert.True(t, custom.Enabled(warning))
}
