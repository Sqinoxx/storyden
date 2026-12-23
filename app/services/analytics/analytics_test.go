package analytics

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/Southclaws/opt"
	"github.com/mileusna/useragent"
	"github.com/rs/xid"
	"github.com/stretchr/testify/assert"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/services/system/server_metrics"
)

const iphone = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1"

func TestResolvePage(t *testing.T) {
	id := xid.New().String()

	for raw, want := range map[string]page{
		"/":                              {Route: "/"},
		"":                               {Route: "/"},
		"/t/" + id + "-ein-titel?page=2": {"/t/[thread]", "thread", id},
		"/t/kaputt":                      {Route: "/t/[thread]"},
		"/d/vorklinik":                   {"/d/[category]", "category", "vorklinik"},
		"/l/anatomie/kopf":               {"/l/[page]", "node", "kopf"},
		"/tags/%C3%BCbung":               {"/tags/[tag]", "tag", "übung"},
		"/m/stefan":                      {Route: "/m/[member]"},
		"/invitation/geheim":             {Route: "/invitation"},
		"/password-reset/token":          {Route: "/password-reset"},
		"/wp-admin/setup.php":            {Route: otherRoute},
	} {
		assert.Equal(t, want, resolvePage(raw), raw)
	}
}

func TestResolveFile(t *testing.T) {
	id := xid.New().String()

	kind, key, ok := resolveFile("https://api.example.org/api/assets/" + id + "-skript.pdf?download=1")
	assert.True(t, ok)
	assert.Equal(t, "asset", kind)
	assert.Equal(t, id, key)

	kind, key, ok = resolveFile("/api/drive/folders/abc/files/f1/content")
	assert.True(t, ok)
	assert.Equal(t, "drive_file", kind)
	assert.Equal(t, "f1", key)

	_, _, ok = resolveFile("https://example.org/bild.png")
	assert.False(t, ok)
}

func TestCleanSearchTerm(t *testing.T) {
	assert.Equal(t, "nervus vagus", cleanSearchTerm("  Nervus   VAGUS "))
	assert.Equal(t, hiddenSearchTerm, cleanSearchTerm("max@example.org"))
	assert.Equal(t, hiddenSearchTerm, cleanSearchTerm("0176 123 456"))
	assert.Equal(t, "ws 2026", cleanSearchTerm("WS 2026"))
}

type fixedSettings struct {
	settings.StatisticsServiceSettings
}

