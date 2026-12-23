package analytics

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/mark"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/accountactivity"
	"github.com/Southclaws/storyden/internal/ent/analyticscounter"
	"github.com/Southclaws/storyden/internal/ent/asset"
	"github.com/Southclaws/storyden/internal/ent/category"
	"github.com/Southclaws/storyden/internal/ent/listing"
	"github.com/Southclaws/storyden/internal/ent/node"
	"github.com/Southclaws/storyden/internal/ent/post"
	"github.com/Southclaws/storyden/internal/ent/predicate"
)

type CounterRow struct {
	Day    string `json:"day"`
	Metric string `json:"metric"`
	Key    string `json:"key"`
	Count  int64  `json:"count"`
	Sum    int64  `json:"sum"`
}

// FirstDays is the first day each metric has a counter for.
func (r *Repository) FirstDays(ctx context.Context) (map[string]string, error) {
	var rows []struct {
		Metric string `json:"metric"`
		Day    string `json:"day"`
	}
	err := r.db.AnalyticsCounter.Query().
		GroupBy(analyticscounter.FieldMetric).
		Aggregate(ent.As(ent.Min(analyticscounter.FieldDay), "day")).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.Metric] = row.Day
	}
	return out, nil
}

// CountersOf reads one key of a dimension for several metrics, day by day.
func (r *Repository) CountersOf(ctx context.Context, metrics []string, dimension, key, from, to string) ([]CounterRow, error) {
	return r.counterRows(ctx, r.db.AnalyticsCounter.Query().Where(
		analyticscounter.MetricIn(metrics...),
		analyticscounter.Dimension(dimension),
		analyticscounter.Key(key),
		analyticscounter.DayGTE(from),
		analyticscounter.DayLTE(to),
	))
}

// CountersByKey reads every key of a dimension for several metrics, day by day.
func (r *Repository) CountersByKey(ctx context.Context, metrics []string, dimension, from, to string) ([]CounterRow, error) {
	return r.counterRows(ctx, r.db.AnalyticsCounter.Query().Where(
		analyticscounter.MetricIn(metrics...),
		analyticscounter.Dimension(dimension),
		analyticscounter.DayGTE(from),
		analyticscounter.DayLTE(to),
	))
}

func (r *Repository) counterRows(ctx context.Context, query *ent.AnalyticsCounterQuery) ([]CounterRow, error) {
	var rows []CounterRow
	err := query.Select(
		analyticscounter.FieldDay,
		analyticscounter.FieldMetric,
		analyticscounter.FieldKey,
		analyticscounter.FieldCount,
		analyticscounter.FieldSum,
	).Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return rows, nil
}

// SumByKey adds up every key of a dimension over a period.
func (r *Repository) SumByKey(ctx context.Context, metric, dimension, from, to string) (map[string]CounterValue, error) {
	var rows []struct {
		Key   string `json:"key"`
		Total int64  `json:"total"`
		Extra int64  `json:"extra"`
	}
	err := r.db.AnalyticsCounter.Query().
		Where(
			analyticscounter.Metric(metric),
			analyticscounter.Dimension(dimension),
			analyticscounter.DayGTE(from),
			analyticscounter.DayLTE(to),
		).
		GroupBy(analyticscounter.FieldKey).
		Aggregate(
			ent.As(ent.Sum(analyticscounter.FieldCount), "total"),
			ent.As(ent.Sum(analyticscounter.FieldSum), "extra"),
		).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make(map[string]CounterValue, len(rows))
	for _, row := range rows {
		out[row.Key] = CounterValue{Count: row.Total, Sum: row.Extra}
	}
	return out, nil
}

// LastDay is the latest day within a period that has a counter for a metric.
func (r *Repository) LastDay(ctx context.Context, metric, from, to string) (string, error) {
	row, err := r.db.AnalyticsCounter.Query().
		Where(
			analyticscounter.Metric(metric),
			analyticscounter.DayGTE(from),
			analyticscounter.DayLTE(to),
		).
		Order(analyticscounter.ByDay(sql.OrderDesc())).
		First(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", fault.Wrap(err, fctx.With(ctx))
	}
	return row.Day, nil
}

type Presence struct {
	AccountID xid.ID `json:"account_id"`
	Day       string `json:"day"`
}

// PresentBetween lists who was here on which day.
func (r *Repository) PresentBetween(ctx context.Context, from, to string) ([]Presence, error) {
	var rows []Presence
	err := r.db.AccountActivity.Query().
		Where(accountactivity.DayGTE(from), accountactivity.DayLTE(to)).
		Select(accountactivity.FieldAccountID, accountactivity.FieldDay).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return rows, nil
}

func (r *Repository) FirstActivityDay(ctx context.Context) (string, error) {
	row, err := r.db.AccountActivity.Query().Order(accountactivity.ByDay()).First(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", fault.Wrap(err, fctx.With(ctx))
	}
	return row.Day, nil
}

type Label struct {
	// ID is the same for every key that leads to the same content.
	ID   string
	Name string
	Path string
}

