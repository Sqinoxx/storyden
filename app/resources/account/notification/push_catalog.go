package notification

import (
	"github.com/Southclaws/storyden/app/resources/rbac"
)

type PushGroup string

const (
	PushGroupMarketplace  PushGroup = "marketplace"
	PushGroupAccess       PushGroup = "access"
	PushGroupAccessManage PushGroup = "access_manage"
	PushGroupDiscussion   PushGroup = "discussion"
	PushGroupEvents       PushGroup = "events"
	PushGroupLibrary      PushGroup = "library"
	PushGroupSuggestions  PushGroup = "suggestions"
	PushGroupModeration   PushGroup = "moderation"
	PushGroupAdmin        PushGroup = "admin"
	PushGroupAccount      PushGroup = "account"
)

type PushCatalogEntry struct {
	Event    Event
	Group    PushGroup
	Default  bool
	Locked   bool
	Requires []rbac.Permission
}

func (e PushCatalogEntry) Permitted(perms rbac.Permissions) bool {
	if len(e.Requires) == 0 {
		return true
	}
	return perms.HasAny(e.Requires...)
}

var (
	managersOfAccess  = []rbac.Permission{rbac.PermissionAdministrator, rbac.PermissionManageAccess}
	managersOfReports = []rbac.Permission{rbac.PermissionAdministrator, rbac.PermissionManageReports}
	administrators    = []rbac.Permission{rbac.PermissionAdministrator}
)

var PushCatalog = []PushCatalogEntry{
	{Event: EventListingOfferReceived, Group: PushGroupMarketplace, Default: true},
	{Event: EventListingExpiring, Group: PushGroupMarketplace, Default: true},

	{Event: EventAccessGranted, Group: PushGroupAccess, Default: true},
	{Event: EventAccessRejected, Group: PushGroupAccess, Default: true},
	{Event: EventAccessRevoked, Group: PushGroupAccess, Default: true},
	{Event: EventAccessExpiring, Group: PushGroupAccess, Default: true},

	{Event: EventAccessRequested, Group: PushGroupAccessManage, Default: false, Requires: managersOfAccess},

	{Event: EventThreadReply, Group: PushGroupDiscussion, Default: true},
	{Event: EventReplyToReply, Group: PushGroupDiscussion, Default: true},
	{Event: EventProfileMention, Group: PushGroupDiscussion, Default: true},
	{Event: EventPostLike, Group: PushGroupDiscussion, Default: false},
	{Event: EventFollow, Group: PushGroupDiscussion, Default: false},

	{Event: EventEventHostAdded, Group: PushGroupEvents, Default: true},
	{Event: EventMemberAttendingEvent, Group: PushGroupEvents, Default: true},
	{Event: EventMemberDeclinedEvent, Group: PushGroupEvents, Default: true},
	{Event: EventAttendeeRemoved, Group: PushGroupEvents, Default: true},

	{Event: EventNodeVersionCreated, Group: PushGroupLibrary, Default: true},
	{Event: EventNodeVersionApplied, Group: PushGroupLibrary, Default: true},
	{Event: EventNodeVersionDeleted, Group: PushGroupLibrary, Default: true},

	{Event: EventSuggestionPlanned, Group: PushGroupSuggestions, Default: true},
	{Event: EventSuggestionImplemented, Group: PushGroupSuggestions, Default: true},
	{Event: EventSuggestionDeclined, Group: PushGroupSuggestions, Default: true},

	{Event: EventReportSubmitted, Group: PushGroupModeration, Default: true, Requires: managersOfReports},
	{Event: EventReportUpdated, Group: PushGroupModeration, Default: true, Requires: managersOfReports},

	{Event: EventBugReportSubmitted, Group: PushGroupAdmin, Default: true, Requires: administrators},

	{Event: EventWarningIssued, Group: PushGroupAccount, Default: true, Locked: true},
}

func LookupPushCatalog(e Event) (PushCatalogEntry, bool) {
	for _, c := range PushCatalog {
		if c.Event == e {
			return c, true
		}
	}
	return PushCatalogEntry{}, false
}

type PushPreferences map[string]bool

func (p PushPreferences) Enabled(c PushCatalogEntry) bool {
	if c.Locked {
		return c.Default
	}
	if v, ok := p[c.Event.String()]; ok {
		return v
	}
	return c.Default
}
