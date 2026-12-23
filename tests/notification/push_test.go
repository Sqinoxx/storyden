package notification_test

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Southclaws/opt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/account/push_subscription"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/services/notification/push"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/config"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

type fakeTransport struct {
	mu         sync.Mutex
	deliveries []push.Delivery
	status     map[string]int
	queued     map[string][]int
}

func (f *fakeTransport) Send(ctx context.Context, d push.Delivery) (push.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deliveries = append(f.deliveries, d)
	if q := f.queued[d.Target.Endpoint]; len(q) > 0 {
		f.queued[d.Target.Endpoint] = q[1:]
		return push.Response{Status: q[0]}, nil
	}
	if s, ok := f.status[d.Target.Endpoint]; ok {
		return push.Response{Status: s}, nil
	}
	return push.Response{Status: http.StatusCreated}, nil
}

func (f *fakeTransport) queue(endpoint string, statuses ...int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queued[endpoint] = append(f.queued[endpoint], statuses...)
}

func (f *fakeTransport) to(endpoint string) []push.Delivery {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []push.Delivery{}
	for _, d := range f.deliveries {
		if d.Target.Endpoint == endpoint {
			out = append(out, d)
		}
	}
	return out
}

func (f *fakeTransport) setStatus(endpoint string, status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status[endpoint] = status
}

func groupIDs(p *openapi.NotificationPreferences) []openapi.NotificationPreferenceGroupID {
	out := []openapi.NotificationPreferenceGroupID{}
	for _, g := range p.Groups {
		out = append(out, g.Id)
	}
	return out
}

func findPref(p *openapi.NotificationPreferences, e openapi.NotificationEvent) *openapi.NotificationPreference {
	for _, g := range p.Groups {
		for _, pref := range g.Preferences {
			if pref.Event == e {
				return &pref
			}
		}
	}
	return nil
}

func subscribeBody(endpoint string) openapi.PushSubscriptionInitialProps {
	return openapi.PushSubscriptionInitialProps{
		Endpoint: endpoint,
		Keys:     openapi.PushSubscriptionKeys{P256dh: "p256dh-" + endpoint, Auth: "auth-" + endpoint},
	}
}

const settle = 500 * time.Millisecond

