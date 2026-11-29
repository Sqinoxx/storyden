package push

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"github.com/Southclaws/storyden/app/resources/account/notification"
)

func TestTitlesAreShortAndDistinct(t *testing.T) {
	seen := map[string]notification.Event{}

	for _, entry := range notification.PushCatalog {
		c, ok := copies[entry.Event]
		if !assert.True(t, ok, "missing copy for %s", entry.Event) {
			continue
		}

		assert.LessOrEqual(t, utf8.RuneCountInString(c.title), 22, entry.Event.String())

		if other, dup := seen[c.title]; dup {
			t.Errorf("title %q used by %s and %s", c.title, other, entry.Event)
		}
		seen[c.title] = entry.Event
	}
}
