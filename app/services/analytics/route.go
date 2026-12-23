package analytics

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/rs/xid"
)

type page struct {
	Route      string
	TargetKind string
	TargetKey  string
}

const (
	maxKeyRunes    = 160
	maxSearchRunes = 80
	otherRoute     = "other"
)

// staticRoutes are pages whose address says nothing beyond which page it is.
var staticRoutes = map[string]bool{
	"/": true, "/login": true, "/register": true, "/password-reset": true,
	"/reports": true, "/robots": true, "/roles": true, "/search": true,
	"/settings": true, "/suggestions": true, "/t": true, "/tags": true,
	"/trash": true, "/access": true, "/admin": true, "/c": true, "/d": true,
	"/drafts": true, "/drive": true, "/flohmarkt": true,
	"/gedankenprotokolle": true, "/impressum": true, "/l": true, "/links": true,
	"/m": true, "/new": true, "/notifications": true, "/queue": true,
	"/flohmarkt/new": true, "/admin/tags": true, "/admin/statistik": true,
}

// resolvePage reduces an address to its page and, where harmless, the content
// shown on it. Profiles, invitations, tokens and drafts keep only the page.
func resolvePage(raw string) page {
	p, _, _ := strings.Cut(raw, "?")
	p, _, _ = strings.Cut(p, "#")
	if decoded, err := url.PathUnescape(p); err == nil {
		p = decoded
	}
	p = "/" + strings.Trim(strings.TrimSpace(p), "/")

	if staticRoutes[p] {
		return page{Route: p}
	}

	segments := strings.Split(strings.TrimPrefix(p, "/"), "/")
	rest := strings.Join(segments[1:], "/")

	switch segments[0] {
	case "t":
		if len(segments) == 2 {
			if id, ok := markID(rest); ok {
				return page{"/t/[thread]", "thread", id}
			}
			return page{Route: "/t/[thread]"}
		}
	case "d":
		if len(segments) == 2 {
			return page{"/d/[category]", "category", clip(rest, maxKeyRunes)}
		}
	case "l":
		if len(segments) > 2 && segments[1] == "versions" {
			return page{Route: "/l/versions"}
		}
		if len(segments) >= 2 {
			return page{"/l/[page]", "node", clip(segments[len(segments)-1], maxKeyRunes)}
		}
	case "tags":
		if len(segments) == 2 {
			return page{"/tags/[tag]", "tag", clip(rest, maxKeyRunes)}
		}
	case "flohmarkt":
		if len(segments) == 2 {
			return page{"/flohmarkt/[listing]", "listing", clip(rest, maxKeyRunes)}
		}
		if len(segments) == 3 && segments[2] == "edit" {
			return page{Route: "/flohmarkt/[listing]/edit"}
		}
	case "drive":
		if len(segments) >= 2 {
			return page{"/drive/[folder]", "drive_folder", clip(segments[1], maxKeyRunes)}
		}
	case "gedankenprotokolle":
		return page{Route: "/gedankenprotokolle/[survey]"}
	case "m":
		return page{Route: "/m/[member]"}
	case "c":
		return page{Route: "/c/[collection]"}
	case "links":
		return page{Route: "/links/[link]"}
	case "robots", "auth", "oauth", "invitation", "password-reset":
		return page{Route: "/" + segments[0]}
	}

	return page{Route: otherRoute}
}

const encodedIDLength = 20

func markID(mark string) (string, bool) {
	if len(mark) < encodedIDLength {
		return "", false
	}
	id, err := xid.FromString(mark[:encodedIDLength])
	if err != nil {
		return "", false
	}
	return id.String(), true
}

// resolveFile finds out which file an address belongs to.
func resolveFile(raw string) (kind, key string, ok bool) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", "", false
	}

	if _, name, found := strings.Cut(u.Path, "/api/assets/"); found {
		if id, ok := markID(name); ok {
			return "asset", id, true
		}
		return "", "", false
	}

	if _, rest, found := strings.Cut(u.Path, "/api/drive/folders/"); found {
		parts := strings.Split(rest, "/")
		if len(parts) >= 3 && parts[1] == "files" && parts[2] != "" {
			return "drive_file", clip(parts[2], maxKeyRunes), true
		}
	}

	return "", "", false
}

func resolveHost(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return clip(strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."), maxKeyRunes)
}

const hiddenSearchTerm = "[ausgeblendet]"

var longNumber = regexp.MustCompile(`(\d[\s/().-]*){6,}`)

// cleanSearchTerm normalises a term and hides what looks like an email address,
// phone or matriculation number.
func cleanSearchTerm(raw string) string {
	term := strings.ToLower(strings.Join(strings.Fields(raw), " "))
	if strings.Contains(term, "@") || longNumber.MatchString(term) {
		return hiddenSearchTerm
	}
	return clip(term, maxSearchRunes)
}

func clip(s string, limit int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, ""))

	if runes := []rune(s); len(runes) > limit {
		return string(runes[:limit])
	}
	return s
}
