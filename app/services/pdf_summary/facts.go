package pdf_summary

import (
	"regexp"
	"strings"
	"time"

	"github.com/Southclaws/storyden/app/services/semester_suggest"
)

const (
	typeExam      = "Altklausur"
	typeTestat    = "Testat/Kolloquium"
	typeProtocol  = "Gedächtnisprotokoll"
	typeScript    = "Skript/Vorlesung"
	typeSummary   = "Zusammenfassung/Lernzettel"
	typePractical = "Praktikum/Anleitung"
	typeOther     = "Sonstiges"
)

var docTypeValues = []string{typeExam, typeTestat, typeProtocol, typeScript, typeSummary, typePractical, typeOther}

var docTypes = []struct {
	keys  []string
	label string
}{
	{[]string{"gedächtnisprotokoll", "protokoll"}, typeProtocol},
	{[]string{"testat", "kolloquium"}, typeTestat},
	{[]string{"altklausur", "klausur", "prüfung", "exam"}, typeExam},
	{[]string{"zusammenfassung", "summary", "lernzettel"}, typeSummary},
	{[]string{"skript", "vorlesung", "folien", "lecture", "script"}, typeScript},
	{[]string{"praktikum", "anleitung"}, typePractical},
}

func docType(name, text string) string {
	hay := strings.ToLower(name + "\n" + firstRunes(text, 3000))
	for _, d := range docTypes {
		for _, k := range d.keys {
			if strings.Contains(hay, k) {
				return d.label
			}
		}
	}
	return ""
}

func isExamType(t string) bool {
	return t == typeExam || t == typeTestat || t == typeProtocol
}

func normaliseDocType(t string) string {
	t = strings.TrimSpace(t)
	for _, v := range docTypeValues {
		if strings.EqualFold(t, v) {
			return v
		}
	}
	return ""
}

// facts are the parts of a summary computed from the document itself, so they
// are right even when the language model is not.
type facts struct {
	pages     int
	docType   string
	semester  string
	questions int
}

var questionStart = regexp.MustCompile(`(?i)^(aufgabe|frage|question|task)\s*\d`)

func factsOf(name, text string, pages int, now time.Time) facts {
	f := facts{
		pages:     pages,
		docType:   docType(name, text),
		questions: countQuestions(text),
	}
	if term, ok := semester_suggest.DetectTerm(name+"\n"+firstRunes(text, 3000), now); ok {
		f.semester = termLabel(term)
	}
	return f
}

func countQuestions(text string) int {
	seen := map[string]bool{}
	n := 0
	for _, u := range splitUnits(text) {
		key := strings.ToLower(u)
		if seen[key] {
			continue
		}
		seen[key] = true
		if strings.HasSuffix(u, "?") || questionStart.MatchString(u) {
			n++
		}
	}
	return n
}

func firstRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
