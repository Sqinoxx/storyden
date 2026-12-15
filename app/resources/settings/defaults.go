package settings

import (
	"time"

	"github.com/Southclaws/opt"
	"github.com/Southclaws/storyden/app/resources/account/authentication"
	"github.com/Southclaws/storyden/app/resources/datagraph"
)

const (
	DefaultTitle       = "Storyden"
	DefaultDescription = "A forum for the modern age"
	DefaultContent     = `<body>
<p>Welcome to your new community!</p>
<p>You can edit this content by clicking Edit below.</p>
<p>This is a <em>rich text section</em> for telling visitors what your community is about.</p>
<p>Add a link to your <a href="https://discord.gg/XF6ZBGF9XF">Discord</a> or other sites.</p>
<p>Enjoy!</p>
</body>`
)
const DefaultColour = "hsl(157, 65%, 44%)"

// skip error check, we know it's correct, it's literally above ^^
var defaultContent, _ = datagraph.NewRichText(DefaultContent)

var DefaultSettings = Settings{
	Title:              opt.New(DefaultTitle),
	Description:        opt.New(DefaultDescription),
	Content:            opt.New(defaultContent),
	AccentColour:       opt.New(DefaultColour),
	AuthenticationMode: opt.New(authentication.ModeHandle),
	RegistrationMode:   opt.New(RegistrationModePublic),
	Services: opt.New(ServiceSettings{
		Moderation: opt.New(ModerationServiceSettings{
			ThreadBodyLengthMax: opt.New(60000),
			ReplyBodyLengthMax:  opt.New(10000),
			SignatureLengthMax:  opt.New(500),
		}),
		Content: opt.New(ContentServiceSettings{
			RepliesPerPage: opt.New(DefaultRepliesPerPage),
			ThreadsPerPage: opt.New(DefaultThreadsPerPage),
		}),
		Market: opt.New(MarketServiceSettings{
			ListingDurationDays:  opt.New(DefaultListingDurationDays),
			ExpiredRetentionDays: opt.New(DefaultExpiredRetentionDays),
			Categories:           opt.New(DefaultMarketCategories),
		}),
		Session: opt.New(SessionServiceSettings{
			IdleTimeout:       opt.New(DefaultSessionIdleTimeout),
			RememberMeDefault: opt.New(DefaultRememberMeDuration),
			RememberMeMax:     opt.New(DefaultRememberMeMax),
		}),
	}),
}

const (
	DefaultRepliesPerPage = 15
	DefaultThreadsPerPage = 50

	DefaultListingDurationDays = 90
	MaxListingDurationDays     = 365

	DefaultExpiredRetentionDays = 120
	MaxExpiredRetentionDays     = 3650

	DefaultSessionIdleTimeout = time.Hour
	DefaultRememberMeDuration = time.Hour * 24 * 30
	DefaultRememberMeMax      = time.Hour * 24 * 365
)

// RepliesPerPage resolves the configured thread reply page size.
func (s *Settings) RepliesPerPage() int {
	return clampPageSize(contentSettings(s).RepliesPerPage, DefaultRepliesPerPage, 200)
}

// ThreadsPerPage resolves the configured thread list page size.
func (s *Settings) ThreadsPerPage() int {
	return clampPageSize(contentSettings(s).ThreadsPerPage, DefaultThreadsPerPage, 100)
}

// SessionIdleTimeout is the sliding window applied to sessions issued without
// "remember me".
func (s *Settings) SessionIdleTimeout() time.Duration {
	return sessionSettings(s).IdleTimeout.Or(DefaultSessionIdleTimeout)
}

// RememberMeDuration resolves a member's requested session length against the
// instance default and maximum.
func (s *Settings) RememberMeDuration(requested opt.Optional[time.Duration]) time.Duration {
	session := sessionSettings(s)
	max := session.RememberMeMax.Or(DefaultRememberMeMax)

	duration := requested.Or(session.RememberMeDefault.Or(DefaultRememberMeDuration))

	if duration > max {
		return max
	}
	if duration < time.Hour {
		return time.Hour
	}

	return duration
}

// MarketEnabled reports whether the Flohmarkt is open to all members. While it
// is in beta (unset or false) only admins and listing moderators can use it.
func (s *Settings) MarketEnabled() bool {
	return s.Services.OrZero().Market.OrZero().Enabled.OrZero()
}

func (s *Settings) aiSettings() AIServiceSettings {
	return s.Services.OrZero().AI.OrZero()
}

func (s *Settings) AIThreadSummaryEnabled() bool {
	return s.aiSettings().ThreadSummary.Or(false)
}

func (s *Settings) AITagSuggestionEnabled() bool {
	return s.aiSettings().TagSuggestion.Or(true)
}

func (s *Settings) AISemesterSuggestionEnabled() bool {
	return s.aiSettings().SemesterSuggestion.Or(true)
}

func (s *Settings) AILibraryAssistEnabled() bool {
	return s.aiSettings().LibraryAssist.Or(true)
}

func (s *Settings) AIPDFSummaryEnabled() bool {
	return s.aiSettings().PDFSummary.Or(false)
}

func (s *Settings) AIPDFSummaryBackgroundEnabled() bool {
	return s.AIPDFSummaryEnabled() && s.aiSettings().PDFSummaryBackground.Or(true)
}

