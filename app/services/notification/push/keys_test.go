package push

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormaliseSubject(t *testing.T) {
	prod := url.URL{Scheme: "https", Host: "unidentists.social"}
	local := url.URL{Scheme: "http", Host: "localhost:8000"}

	cases := []struct {
		configured string
		public     url.URL
		want       string
	}{
		{"", prod, "https://unidentists.social"},
		{"", local, "noreply@example.com"},
		{"", url.URL{Scheme: "http", Host: "forum.example.org"}, "noreply@forum.example.org"},
		{"mailto:admin@unidentists.social", prod, "admin@unidentists.social"},
		{"MAILTO: admin@unidentists.social", local, "admin@unidentists.social"},
		{"admin@unidentists.social", local, "admin@unidentists.social"},
		{"https://unidentists.social/kontakt", local, "https://unidentists.social/kontakt"},
		{"http://localhost:3000", prod, "https://unidentists.social"},
	}

	for _, c := range cases {
		assert.Equal(t, c.want, normaliseSubject(c.configured, c.public), c.configured)
	}
}
