package analytics

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/account"
	"github.com/Southclaws/storyden/internal/ent/accountactivity"
	"github.com/Southclaws/storyden/internal/ent/analyticscounter"
	"github.com/Southclaws/storyden/internal/ent/analyticsevent"
	"github.com/Southclaws/storyden/internal/ent/servermetrichour"
)

const batchSize = 200

// anonymisedHandlePrefix is what members who deleted their own account get.
const anonymisedHandlePrefix = "deleted-"

type Repository struct {
	db *ent.Client
}

func New(db *ent.Client) *Repository {
	return &Repository{db: db}
}

func (r *Repository) AddEvents(ctx context.Context, events []Event) error {
	shuffled := append([]Event{}, events...)
	rand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	return inBatches(shuffled, func(batch []Event) error {
		creates := make([]*ent.AnalyticsEventCreate, len(batch))
		for i, e := range batch {
			creates[i] = r.db.AnalyticsEvent.Create().
				SetID(coarseID(e.At)).
				SetDay(Day(e.At)).
				SetHour(e.At.In(Location).Hour()).
				SetKind(e.Kind).
				SetRoute(e.Route).
				SetPreviousRoute(e.PreviousRoute).
				SetTargetKind(e.TargetKind).
				SetTargetKey(e.TargetKey).
				SetLabel(e.Label).
				SetReferrer(e.Referrer).
				SetDevice(e.Device).
				SetAudience(e.Audience).
				SetNillableSemester(e.Semester).
				SetEntry(e.Entry).
				SetFirstToday(e.FirstToday).
				SetValue(e.Value)
		}
		if err := r.db.AnalyticsEvent.CreateBulk(creates...).Exec(ctx); err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		return nil
	})
}

type conflict int

const (
	conflictAdd conflict = iota
	conflictMax
	conflictSet
)

func (c conflict) apply(u *sql.UpdateSet, column string) {
	current := fmt.Sprintf(`"%s"."%s"`, analyticscounter.Table, column)
	incoming := fmt.Sprintf(`"excluded"."%s"`, column)

	switch c {
	case conflictAdd:
		u.Set(column, sql.Expr(current+" + "+incoming))
	case conflictMax:
		u.Set(column, sql.Expr(fmt.Sprintf("CASE WHEN %s > %s THEN %s ELSE %s END", incoming, current, incoming, current)))
	case conflictSet:
		u.SetExcluded(column)
	}
}

func (r *Repository) AddCounters(ctx context.Context, counters Counters) error {
	return r.writeCounters(ctx, counters, conflictAdd)
}

// RaiseCounters keeps whichever value is higher, for peaks.
func (r *Repository) RaiseCounters(ctx context.Context, counters Counters) error {
	return r.writeCounters(ctx, counters, conflictMax)
}

func (r *Repository) SetCounters(ctx context.Context, counters Counters) error {
	return r.writeCounters(ctx, counters, conflictSet)
}

func (r *Repository) writeCounters(ctx context.Context, counters Counters, c conflict) error {
	keys := make([]CounterKey, 0, len(counters))
	for k := range counters {
		keys = append(keys, k)
	}

	return inBatches(keys, func(batch []CounterKey) error {
		creates := make([]*ent.AnalyticsCounterCreate, len(batch))
		for i, k := range batch {
			v := counters[k]
			creates[i] = r.db.AnalyticsCounter.Create().
				SetDay(k.Day).
				SetMetric(k.Metric).
				SetDimension(k.Dimension).
				SetKey(k.Key).
				SetCount(v.Count).
				SetSum(v.Sum)
		}

		err := r.db.AnalyticsCounter.CreateBulk(creates...).
			OnConflict(
				sql.ConflictColumns(
					analyticscounter.FieldDay,
					analyticscounter.FieldMetric,
					analyticscounter.FieldDimension,
					analyticscounter.FieldKey,
				),
				sql.ResolveWith(func(u *sql.UpdateSet) {
					c.apply(u, analyticscounter.FieldCount)
					c.apply(u, analyticscounter.FieldSum)
				}),
			).
			Exec(ctx)
		if err != nil {
			return fault.Wrap(err, fctx.With(ctx))
		}
		return nil
	})
}

type metricDay struct {
	Metric string
	Day    string
}

