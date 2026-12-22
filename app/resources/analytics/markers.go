package analytics

import (
	"context"

	"github.com/rs/xid"

	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/ent/analyticsmarker"
)

type Marker struct {
	ID    xid.ID
	Kind  string
	Label string
	From  string
	To    string
}

func mapMarker(in *ent.AnalyticsMarker) Marker {
	return Marker{ID: in.ID, Kind: in.Kind, Label: in.Label, From: in.FromDay, To: in.ToDay}
}

func (r *Repository) Markers(ctx context.Context) ([]Marker, error) {
	rows, err := r.db.AnalyticsMarker.Query().
		Order(analyticsmarker.ByFromDay(), analyticsmarker.ByID()).
		All(ctx)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := make([]Marker, len(rows))
	for i, row := range rows {
		out[i] = mapMarker(row)
	}
	return out, nil
}

func (r *Repository) AddMarker(ctx context.Context, m Marker) (*Marker, error) {
	row, err := r.db.AnalyticsMarker.Create().
		SetKind(m.Kind).SetLabel(m.Label).SetFromDay(m.From).SetToDay(m.To).
		Save(ctx)
	if err != nil {
		return nil, wrapWatch(ctx, err)
	}
	out := mapMarker(row)
	return &out, nil
}

func (r *Repository) DeleteMarker(ctx context.Context, id xid.ID) error {
	if err := r.db.AnalyticsMarker.DeleteOneID(id).Exec(ctx); err != nil {
		return wrapWatch(ctx, err)
	}
	return nil
}
