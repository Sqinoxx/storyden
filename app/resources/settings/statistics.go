package settings

const (
	DefaultStatisticsRawRetentionDays      = 90
	DefaultStatisticsActivityRetentionDays = 400

	MinStatisticsRetentionDays = 7
	MaxStatisticsRetentionDays = 3650
)

// Statistics is the resolved form of StatisticsServiceSettings.
type Statistics struct {
	Enabled               bool
	Pages                 bool
	Activity              bool
	Devices               bool
	Search                bool
	Files                 bool
	Notifications         bool
	Logins                bool
	AI                    bool
	Performance           bool
	Server                bool
	IncludeTeam           bool
	RawRetentionDays      int
	ActivityRetentionDays int
}

func (s *Settings) Statistics() Statistics {
	in := s.Services.OrZero().Statistics.OrZero()
	on := in.Enabled.Or(true)

	return Statistics{
		Enabled:               on,
		Pages:                 on && in.Pages.Or(true),
		Activity:              on && in.Activity.Or(true),
		Devices:               on && in.Devices.Or(true),
		Search:                on && in.Search.Or(true),
		Files:                 on && in.Files.Or(true),
		Notifications:         on && in.Notifications.Or(true),
		Logins:                on && in.Logins.Or(true),
		AI:                    on && in.AI.Or(true),
		Performance:           on && in.Performance.Or(true),
		Server:                on && in.Server.Or(true),
		IncludeTeam:           in.IncludeTeam.Or(false),
		RawRetentionDays:      clampRetention(in.RawRetentionDays.Or(DefaultStatisticsRawRetentionDays)),
		ActivityRetentionDays: clampRetention(in.ActivityRetentionDays.Or(DefaultStatisticsActivityRetentionDays)),
	}
}

func clampRetention(days int) int {
	return min(max(days, MinStatisticsRetentionDays), MaxStatisticsRetentionDays)
}
