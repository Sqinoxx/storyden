package pdf_summary

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/Southclaws/storyden/app/services/account/semester"
)

const missing = "nicht angegeben"

const (
	labelPages       = "Seitenanzahl"
	labelType        = "Dokumentart"
	labelSubject     = "Fach"
	labelSemester    = "Semester"
	labelPeople      = "Dozent/Uni"
	labelSolutions   = "Lösungen enthalten"
	labelQuestions   = "Fragen/Aufgaben"
	labelDescription = "Kurzbeschreibung"
	labelTopics      = "Themen"
	labelTerms       = "Stichworte"
)

// fields hold every value of a summary. All summaries render the same labels
// in the same order, so members can compare documents at a glance.
type fields struct {
	facts
	subject     string
	people      string
	solutions   string
	description string
	topics      []string
}

func render(f fields) string {
	var b strings.Builder
	line(&b, labelPages, count(f.pages, ""))
	line(&b, labelType, f.docType)
	line(&b, labelSubject, f.subject)
	line(&b, labelSemester, f.semester)
	line(&b, labelPeople, f.people)
	if isExamType(f.docType) {
		line(&b, labelSolutions, f.solutions)
		line(&b, labelQuestions, count(f.questions, "ca. "))
	}
	line(&b, labelDescription, f.description)
	list(&b, labelTopics, f.topics)
	return b.String()
}

// renderPreview shows the facts known without the language model under the
// same labels as a finished summary.
func renderPreview(f facts, terms []string) string {
	var b strings.Builder
	line(&b, labelPages, count(f.pages, ""))
	line(&b, labelType, f.docType)
	line(&b, labelSemester, f.semester)
	if isExamType(f.docType) {
		line(&b, labelQuestions, count(f.questions, "ca. "))
	}
	if len(terms) > 0 {
		line(&b, labelTerms, strings.Join(terms, ", "))
	}
	return b.String()
}

func line(b *strings.Builder, label, value string) {
	if strings.TrimSpace(value) == "" {
		value = missing
	}
	fmt.Fprintf(b, "<p><strong>%s:</strong> %s</p>", label, html.EscapeString(value))
}

func list(b *strings.Builder, label string, items []string) {
	if len(items) == 0 {
		line(b, label, "")
		return
	}
	fmt.Fprintf(b, "<p><strong>%s:</strong></p><ul>", label)
	for _, it := range items {
		fmt.Fprintf(b, "<li>%s</li>", html.EscapeString(it))
	}
	b.WriteString("</ul>")
}

func count(n int, prefix string) string {
	if n <= 0 {
		return ""
	}
	return prefix + strconv.Itoa(n)
}

func termLabel(t semester.Term) string {
	if t.Winter {
		return fmt.Sprintf("WS %02d/%02d", t.Year%100, (t.Year+1)%100)
	}
	return fmt.Sprintf("SoSe %02d", t.Year%100)
}