func (s *Settings) AIPDFSummaryNightOnly() bool {
	return s.aiSettings().PDFSummaryNightOnly.Or(true)
}

const (
	DefaultPDFSummaryNightStart = 23
	DefaultPDFSummaryNightEnd   = 5
)

// AIPDFSummaryNight is the hour window, in server local time, for background
// PDF summaries and the larger model. An invalid or empty window falls back to
// the defaults.
func (s *Settings) AIPDFSummaryNight() (start, end int) {
	ai := s.aiSettings()
	start = ai.PDFSummaryNightStart.Or(DefaultPDFSummaryNightStart)
	end = ai.PDFSummaryNightEnd.Or(DefaultPDFSummaryNightEnd)
	if start < 0 || start > 23 || end < 0 || end > 23 || start == end {
		return DefaultPDFSummaryNightStart, DefaultPDFSummaryNightEnd
	}
	return start, end
}

func (s *Settings) AIPDFSummaryLargeModel() bool {
	return s.aiSettings().PDFSummaryLargeModel.Or(false)
}

var DefaultExams = []ExamType{
	{
		ID:            "physikum",
		Name:          "Physikum",
		TitleTemplate: "Fragensammlung zum Physikum {semester} {jahr}",
		Subjects: []ExamSubject{
			{ID: "anatomie", Name: "Anatomie"},
			{ID: "biochemie", Name: "Biochemie"},
			{ID: "physiologie", Name: "Physiologie"},
			{ID: "zahnersatzkunde", Name: "Zahnersatzkunde"},
		},
	},
	{
		ID:            "staatsexamen",
		Name:          "Staatsexamen",
		TitleTemplate: "Fragensammlung zum Staatsexamen {semester} {jahr}",
		Subjects: []ExamSubject{
			{ID: "mkg", Name: "MKG"},
			{ID: "kfo", Name: "KFO"},
			{ID: "cons", Name: "Cons"},
			{ID: "prothetik", Name: "Prothetik"},
		},
	},
}

func (s *Settings) Exams() []ExamType {
	c := s.Services.OrZero().Exam.OrZero().Exams.OrZero()
	if len(c) == 0 {
		c = DefaultExams
	}
	out := make([]ExamType, len(c))
	for i, e := range c {
		e.Subjects = append([]ExamSubject{}, e.Subjects...)
		out[i] = e
	}
	return out
}

func (s *Settings) ExamEnabled() bool {
	return s.Services.OrZero().Exam.OrZero().Enabled.OrZero()
}

func (s *Settings) ExamFieldRequired(id string) bool {
	v, ok := s.Services.OrZero().Exam.OrZero().RequiredFields.OrZero()[id]
	return !ok || v
}

func (s *Settings) ExamRequiredFields() map[string]bool {
	out := map[string]bool{}
	for k, v := range s.Services.OrZero().Exam.OrZero().RequiredFields.OrZero() {
		out[k] = v
	}
	return out
}

func (s *Settings) ExamLogoAsset() opt.Optional[string] {
	v := s.Services.OrZero().Exam.OrZero().LogoAsset.OrZero()
	if v == "" {
		return opt.NewEmpty[string]()
	}
	return opt.New(v)
}

var DefaultMarketCategories = []MarketCategory{
	{ID: "books", Name: "Bücher & Skripten"},
	{ID: "instruments", Name: "Instrumente & Ausrüstung"},
	{ID: "electronics", Name: "Elektronik"},
	{ID: "clothing", Name: "Kleidung"},
	{ID: "furniture", Name: "Möbel & Wohnen"},
	{ID: "tickets", Name: "Tickets"},
	{ID: "other", Name: "Sonstiges"},
}

// MarketCategories resolves the admin-defined Flohmarkt categories, falling
// back to the defaults when none are configured.
func (s *Settings) MarketCategories() []MarketCategory {
	c := s.Services.OrZero().Market.OrZero().Categories.OrZero()
	if len(c) == 0 {
		return DefaultMarketCategories
	}
	return c
}

func (s *Settings) HasMarketCategory(id string) bool {
	for _, c := range s.MarketCategories() {
		if c.ID == id {
			return true
		}
	}
	return false
}

// ListingDuration resolves how long a Flohmarkt listing stays visible.
func (s *Settings) ListingDuration() time.Duration {
	days := clampPageSize(s.Services.OrZero().Market.OrZero().ListingDurationDays, DefaultListingDurationDays, MaxListingDurationDays)
	return time.Duration(days) * 24 * time.Hour
}

func (s *Settings) ExpiredListingRetention() time.Duration {
	days := clampPageSize(s.Services.OrZero().Market.OrZero().ExpiredRetentionDays, DefaultExpiredRetentionDays, MaxExpiredRetentionDays)
	return time.Duration(days) * 24 * time.Hour
}

func contentSettings(s *Settings) ContentServiceSettings {
	return s.Services.OrZero().Content.OrZero()
}

func sessionSettings(s *Settings) SessionServiceSettings {
	return s.Services.OrZero().Session.OrZero()
}

func clampPageSize(configured opt.Optional[int], fallback int, max int) int {
	size := configured.Or(fallback)

	if size < 1 {
		return fallback
	}
	if size > max {
		return max
	}

	return size
}
