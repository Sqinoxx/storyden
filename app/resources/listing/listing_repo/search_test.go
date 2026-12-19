package listing_repo

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMatchText(t *testing.T) {
	cases := []struct {
		query string
		text  string
		want  matchKind
	}{
		{"gitarre", "Akustikgitarre Yamaha", matchExact},
		{"Gitare", "Akustikgitarre Yamaha", matchFuzzy},
		{"akustikgitrare", "Akustikgitarre Yamaha", matchFuzzy},
		{"Fahrad", "Damen Fahrrad, 28 Zoll", matchFuzzy},
		{"Kinderwagn", "Kinderwagen von Hauck", matchFuzzy},
		{"Kühlschrnak", "Kuehlschrank klein", matchFuzzy},
		{"kuhlschrank", "Kühlschrank", matchExact},
		{"strasse", "Große Straße 5", matchExact},
		{"rotes Fahrrad", "Fahrrad, Farbe: rotes Gestell", matchExact},
		{"rotes Fahrad", "Fahrrad, Farbe: rotes Gestell", matchFuzzy},
		{"blaues Fahrrad", "Fahrrad, Farbe: rotes Gestell", matchNone},
		{"Tsich", "Schreibtisch", matchFuzzy},
		{"Physiologei", "Physiologie Lehrbuch", matchFuzzy},
		{"Lampe", "Stehleuchte", matchNone},
		{"Sofa", "Sessel", matchNone},
		{"ipd", "iPad Air", matchNone},
		{"Kamera", "Spiegelreflexkamera Canon", matchExact},
		{"Camera", "Spiegelreflexkamera Canon", matchFuzzy},
	}

	for _, c := range cases {
		t.Run(c.query+"/"+c.text, func(t *testing.T) {
			assert.Equal(t, c.want, matchText(searchTerms(c.query), normaliseSearch(c.text)))
		})
	}
}

func TestApproxContains(t *testing.T) {
	a := assert.New(t)

	a.True(approxContains("fahrad", "fahrrad", 1))
	a.True(approxContains("fahrard", "fahrrad", 1))
	a.False(approxContains("fhrd", "fahrrad", 1))
	a.False(approxContains("abc", "abd", 0))
}
