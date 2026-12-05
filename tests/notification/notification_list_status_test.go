package notification_test

import (
	"context"
	"testing"

	"github.com/Southclaws/opt"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/account/notification"
	"github.com/Southclaws/storyden/app/resources/account/notification/notify_writer"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestNotificationListStatusFilter(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		aw *account_writer.Writer,
		nw *notify_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			userCtx, userAcc := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			userSession := sh.WithSession(userCtx)

			events := []notification.Event{notification.EventThreadReply, notification.EventPostLike, notification.EventFollow}
			ids := make([]string, 0, len(events))
			for _, ev := range events {
				n, err := nw.Notification(root, userAcc.ID, ev, opt.NewEmpty[datagraph.ItemRef](), opt.New(userAcc.ID))
				r.NoError(err)
				ids = append(ids, n.ID.String())
			}

			statusRead := openapi.Read
			upd, err := cl.NotificationUpdateManyWithResponse(root, openapi.NotificationListUpdate{
				Notifications: []openapi.NotificationMutation{{Id: ids[0], Status: &statusRead}},
			}, userSession)
			tests.Ok(t, err, upd)

			list := func(status ...openapi.NotificationStatus) []openapi.Notification {
				params := &openapi.NotificationListParams{}
				if len(status) > 0 {
					q := openapi.NotificationStatusQuery(status)
					params.Status = &q
				}
				resp, err := cl.NotificationListWithResponse(root, params, userSession)
				tests.Ok(t, err, resp)
				return resp.JSON200.Notifications
			}

			r.Len(list(), 3)
			r.Len(list(openapi.Read, openapi.Unread), 3)

			unread := list(openapi.Unread)
			r.Len(unread, 2)
			for _, n := range unread {
				r.Equal(openapi.Unread, n.Status)
				r.NotEqual(ids[0], n.Id)
			}

			read := list(openapi.Read)
			r.Len(read, 1)
			r.Equal(ids[0], read[0].Id)
		}))
	}))
}
