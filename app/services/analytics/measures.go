package analytics

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/app/resources/analytics"
)

type Unit string

const (
	UnitCount    Unit = "count"
	UnitAverage  Unit = "average"
	UnitPercent  Unit = "percent"
	UnitDuration Unit = "duration"
	UnitBytes    Unit = "bytes"
	UnitEuro     Unit = "euro"
)

type amount struct {
	metric string
	sum    bool
}

// Measure is a figure people know by name. It mirrors the measures of the
// statistics page, so goals, alerts and the weekly report show the same values.
type Measure struct {
	ID    string
	Label string
	Unit  Unit

	// Lower means that a smaller figure is the better one.
	Lower bool

	top    []amount
	bottom *amount
	scale  float64
	server func([]analytics.ServerHour) *float64
}

func counted(id, label string) Measure {
	return Measure{ID: id, Label: label, Unit: UnitCount, top: []amount{{metric: id}}}
}

func (m Measure) as(unit Unit) Measure {
	m.Unit = unit
	return m
}

func (m Measure) lower() Measure {
	m.Lower = true
	return m
}

func ratioOf(id, label string, unit Unit, top, bottom amount, scale float64) Measure {
	return Measure{ID: id, Label: label, Unit: unit, top: []amount{top}, bottom: &bottom, scale: scale}
}

func served(id, label string, unit Unit, read func([]analytics.ServerHour) *float64) Measure {
	return Measure{ID: id, Label: label, Unit: unit, Lower: true, server: read}
}

var measures = []Measure{
	counted(metricActiveMembers, "Aktive Mitglieder"),
	counted("active", "Aktive pro Tag").as(UnitAverage),
	ratioOf("active_time", "Zeit pro Tag", UnitDuration, amount{"active", true}, amount{metric: "active"}, 1),
	counted("signup", "Neue Mitglieder"),
	counted("members", "Mitglieder gesamt"),
	counted("login", "Anmeldungen"),
	counted("online_peak", "Gleichzeitig online"),

	counted("visit", "Besuche"),
	counted("page_view", "Seitenaufrufe"),
	ratioOf("pages_per_visit", "Seiten pro Besuch", UnitAverage, amount{metric: "page_view"}, amount{metric: "visit"}, 1),
	ratioOf("read_time", "Zeit pro Seite", UnitDuration, amount{"page_time", true}, amount{metric: "page_time"}, 0.001),
	counted("search", "Suchen"),
	ratioOf("search_miss", "Suchen ohne Treffer", UnitPercent, amount{metric: "search_empty"}, amount{metric: "search"}, 1).lower(),
	counted("file_preview", "Dateivorschauen"),
	counted("file_download", "Downloads"),
	counted("outbound", "Klicks nach außen"),
	counted("not_found", "Nicht gefundene Seiten").lower(),

	{ID: "posts", Label: "Neue Beiträge", Unit: UnitCount, top: []amount{{metric: "thread"}, {metric: "reply"}}},
	counted("thread", "Neue Themen"),
	counted("reply", "Antworten"),
	counted("contributor", "Schreibende pro Tag").as(UnitAverage),
	{ID: "reactions", Label: "Likes und Reaktionen", Unit: UnitCount, top: []amount{{metric: "like"}, {metric: "react"}}},
	counted("upload", "Hochgeladene Dateien"),
	{ID: "upload_size", Label: "Hochgeladene Menge", Unit: UnitBytes, top: []amount{{"upload", true}}},
	counted("library_page", "Neue Wiki-Seiten"),
	counted("library_edit", "Wiki-Bearbeitungen"),

	counted("listing", "Neue Inserate"),
	counted("listing_sold", "Verkauft"),
	{ID: "listing_volume", Label: "Verkaufswert", Unit: UnitEuro, top: []amount{{"listing_sold", true}}, scale: 0.01},
	counted("listing_offer", "Preisvorschläge"),
	counted("listing_favourite", "Gemerkte Inserate"),
	counted("exam_protocol", "Gedankenprotokolle"),
	counted("access_request", "Zugangsanfragen"),

	counted("notification", "Benachrichtigungen"),
	counted("notification_read", "Davon gelesen"),
	counted("push_sent", "Push-Nachrichten"),
	ratioOf("push_rate", "Push angetippt", UnitPercent, amount{metric: "push_open"}, amount{metric: "push_sent"}, 1),
	counted("email", "E-Mails"),

	counted("report", "Meldungen").lower(),
	counted("feedback", "Feedback"),
	counted("moderation", "Moderationsaktionen"),
	counted("login_failed", "Fehlgeschlagene Anmeldungen").lower(),
	counted("login_locked", "Gesperrte Anmeldungen").lower(),
	counted("ai", "KI-Anfragen"),
	ratioOf("ai_time", "KI-Antwortzeit", UnitDuration, amount{"ai", true}, amount{metric: "ai"}, 0.001).lower(),
	counted("ai_failed", "KI-Fehler").lower(),

	served("server_cpu", "Prozessorlast", UnitPercent, busiest(func(h analytics.ServerHour) float64 { return h.CPUAvg })),
	served("server_memory", "Arbeitsspeicher", UnitPercent, busiest(func(h analytics.ServerHour) float64 { return h.MemAvg })),
	served("server_disk", "Belegter Speicherplatz", UnitPercent, diskShare),
	served("server_latency", "Antwortzeit des Servers", UnitDuration, latencyOf),
	served("server_errors", "Serverfehler", UnitCount, serverErrors),
}