// Reconcile makes the stored counters of the given metrics match next from the
// given day on, writing only what differs. With keep set, a day whose total
// went down stays as it was, for sources whose rows disappear over time.
func (r *Repository) Reconcile(ctx context.Context, metrics []string, since string, next Counters, keep bool) error {
	if len(metrics) == 0 {
		return nil
	}

	query := r.db.AnalyticsCounter.Query().Where(analyticscounter.MetricIn(metrics...))
	if since != "" {
		query.Where(analyticscounter.DayGTE(since))
	}

	rows, err := query.All(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	frozen := map[metricDay]bool{}
	if keep {
		for _, row := range rows {
			total := CounterKey{Day: row.Day, Metric: row.Metric}
			if row.Dimension == "" && row.Key == "" && next[total].Count < row.Count {
				frozen[metricDay{row.Metric, row.Day}] = true
			}
		}
	}

	changed := Counters{}
	for k, v := range next {
		if k.Day >= since && !frozen[metricDay{k.Metric, k.Day}] {
			changed[k] = v
		}
	}

	stale := []xid.ID{}
	for _, row := range rows {
		if frozen[metricDay{row.Metric, row.Day}] {
			continue
		}

		k := CounterKey{Day: row.Day, Metric: row.Metric, Dimension: row.Dimension, Key: row.Key}
		want, ok := changed[k]
		if !ok {
			stale = append(stale, row.ID)
			continue
		}
		if want == (CounterValue{Count: row.Count, Sum: row.Sum}) {
			delete(changed, k)
		}
	}

	err = inBatches(stale, func(batch []xid.ID) error {
		_, err := r.db.AnalyticsCounter.Delete().Where(analyticscounter.IDIn(batch...)).Exec(ctx)
		return err
	})
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	return r.SetCounters(ctx, changed)
}

func (r *Repository) AddActivity(ctx context.Context, activity map[ActivityKey]Activity) error {
	for k, delta := range activity {
		existing, err := r.db.AccountActivity.Query().
			Where(accountactivity.AccountID(k.AccountID), accountactivity.Day(k.Day)).
			Only(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fault.Wrap(err, fctx.With(ctx))
		}

		if existing == nil {
			merged := Activity{}.Merge(delta)
			err := r.db.AccountActivity.Create().
				SetAccountID(k.AccountID).
				SetDay(k.Day).
				SetFirstSeenAt(merged.FirstSeenAt).
				SetLastSeenAt(merged.LastSeenAt).
				SetActiveSeconds(merged.ActiveSeconds).
				SetPageViews(merged.PageViews).
				SetVisits(merged.Visits).
				SetClients(merged.Clients).
				Exec(ctx)
			if ent.IsConstraintError(err) {
				continue
			}
			if err != nil {
				return fault.Wrap(err, fctx.With(ctx))
			}
			continue
		}

		merged := mapActivity(existing).Merge(delta)
		err = r.db.AccountActivity.UpdateOneID(existing.ID).
			SetFirstSeenAt(merged.FirstSeenAt).
			SetLastSeenAt(merged.LastSeenAt).
			SetActiveSeconds(merged.ActiveSeconds).
			SetPageViews(merged.PageViews).
			SetVisits(merged.Visits).
			SetClients(merged.Clients).
			Exec(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return fault.Wrap(err, fctx.With(ctx))
		}
	}

	return nil
}

func mapActivity(in *ent.AccountActivity) Activity {
	return Activity{
		FirstSeenAt:   in.FirstSeenAt,
		LastSeenAt:    in.LastSeenAt,
		ActiveSeconds: in.ActiveSeconds,
		PageViews:     in.PageViews,
		Visits:        in.Visits,
		Clients:       in.Clients,
	}
}

func (r *Repository) ActivitySince(ctx context.Context, day string) ([]ActivityRow, error) {
	rows, err := r.db.AccountActivity.Query().Where(accountactivity.DayGTE(day)).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]ActivityRow, len(rows))
	for i, row := range rows {
		out[i] = ActivityRow{
			ActivityKey: ActivityKey{AccountID: row.AccountID, Day: row.Day},
			Activity:    mapActivity(row),
		}
	}

	return out, nil
}

