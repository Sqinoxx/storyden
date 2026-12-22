package analytics

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/analyticscounter"
	"github.com/Southclaws/storyden/internal/ent/analyticsevent"
	"github.com/Southclaws/storyden/internal/ent/asset"
	"github.com/Southclaws/storyden/internal/ent/node"
	"github.com/Southclaws/storyden/internal/ent/servermetrichour"
)

type LabelCount struct {
	Label   string `json:"label"`
	Count   int64  `json:"count"`
	Sum     int64  `json:"sum"`
	LastDay string `json:"last_day"`
}

// EventLabels counts how often each label occurs among the raw events. With
// onlyZero it is limited to events without a value, such as empty searches.
func (r *Repository) EventLabels(ctx context.Context, kind, from, to string, onlyZero bool) ([]LabelCount, error) {
	query := r.db.AnalyticsEvent.Query().Where(
		analyticsevent.Kind(kind),
		analyticsevent.LabelNEQ(""),
		analyticsevent.DayGTE(from),
		analyticsevent.DayLTE(to),
	)
	if onlyZero {
		query.Where(analyticsevent.Value(0))
	}

	var rows []LabelCount
	err := query.GroupBy(analyticsevent.FieldLabel).
		Aggregate(
			ent.Count(),
			ent.As(ent.Sum(analyticsevent.FieldValue), "sum"),
			ent.As(ent.Max(analyticsevent.FieldDay), "last_day"),
		).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return rows, nil
}

func (r *Repository) FirstEventDay(ctx context.Context, kind string) (string, error) {
	row, err := r.db.AnalyticsEvent.Query().
		Where(analyticsevent.Kind(kind)).
		Order(analyticsevent.ByDay()).
		First(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", fault.Wrap(err, fctx.With(ctx))
	}
	return row.Day, nil
}

// KeysOf lists everything a dimension of these metrics was ever counted for.
func (r *Repository) KeysOf(ctx context.Context, metrics []string, dimension string) (map[string]bool, error) {
	keys, err := r.db.AnalyticsCounter.Query().
		Where(analyticscounter.MetricIn(metrics...), analyticscounter.Dimension(dimension)).
		GroupBy(analyticscounter.FieldKey).
		Strings(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make(map[string]bool, len(keys))
	for _, k := range keys {
		out[k] = true
	}
	return out, nil
}

// CountersOfKeys reads several keys that mean the same content as if they were
// one, day by day.
func (r *Repository) CountersOfKeys(ctx context.Context, metrics []string, dimension string, keys []string, from, to string) ([]CounterRow, error) {
	if len(keys) == 0 {
		return nil, nil
	}

	var rows []CounterRow
	err := r.db.AnalyticsCounter.Query().
		Where(
			analyticscounter.MetricIn(metrics...),
			analyticscounter.Dimension(dimension),
			analyticscounter.KeyIn(keys...),
			analyticscounter.DayGTE(from),
			analyticscounter.DayLTE(to),
		).
		GroupBy(analyticscounter.FieldDay, analyticscounter.FieldMetric).
		Aggregate(
			ent.As(ent.Sum(analyticscounter.FieldCount), "count"),
			ent.As(ent.Sum(analyticscounter.FieldSum), "sum"),
		).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	return rows, nil
}

type File struct {
	ID        xid.ID
	Filename  string
	Type      string
	Size      int64
	CreatedAt time.Time
	Public    bool
}

// Files lists every uploaded file except those made from another one.
func (r *Repository) Files(ctx context.Context) ([]File, error) {
	public, err := r.db.Asset.Query().Where(asset.ParentAssetIDIsNil(), publicAsset()).IDs(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	visible := make(map[xid.ID]bool, len(public))
	for _, id := range public {
		visible[id] = true
	}

	rows, err := r.db.Asset.Query().
		Where(asset.ParentAssetIDIsNil()).
		Select(asset.FieldID, asset.FieldFilename, asset.FieldMimeType, asset.FieldSize, asset.FieldCreatedAt).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]File, len(rows))
	for i, a := range rows {
		out[i] = File{
			ID:        a.ID,
			Filename:  a.Filename,
			Type:      FileType(a.MimeType),
			Size:      int64(a.Size),
			CreatedAt: a.CreatedAt,
			Public:    visible[a.ID],
		}
	}
	return out, nil
}

type LibraryPage struct {
	ID        xid.ID
	Name      string
	Slug      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (r *Repository) PublishedPages(ctx context.Context) ([]LibraryPage, error) {
	rows, err := r.db.Node.Query().
		Where(node.VisibilityEQ(node.VisibilityPublished)).
		Select(node.FieldID, node.FieldName, node.FieldSlug, node.FieldCreatedAt, node.FieldUpdatedAt).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	out := make([]LibraryPage, len(rows))
	for i, n := range rows {
		out[i] = LibraryPage{ID: n.ID, Name: n.Name, Slug: n.Slug, CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt}
	}
	return out, nil
}

// LastServerHour is the latest stored server load, or nil without any.
func (r *Repository) LastServerHour(ctx context.Context) (*ServerHour, error) {
	row, err := r.db.ServerMetricHour.Query().
		Where(servermetrichour.DiskTotalBytesGT(0)).
		Order(servermetrichour.ByHour(sql.OrderDesc())).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	h := mapServerHour(row)
	return &h, nil
}
