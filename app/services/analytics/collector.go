// Package analytics collects usage data for the admin statistics. Requests only
// touch memory, everything is written in batches by a background job.
//
// What a member reads, searches or downloads is stored without their name. Only
// how long and on which device they were here is kept per member and day.
package analytics

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Southclaws/opt"
	"github.com/mileusna/useragent"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/internal/infrastructure/ai"
)

const (
	flushInterval  = 15 * time.Second
	settingsTTL    = 15 * time.Second
	visitGap       = 30 * time.Minute
	heartbeatGap   = time.Minute
	searchSettle   = 15 * time.Second
	searchRepeat   = 10 * time.Minute
	maxBuffered    = 20_000
	maxPerRequest  = 50
	maxPageTime    = 30 * time.Minute
	maxVital       = 120_000
	maxOnlineAlive = 24 * time.Hour

	// clsScale stores the layout shift, usually below 1, as thousandths.
	clsScale = 1000
)

// Report is what a browser sends about what happened on the page.
type Report struct {
	Standalone bool    `json:"s"`
	Events     []Entry `json:"e"`
}

type Entry struct {
	Type     string  `json:"t"`
	Path     string  `json:"p"`
	Previous string  `json:"f"`
	Referrer string  `json:"r"`
	URL      string  `json:"u"`
	Name     string  `json:"n"`
	Rating   string  `json:"q"`
	Value    float64 `json:"v"`
	First    bool    `json:"i"`
}

type settingsReader interface {
	Get(ctx context.Context) (*settings.Settings, error)
}

type pendingSearch struct {
	term    string
	results int
	source  string
	person  person
	member  bool
	device  string
	at      time.Time
}

type Collector struct {
	logger   *slog.Logger
	repo     *analytics.Repository
	settings settingsReader
	dir      *directory
	now      func() time.Time

	configMu sync.Mutex
	config   settings.Statistics
	configAt time.Time

	mu         sync.Mutex
	events     []analytics.Event
	counters   analytics.Counters
	peaks      analytics.Counters
	activity   map[analytics.ActivityKey]analytics.Activity
	lastSeen   map[xid.ID]time.Time
	lastBeat   map[xid.ID]time.Time
	seen       map[string]struct{}
	seenDay    string
	searches   map[string]pendingSearch
	lastSearch map[string]pendingSearch
	live       liveState
	dropped    int
}

func NewCollector(logger *slog.Logger, repo *analytics.Repository, set *settings.SettingsRepository) *Collector {
	c := newCollector(logger, repo, set, time.Now)
	c.dir.load = repo.People
	return c
}

func newCollector(logger *slog.Logger, repo *analytics.Repository, set settingsReader, now func() time.Time) *Collector {
	return &Collector{
		logger:     logger,
		repo:       repo,
		settings:   set,
		dir:        &directory{now: now},
		now:        now,
		counters:   analytics.Counters{},
		peaks:      analytics.Counters{},
		activity:   map[analytics.ActivityKey]analytics.Activity{},
		lastSeen:   map[xid.ID]time.Time{},
		lastBeat:   map[xid.ID]time.Time{},
		seen:       map[string]struct{}{},
		searches:   map[string]pendingSearch{},
		lastSearch: map[string]pendingSearch{},
		live:       newLiveState(),
	}
}

// Config is cached because reading settings triggers a database query.
func (c *Collector) Config(ctx context.Context) settings.Statistics {
	c.configMu.Lock()
	defer c.configMu.Unlock()

	if !c.configAt.IsZero() && c.now().Sub(c.configAt) < settingsTTL {
		return c.config
	}

	s, err := c.settings.Get(ctx)
	if err != nil {
		return c.config
	}

	c.config = s.Statistics()
	c.configAt = c.now()
	return c.config
}

// ForgetConfig makes changed settings take effect at once.
func (c *Collector) ForgetConfig() {
	c.configMu.Lock()
	defer c.configMu.Unlock()
	c.configAt = time.Time{}
}

type visitor struct {
	id       xid.ID
	member   bool
	person   person
	device   string
	client   string
	semester *int
}

func (v visitor) audience() string {
	if v.member {
		return audienceMember
	}
	return audienceGuest
}

func (c *Collector) visitor(ctx context.Context, cfg settings.Statistics, accountID opt.Optional[account.AccountID], ua useragent.UserAgent, standalone bool) (visitor, bool) {
	if ua.Bot {
		return visitor{}, false
	}

	v := visitor{}
	if id, ok := accountID.Get(); ok {
		p, known := c.dir.lookup(ctx, xid.ID(id))
		if !known || p.bot || p.deleted {
			return visitor{}, false
		}
		v.id, v.member, v.person = xid.ID(id), true, p
		v.semester = c.dir.anonymousSemester(p)
	}

	if cfg.Devices {
		v.device = deviceClass(ua)
		v.client = clientName(ua, v.device, standalone)
	}

	return v, true
}