func TestPushNotifications(t *testing.T) {
	t.Parallel()

	fake := &fakeTransport{status: map[string]int{}, queued: map[string][]int{}}

	integration.Test(t, &config.Config{PushNotificationsEnabled: true}, e2e.Setup(),
		fx.Decorate(func(push.Transport) push.Transport { return fake }),
		fx.Invoke(func(
			lc fx.Lifecycle,
			root context.Context,
			cl *openapi.ClientWithResponses,
			sh *e2e.SessionHelper,
			aw *account_writer.Writer,
			subs *push_subscription.Repository,
		) {
			lc.Append(fx.StartHook(func() {
				adminCtx, _ := e2e.WithAccount(root, aw, seed.Account_001_Odin)
				adminSession := sh.WithSession(adminCtx)
				sellerCtx, seller := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
				sellerSession := sh.WithSession(sellerCtx)
				buyerCtx, _ := e2e.WithAccount(root, aw, seed.Account_004_Loki)
				buyerSession := sh.WithSession(buyerCtx)
				managerCtx, manager := e2e.WithAccount(root, aw, seed.Account_005_Þórr)
				managerSession := sh.WithSession(managerCtx)

				sellerDevice := "https://fcm.googleapis.com/fcm/send/seller-" + uuid.NewString()
				managerDevice := "https://fcm.googleapis.com/fcm/send/manager-" + uuid.NewString()

				tests.AssertRequest(cl.AdminSettingsUpdateWithResponse(root, openapi.AdminSettingsUpdateJSONRequestBody{
					Services: &openapi.AdminSettingsServiceProps{
						Market: &openapi.MarketServiceSettings{Enabled: opt.New(true).Ptr()},
					},
				}, adminSession))(t, http.StatusOK)

				role := tests.AssertRequest(cl.RoleCreateWithResponse(root, openapi.RoleCreateJSONRequestBody{
					Name:        "zugangsverwaltung-" + uuid.NewString(),
					Colour:      "green",
					Permissions: openapi.PermissionList{openapi.MANAGEACCESS},
				}, adminSession))(t, http.StatusOK).JSON200
				tests.AssertRequest(cl.AccountAddRoleWithResponse(root, manager.Handle, role.Id, adminSession))(t, http.StatusOK)

				t.Run("config", func(t *testing.T) {
					r := require.New(t)

					tests.AssertRequest(cl.NotificationPushConfigGetWithResponse(root))(t, http.StatusUnauthorized)

					a := tests.AssertRequest(cl.NotificationPushConfigGetWithResponse(root, sellerSession))(t, http.StatusOK).JSON200
					b := tests.AssertRequest(cl.NotificationPushConfigGetWithResponse(root, buyerSession))(t, http.StatusOK).JSON200
					r.True(a.Enabled)
					r.NotEmpty(a.VapidPublicKey)
					r.Equal(a.VapidPublicKey, b.VapidPublicKey)
				})

				t.Run("member_preferences_hide_staff_groups", func(t *testing.T) {
					r := require.New(t)

					prefs := tests.AssertRequest(cl.NotificationPreferencesGetWithResponse(root, sellerSession))(t, http.StatusOK).JSON200
					ids := groupIDs(prefs)
					r.Contains(ids, openapi.NotificationPreferenceGroupIDMarketplace)
					r.Contains(ids, openapi.NotificationPreferenceGroupIDAccess)
					r.NotContains(ids, openapi.NotificationPreferenceGroupIDAccessManage)
					r.NotContains(ids, openapi.NotificationPreferenceGroupIDModeration)
					r.NotContains(ids, openapi.NotificationPreferenceGroupIDAdmin)
					r.Nil(findPref(prefs, openapi.NotificationEventAccessRequested))

					offer := findPref(prefs, openapi.NotificationEventListingOfferReceived)
					r.NotNil(offer)
					r.True(offer.Enabled)
					r.True(offer.Default)

					tests.AssertRequest(cl.NotificationPreferencesUpdateWithResponse(root, openapi.NotificationPreferencesMutableProps{
						Preferences: []openapi.NotificationPreferenceMutation{{Event: openapi.NotificationEventAccessRequested, Enabled: true}},
					}, sellerSession))(t, http.StatusForbidden)
				})

				t.Run("staff_preferences", func(t *testing.T) {
					r := require.New(t)

					managerPrefs := tests.AssertRequest(cl.NotificationPreferencesGetWithResponse(root, managerSession))(t, http.StatusOK).JSON200
					ids := groupIDs(managerPrefs)
					r.Contains(ids, openapi.NotificationPreferenceGroupIDAccessManage)
					r.NotContains(ids, openapi.NotificationPreferenceGroupIDModeration)
					r.NotContains(ids, openapi.NotificationPreferenceGroupIDAdmin)

					requested := findPref(managerPrefs, openapi.NotificationEventAccessRequested)
					r.NotNil(requested)
					r.False(requested.Enabled)
					r.False(requested.Default)

					adminPrefs := tests.AssertRequest(cl.NotificationPreferencesGetWithResponse(root, adminSession))(t, http.StatusOK).JSON200
					ids = groupIDs(adminPrefs)
					r.Contains(ids, openapi.NotificationPreferenceGroupIDAccessManage)
					r.Contains(ids, openapi.NotificationPreferenceGroupIDModeration)
					r.Contains(ids, openapi.NotificationPreferenceGroupIDAdmin)
				})

				t.Run("locked_preference_cannot_be_disabled", func(t *testing.T) {
					r := require.New(t)

					prefs := tests.AssertRequest(cl.NotificationPreferencesUpdateWithResponse(root, openapi.NotificationPreferencesMutableProps{
						Preferences: []openapi.NotificationPreferenceMutation{{Event: openapi.NotificationEventWarningIssued, Enabled: false}},
					}, sellerSession))(t, http.StatusOK).JSON200

					warning := findPref(prefs, openapi.NotificationEventWarningIssued)
					r.NotNil(warning)
					r.True(warning.Enabled)
					r.True(warning.Locked)
				})

				tests.AssertRequest(cl.NotificationPushSubscribeWithResponse(root, subscribeBody(sellerDevice), sellerSession))(t, http.StatusOK)
				tests.AssertRequest(cl.NotificationPushSubscribeWithResponse(root, subscribeBody(managerDevice), managerSession))(t, http.StatusOK)

				tests.AssertRequest(cl.AccountPhoneSetWithResponse(root, openapi.AccountPhoneSetProps{Phone: "+436641234511"}, sellerSession))(t, http.StatusOK)
				tests.AssertRequest(cl.AccountPhoneSetWithResponse(root, openapi.AccountPhoneSetProps{Phone: "+436641234522"}, buyerSession))(t, http.StatusOK)

				listing := tests.AssertRequest(cl.ListingCreateWithResponse(root, openapi.ListingInitialProps{
					Title:     "Phantomkopf",
					Price:     45000,
					PriceType: openapi.ListingPriceTypeNegotiable,
					Category:  "books",
					Condition: openapi.ListingConditionUsed,
				}, sellerSession))(t, http.StatusOK).JSON200

				t.Run("offer_pushes_owner_without_private_details", func(t *testing.T) {
					r := require.New(t)

					tests.AssertRequest(cl.ListingOfferSubmitWithResponse(root, listing.Slug, openapi.ListingOfferProps{
						Amount:  41234,
						Message: opt.New("Abholung in Graz möglich").Ptr(),
					}, buyerSession))(t, http.StatusOK)

					r.Eventually(func() bool { return len(fake.to(sellerDevice)) == 1 }, 5*time.Second, 50*time.Millisecond)

					d := fake.to(sellerDevice)[0]
					body := string(d.Payload)
					r.Contains(body, "/flohmarkt/"+listing.Slug)
					r.Contains(body, "Angebot")
					r.NotContains(body, "41234")
					r.NotContains(body, "412")
					r.NotContains(body, "Graz")
					r.NotContains(body, "436641234522")
					r.Equal("p256dh-"+sellerDevice, d.Target.P256dh)
					r.NotEmpty(d.Keys.PublicKey)
					r.NotEmpty(d.Keys.PrivateKey)
					r.Contains(body, `"tag":"listing_offer_received:`+listing.Id+`"`)
					r.Len(d.Topic, 32)
					r.Regexp(`^[A-Za-z0-9_-]+$`, d.Topic)
				})

				t.Run("transient_failure_is_retried_once", func(t *testing.T) {
					r := require.New(t)

					fake.queue(sellerDevice, http.StatusServiceUnavailable)
					tests.AssertRequest(cl.ListingOfferSubmitWithResponse(root, listing.Slug, openapi.ListingOfferProps{Amount: 41500}, buyerSession))(t, http.StatusOK)

					r.Eventually(func() bool { return len(fake.to(sellerDevice)) == 3 }, 5*time.Second, 50*time.Millisecond)
					time.Sleep(settle)
					r.Len(fake.to(sellerDevice), 3)

					list, err := subs.ListByAccount(root, seller.ID)
					r.NoError(err)
					r.Len(list, 1)
				})

				t.Run("disabled_event_skips_push_but_keeps_in_app", func(t *testing.T) {
					r := require.New(t)

					tests.AssertRequest(cl.NotificationPreferencesUpdateWithResponse(root, openapi.NotificationPreferencesMutableProps{
						Preferences: []openapi.NotificationPreferenceMutation{{Event: openapi.NotificationEventListingOfferReceived, Enabled: false}},
					}, sellerSession))(t, http.StatusOK)

					before := tests.AssertRequest(cl.NotificationListWithResponse(root, &openapi.NotificationListParams{}, sellerSession))(t, http.StatusOK).JSON200
					tests.AssertRequest(cl.ListingOfferSubmitWithResponse(root, listing.Slug, openapi.ListingOfferProps{Amount: 42000}, buyerSession))(t, http.StatusOK)

					r.Eventually(func() bool {
						after := tests.AssertRequest(cl.NotificationListWithResponse(root, &openapi.NotificationListParams{}, sellerSession))(t, http.StatusOK).JSON200
						return len(after.Notifications) == len(before.Notifications)+1
					}, 5*time.Second, 50*time.Millisecond)

					time.Sleep(settle)
					r.Len(fake.to(sellerDevice), 3)
				})

				pass := tests.AssertRequest(cl.AccessPassCreateWithResponse(root, openapi.AccessPassInitialProps{
					Name: "Skripten " + uuid.NewString(),
				}, adminSession))(t, http.StatusOK).JSON200

				t.Run("access_request_push_is_opt_in_for_managers", func(t *testing.T) {
					r := require.New(t)

					tests.AssertRequest(cl.AccessPassRequestWithResponse(root, pass.Id, openapi.AccessPassRequestProps{}, buyerSession))(t, http.StatusOK)
					r.Eventually(func() bool {
						list := tests.AssertRequest(cl.NotificationListWithResponse(root, &openapi.NotificationListParams{}, managerSession))(t, http.StatusOK).JSON200
						return len(list.Notifications) == 1
					}, 5*time.Second, 50*time.Millisecond)
					time.Sleep(settle)
					r.Empty(fake.to(managerDevice))

					prefs := tests.AssertRequest(cl.NotificationPreferencesUpdateWithResponse(root, openapi.NotificationPreferencesMutableProps{
						Preferences: []openapi.NotificationPreferenceMutation{{Event: openapi.NotificationEventAccessRequested, Enabled: true}},
					}, managerSession))(t, http.StatusOK).JSON200
					r.True(findPref(prefs, openapi.NotificationEventAccessRequested).Enabled)

					tests.AssertRequest(cl.AccessPassRequestWithResponse(root, pass.Id, openapi.AccessPassRequestProps{}, sellerSession))(t, http.StatusOK)
					r.Eventually(func() bool { return len(fake.to(managerDevice)) == 1 }, 5*time.Second, 50*time.Millisecond)

					body := string(fake.to(managerDevice)[0].Payload)
					r.Contains(body, "/access?tab=requests")
					r.Contains(body, seller.Handle)
				})

				t.Run("revoked_manager_gets_no_push", func(t *testing.T) {
					r := require.New(t)

					tests.AssertRequest(cl.AccountRemoveRoleWithResponse(root, manager.Handle, role.Id, adminSession))(t, http.StatusOK)

					prefs := tests.AssertRequest(cl.NotificationPreferencesGetWithResponse(root, managerSession))(t, http.StatusOK).JSON200
					r.NotContains(groupIDs(prefs), openapi.NotificationPreferenceGroupIDAccessManage)

					tests.AssertRequest(cl.AccessPassRequestWithdrawWithResponse(root, pass.Id, buyerSession))(t, http.StatusOK)
					tests.AssertRequest(cl.AccessPassRequestWithResponse(root, pass.Id, openapi.AccessPassRequestProps{}, buyerSession))(t, http.StatusOK)

					time.Sleep(settle * 2)
					r.Len(fake.to(managerDevice), 1)
				})

				t.Run("unsubscribe_is_scoped_to_own_account", func(t *testing.T) {
					r := require.New(t)

					tests.AssertRequest(cl.NotificationPushUnsubscribeWithResponse(root, openapi.PushSubscriptionRemoveProps{Endpoint: managerDevice}, buyerSession))(t, http.StatusOK)
					list, err := subs.ListByAccount(root, manager.ID)
					r.NoError(err)
					r.Len(list, 1)

					tests.AssertRequest(cl.NotificationPushUnsubscribeWithResponse(root, openapi.PushSubscriptionRemoveProps{Endpoint: managerDevice}, managerSession))(t, http.StatusOK)
					list, err = subs.ListByAccount(root, manager.ID)
					r.NoError(err)
					r.Empty(list)
				})

				t.Run("subscribe_rejects_incomplete_keys", func(t *testing.T) {
					tests.AssertRequest(cl.NotificationPushSubscribeWithResponse(root, openapi.PushSubscriptionInitialProps{
						Endpoint: "https://fcm.googleapis.com/fcm/send/broken",
					}, sellerSession))(t, http.StatusBadRequest)
				})

				t.Run("subscribe_rejects_non_push_service_endpoints", func(t *testing.T) {
					for _, endpoint := range []string{
						"http://fcm.googleapis.com/fcm/send/plain",
						"https://127.0.0.1/internal",
						"https://localhost:8000/api/admin",
						"https://fcm.googleapis.com.attacker.example/x",
					} {
						tests.AssertRequest(cl.NotificationPushSubscribeWithResponse(root, subscribeBody(endpoint), buyerSession))(t, http.StatusBadRequest)
					}
				})

				t.Run("device_count_is_capped", func(t *testing.T) {
					r := require.New(t)

					capCtx, capAcc := e2e.WithAccount(root, aw, seed.Account_006_Freyja)
					capSession := sh.WithSession(capCtx)

					var newest string
					for i := 0; i < push.MaxDevicesPerAccount+3; i++ {
						newest = "https://fcm.googleapis.com/fcm/send/cap-" + uuid.NewString()
						tests.AssertRequest(cl.NotificationPushSubscribeWithResponse(root, subscribeBody(newest), capSession))(t, http.StatusOK)
					}

					list, err := subs.ListByAccount(root, capAcc.ID)
					r.NoError(err)
					r.Len(list, push.MaxDevicesPerAccount)

					found := false
					for _, s := range list {
						if s.Endpoint == newest {
							found = true
						}
					}
					r.True(found)
				})

				t.Run("gone_subscription_is_removed", func(t *testing.T) {
					r := require.New(t)
					a := assert.New(t)

					tests.AssertRequest(cl.NotificationPreferencesUpdateWithResponse(root, openapi.NotificationPreferencesMutableProps{
						Preferences: []openapi.NotificationPreferenceMutation{{Event: openapi.NotificationEventListingOfferReceived, Enabled: true}},
					}, sellerSession))(t, http.StatusOK)

					fake.setStatus(sellerDevice, http.StatusGone)
					tests.AssertRequest(cl.ListingOfferSubmitWithResponse(root, listing.Slug, openapi.ListingOfferProps{Amount: 43000}, buyerSession))(t, http.StatusOK)

					r.Eventually(func() bool {
						list, err := subs.ListByAccount(root, seller.ID)
						return err == nil && len(list) == 0
					}, 5*time.Second, 50*time.Millisecond)
					a.Len(fake.to(sellerDevice), 4)
					a.False(strings.Contains(string(fake.to(sellerDevice)[3].Payload), "43000"))
				})
			}))
		}))
}

