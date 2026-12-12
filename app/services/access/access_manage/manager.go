// Package access_manage runs the request and approval flow for access passes.
// Payment happens offline: a member requests a pass, pays the student council
// quoting their reference code, and someone with MANAGE_ACCESS activates it.
package access_manage

import (
	"context"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/fmsg"
	"github.com/Southclaws/fault/ftag"
	"github.com/Southclaws/opt"

	"github.com/Southclaws/storyden/app/resources/access"
	"github.com/Southclaws/storyden/app/resources/access/access_repo"
	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_querier"
	"github.com/Southclaws/storyden/app/resources/account/notification"
	"github.com/Southclaws/storyden/app/resources/audit"
	"github.com/Southclaws/storyden/app/resources/audit/audit_querier"
	"github.com/Southclaws/storyden/app/resources/audit/audit_writer"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/rbac"
	"github.com/Southclaws/storyden/app/services/authentication/session"
	"github.com/Southclaws/storyden/app/services/notification/notify"
)

var (
	ErrNotRequestable   = fault.New("pass does not accept requests", ftag.With(ftag.InvalidArgument))
	ErrNoPendingRequest = fault.New("no pending request", ftag.With(ftag.InvalidArgument))
	ErrNotActive        = fault.New("grant is not active", ftag.With(ftag.InvalidArgument))
	ErrAccountNotFound  = fault.New("account not found", ftag.With(ftag.NotFound))
)

type RemoveAction string

const (
	RemoveActionReject RemoveAction = "reject"
	RemoveActionRevoke RemoveAction = "revoke"
)

type Manager struct {
	logger         *slog.Logger
	repo           *access_repo.Repository
	accountQuerier *account_querier.Querier
	auditWriter    *audit_writer.Writer
	auditQuerier   *audit_querier.Querier
	notifier       *notify.Notifier
}

func New(
	logger *slog.Logger,
	repo *access_repo.Repository,
	accountQuerier *account_querier.Querier,
	auditWriter *audit_writer.Writer,
	auditQuerier *audit_querier.Querier,
	notifier *notify.Notifier,
) *Manager {
	return &Manager{
		logger:         logger,
		repo:           repo,
		accountQuerier: accountQuerier,
		auditWriter:    auditWriter,
		auditQuerier:   auditQuerier,
		notifier:       notifier,
	}
}

type PassWithMembership struct {
	*access.Pass
	Membership opt.Optional[access.Grant]
}

// ListPasses returns every pass with the requester's own grant attached.
func (m *Manager) ListPasses(ctx context.Context) ([]*PassWithMembership, error) {
	passes, err := m.repo.ListPasses(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	mine := map[access.PassID]*access.Grant{}
	if accountID, ok := session.GetOptAccountID(ctx).Get(); ok {
		grants, err := m.repo.ListAccountGrants(ctx, accountID)
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}
		for _, g := range grants {
			mine[g.PassID] = g
		}
	}

	out := make([]*PassWithMembership, len(passes))
	for i, p := range passes {
		out[i] = &PassWithMembership{
			Pass:       p,
			Membership: opt.NewPtr(mine[p.ID]),
		}
	}

	return out, nil
}