func deviceClass(ua useragent.UserAgent) string {
	switch {
	case ua.Tablet:
		return "tablet"
	case ua.Mobile:
		return "mobile"
	case ua.Desktop:
		return "desktop"
	default:
		return "other"
	}
}

func clientName(ua useragent.UserAgent, device string, standalone bool) string {
	mode := "browser"
	if standalone {
		mode = "app"
	}
	part := func(s string) string {
		s = strings.ReplaceAll(clip(strings.TrimSpace(s), 40), "|", "")
		if s == "" {
			return "other"
		}
		return s
	}
	return strings.Join([]string{device, part(ua.Name), part(ua.OS), mode}, "|")
}

// Ingest notes what happened in a browser. The guest key only tells guests apart
// who are here at the same moment and never leaves memory.
func (c *Collector) Ingest(ctx context.Context, accountID opt.Optional[account.AccountID], guestKey string, ua useragent.UserAgent, r Report) {
	cfg := c.Config(ctx)
	if !cfg.Enabled || len(r.Events) == 0 {
		return
	}

	v, ok := c.visitor(ctx, cfg, accountID, ua, r.Standalone)
	if !ok {
		return
	}

	anonymous := !v.person.team || cfg.IncludeTeam
	now := c.now()

	c.mu.Lock()
	defer c.mu.Unlock()

	for _, e := range r.Events[:min(len(r.Events), maxPerRequest)] {
		if e.Type == analytics.KindPageView {
			c.countVisit(cfg, v, e, now, anonymous)
		}
		if e.Type == analytics.KindPushOpen {
			if cfg.Notifications {
				c.count(now, "push_open", "", 0)
			}
			continue
		}
		if anonymous {
			c.record(cfg, v, e, now)
			c.follow(cfg, v, v.liveKey(guestKey), e, now)
		}
	}
}

func (c *Collector) follow(cfg settings.Statistics, v visitor, key string, e Entry, now time.Time) {
	switch e.Type {
	case analytics.KindPageView:
		if cfg.Pages {
			c.live.pulse(now, pulseView)
			c.live.visit(key, liveView{page: resolvePage(e.Path), member: v.member, device: v.device, at: now})
		}
	case analytics.KindPageExit:
		c.live.leave(key, resolvePage(e.Path))
	case analytics.KindFilePreview, analytics.KindFileDownload:
		if _, _, ok := resolveFile(e.URL); ok && cfg.Files {
			c.live.pulse(now, pulseFile)
		}
	}
}

// countVisit notes that somebody is here. A visit starts when a member was away
// for a while, or for guests when they open the first page.
func (c *Collector) countVisit(cfg settings.Statistics, v visitor, e Entry, now time.Time, anonymous bool) {
	visit := !v.member && e.First

	if v.member {
		visit = c.touch(v.id, now)
		if cfg.Activity {
			delta := analytics.Activity{FirstSeenAt: now, LastSeenAt: now, PageViews: 1}
			if visit {
				delta.Visits = 1
			}
			if v.client != "" {
				delta.Clients = []string{v.client}
			}
			c.addActivity(v.id, now, delta)
		}
	}

	if visit && anonymous && cfg.Pages {
		c.countAnonymous(now, "visit", v, 0)
		if v.client != "" {
			parts := strings.Split(v.client, "|")
			c.add(now, "visit", "browser", parts[1], 1, 0)
			c.add(now, "visit", "os", parts[2], 1, 0)
			c.add(now, "visit", "mode", parts[3], 1, 0)
		}
		if host := resolveHost(e.Referrer); host != "" {
			c.add(now, "visit", "referrer", host, 1, 0)
		}
		c.add(now, "visit", "entry", resolvePage(e.Path).Route, 1, 0)
	}
}

func (c *Collector) touch(id xid.ID, now time.Time) bool {
	last, ok := c.lastSeen[id]
	c.lastSeen[id] = now
	return !ok || now.Sub(last) > visitGap
}

func (c *Collector) addActivity(id xid.ID, now time.Time, delta analytics.Activity) {
	k := analytics.ActivityKey{AccountID: id, Day: analytics.Day(now)}
	c.activity[k] = c.activity[k].Merge(delta)
}