func (f fixedSettings) Get(context.Context) (*settings.Settings, error) {
	return &settings.Settings{Services: opt.New(settings.ServiceSettings{Statistics: opt.New(f.StatisticsServiceSettings)})}, nil
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func testCollector(s settings.StatisticsServiceSettings, members ...analytics.Person) (*Collector, *clock) {
	clk := &clock{time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}
	c := newCollector(slog.Default(), nil, fixedSettings{s}, clk.now)
	c.dir.load = func(context.Context) ([]analytics.Person, error) { return members, nil }
	return c, clk
}

func (c *Collector) counted(metric, dimension, key string) int64 {
	return c.counters[analytics.CounterKey{Day: analytics.Day(c.now()), Metric: metric, Dimension: dimension, Key: key}].Count
}

func as(p analytics.Person) opt.Optional[account.AccountID] {
	return opt.New(account.AccountID(p.ID))
}

var guest = opt.NewEmpty[account.AccountID]()

func TestCollectorCountsPageViewsWithoutNamingAnybody(t *testing.T) {
	member := analytics.Person{ID: xid.New()}
	c, clk := testCollector(settings.StatisticsServiceSettings{}, member)
	ctx := context.Background()
	ua := useragent.Parse(iphone)
	thread := "/t/" + xid.New().String() + "-titel"

	view := func(e Entry) {
		e.Type = analytics.KindPageView
		c.Ingest(ctx, as(member), "1.2.3.4", ua, Report{Events: []Entry{e}})
	}
	view(Entry{Path: thread, First: true, Referrer: "https://www.google.com/search?q=x"})
	clk.advance(time.Minute)
	view(Entry{Path: thread, Previous: "/"})

	assert.EqualValues(t, 2, c.counted("page_view", "", ""))
	assert.EqualValues(t, 2, c.counted("page_view", "route", "/t/[thread]"))
	assert.EqualValues(t, 1, c.counted("page_view", "path", "/>/t/[thread]"))
	assert.EqualValues(t, 1, c.counted("visit", "", ""))
	assert.EqualValues(t, 1, c.counted("visit", "referrer", "google.com"))
	assert.EqualValues(t, 1, c.counted("page_reader", "thread", c.events[0].TargetKey))
	assert.Equal(t, "mobile", c.events[0].Device)
	assert.Nil(t, c.events[0].Semester)

	clk.advance(visitGap + time.Minute)
	view(Entry{Path: "/"})
	assert.EqualValues(t, 2, c.counted("visit", "", ""))

	k := analytics.ActivityKey{AccountID: member.ID, Day: analytics.Day(clk.t)}
	assert.Equal(t, 3, c.activity[k].PageViews)
	assert.Equal(t, 2, c.activity[k].Visits)
}

func TestCollectorIgnoresTeamBotsAndSwitchedOffParts(t *testing.T) {
	admin := analytics.Person{ID: xid.New(), Team: true}
	bot := analytics.Person{ID: xid.New(), Bot: true}
	ctx := context.Background()
	ua := useragent.Parse(iphone)
	report := Report{Events: []Entry{{Type: analytics.KindPageView, Path: "/"}}}

	c, _ := testCollector(settings.StatisticsServiceSettings{}, admin, bot)
	c.Ingest(ctx, as(admin), "1.2.3.4", ua, report)
	c.Ingest(ctx, as(bot), "1.2.3.4", ua, report)
	c.Ingest(ctx, guest, "1.2.3.4", useragent.Parse("Googlebot/2.1 (+http://www.google.com/bot.html)"), report)
	assert.Empty(t, c.events)
	assert.Empty(t, c.counters)
	assert.Len(t, c.activity, 1, "an admin still shows up as active")

	c, _ = testCollector(settings.StatisticsServiceSettings{IncludeTeam: opt.New(true)}, admin)
	c.Ingest(ctx, as(admin), "1.2.3.4", ua, report)
	assert.Len(t, c.events, 1)

	c, _ = testCollector(settings.StatisticsServiceSettings{Enabled: opt.New(false)}, admin)
	c.Ingest(ctx, guest, "1.2.3.4", ua, report)
	c.Heartbeat(ctx, account.AccountID(admin.ID), 1)
	c.Search(ctx, guest, "1.2.3.4", ua, "search", "anatomie", 3)
	c.Login(ctx, "password")
	assert.Empty(t, c.events)
	assert.Empty(t, c.counters)
	assert.Empty(t, c.peaks)
	assert.Empty(t, c.activity)
	assert.Empty(t, c.searches)
}

func TestCollectorMeasuresTimeOnceAcrossTabs(t *testing.T) {
	member := analytics.Person{ID: xid.New()}
	c, clk := testCollector(settings.StatisticsServiceSettings{}, member)

	beat := func(d time.Duration) {
		clk.advance(d)
		c.Heartbeat(context.Background(), account.AccountID(member.ID), 4)
	}
	beat(0)
	beat(10 * time.Second)
	beat(10 * time.Second)
	beat(10 * time.Minute)
	beat(20 * time.Second)

	k := analytics.ActivityKey{AccountID: member.ID, Day: analytics.Day(clk.t)}
	assert.Equal(t, 40, c.activity[k].ActiveSeconds)
	assert.EqualValues(t, 4, c.peaks[analytics.CounterKey{Day: k.Day, Metric: "online_peak"}].Count)
}

func TestCollectorCountsTypingAsOneSearch(t *testing.T) {
	c, clk := testCollector(settings.StatisticsServiceSettings{})
	ua := useragent.Parse(iphone)
	search := func(q string, results int) {
		c.Search(context.Background(), guest, "1.2.3.4", ua, "quick", q, results)
		clk.advance(time.Second)
	}
	settle := func() {
		clk.advance(searchSettle)
		for key, s := range c.searches {
			c.commitSearch(key, s)
		}
	}

	search("an", 50)
	search("anat", 9)
	search("anatomie", 7)
	settle()
	assert.EqualValues(t, 1, c.counted("search", "", ""))
	assert.Equal(t, "anatomie", c.events[0].Label)

	search("anatomie", 7)
	settle()
	assert.EqualValues(t, 1, c.counted("search", "", ""), "the same term again is no new search")

	search("xyz", 0)
	search("physik", 1)
	settle()
	assert.EqualValues(t, 3, c.counted("search", "", ""))
	assert.EqualValues(t, 1, c.counted("search_empty", "", ""))
}

func TestCollectorKeepsSmallLayoutShifts(t *testing.T) {
	c, _ := testCollector(settings.StatisticsServiceSettings{})
	c.Ingest(context.Background(), guest, "1.2.3.4", useragent.Parse(iphone), Report{Events: []Entry{
		{Type: analytics.KindVital, Path: "/", Name: "CLS", Rating: "good", Value: 0.05},
		{Type: analytics.KindVital, Path: "/", Name: "Evil", Rating: "good", Value: 1},
	}})
	assert.Len(t, c.events, 1)
	assert.EqualValues(t, 50, c.events[0].Value)
}

func TestTally(t *testing.T) {
	member, bot := xid.New(), xid.New()
	ppl := newPeople([]analytics.Person{{ID: member}, {ID: bot, Bot: true}})
	lateEvening := time.Date(2026, 6, 30, 22, 30, 0, 0, time.UTC)

	out := tally("login", []analytics.Occurrence{
		{At: lateEvening, AccountID: member},
		{At: lateEvening, AccountID: bot},
	}, ppl)

	assert.EqualValues(t, 1, out[analytics.CounterKey{Day: "2026-07-01", Metric: "login"}].Count, "days follow German time")
	assert.EqualValues(t, 1, out[analytics.CounterKey{Day: "2026-07-01", Metric: "login", Dimension: "hour", Key: "0"}].Count)
	assert.EqualValues(t, 1, out[analytics.CounterKey{Day: "2026-07-01", Metric: "login", Dimension: "semester", Key: "unknown"}].Count)
}

func TestTallyActivity(t *testing.T) {
	a, b := xid.New(), xid.New()
	ppl := newPeople([]analytics.Person{{ID: a}, {ID: b}})
	row := func(id xid.ID, day string, seconds int, clients ...string) analytics.ActivityRow {
		return analytics.ActivityRow{
			ActivityKey: analytics.ActivityKey{AccountID: id, Day: day},
			Activity:    analytics.Activity{ActiveSeconds: seconds, Clients: clients},
		}
	}

	out := tallyActivity([]analytics.ActivityRow{
		row(a, "2026-12-01", 60, "mobile|Safari|iOS|app", "mobile|Safari|iOS|browser"),
		row(b, "2026-12-01", 30),
		row(a, "2026-12-09", 10),
	}, ppl, time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC))

	get := func(day, metric, dimension, key string) analytics.CounterValue {
		return out[analytics.CounterKey{Day: day, Metric: metric, Dimension: dimension, Key: key}]
	}
	assert.Equal(t, analytics.CounterValue{Count: 2, Sum: 90}, get("2026-12-01", "active", "", ""))
	assert.EqualValues(t, 1, get("2026-12-01", "active", "device", "mobile").Count)
	assert.EqualValues(t, 1, get("2026-12-01", "active", "mode", "app").Count)
	assert.EqualValues(t, 2, get("2026-12-07", "active_7d", "", "").Count)
	assert.EqualValues(t, 0, get("2026-12-08", "active_7d", "", "").Count)
	assert.EqualValues(t, 1, get("2026-12-10", "active_7d", "", "").Count)
	assert.EqualValues(t, 2, get("2026-12-10", "active_30d", "", "").Count)
}