func TestPushKeysRecoverFromForeignSecret(t *testing.T) {
	t.Parallel()

	integration.Test(t, &config.Config{PushNotificationsEnabled: true}, e2e.Setup(),
		fx.Invoke(func(
			lc fx.Lifecycle,
			root context.Context,
			db *ent.Client,
			cl *openapi.ClientWithResponses,
			sh *e2e.SessionHelper,
			aw *account_writer.Writer,
			subs *push_subscription.Repository,
		) {
			lc.Append(fx.StartHook(func() {
				r := require.New(t)

				memberCtx, member := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
				memberSession := sh.WithSession(memberCtx)

				foreign := push_subscription.NewKeyStore(db, config.Config{JWTSecret: []byte("ffffffffffffffffffffffffffffffff")})
				r.NoError(foreign.Store(root, push_subscription.VAPIDKeys{PublicKey: "old-public", PrivateKey: "old-private"}))

				_, err := subs.Upsert(root, member.ID, "https://fcm.googleapis.com/fcm/send/old-"+uuid.NewString(), "p", "a", "ua")
				r.NoError(err)

				cfg := tests.AssertRequest(cl.NotificationPushConfigGetWithResponse(root, memberSession))(t, http.StatusOK).JSON200
				r.True(cfg.Enabled)
				r.NotEmpty(cfg.VapidPublicKey)
				r.NotEqual("old-public", cfg.VapidPublicKey)

				list, err := subs.ListByAccount(root, member.ID)
				r.NoError(err)
				r.Empty(list)

				again := tests.AssertRequest(cl.NotificationPushConfigGetWithResponse(root, memberSession))(t, http.StatusOK).JSON200
				r.Equal(cfg.VapidPublicKey, again.VapidPublicKey)
			}))
		}))
}