func (c *Collector) record(cfg settings.Statistics, v visitor, e Entry, now time.Time) {
	p := resolvePage(e.Path)

	event := analytics.Event{
		At:         now,
		Kind:       e.Type,
		Route:      p.Route,
		TargetKind: p.TargetKind,
		TargetKey:  p.TargetKey,
		Device:     v.device,
		Audience:   v.audience(),
		Semester:   v.semester,
	}

	switch e.Type {
	case analytics.KindPageView:
		if !cfg.Pages {
			return
		}
		event.Entry = e.First
		event.Referrer = resolveHost(e.Referrer)
		if e.Previous != "" {
			event.PreviousRoute = resolvePage(e.Previous).Route
		}
		event.FirstToday = c.firstToday(v, now, e.Type, p.Route, p.TargetKey)

		c.countAnonymous(now, e.Type, v, 0)
		c.add(now, e.Type, "route", p.Route, 1, 0)
		if p.TargetKind != "" {
			c.add(now, e.Type, p.TargetKind, p.TargetKey, 1, 0)
			if event.FirstToday {
				c.add(now, "page_reader", p.TargetKind, p.TargetKey, 1, 0)
			}
		}
		if event.PreviousRoute != "" {
			c.add(now, e.Type, "path", event.PreviousRoute+">"+p.Route, 1, 0)
		}

	case analytics.KindPageTime:
		if !cfg.Pages || e.Value <= 0 {
			return
		}
		event.Value = int64(min(e.Value, float64(maxPageTime.Milliseconds())))
		c.countAnonymous(now, e.Type, v, event.Value)
		c.add(now, e.Type, "route", p.Route, 1, event.Value)
		if p.TargetKind != "" {
			c.add(now, e.Type, p.TargetKind, p.TargetKey, 1, event.Value)
		}

	case analytics.KindPageExit:
		if !cfg.Pages {
			return
		}
		c.add(now, e.Type, "", "", 1, 0)
		c.add(now, e.Type, "route", p.Route, 1, 0)

	case analytics.KindNotFound:
		if !cfg.Pages {
			return
		}
		if p.Route == otherRoute || p.TargetKind != "" {
			path, _, _ := strings.Cut(e.Path, "?")
			event.Label = clip(path, maxKeyRunes)
		}
		c.add(now, e.Type, "", "", 1, 0)

	case analytics.KindOutbound:
		if !cfg.Pages {
			return
		}
		event.Label = resolveHost(e.URL)
		if event.Label == "" {
			return
		}
		c.add(now, e.Type, "", "", 1, 0)
		c.add(now, e.Type, "host", event.Label, 1, 0)

	case analytics.KindFilePreview, analytics.KindFileDownload:
		if !cfg.Files {
			return
		}
		kind, key, ok := resolveFile(e.URL)
		if !ok {
			return
		}
		event.TargetKind, event.TargetKey = kind, key
		event.FirstToday = c.firstToday(v, now, e.Type, kind, key)
		c.countAnonymous(now, e.Type, v, 0)
		c.add(now, e.Type, kind, key, 1, 0)

	case analytics.KindVital:
		name, rating := strings.ToUpper(e.Name), strings.ToLower(e.Rating)
		if !cfg.Performance || !vitals[name] || !ratings[rating] || e.Value < 0 {
			return
		}
		value := e.Value
		if name == "CLS" {
			value *= clsScale
		}
		event.Label = name
		event.Value = int64(min(value, maxVital))
		event.TargetKind, event.TargetKey = "", ""
		c.add(now, e.Type, name, rating, 1, event.Value)
		if v.device != "" {
			c.add(now, e.Type, name+"_device", v.device, 1, event.Value)
		}

	default:
		return
	}

	c.push(event)
}

var (
	vitals  = map[string]bool{"LCP": true, "INP": true, "CLS": true, "TTFB": true, "FCP": true}
	ratings = map[string]bool{"good": true, "needs-improvement": true, "poor": true}
)

func (c *Collector) push(e analytics.Event) {
	if len(c.events) >= maxBuffered {
		c.dropped++
		return
	}
	c.events = append(c.events, e)
}

// firstToday tells whether a member opens something for the first time today.
// Who it was only lives in memory, the stored event just says yes or no.
func (c *Collector) firstToday(v visitor, now time.Time, parts ...string) bool {
	if !v.member {
		return false
	}
	if day := analytics.Day(now); c.seenDay != day {
		c.seenDay = day
		c.seen = map[string]struct{}{}
	}

	k := v.id.String() + "\x00" + strings.Join(parts, "\x00")
	if _, ok := c.seen[k]; ok || len(c.seen) >= maxBuffered*5 {
		return false
	}
	c.seen[k] = struct{}{}
	return true
}

