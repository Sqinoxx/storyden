package push

import (
	"crypto/sha256"
	"encoding/base64"
	"unicode"
	"unicode/utf8"

	"github.com/Southclaws/storyden/app/resources/account/notification"
	"github.com/Southclaws/storyden/app/resources/datagraph"
)

type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}

type eventCopy struct {
	title string
	text  string
}

var copies = map[notification.Event]eventCopy{
	notification.EventThreadReply:           {"Neue Antwort", "hat auf deinen Beitrag geantwortet"},
	notification.EventReplyToReply:          {"Neue Antwort", "hat dir geantwortet"},
	notification.EventPostLike:              {"Gefällt mir", "mag deinen Beitrag"},
	notification.EventFollow:                {"Neuer Follower", "folgt dir jetzt"},
	notification.EventProfileMention:        {"Erwähnung", "hat dich erwähnt"},
	notification.EventEventHostAdded:        {"Veranstaltung", "hat dich als Veranstalter hinzugefügt"},
	notification.EventMemberAttendingEvent:  {"Veranstaltung", "nimmt an deiner Veranstaltung teil"},
	notification.EventMemberDeclinedEvent:   {"Veranstaltung", "hat deine Veranstaltung abgesagt"},
	notification.EventAttendeeRemoved:       {"Veranstaltung", "hat dich von der Veranstaltung entfernt"},
	notification.EventReportSubmitted:       {"Neue Meldung", "hat eine Meldung eingereicht"},
	notification.EventReportUpdated:         {"Meldung", "Meldungsstatus aktualisiert"},
	notification.EventBugReportSubmitted:    {"Fehlerbericht", "hat einen Fehler gemeldet"},
	notification.EventSuggestionPlanned:     {"Vorschlag", "hat deinen Vorschlag eingeplant"},
	notification.EventSuggestionImplemented: {"Vorschlag", "hat deinen Vorschlag umgesetzt"},
	notification.EventSuggestionDeclined:    {"Vorschlag", "hat deinen Vorschlag abgelehnt"},
	notification.EventWarningIssued:         {"Verwarnung", "hat dich verwarnt"},
	notification.EventNodeVersionCreated:    {"Bibliothek", "hat einen Entwurf für deine Seite erstellt"},
	notification.EventNodeVersionApplied:    {"Bibliothek", "hat deinen Entwurf übernommen"},
	notification.EventNodeVersionDeleted:    {"Bibliothek", "hat deinen Entwurf verworfen"},
	notification.EventListingOfferReceived:  {"Flohmarkt: Neues Angebot", "hat ein Angebot für dein Inserat gemacht"},
	notification.EventListingExpiring:       {"Flohmarkt", "dein Inserat läuft in 3 Tagen ab"},
	notification.EventAccessRequested:       {"Neue Zugangsanfrage", "hat Zugang zu einem Paket angefragt"},
	notification.EventAccessGranted:         {"Zugang freigeschaltet", "hat deinen Zugang freigeschaltet"},
	notification.EventAccessRejected:        {"Zugangsanfrage abgelehnt", "hat deine Zugangsanfrage abgelehnt"},
	notification.EventAccessRevoked:         {"Zugang entzogen", "hat dir einen Zugang entzogen"},
	notification.EventAccessExpiring:        {"Zugang läuft ab", "dein Zugang läuft bald ab"},
}

func BuildMessage(n *notification.Notification) Message {
	c, ok := copies[n.Event]
	if !ok {
		c = eventCopy{"Neue Benachrichtigung", "Du hast eine neue Benachrichtigung"}
	}

	body := capitalise(c.text)
	if src, ok := n.Source.Get(); ok {
		body = src.Handle + " " + c.text
	}

	return Message{
		Title: c.title,
		Body:  body,
		URL:   urlFor(n),
		Tag:   tagFor(n),
	}
}

func tagFor(n *notification.Notification) string {
	if id := itemID(n); id != "" {
		return n.Event.String() + ":" + id
	}
	return n.Event.String()
}

func TopicFor(tag string) string {
	sum := sha256.Sum256([]byte(tag))
	return base64.RawURLEncoding.EncodeToString(sum[:24])
}

func capitalise(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

func itemID(n *notification.Notification) string {
	if n.Item == nil {
		return ""
	}
	return n.Item.GetID().String()
}

func itemSlug(n *notification.Notification) string {
	if n.Item == nil {
		return ""
	}
	if s, ok := n.Item.(datagraph.Slugged); ok {
		return s.GetSlug()
	}
	return ""
}

func urlFor(n *notification.Notification) string {
	switch n.Event {
	case notification.EventThreadReply,
		notification.EventReplyToReply,
		notification.EventPostLike,
		notification.EventProfileMention:
		if id := itemID(n); id != "" {
			return "/t/locate/" + id
		}
		return "/notifications"

	case notification.EventFollow:
		if src, ok := n.Source.Get(); ok {
			return "/m/" + src.Handle
		}
		return "/notifications"

	case notification.EventReportSubmitted, notification.EventReportUpdated:
		return "/reports"

	case notification.EventBugReportSubmitted:
		return "/admin?tab=bug_reports"

	case notification.EventSuggestionPlanned,
		notification.EventSuggestionImplemented,
		notification.EventSuggestionDeclined:
		return "/suggestions"

	case notification.EventWarningIssued:
		if s := itemSlug(n); s != "" {
			return "/m/" + s
		}
		return "/notifications"

	case notification.EventNodeVersionCreated,
		notification.EventNodeVersionApplied,
		notification.EventNodeVersionDeleted:
		if s := itemSlug(n); s != "" {
			return "/l/" + s
		}
		return "/notifications"

	case notification.EventListingOfferReceived:
		if s := itemSlug(n); s != "" {
			return "/flohmarkt/" + s
		}
		return "/flohmarkt?scope=mine"

	case notification.EventListingExpiring:
		return "/flohmarkt?scope=mine"

	case notification.EventAccessRequested:
		return "/access?tab=requests"

	case notification.EventAccessGranted,
		notification.EventAccessRejected,
		notification.EventAccessRevoked,
		notification.EventAccessExpiring:
		return "/access"
	}

	return "/notifications"
}
