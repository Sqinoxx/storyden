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
	notification.EventReplyToReply:          {"Antwort an dich", "hat dir geantwortet"},
	notification.EventPostLike:              {"Gefällt mir", "mag deinen Beitrag"},
	notification.EventFollow:                {"Neuer Follower", "folgt dir jetzt"},
	notification.EventProfileMention:        {"Erwähnung", "hat dich erwähnt"},
	notification.EventEventHostAdded:        {"Mitveranstalter", "hat dich als Veranstalter hinzugefügt"},
	notification.EventMemberAttendingEvent:  {"Neue Zusage", "nimmt an deiner Veranstaltung teil"},
	notification.EventMemberDeclinedEvent:   {"Absage", "hat für deine Veranstaltung abgesagt"},
	notification.EventAttendeeRemoved:       {"Teilnahme entfernt", "hat dich von der Veranstaltung entfernt"},
	notification.EventReportSubmitted:       {"Neue Meldung", "hat einen Inhalt gemeldet"},
	notification.EventReportUpdated:         {"Meldung aktualisiert", "hat eine Meldung bearbeitet"},
	notification.EventBugReportSubmitted:    {"Fehlerbericht", "hat einen Fehler gemeldet"},
	notification.EventSuggestionPlanned:     {"Vorschlag geplant", "hat deinen Vorschlag eingeplant"},
	notification.EventSuggestionImplemented: {"Vorschlag umgesetzt", "hat deinen Vorschlag umgesetzt"},
	notification.EventSuggestionDeclined:    {"Vorschlag abgelehnt", "hat deinen Vorschlag abgelehnt"},
	notification.EventWarningIssued:         {"Verwarnung", "hat dich verwarnt"},
	notification.EventNodeVersionCreated:    {"Neuer Entwurf", "hat einen Entwurf für deine Seite erstellt"},
	notification.EventNodeVersionApplied:    {"Entwurf übernommen", "hat deinen Entwurf übernommen"},
	notification.EventNodeVersionDeleted:    {"Entwurf verworfen", "hat deinen Entwurf verworfen"},
	notification.EventListingOfferReceived:  {"Neues Angebot", "hat ein Angebot für dein Inserat gemacht"},
	notification.EventListingExpiring:       {"Inserat läuft ab", "dein Flohmarkt-Inserat läuft in 3 Tagen ab"},
	notification.EventListingPriceDropped:   {"Preis gesenkt", "hat den Preis eines gemerkten Inserats gesenkt"},
	notification.EventAccessRequested:       {"Zugangsanfrage", "möchte Zugang zu einem Paket"},
	notification.EventAccessGranted:         {"Zugang freigeschaltet", "hat deinen Zugang freigeschaltet"},
	notification.EventAccessRejected:        {"Anfrage abgelehnt", "hat deine Zugangsanfrage abgelehnt"},
	notification.EventAccessRevoked:         {"Zugang entzogen", "hat dir einen Zugang entzogen"},
	notification.EventAccessExpiring:        {"Zugang läuft ab", "dein Zugang läuft bald ab"},
	notification.EventExamProtocolReminder:  {"Gedankenprotokolle", "erinnert dich an deine offenen Gedankenprotokolle"},
	notification.EventStatisticsAlert:       {"Statistik-Warnung", "eine Kennzahl ist auffällig"},
	notification.EventStatisticsGoal:        {"Ziel erreicht", "ihr habt ein Ziel aus der Statistik erreicht"},
	notification.EventStatisticsReport:      {"Wochenbericht", "dein Bericht über die letzte Woche ist da"},
}

func BuildMessage(n *notification.Notification) Message {
	c, ok := copies[n.Event]
	if !ok {
		c = eventCopy{"Benachrichtigung", "Du hast eine neue Benachrichtigung"}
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

	case notification.EventListingOfferReceived, notification.EventListingExpiring:
		if s := itemSlug(n); s != "" {
			return "/flohmarkt/" + s
		}
		return "/flohmarkt?scope=mine"

	case notification.EventListingPriceDropped:
		if s := itemSlug(n); s != "" {
			return "/flohmarkt/" + s
		}
		return "/flohmarkt?scope=favourites"

	case notification.EventAccessRequested:
		return "/access?tab=requests"

	case notification.EventAccessGranted,
		notification.EventAccessRejected,
		notification.EventAccessRevoked,
		notification.EventAccessExpiring:
		return "/access"

	case notification.EventExamProtocolReminder:
		return "/gedankenprotokolle"

	case notification.EventStatisticsAlert, notification.EventStatisticsGoal:
		return "/admin/statistik?bereich=ziele"

	case notification.EventStatisticsReport:
		return "/admin/statistik?bereich=bericht"
	}

	return "/notifications"
}
