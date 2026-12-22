package notification

//go:generate go run github.com/Southclaws/enumerator

type eventEnum string

// TODO: Maybe rename these, "Event" is duplicated on events management.
const (
	eventThreadReply           eventEnum = "thread_reply"
	eventReplyToReply          eventEnum = "reply_to_reply"
	eventPostLike              eventEnum = "post_like"
	eventFollow                eventEnum = "follow"
	eventProfileMention        eventEnum = "profile_mention"
	eventEventHostAdded        eventEnum = `event_host_added`
	eventMemberAttendingEvent  eventEnum = `member_attending_event`
	eventMemberDeclinedEvent   eventEnum = `member_declined_event`
	eventAttendeeRemoved       eventEnum = `attendee_removed`
	eventReportSubmitted       eventEnum = "report_submitted"
	eventReportUpdated         eventEnum = "report_updated"
	eventBugReportSubmitted    eventEnum = "bug_report_submitted"
	eventSuggestionPlanned     eventEnum = "suggestion_planned"
	eventSuggestionImplemented eventEnum = "suggestion_implemented"
	eventSuggestionDeclined    eventEnum = "suggestion_declined"
	eventWarningIssued         eventEnum = "warning_issued"
	eventNodeVersionCreated    eventEnum = "node_version_created"
	eventNodeVersionApplied    eventEnum = "node_version_applied"
	eventNodeVersionDeleted    eventEnum = "node_version_deleted"
	eventListingOfferReceived  eventEnum = "listing_offer_received"
	eventListingExpiring       eventEnum = "listing_expiring"
	eventListingPriceDropped   eventEnum = "listing_price_dropped"
	eventAccessRequested       eventEnum = "access_requested"
	eventAccessGranted         eventEnum = "access_granted"
	eventAccessRejected        eventEnum = "access_rejected"
	eventAccessRevoked         eventEnum = "access_revoked"
	eventAccessExpiring        eventEnum = "access_expiring"
	eventExamProtocolReminder  eventEnum = "exam_protocol_reminder"
	eventStatisticsAlert       eventEnum = "statistics_alert"
	eventStatisticsGoal        eventEnum = "statistics_goal"
	eventStatisticsReport      eventEnum = "statistics_report"
)
