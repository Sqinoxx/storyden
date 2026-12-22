package bindings

import (
	"context"

	"github.com/Southclaws/fault/ftag"

	"github.com/Southclaws/storyden/app/resources/account/loginguard"
	"github.com/Southclaws/storyden/app/services/analytics"
)

func countFailedLogin(ctx context.Context, usage *analytics.Collector, method string, err error) {
	switch ftag.Get(err) {
	case loginguard.KindLockedOut:
		usage.LoginFailed(ctx, method, true)
	case ftag.Internal:
	default:
		usage.LoginFailed(ctx, method, false)
	}
}
