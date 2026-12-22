// Package analytics persists usage data for the admin statistics: raw events
// and daily counters that never name a member, one activity row per member and
// day, and hourly server load.
package analytics

import (
	"math/rand/v2"
	"time"
	_ "time/tzdata"

	"github.com/rs/xid"
)

const DayFormat = "2006-01-02"

var Location = mustLoadLocation("Europe/Berlin")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func Day(t time.Time) string {
	return t.In(Location).Format(DayFormat)
}

const (
	KindPageView     = "page_view"
	KindPageTime     = "page_time"
	KindPageExit     = "page_exit"
	KindNotFound     = "not_found"
	KindOutbound     = "outbound"
	KindFilePreview  = "file_preview"
	KindFileDownload = "file_download"
	KindSearch       = "search"
	KindVital        = "vital"
	KindPushOpen     = "push_open"
)

// Event is one raw usage event. There is no field for an account on purpose.
type Event struct {
	At            time.Time
	Kind          string
	Route         string
	PreviousRoute string
	TargetKind    string
	TargetKey     string
	Label         string
	Referrer      string
	Device        string
	Audience      string
	Semester      *int
	Entry         bool
	FirstToday    bool
	Value         int64
}

type CounterKey struct {
	Day       string
	Metric    string
	Dimension string
	Key       string
}

type CounterValue struct {
	Count int64
	Sum   int64
}

type Counters map[CounterKey]CounterValue

func (c Counters) Add(k CounterKey, count, sum int64) {
	v := c[k]
	v.Count += count
	v.Sum += sum
	c[k] = v
}

type ActivityKey struct {
	AccountID xid.ID
	Day       string
}

type Activity struct {
	FirstSeenAt   time.Time
	LastSeenAt    time.Time
	ActiveSeconds int
	PageViews     int
	Visits        int
	Clients       []string
}

type ActivityRow struct {
	ActivityKey
	Activity
}

func (a Activity) Merge(b Activity) Activity {
	if a.FirstSeenAt.IsZero() || (!b.FirstSeenAt.IsZero() && b.FirstSeenAt.Before(a.FirstSeenAt)) {
		a.FirstSeenAt = b.FirstSeenAt
	}
	if b.LastSeenAt.After(a.LastSeenAt) {
		a.LastSeenAt = b.LastSeenAt
	}
	a.ActiveSeconds += b.ActiveSeconds
	a.PageViews += b.PageViews
	a.Visits += b.Visits

	seen := map[string]bool{}
	merged := []string{}
	for _, c := range append(append([]string{}, a.Clients...), b.Clients...) {
		if c != "" && !seen[c] {
			seen[c] = true
			merged = append(merged, c)
		}
	}
	a.Clients = merged

	return a
}

// coarseID is an ID that only reveals the hour. A regular xid contains the
// exact second and would let an event be matched with a member's activity.
func coarseID(at time.Time) xid.ID {
	var id xid.ID
	copy(id[:4], xid.NewWithTime(at.Truncate(time.Hour)).Bytes()[:4])
	for i := 4; i < len(id); i++ {
		id[i] = byte(rand.UintN(256))
	}
	return id
}
