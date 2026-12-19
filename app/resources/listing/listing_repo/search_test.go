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
		{"Gitare", "Akustikgitarre Yamaha", matchExact},
		{"Gitrre", "Akustikgitarre Yamaha", matchFuzzy},
		{"akustikgitrare", "Akustikgitarre Yamaha", matchFuzzy},
		{"Fahrad", "Damen Fahrrad, 28 Zoll", matchFuzzy},
		{"Kinderwagn", "Kinderwagen von Hauck", matchExact},
		{"Kindrwagen", "Kinderwagen von Hauck", matchFuzzy},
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
		{"Bücher", "Medizin Buch, 3. Auflage", matchExact},
		{"Stühle", "Stuhl aus Holz", matchExact},
		{"Lampen", "Schreibtischlampe", matchExact},
		{"Hosen", "Jeans Hose W32", matchExact},
		{"Schreibtischlampe", "Schreibtisch-Lampe, schwarz", matchExact},
		{"ebike", "E-Bike mit Akku", matchExact},
		{"Hose", "Hosentasche", matchExact},
		{"Rose", "Hose", matchFuzzy},
	}

	for _, c := range cases {
		t.Run(c.query+"/"+c.text, func(t *testing.T) {
			assert.Equal(t, c.want, matchText(searchTerms(c.query), newSearchText(c.text)))
		})
	}
}

func TestStemTerm(t *testing.T) {
	a := assert.New(t)

	a.Equal("buch", stemTerm("bucher"))
	a.Equal("kleid", stemTerm("kleidern"))
	a.Equal("hose", stemTerm("hosen"))
	a.Equal("hose", stemTerm("hose"))
	a.Equal("tisch", stemTerm("tische"))
}

func TestApproxContains(t *testing.T) {
	a := assert.New(t)

	a.True(approxContains("fahrad", "fahrrad", 1))
	a.True(approxContains("fahrard", "fahrrad", 1))
	a.False(approxContains("fhrd", "fahrrad", 1))
	a.False(approxContains("abc", "abd", 0))
}
