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
	PushGroupSuggestions  PushGroup = "suggestions"
	PushGroupModeration   PushGroup = "moderation"
	PushGroupAdmin        PushGroup = "admin"
	PushGroupAccount      PushGroup = "account"
	PushGroupExamProtocol PushGroup = "exam_protocols"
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
	managersOfAccess  = []rbac.Permission{rbac.PermissionAdministrator, rbac.PermissionManageAccess, rbac.PermissionManageAccessMembers}
	managersOfReports = []rbac.Permission{rbac.PermissionAdministrator, rbac.PermissionManageReports}
	administrators    = []rbac.Permission{rbac.PermissionAdministrator}
	statisticians     = []rbac.Permission{rbac.PermissionAdministrator, rbac.PermissionViewStatistics}
)

var PushCatalog = []PushCatalogEntry{
	{Event: EventListingOfferReceived, Group: PushGroupMarketplace, Default: true},
	{Event: EventListingExpiring, Group: PushGroupMarketplace, Default: false},
	{Event: EventListingPriceDropped, Group: PushGroupMarketplace, Default: true},

	{Event: EventAccessGranted, Group: PushGroupAccess, Default: true},
	{Event: EventAccessRejected, Group: PushGroupAccess, Default: true},
	{Event: EventAccessRevoked, Group: PushGroupAccess, Default: false},
	{Event: EventAccessExpiring, Group: PushGroupAccess, Default: false},

	{Event: EventAccessRequested, Group: PushGroupAccessManage, Default: false, Requires: managersOfAccess},

	{Event: EventThreadReply, Group: PushGroupDiscussion, Default: true},
	{Event: EventReplyToReply, Group: PushGroupDiscussion, Default: false},
	{Event: EventProfileMention, Group: PushGroupDiscussion, Default: true},
	{Event: EventPostLike, Group: PushGroupDiscussion, Default: false},
	{Event: EventFollow, Group: PushGroupDiscussion, Default: false},

	{Event: EventSuggestionPlanned, Group: PushGroupSuggestions, Default: false},
	{Event: EventSuggestionImplemented, Group: PushGroupSuggestions, Default: true},
	{Event: EventSuggestionDeclined, Group: PushGroupSuggestions, Default: false},

	{Event: EventReportSubmitted, Group: PushGroupModeration, Default: true, Requires: managersOfReports},
	{Event: EventReportUpdated, Group: PushGroupModeration, Default: false, Requires: managersOfReports},

	{Event: EventBugReportSubmitted, Group: PushGroupAdmin, Default: true, Requires: administrators},
	{Event: EventStatisticsAlert, Group: PushGroupAdmin, Default: true, Requires: statisticians},
	{Event: EventStatisticsGoal, Group: PushGroupAdmin, Default: true, Requires: statisticians},
	{Event: EventStatisticsReport, Group: PushGroupAdmin, Default: false, Requires: statisticians},

	{Event: EventWarningIssued, Group: PushGroupAccount, Default: true, Locked: true},

	{Event: EventExamProtocolReminder, Group: PushGroupExamProtocol, Default: true},
}

var PushExcluded = []Event{
	EventEventHostAdded,
	EventMemberAttendingEvent,
	EventMemberDeclinedEvent,
	EventAttendeeRemoved,
	EventNodeVersionCreated,
	EventNodeVersionApplied,
	EventNodeVersionDeleted,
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