func (c *Collector) add(now time.Time, metric, dimension, key string, count, sum int64) {
	k := analytics.CounterKey{Day: analytics.Day(now), Metric: metric, Dimension: dimension, Key: key}
	if _, ok := c.counters[k]; !ok && len(c.counters) >= maxBuffered {
		c.dropped++
		return
	}
	c.counters.Add(k, count, sum)
}

func (c *Collector) count(now time.Time, metric, label string, sum int64) {
	c.add(now, metric, "", "", 1, sum)
	c.add(now, metric, "hour", hourKey(now), 1, sum)
	if label != "" {
		c.add(now, metric, "label", label, 1, sum)
	}
}

func (c *Collector) countAnonymous(now time.Time, metric string, v visitor, sum int64) {
	c.count(now, metric, "", sum)
	c.add(now, metric, "audience", v.audience(), 1, sum)
	if v.device != "" {
		c.add(now, metric, "device", v.device, 1, sum)
	}
	if v.semester != nil {
		c.add(now, metric, "semester", semesterKey(*v.semester, true), 1, sum)
	}
}

func hourKey(t time.Time) string {
	return strconv.Itoa(t.In(analytics.Location).Hour())
}

// Heartbeat measures how long a member is here. Several open tabs do not count
// twice because only the time since the last sign of life is added.
func (c *Collector) Heartbeat(ctx context.Context, accountID account.AccountID, online int) {
	cfg := c.Config(ctx)
	if !cfg.Enabled {
		return
	}

	id := xid.ID(accountID)
	p, known := c.dir.lookup(ctx, id)
	now := c.now()

	c.mu.Lock()
	defer c.mu.Unlock()

	c.live.stay(id.String(), now)

	if cfg.Activity && known && !p.bot && !p.deleted {
		delta := analytics.Activity{FirstSeenAt: now, LastSeenAt: now}
		if last, ok := c.lastBeat[id]; ok {
			if gap := now.Sub(last); gap > 0 && gap <= heartbeatGap {
				delta.ActiveSeconds = int(gap.Round(time.Second).Seconds())
			}
		}
		c.lastBeat[id] = now
		if _, ok := c.lastSeen[id]; ok {
			c.lastSeen[id] = now
		}
		c.addActivity(id, now, delta)
	}

	if cfg.Pages {
		c.raise(now, "online_peak", "", "", int64(online))
		c.raise(now, "online_peak", "hour", hourKey(now), int64(online))
	}
}

func (c *Collector) raise(now time.Time, metric, dimension, key string, value int64) {
	k := analytics.CounterKey{Day: analytics.Day(now), Metric: metric, Dimension: dimension, Key: key}
	if value > c.peaks[k].Count {
		c.peaks[k] = analytics.CounterValue{Count: value}
	}
}

