package analytics_watch

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/rs/xid"

	usage "github.com/Southclaws/storyden/app/resources/analytics"
)

const (
	maxMarkers     = 200
	maxMarkerLabel = 60

	markerRelease = "release"
)

var markerKinds = []string{"exams", "holidays", "event"}

func (s *Service) Markers(ctx context.Context) ([]usage.Marker, error) {
	return s.repo.Markers(ctx)
}

func (s *Service) AddMarker(ctx context.Context, m usage.Marker) (*usage.Marker, error) {
	m.Label = strings.TrimSpace(m.Label)
	if m.Label == "" || utf8.RuneCountInString(m.Label) > maxMarkerLabel {
		return nil, fault.Wrap(invalid("invalid name", "The name needs 1 to 60 characters."), fctx.With(ctx))
	}
	if !slices.Contains(markerKinds, m.Kind) {
		return nil, fault.Wrap(invalid("unknown marker kind", "This kind of marker does not exist."), fctx.With(ctx))
	}
	for _, day := range []string{m.From, m.To} {
		if _, err := time.Parse(usage.DayFormat, day); err != nil {
			return nil, fault.Wrap(invalid("invalid day", "Days are written as YYYY-MM-DD."), fctx.With(ctx))
		}
	}
	if m.From > m.To {
		return nil, fault.Wrap(invalid("invalid period", "The first day has to be before the last day."), fctx.With(ctx))
	}

	existing, err := s.repo.Markers(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	manual := slices.DeleteFunc(existing, func(e usage.Marker) bool { return e.Kind == markerRelease })
	if len(manual) >= maxMarkers {
		return nil, fault.Wrap(invalid("too many markers", "There can be 200 markers at most."), fctx.With(ctx))
	}
	return s.repo.AddMarker(ctx, m)
}

func (s *Service) DeleteMarker(ctx context.Context, id xid.ID) error {
	return s.repo.DeleteMarker(ctx, id)
}

// MarkRelease notes the first day a build was running. Going back to an earlier
// build is not a new release.
func (s *Service) MarkRelease(ctx context.Context, now time.Time) error {
	if s.build == "" {
		return nil
	}
	existing, err := s.repo.Markers(ctx)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	for _, m := range existing {
		if m.Kind == markerRelease && m.Label == s.build {
			return nil
		}
	}
	day := usage.Day(now)
	_, err = s.repo.AddMarker(ctx, usage.Marker{Kind: markerRelease, Label: s.build, From: day, To: day})
	return err
}