// busiest takes the busiest hour, since a single spike is nothing to act on.
func busiest(read func(analytics.ServerHour) float64) func([]analytics.ServerHour) *float64 {
	return func(hours []analytics.ServerHour) *float64 {
		var out *float64
		for _, h := range hours {
			if h.Samples == 0 {
				continue
			}
			if v := read(h) / 100; out == nil || v > *out {
				out = &v
			}
		}
		return out
	}
}

func diskShare(hours []analytics.ServerHour) *float64 {
	for i := len(hours) - 1; i >= 0; i-- {
		if h := hours[i]; h.DiskTotalBytes > 0 {
			v := float64(h.DiskUsedBytes) / float64(h.DiskTotalBytes)
			return &v
		}
	}
	return nil
}

func latencyOf(hours []analytics.ServerHour) *float64 {
	total, requests := 0.0, 0.0
	for _, h := range hours {
		total += h.LatencyAvgMs * float64(h.Requests)
		requests += float64(h.Requests)
	}
	if requests == 0 {
		return nil
	}
	v := total / requests / 1000
	return &v
}

func serverErrors(hours []analytics.ServerHour) *float64 {
	if len(hours) == 0 {
		return nil
	}
	v := 0.0
	for _, h := range hours {
		v += float64(h.Errors)
	}
	return &v
}

func FindMeasure(id string) (Measure, bool) {
	for _, m := range measures {
		if m.ID == id {
			return m, true
		}
	}
	return Measure{}, false
}

func (m Measure) IsServer() bool { return m.server != nil }

// Accumulates is whether the figure only grows while its period lasts.
func (m Measure) Accumulates() bool {
	if m.bottom != nil || m.IsServer() {
		return false
	}
	for _, a := range m.top {
		if catalogue[a.metric].aggregate != aggregateSum {
			return false
		}
	}
	return true
}

// Settles is whether the figure can no longer fall below what it reached.
func (m Measure) Settles() bool {
	if m.Accumulates() || m.ID == "server_errors" {
		return true
	}
	if m.bottom != nil || m.IsServer() {
		return false
	}
	kind := catalogue[m.top[0].metric].aggregate
	return kind == aggregateDistinct || kind == aggregateMax
}

func (m Measure) metrics() []string {
	out := []string{}
	for _, a := range m.top {
		out = append(out, a.metric)
	}
	if m.bottom != nil && m.bottom.metric != m.top[0].metric {
		out = append(out, m.bottom.metric)
	}
	return out
}

func (m Measure) value(read func(metric string) *Value) *float64 {
	pick := func(a amount) *float64 {
		v := read(a.metric)
		if v == nil {
			return nil
		}
		if a.sum {
			return &v.Sum
		}
		return &v.Count
	}

	var out *float64
	for _, a := range m.top {
		if v := pick(a); v != nil {
			total := *v
			if out != nil {
				total += *out
			}
			out = &total
		}
	}
	if out == nil {
		return nil
	}

	if m.bottom != nil {
		bottom := pick(*m.bottom)
		if bottom == nil || *bottom == 0 {
			return nil
		}
		*out /= *bottom
	}
	if m.scale != 0 {
		*out *= m.scale
	}
	return out
}

type MeasurePoint struct {
	Date  string
	Value *float64
}

type Reading struct {
	Measure Measure
	// Since is the first day on which every part of the figure is known.
	Since  string
	Value  *float64
	Points []MeasurePoint
}

// Read works out several measures for one period and splits them by step.
func (s *Service) Read(ctx context.Context, wanted []Measure, from, to string, step Step, now time.Time) ([]Reading, error) {
	names, listed := []string{}, map[string]bool{}
	for _, m := range wanted {
		if m.IsServer() {
			continue
		}
		for _, metric := range m.metrics() {
			if !listed[metric] {
				listed[metric] = true
				names = append(names, metric)
			}
		}
	}

	report := &PeriodReport{}
	if len(names) > 0 {
		var err error
		if report, err = s.Report(ctx, ReportQuery{From: from, To: to, Step: step, Metrics: names}, now); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}
	metrics := map[string]ReportMetric{}
	for _, m := range report.Metrics {
		metrics[m.Metric] = m
	}

	out := make([]Reading, len(wanted))
	for i, m := range wanted {
		if m.IsServer() {
			v, err := s.readServer(ctx, m, from, to)
			if err != nil {
				return nil, fault.Wrap(err, fctx.With(ctx))
			}
			out[i] = Reading{Measure: m, Value: v}
			continue
		}

		r := Reading{Measure: m, Value: m.value(func(name string) *Value { return metrics[name].Current })}
		parts := m.metrics()
		for _, name := range parts {
			r.Since = max(r.Since, metrics[name].Since)
		}
		for p, point := range metrics[parts[0]].Points {
			r.Points = append(r.Points, MeasurePoint{
				Date:  point.Date,
				Value: m.value(func(name string) *Value { return metrics[name].Points[p].Current }),
			})
		}
		out[i] = r
	}
	return out, nil
}

func (s *Service) readServer(ctx context.Context, m Measure, from, to string) (*float64, error) {
	start, err := parseDay(from)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	end, err := parseDay(to)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	end = end.AddDate(0, 0, 1)

	hours, err := s.repo.ServerHours(ctx, start)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	within := []analytics.ServerHour{}
	for _, h := range hours {
		if h.Hour.Before(end) {
			within = append(within, h)
		}
	}
	return m.server(within), nil
}

// Collects is whether usage data is being gathered at all right now.
func (s *Service) Collects(ctx context.Context) bool {
	return s.collector.Config(ctx).Enabled
}