// Search waits until a member stopped typing, so "an", "ana", "anatomie" counts
// as one search. The caller key never leaves memory.
func (c *Collector) Search(ctx context.Context, accountID opt.Optional[account.AccountID], guestKey string, ua useragent.UserAgent, source, raw string, results int) {
	cfg := c.Config(ctx)
	term := cleanSearchTerm(raw)
	if !cfg.Search || len([]rune(term)) < 2 {
		return
	}

	v, ok := c.visitor(ctx, cfg, accountID, ua, false)
	if !ok || (v.person.team && !cfg.IncludeTeam) {
		return
	}

	key := guestKey
	if v.member {
		key = v.id.String()
	}
	next := pendingSearch{
		term: term, results: results, source: source,
		person: v.person, member: v.member, device: v.device, at: c.now(),
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if last, ok := c.lastSearch[key]; ok && last.term == term && next.at.Sub(last.at) < searchRepeat {
		return
	}
	if old, ok := c.searches[key]; ok && !sameSearch(old, next) {
		c.commitSearch(key, old)
	}
	if len(c.searches) < maxBuffered {
		c.searches[key] = next
	}
}

func sameSearch(old, next pendingSearch) bool {
	if next.at.Sub(old.at) >= searchSettle {
		return old.term == next.term
	}
	return strings.HasPrefix(next.term, old.term) || strings.HasPrefix(old.term, next.term)
}

func (c *Collector) commitSearch(key string, s pendingSearch) {
	delete(c.searches, key)
	c.lastSearch[key] = s

	v := visitor{member: s.member, person: s.person, device: s.device}
	if s.member {
		v.semester = c.dir.anonymousSemester(s.person)
	}

	c.live.pulse(s.at, pulseSearch)
	c.countAnonymous(s.at, analytics.KindSearch, v, int64(s.results))
	c.add(s.at, analytics.KindSearch, "source", s.source, 1, 0)
	if s.results == 0 {
		c.count(s.at, "search_empty", "", 0)
	}

	c.push(analytics.Event{
		At:       s.at,
		Kind:     analytics.KindSearch,
		Route:    s.source,
		Label:    s.term,
		Device:   s.device,
		Audience: v.audience(),
		Semester: v.semester,
		Value:    int64(s.results),
	})
}

func (c *Collector) Login(ctx context.Context, method string) {
	if c.Config(ctx).Logins {
		c.countLocked("login_method", method, 0)
	}
}

func (c *Collector) LoginFailed(ctx context.Context, method string, locked bool) {
	if !c.Config(ctx).Logins {
		return
	}
	if locked {
		c.countLocked("login_locked", method, 0)
		return
	}
	c.countLocked("login_failed", method, 0)
}

func (c *Collector) NotificationsRead(ctx context.Context, n int) {
	if n > 0 && c.Config(ctx).Notifications {
		c.mu.Lock()
		defer c.mu.Unlock()
		now := c.now()
		c.add(now, "notification_read", "", "", int64(n), 0)
		c.add(now, "notification_read", "hour", hourKey(now), int64(n), 0)
	}
}

func (c *Collector) Push(ctx context.Context, event string, delivered bool) {
	if !c.Config(ctx).Notifications {
		return
	}
	metric := "push_sent"
	if !delivered {
		metric = "push_failed"
	}
	c.countLocked(metric, event, 0)
}

func (c *Collector) AI(u ai.Usage) {
	if !c.Config(context.Background()).AI {
		return
	}
	feature := u.Feature
	if feature == "" {
		feature = "other"
	}

	metric := "ai"
	switch u.Outcome {
	case ai.OutcomeFailed:
		metric = "ai_failed"
	case ai.OutcomeBusy:
		metric = "ai_busy"
	case ai.OutcomeCancelled:
		metric = "ai_cancelled"
	}
	c.countLocked(metric, feature, u.Duration.Milliseconds())
}

func (c *Collector) countLocked(metric, label string, sum int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count(c.now(), metric, label, sum)
}

// Flush writes everything collected so far. A batch that fails is dropped, as
// writing it again could count parts of it twice.
func (c *Collector) Flush(ctx context.Context, final bool) {
	now := c.now()

	c.mu.Lock()
	for key, s := range c.searches {
		if final || now.Sub(s.at) >= searchSettle {
			c.commitSearch(key, s)
		}
	}
	for key, s := range c.lastSearch {
		if now.Sub(s.at) >= searchRepeat {
			delete(c.lastSearch, key)
		}
	}
	for id, at := range c.lastSeen {
		if now.Sub(at) > maxOnlineAlive {
			delete(c.lastSeen, id)
		}
	}
	for id, at := range c.lastBeat {
		if now.Sub(at) > heartbeatGap {
			delete(c.lastBeat, id)
		}
	}

	c.live.prune(now)

	events, counters, peaks, activity, dropped := c.events, c.counters, c.peaks, c.activity, c.dropped
	c.events = nil
	c.counters = analytics.Counters{}
	c.peaks = analytics.Counters{}
	c.activity = map[analytics.ActivityKey]analytics.Activity{}
	c.dropped = 0
	c.mu.Unlock()

	if dropped > 0 {
		c.logger.Warn("usage statistics buffer full, dropped entries", slog.Int("count", dropped))
	}

	c.attempt("events", func() error { return c.repo.AddEvents(ctx, events) })
	c.attempt("counters", func() error { return c.repo.AddCounters(ctx, counters) })
	c.attempt("peaks", func() error { return c.repo.RaiseCounters(ctx, peaks) })
	c.attempt("activity", func() error { return c.repo.AddActivity(ctx, activity) })
}

func (c *Collector) attempt(what string, fn func() error) {
	if err := fn(); err != nil {
		c.logger.Warn("failed to store usage statistics", slog.String("part", what), slog.String("error", err.Error()))
	}
}

// discard forgets what was collected but not written yet.
func (c *Collector) discard(scope Scope) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if scope != ScopeActivity {
		c.events = nil
		c.searches = map[string]pendingSearch{}
		c.live = newLiveState()
	}
	if scope != ScopeEvents {
		c.activity = map[analytics.ActivityKey]analytics.Activity{}
	}
	if scope == ScopeAll {
		c.counters = analytics.Counters{}
		c.peaks = analytics.Counters{}
	}
}