func TestServerHours(t *testing.T) {
	base := time.Date(2026, 12, 1, 9, 59, 50, 0, time.UTC)
	temp := 60.0
	snapshot := server_metrics.Snapshot{History: []server_metrics.Point{
		{Time: base.Add(-time.Minute), CPU: 100},
		{Time: base, CPU: 10, RPS: 2, NetIn: 100, TemperatureC: &temp},
		{Time: base.Add(5 * time.Second), CPU: 30, RPS: 4, NetIn: 100},
		{Time: base.Add(10 * time.Second), CPU: 50},
	}}

	hours := serverHours(snapshot, base.Add(-time.Minute))

	assert.Len(t, hours, 2)
	assert.Equal(t, 2, hours[0].Samples)
	assert.InDelta(t, 20, hours[0].CPUAvg, 0.001)
	assert.InDelta(t, 30, hours[0].CPUMax, 0.001)
	assert.EqualValues(t, 30, hours[0].Requests)
	assert.EqualValues(t, 1000, hours[0].NetInBytes)
	assert.Equal(t, 1, hours[0].TemperatureSamples)
	assert.InDelta(t, 50, hours[1].CPUAvg, 0.001)
}

func TestLiveNeverGivesAwayWhoReadsWhat(t *testing.T) {
	member := analytics.Person{ID: xid.New()}
	admin := analytics.Person{ID: xid.New(), Team: true}
	c, clk := testCollector(settings.StatisticsServiceSettings{}, member, admin)
	ctx := context.Background()
	ua := useragent.Parse(iphone)
	send := func(who opt.Optional[account.AccountID], guestKey, kind, path string) {
		c.Ingest(ctx, who, guestKey, ua, Report{Events: []Entry{{Type: kind, Path: path}}})
	}

	send(as(member), "", analytics.KindPageView, "/drive")
	send(as(admin), "", analytics.KindPageView, "/admin")
	send(guest, "a", analytics.KindPageView, "/")

	live := c.Live()
	assert.Equal(t, 1, live.Members, "admins are not counted")
	assert.Equal(t, 1, live.Guests)
	assert.True(t, live.PagesHidden)
	assert.Empty(t, live.Pages)

	send(guest, "b", analytics.KindPageView, "/")
	live = c.Live()
	assert.False(t, live.PagesHidden)
	assert.Equal(t, []LivePage{{Route: "/", Count: 2}, {Route: "/drive", Count: 1}}, live.Pages)
	assert.Len(t, live.Minutes, liveMinutes)
	assert.Equal(t, 3, live.Minutes[liveMinutes-1].Views)

	send(guest, "b", analytics.KindPageExit, "/t")
	assert.Equal(t, 2, c.Live().Guests, "closing another tab changes nothing")
	send(guest, "b", analytics.KindPageExit, "/")
	assert.Equal(t, 1, c.Live().Guests)

	clk.advance(2 * time.Minute)
	assert.Equal(t, 0, c.Live().Members, "no sign of life")
	c.Heartbeat(ctx, account.AccountID(member.ID), 1)
	assert.Equal(t, 1, c.Live().Members)
}

