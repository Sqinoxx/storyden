package settings_manager

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/resources/settings"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/internal/infrastructure/pubsub"
	"github.com/Southclaws/storyden/lib/plugin/rpc"
)

type Manager struct {
	repo *settings.SettingsRepository
	bus  *pubsub.Bus
}

func New(repo *settings.SettingsRepository, bus *pubsub.Bus) *Manager {
	return &Manager{
		repo: repo,
		bus:  bus,
	}
}

func (m *Manager) Get(ctx context.Context) (*settings.Settings, error) {
	s, err := m.repo.Get(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return s, nil
}

var readPermissions = []rbac.Permission{
	rbac.PermissionManageSettings,
	rbac.PermissionManageAnnouncements,
	rbac.PermissionManageDrive,
	rbac.PermissionManageMarketSettings,
	rbac.PermissionManageExamSettings,
}

func (m *Manager) AuthoriseRead(ctx context.Context) error {
	if err := session.Authorise(ctx, nil, readPermissions...); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}
	return nil
}

func requiredPermissions(s settings.Settings) []rbac.Permission {
	general := s.Title.Ok() ||
		s.Description.Ok() ||
		s.Content.Ok() ||
		s.AccentColour.Ok() ||
		s.Public.Ok() ||
		s.AuthenticationMode.Ok() ||
		s.RegistrationMode.Ok() ||
		s.Metadata.Ok()

	perms := []rbac.Permission{}

	if svc, ok := s.Services.Get(); ok {
		if svc.Drive.Ok() {
			perms = append(perms, rbac.PermissionManageDrive)
		}
		if svc.Market.Ok() {
			perms = append(perms, rbac.PermissionManageMarketSettings)
		}
		if svc.Exam.Ok() {
			perms = append(perms, rbac.PermissionManageExamSettings)
		}
		if svc.ClientIP.Ok() ||
			svc.RateLimit.Ok() ||
			svc.Moderation.Ok() ||
			svc.Robots.Ok() ||
			svc.Content.Ok() ||
			svc.Session.Ok() ||
			svc.Assets.Ok() ||
			svc.AI.Ok() ||
			svc.Statistics.Ok() {
			general = true
		}
	}

	if s.Motd.Ok() {
		perms = append(perms, rbac.PermissionManageAnnouncements)
	}

	if general || len(perms) == 0 {
		perms = append(perms, rbac.PermissionManageSettings)
	}

	return perms
}

func (m *Manager) Set(ctx context.Context, s settings.Settings) (*settings.Settings, error) {
	for _, perm := range requiredPermissions(s) {
		if err := session.Authorise(ctx, nil, perm); err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
	}

	updated, err := m.repo.Set(ctx, s)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	m.bus.Publish(ctx, &rpc.EventSettingsUpdated{
		Settings: rpc.SerialiseSettings(*updated),
	})

	return updated, nil
}