func (r *Repository) PruneEvents(ctx context.Context, before time.Time) (int, error) {
	n, err := r.db.AnalyticsEvent.Delete().Where(analyticsevent.DayLT(Day(before))).Exec(ctx)
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}
	return n, nil
}

func (r *Repository) PruneActivity(ctx context.Context, before time.Time) (int, error) {
	n, err := r.db.AccountActivity.Delete().
		Where(accountactivity.Or(
			accountactivity.DayLT(Day(before)),
			accountactivity.HasAccountWith(account.HandleHasPrefix(anonymisedHandlePrefix)),
		)).
		Exec(ctx)
	if err != nil {
		return 0, fault.Wrap(err, fctx.With(ctx))
	}
	return n, nil
}

func (r *Repository) DeleteEvents(ctx context.Context) error {
	_, err := r.db.AnalyticsEvent.Delete().Exec(ctx)
	return fault.Wrap(err, fctx.With(ctx))
}

func (r *Repository) DeleteActivity(ctx context.Context) error {
	_, err := r.db.AccountActivity.Delete().Exec(ctx)
	return fault.Wrap(err, fctx.With(ctx))
}

func (r *Repository) DeleteCounters(ctx context.Context) error {
	_, err := r.db.AnalyticsCounter.Delete().Exec(ctx)
	return fault.Wrap(err, fctx.With(ctx))
}

func (r *Repository) DeleteServerHours(ctx context.Context) error {
	_, err := r.db.ServerMetricHour.Delete().Exec(ctx)
	return fault.Wrap(err, fctx.With(ctx))
}

type Status struct {
	Events          int
	EventsSince     string
	ActivityDays    int
	ActivitySince   string
	Counters        int
	CountersSince   string
	ServerHours     int
	ServerSince     *time.Time
	EventsByKind7d  map[string]int
	EventsByKindAll map[string]int
}

func (r *Repository) Status(ctx context.Context, now time.Time) (*Status, error) {
	s := &Status{}
	var err error

	if s.EventsByKindAll, err = r.eventsByKind(ctx, ""); err != nil {
		return nil, err
	}
	if s.EventsByKind7d, err = r.eventsByKind(ctx, Day(now.AddDate(0, 0, -6))); err != nil {
		return nil, err
	}
	for _, n := range s.EventsByKindAll {
		s.Events += n
	}

	if e, err := r.db.AnalyticsEvent.Query().Order(ent.Asc(analyticsevent.FieldDay)).First(ctx); err == nil {
		s.EventsSince = e.Day
	} else if !ent.IsNotFound(err) {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if s.ActivityDays, err = r.db.AccountActivity.Query().Count(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if a, err := r.db.AccountActivity.Query().Order(ent.Asc(accountactivity.FieldDay)).First(ctx); err == nil {
		s.ActivitySince = a.Day
	} else if !ent.IsNotFound(err) {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if s.Counters, err = r.db.AnalyticsCounter.Query().Count(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if c, err := r.db.AnalyticsCounter.Query().Order(ent.Asc(analyticscounter.FieldDay)).First(ctx); err == nil {
		s.CountersSince = c.Day
	} else if !ent.IsNotFound(err) {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if s.ServerHours, err = r.db.ServerMetricHour.Query().Count(ctx); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	if h, err := r.db.ServerMetricHour.Query().Order(ent.Asc(servermetrichour.FieldHour)).First(ctx); err == nil {
		s.ServerSince = &h.Hour
	} else if !ent.IsNotFound(err) {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return s, nil
}

func (r *Repository) eventsByKind(ctx context.Context, since string) (map[string]int, error) {
	query := r.db.AnalyticsEvent.Query()
	if since != "" {
		query.Where(analyticsevent.DayGTE(since))
	}

	var rows []struct {
		Kind  string `json:"kind"`
		Count int    `json:"count"`
	}
	err := query.GroupBy(analyticsevent.FieldKind).Aggregate(ent.Count()).Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make(map[string]int, len(rows))
	for _, row := range rows {
		out[row.Kind] = row.Count
	}
	return out, nil
}

func inBatches[T any](items []T, fn func([]T) error) error {
	for start := 0; start < len(items); start += batchSize {
		if err := fn(items[start:min(start+batchSize, len(items))]); err != nil {
			return err
		}
	}
	return nil
}