func TestSearchTerms(t *testing.T) {
	terms, unanswered, total := searchTerms(
		[]analytics.LabelCount{{Label: "anatomie", Count: 4, Sum: 20}, {Label: "physikum", Count: 6, Sum: 3}},
		[]analytics.LabelCount{{Label: "physikum", Count: 5}},
	)
	assert.EqualValues(t, 10, total)
	assert.Equal(t, "physikum", terms[0].Term)
	assert.InDelta(t, 5, terms[1].Results, 0.001)
	assert.Len(t, unanswered, 1)
	assert.EqualValues(t, 5, unanswered[0].Empty)
}

func TestPageRowsJoinIDAndSlug(t *testing.T) {
	label := analytics.Label{ID: "1", Name: "Kopf", Path: "/l/kopf"}
	rows, total := pageRows(map[string]map[string]analytics.CounterValue{
		"page_view": {"1": {Count: 2}, "kopf": {Count: 3}, "weg": {Count: 1}},
		"page_time": {"1": {Count: 1, Sum: 4000}, "kopf": {Count: 1, Sum: 2000}},
	}, map[string]analytics.CounterValue{"kopf": {Count: 7}}, true, map[string]analytics.Label{"1": label, "kopf": label})

	assert.EqualValues(t, 6, total)
	assert.Len(t, rows, 2)
	assert.EqualValues(t, 5, rows[0].Views)
	assert.InDelta(t, 3, rows[0].Seconds, 0.001)
	assert.EqualValues(t, 7, *rows[0].PreviousViews)
	assert.Equal(t, "weg", rows[1].Key)
}

func TestStorageForecast(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	files := []analytics.File{
		{Size: 600, CreatedAt: now.AddDate(0, 0, -10)},
		{Size: 400, CreatedAt: now.AddDate(0, 0, -1)},
	}
	server := &analytics.ServerHour{DiskUsedBytes: 5000, DiskTotalBytes: 6000}

	got := storageOf(files, []string{"2026-12-09", "2026-12-10", "2026-12-11"}, server, now)

	assert.EqualValues(t, 1000, got.Bytes)
	assert.Equal(t, []StoragePoint{{"2026-12-09", 600}, {"2026-12-10", 1000}, {"2026-12-11", 1000}}, got.Points)
	assert.InDelta(t, 100, got.BytesPerDay, 0.001)
	assert.Equal(t, 10, *got.FullInDays)

	assert.Nil(t, storageOf(nil, []string{"2026-12-11"}, server, now).FullInDays)
}
