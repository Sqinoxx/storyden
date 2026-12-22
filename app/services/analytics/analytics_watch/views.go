package analytics_watch

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	usage "github.com/Southclaws/storyden/app/resources/analytics"
)

const (
	maxViews     = 50
	maxViewName  = 60
	maxViewQuery = 500
)

func (s *Service) Views(ctx context.Context, id account.AccountID) ([]usage.View, error) {
	return s.repo.Views(ctx, xid.ID(id))
}

func (s *Service) AddView(ctx context.Context, v usage.View) (*usage.View, error) {
	v.Name = strings.TrimSpace(v.Name)
	if v.Name == "" || utf8.RuneCountInString(v.Name) > maxViewName {
		return nil, fault.Wrap(invalid("invalid name", "The name needs 1 to 60 characters."), fctx.With(ctx))
	}
	if len(v.Query) > maxViewQuery {
		return nil, fault.Wrap(invalid("invalid view", "This view cannot be saved."), fctx.With(ctx))
	}

	existing, err := s.repo.Views(ctx, v.AccountID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}
	own := 0
	for _, e := range existing {
		if e.AccountID == v.AccountID {
			own++
		}
	}
	if own >= maxViews {
		return nil, fault.Wrap(invalid("too many views", "You can save 50 views at most."), fctx.With(ctx))
	}
	return s.repo.AddView(ctx, v)
}

// DeleteView removes an own view, or with everything also a shared one.
func (s *Service) DeleteView(ctx context.Context, id xid.ID, by account.AccountID, everything bool) error {
	v, err := s.repo.View(ctx, id)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	if v.AccountID != xid.ID(by) && !(everything && v.Shared) {
		return fault.New("view belongs to someone else", fctx.With(ctx), ftag.With(ftag.NotFound))
	}
	return s.repo.DeleteView(ctx, id)
}