// Labels names the content behind the keys of a dimension. Unless everything
// may be seen, content that is not public stays unnamed.
func (r *Repository) Labels(ctx context.Context, dimension string, keys []string, everything bool) (map[string]Label, error) {
	switch dimension {
	case "thread":
		return r.threadLabels(ctx, keys, everything)
	case "node":
		return r.nodeLabels(ctx, keys, everything)
	case "category":
		return r.categoryLabels(ctx, keys, everything)
	case "asset":
		return r.assetLabels(ctx, keys, everything)
	case "listing":
		return r.listingLabels(ctx, keys)
	default:
		return nil, nil
	}
}

func parseIDs(keys []string) []xid.ID {
	ids := []xid.ID{}
	for _, k := range keys {
		if id, err := xid.FromString(k); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

func publicThread() predicate.Post {
	return post.And(
		post.VisibilityEQ(post.VisibilityPublished),
		post.Not(post.HasCategoryWith(category.Hidden(true))),
	)
}

// publicAsset is a file somebody can come across without any special rights.
func publicAsset() predicate.Asset {
	return asset.Or(
		asset.HasPostsWith(
			post.DeletedAtIsNil(),
			post.Or(
				post.And(post.RootPostIDIsNil(), publicThread()),
				post.HasRootWith(post.DeletedAtIsNil(), publicThread()),
			),
		),
		asset.HasNodesWith(node.VisibilityEQ(node.VisibilityPublished)),
	)
}

func (r *Repository) assetLabels(ctx context.Context, keys []string, everything bool) (map[string]Label, error) {
	query := r.db.Asset.Query().Where(asset.IDIn(parseIDs(keys)...))
	if !everything {
		query.Where(publicAsset())
	}
	rows, err := query.Select(asset.FieldID, asset.FieldFilename).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := map[string]Label{}
	for _, a := range rows {
		out[a.ID.String()] = Label{ID: a.ID.String(), Name: a.Filename, Path: "/api/assets/" + a.Filename}
	}
	return out, nil
}

func (r *Repository) listingLabels(ctx context.Context, keys []string) (map[string]Label, error) {
	ids, slugs, keysOf := byMark(keys)
	rows, err := r.db.Listing.Query().
		Where(listing.Or(listing.IDIn(ids...), listing.SlugIn(slugs...)), listing.DeletedAtIsNil()).
		Select(listing.FieldID, listing.FieldTitle, listing.FieldSlug).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := map[string]Label{}
	for _, l := range rows {
		for _, k := range keysOf(l.ID, l.Slug) {
			out[k] = Label{ID: l.ID.String(), Name: l.Title, Path: "/flohmarkt/" + l.Slug}
		}
	}
	return out, nil
}

func (r *Repository) threadLabels(ctx context.Context, keys []string, everything bool) (map[string]Label, error) {
	ids := parseIDs(keys)

	query := r.db.Post.Query().Where(post.IDIn(ids...), post.DeletedAtIsNil())
	if !everything {
		query.Where(publicThread())
	}
	rows, err := query.Select(post.FieldID, post.FieldTitle, post.FieldSlug).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := map[string]Label{}
	for _, p := range rows {
		out[p.ID.String()] = Label{ID: p.ID.String(), Name: p.Title, Path: "/t/" + mark.NewMark(p.ID, p.Slug).String()}
	}
	return out, nil
}

// byMark finds rows for keys that are either an ID, an ID with a slug or only
// a slug, and hands back which key each of them belongs to.
func byMark(keys []string) (ids []xid.ID, slugs []string, keysOf func(id xid.ID, slug string) []string) {
	byID := map[xid.ID][]string{}
	bySlug := map[string][]string{}

	for _, k := range keys {
		m := mark.NewQueryKey(k)
		m.Apply(
			func(id xid.ID) { ids = append(ids, id); byID[id] = append(byID[id], k) },
			func(slug string) { slugs = append(slugs, slug); bySlug[slug] = append(bySlug[slug], k) },
		)
	}

	return ids, slugs, func(id xid.ID, slug string) []string {
		return append(append([]string{}, byID[id]...), bySlug[slug]...)
	}
}

func (r *Repository) nodeLabels(ctx context.Context, keys []string, everything bool) (map[string]Label, error) {
	ids, slugs, keysOf := byMark(keys)

	query := r.db.Node.Query().Where(node.Or(node.IDIn(ids...), node.SlugIn(slugs...)))
	if !everything {
		query.Where(node.VisibilityEQ(node.VisibilityPublished))
	}
	rows, err := query.Select(node.FieldID, node.FieldName, node.FieldSlug).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := map[string]Label{}
	for _, n := range rows {
		for _, k := range keysOf(n.ID, n.Slug) {
			out[k] = Label{ID: n.ID.String(), Name: n.Name, Path: "/l/" + n.Slug}
		}
	}
	return out, nil
}

func (r *Repository) categoryLabels(ctx context.Context, keys []string, everything bool) (map[string]Label, error) {
	ids, slugs, keysOf := byMark(keys)

	query := r.db.Category.Query().Where(category.Or(category.IDIn(ids...), category.SlugIn(slugs...)))
	if !everything {
		query.Where(category.Hidden(false))
	}
	rows, err := query.Select(category.FieldID, category.FieldName, category.FieldSlug).All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := map[string]Label{}
	for _, c := range rows {
		for _, k := range keysOf(c.ID, c.Slug) {
			out[k] = Label{ID: c.ID.String(), Name: c.Name, Path: "/d/" + c.Slug}
		}
	}
	return out, nil
}