func (m *Manager) withMembership(ctx context.Context, passID access.PassID, accountID account.AccountID) (*PassWithMembership, error) {
	p, err := m.repo.GetPass(ctx, passID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	g, err := m.repo.GetGrant(ctx, accountID, passID)
	if err != nil {
		if ftag.Get(err) == ftag.NotFound {
			return &PassWithMembership{Pass: p}, nil
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return &PassWithMembership{Pass: p, Membership: opt.NewPtr(g)}, nil
}

const FirstNameMaxLength = 50

func normaliseFirstName(ctx context.Context, in opt.Optional[string]) (opt.Optional[string], error) {
	name := strings.Join(strings.Fields(in.OrZero()), " ")
	if name == "" {
		return opt.NewEmpty[string](), nil
	}
	if utf8.RuneCountInString(name) > FirstNameMaxLength {
		return opt.NewEmpty[string](), fault.New("first name too long", fctx.With(ctx), ftag.With(ftag.InvalidArgument),
			fmsg.WithDesc("first name too long", "Der Vorname ist zu lang."))
	}
	return opt.New(name), nil
}

func (m *Manager) Request(ctx context.Context, passID access.PassID, firstName opt.Optional[string]) (*PassWithMembership, error) {
	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	firstName, err = normaliseFirstName(ctx, firstName)
	if err != nil {
		return nil, err
	}

	current, err := m.withMembership(ctx, passID, accountID)
	if err != nil {
		return nil, err
	}

	if g, ok := current.Membership.Get(); ok {
		if g.IsEffective(time.Now()) || g.Status == access.GrantStatusRequested {
			return current, nil
		}
	}

	if !current.Requestable {
		return nil, fault.Wrap(ErrNotRequestable, fctx.With(ctx),
			fmsg.WithDesc("not requestable", "This pass cannot be requested here, please contact the student council directly."))
	}

	if _, err := m.repo.SetGrant(ctx, accountID, passID, access.GrantStatusRequested, access_repo.GrantOptions{FirstName: firstName}); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if err := m.notifyManagers(ctx, accountID); err != nil {
		m.logger.Error("failed to notify access managers", slog.String("error", err.Error()))
	}

	return m.withMembership(ctx, passID, accountID)
}

func (m *Manager) Withdraw(ctx context.Context, passID access.PassID) (*PassWithMembership, error) {
	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	g, err := m.repo.GetGrant(ctx, accountID, passID)
	if err != nil {
		if ftag.Get(err) == ftag.NotFound {
			return nil, fault.Wrap(ErrNoPendingRequest, fctx.With(ctx))
		}
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if g.Status != access.GrantStatusRequested {
		return nil, fault.Wrap(ErrNoPendingRequest, fctx.With(ctx))
	}

	if err := m.repo.DeleteGrant(ctx, g.ID); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return m.withMembership(ctx, passID, accountID)
}

type GrantParams struct {
	ExpiresAt opt.Optional[time.Time]
	Note      opt.Optional[string]
}

func (m *Manager) Grant(ctx context.Context, handle string, passID access.PassID, params GrantParams) (*access.Grant, error) {
	managerID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	memberID, err := m.lookup(ctx, handle)
	if err != nil {
		return nil, err
	}

	if exp, ok := params.ExpiresAt.Get(); ok && !exp.After(time.Now()) {
		return nil, fault.New("expiry in the past",
			fctx.With(ctx),
			ftag.With(ftag.InvalidArgument),
			fmsg.WithDesc("expiry", "The expiry date must be in the future."))
	}

	g, err := m.repo.SetGrant(ctx, memberID, passID, access.GrantStatusActive, access_repo.GrantOptions{
		ExpiresAt: params.ExpiresAt,
		DecidedBy: opt.New(managerID),
		Note:      params.Note,
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	m.recordAudit(ctx, managerID, g)

	if err := m.notifier.Send(ctx, memberID, opt.New(managerID), notification.EventAccessGranted, nil); err != nil {
		m.logger.Error("failed to notify member of access grant", slog.String("error", err.Error()))
	}

	return m.repo.GetGrantDetailed(ctx, memberID, passID)
}

func (m *Manager) Remove(ctx context.Context, handle string, passID access.PassID, action RemoveAction, reason string) (*access.Grant, error) {
	managerID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	memberID, err := m.lookup(ctx, handle)
	if err != nil {
		return nil, err
	}

	current, err := m.repo.GetGrant(ctx, memberID, passID)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	var status access.GrantStatus
	switch action {
	case RemoveActionReject:
		if current.Status != access.GrantStatusRequested {
			return nil, fault.Wrap(ErrNoPendingRequest, fctx.With(ctx))
		}
		status = access.GrantStatusRejected

	case RemoveActionRevoke:
		if current.Status != access.GrantStatusActive {
			return nil, fault.Wrap(ErrNotActive, fctx.With(ctx))
		}
		status = access.GrantStatusRevoked

	default:
		return nil, fault.New("unknown action", fctx.With(ctx), ftag.With(ftag.InvalidArgument))
	}

	g, err := m.repo.SetGrant(ctx, memberID, passID, status, access_repo.GrantOptions{
		DecidedBy: opt.New(managerID),
		Reason:    strings.TrimSpace(reason),
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	m.recordAudit(ctx, managerID, g)

	event := notification.EventAccessRejected
	if status == access.GrantStatusRevoked {
		event = notification.EventAccessRevoked
	}
	if err := m.notifier.Send(ctx, memberID, opt.New(managerID), event, nil); err != nil {
		m.logger.Error("failed to notify member of access decision", slog.String("error", err.Error()))
	}

	return m.repo.GetGrantDetailed(ctx, memberID, passID)
}

type ListParams struct {
	Status opt.Optional[string]
	PassID opt.Optional[access.PassID]
	Handle opt.Optional[string]
}

func (m *Manager) ListGrants(ctx context.Context, params ListParams) ([]*access.Grant, error) {
	filter := access_repo.GrantFilter{
		Status: params.Status,
		PassID: params.PassID,
	}

	if handle, ok := params.Handle.Get(); ok {
		id, err := m.lookup(ctx, handle)
		if err != nil {
			return nil, err
		}
		filter.AccountID = opt.New(id)
	}

	return m.repo.ListGrants(ctx, filter, time.Now())
}

const historyLimit = 100

func (m *Manager) History(ctx context.Context, handle string, passID opt.Optional[access.PassID]) ([]*audit.AuditLog, error) {
	memberID, err := m.lookup(ctx, handle)
	if err != nil {
		return nil, err
	}

	meta := map[string]string{"account_id": memberID.String()}
	passID.Call(func(id access.PassID) { meta["pass_id"] = id.String() })

	result, err := m.auditQuerier.List(ctx, pagination.NewPageParams(1, historyLimit), audit_querier.Filter{
		Types:    opt.New([]audit.EventType{audit.EventTypeAccessGrantUpdated}),
		Metadata: meta,
	})
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if len(result.Items) > historyLimit {
		return result.Items[:historyLimit], nil
	}

	return result.Items, nil
}

func (m *Manager) lookup(ctx context.Context, handle string) (account.AccountID, error) {
	acc, exists, err := m.accountQuerier.LookupByHandle(ctx, handle)
	if err != nil {
		return account.AccountID{}, fault.Wrap(err, fctx.With(ctx))
	}
	if !exists {
		return account.AccountID{}, fault.Wrap(ErrAccountNotFound, fctx.With(ctx))
	}
	return acc.ID, nil
}

func (m *Manager) notifyManagers(ctx context.Context, requester account.AccountID) error {
	managers, err := m.accountQuerier.ListByHeldPermission(ctx, rbac.PermissionAdministrator, rbac.PermissionManageAccess, rbac.PermissionManageAccessMembers)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	for _, acc := range managers {
		if err := m.notifier.Send(ctx, acc.ID, opt.New(requester), notification.EventAccessRequested, nil); err != nil {
			m.logger.Error("failed to notify access manager",
				slog.String("manager_id", acc.ID.String()),
				slog.String("error", err.Error()))
		}
	}

	return nil
}

func (m *Manager) recordAudit(ctx context.Context, managerID account.AccountID, g *access.Grant) {
	pass, err := m.repo.GetPass(ctx, g.PassID)
	if err != nil {
		m.logger.Error("failed to load pass for audit", slog.String("error", err.Error()))
		return
	}

	meta := map[string]any{
		"account_id": g.AccountID.String(),
		"pass_id":    g.PassID.String(),
		"pass_name":  pass.Name,
		"status":     g.DisplayStatus(time.Now()),
	}
	g.ExpiresAt.Call(func(t time.Time) { meta["expires_at"] = t.Format(time.RFC3339) })
	if g.Note != "" {
		meta["note"] = g.Note
	}
	if g.Reason != "" {
		meta["reason"] = g.Reason
	}

	if _, err := m.auditWriter.Create(ctx, audit.EventTypeAccessGrantUpdated, opt.New(managerID), opt.NewEmpty[datagraph.Ref](), meta); err != nil {
		m.logger.Error("failed to write access audit log", slog.String("error", err.Error()))
	}
}

type PassAction string

const (
	PassActionCreated PassAction = "created"
	PassActionUpdated PassAction = "updated"
	PassActionDeleted PassAction = "deleted"
)

func (m *Manager) CreatePass(ctx context.Context, name string, opts ...access_repo.PassOption) (*access.Pass, error) {
	if err := session.Authorise(ctx, nil, rbac.PermissionManageAccess); err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	p, err := m.repo.CreatePass(ctx, name, opts...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	m.recordPassAudit(ctx, p.PassRef, PassActionCreated)

	return p, nil
}

func (m *Manager) UpdatePass(ctx context.Context, id access.PassID, opts ...access_repo.PassOption) (*access.Pass, error) {
	p, err := m.repo.UpdatePass(ctx, id, opts...)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	m.recordPassAudit(ctx, p.PassRef, PassActionUpdated)

	return p, nil
}

func (m *Manager) DeletePass(ctx context.Context, id access.PassID) error {
	p, err := m.repo.GetPass(ctx, id)
	if err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	if err := m.repo.DeletePass(ctx, id); err != nil {
		return fault.Wrap(err, fctx.With(ctx))
	}

	m.recordPassAudit(ctx, p.PassRef, PassActionDeleted)

	return nil
}

func (m *Manager) recordPassAudit(ctx context.Context, p access.PassRef, action PassAction) {
	meta := map[string]any{
		"pass_id":   p.ID.String(),
		"pass_name": p.Name,
		"action":    string(action),
	}

	if _, err := m.auditWriter.Create(ctx, audit.EventTypeAccessPassUpdated, session.GetOptAccountID(ctx), opt.NewEmpty[datagraph.Ref](), meta); err != nil {
		m.logger.Error("failed to write access pass audit log", slog.String("error", err.Error()))
	}
}
