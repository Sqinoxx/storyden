package analytics_watch

import (
	"fmt"
	"math"
	"time"

	"golang.org/x/text/language"
	"golang.org/x/text/message"

	usage "github.com/Southclaws/storyden/app/resources/analytics"
	"github.com/Southclaws/storyden/app/services/analytics"
)

var german = message.NewPrinter(language.German)

var goalText = map[GoalState]string{
	GoalReached: "Erreicht",
	GoalOnTrack: "Auf Kurs",
	GoalBehind:  "Reicht so nicht",
	GoalMissed:  "Verfehlt",
	GoalOpen:    "Offen",
}

func format(unit analytics.Unit, v float64) string {
	switch unit {
	case analytics.UnitAverage:
		return german.Sprintf("%.1f", v)
	case analytics.UnitPercent:
		return german.Sprintf("%.0f %%", v*100)
	case analytics.UnitEuro:
		return german.Sprintf("%.0f €", v)
	case analytics.UnitDuration:
		return formatDuration(v)
	case analytics.UnitBytes:
		return formatBytes(v)
	default:
		return german.Sprintf("%.0f", v)
	}
}

func formatDuration(seconds float64) string {
	if seconds < 10 {
		return german.Sprintf("%.1f s", seconds)
	}
	whole := int(math.Round(seconds))
	switch {
	case whole < 60:
		return fmt.Sprintf("%d s", whole)
	case whole < 3600:
		return fmt.Sprintf("%d min %d s", whole/60, whole%60)
	default:
		return fmt.Sprintf("%d h %d min", whole/3600, whole%3600/60)
	}
}

func formatBytes(v float64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	i := 0
	for v >= 1000 && i < len(units)-1 {
		v /= 1000
		i++
	}
	if i == 0 || v >= 100 {
		return german.Sprintf("%.0f %s", v, units[i])
	}
	return german.Sprintf("%.1f %s", v, units[i])
}

func changeText(value, previous *float64) string {
	if value == nil || previous == nil {
		return ""
	}
	if *previous == 0 {
		if *value == 0 {
			return "unverändert"
		}
		return "vorher 0"
	}
	percent := (*value - *previous) / *previous * 100
	switch {
	case math.Abs(percent) < 0.5:
		return "unverändert"
	case percent > 0:
		return german.Sprintf("+%.0f %%", percent)
	default:
		return german.Sprintf("−%.0f %%", -percent)
	}
}

func describeAlert(a usage.Alert) string {
	m, _ := analytics.FindMeasure(a.Measure)

	when := "an einem Tag"
	if a.Window == WindowWeek {
		when = "in sieben Tagen"
	}

	limit := format(m.Unit, a.Threshold)
	rule := ""
	switch a.Condition {
	case ConditionAbove:
		rule = "mehr als " + limit
	case ConditionBelow:
		rule = "weniger als " + limit
	case ConditionRise:
		rule = "mindestens " + format(analytics.UnitPercent, a.Threshold) + " mehr als eine Woche davor"
	case ConditionDrop:
		rule = "mindestens " + format(analytics.UnitPercent, a.Threshold) + " weniger als eine Woche davor"
	}

	out := fmt.Sprintf("%s %s: %s.", m.Label, when, rule)
	if a.Value == nil {
		return out
	}
	if a.Base != nil {
		return fmt.Sprintf("%s Gemessen: %s statt %s.", out, format(m.Unit, *a.Value), format(m.Unit, *a.Base))
	}
	return fmt.Sprintf("%s Gemessen: %s.", out, format(m.Unit, *a.Value))
}

func spanOf(from, to string) string {
	short := func(day string) string {
		at, err := time.Parse(usage.DayFormat, day)
		if err != nil {
			return day
		}
		return at.Format("2.1.")
	}
	return short(from) + " bis " + short(to)
}
