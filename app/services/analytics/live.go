package analytics

import (
	"sort"
	"time"

	"github.com/Southclaws/storyden/app/resources/analytics"
)

const (
	liveMinutes  = 30
	liveMember   = time.Minute
	liveGuest    = 5 * time.Minute
	livePageSize = 20

	// minLiveVisitors is how many people have to be here before the open pages
	// are shown. With fewer it would be obvious who of them reads what.
	minLiveVisitors = 3
)

type livePulse string

const (
	pulseView   livePulse = "view"
	pulseSearch livePulse = "search"
	pulseFile   livePulse = "file"
)

type liveView struct {
	page   page
	member bool
	device string
	at     time.Time
}

func (v liveView) open(now time.Time) bool {
	if v.member {
		return now.Sub(v.at) <= liveMember
	}
	return now.Sub(v.at) <= liveGuest
}

// liveState is what is going on right now. It only exists in memory and is
// never handed out per visitor.
type liveState struct {
	views   map[string]liveView
	minutes map[int64]map[livePulse]int
}

func newLiveState() liveState {
	return liveState{views: map[string]liveView{}, minutes: map[int64]map[livePulse]int{}}
}

func (l liveState) pulse(at time.Time, kind livePulse) {
	minute := at.Unix() / 60
	if l.minutes[minute] == nil {
		l.minutes[minute] = map[livePulse]int{}
	}
	l.minutes[minute][kind]++
}

func (l liveState) visit(key string, v liveView) {
	if key == "" {
		return
	}
	if _, known := l.views[key]; known || len(l.views) < maxBuffered {
		l.views[key] = v
	}
}

func (l liveState) stay(key string, now time.Time) {
	if v, ok := l.views[key]; ok {
		v.at = now
		l.views[key] = v
	}
}

// leave ignores closing a page that is not the latest one, as that was another
// tab or the page before.
func (l liveState) leave(key string, p page) {
	if v, ok := l.views[key]; ok && v.page == p {
		delete(l.views, key)
	}
}

func (l liveState) prune(now time.Time) {
	for key, v := range l.views {
		if now.Sub(v.at) > visitGap {
			delete(l.views, key)
		}
	}
	for minute := range l.minutes {
		if minute <= now.Unix()/60-liveMinutes {
			delete(l.minutes, minute)
		}
	}
}

type Live struct {
	Members int
	Guests  int
	Devices map[string]int
	Pages   []LivePage
	Minutes []LiveMinute

	// PagesHidden is set while too few people are here to show what is open.
	PagesHidden bool
}

type LivePage struct {
	Route      string
	TargetKind string
	TargetKey  string
	Label      string
	Path       string
	Count      int
}

type LiveMinute struct {
	At       time.Time
	Views    int
	Searches int
	Files    int
}

func (l liveState) snapshot(now time.Time) Live {
	out := Live{Devices: map[string]int{}, Pages: []LivePage{}}

	pages := map[page]int{}
	for _, v := range l.views {
		if !v.open(now) {
			continue
		}
		if v.member {
			out.Members++
		} else {
			out.Guests++
		}
		if v.device != "" {
			out.Devices[v.device]++
		}
		pages[v.page]++
	}

	visitors := out.Members + out.Guests
	out.PagesHidden = visitors > 0 && visitors < minLiveVisitors
	if !out.PagesHidden {
		for p, count := range pages {
			out.Pages = append(out.Pages, LivePage{
				Route: p.Route, TargetKind: p.TargetKind, TargetKey: p.TargetKey, Count: count,
			})
		}
	}
	sort.Slice(out.Pages, func(i, j int) bool {
		a, b := out.Pages[i], out.Pages[j]
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		return a.Route+a.TargetKey < b.Route+b.TargetKey
	})
	out.Pages = out.Pages[:min(len(out.Pages), livePageSize)]

	current := now.Unix() / 60
	for minute := current - liveMinutes + 1; minute <= current; minute++ {
		counts := l.minutes[minute]
		out.Minutes = append(out.Minutes, LiveMinute{
			At:       time.Unix(minute*60, 0).In(analytics.Location),
			Views:    counts[pulseView],
			Searches: counts[pulseSearch],
			Files:    counts[pulseFile],
		})
	}

	return out
}

func (v visitor) liveKey(guestKey string) string {
	if v.member {
		return v.id.String()
	}
	return guestKey
}

func (c *Collector) Live() Live {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.live.snapshot(c.now())
}
