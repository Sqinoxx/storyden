package pdf_summary

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Southclaws/opt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Southclaws/storyden/app/resources/asset"
)

var testNow = time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC)

func longScript(paragraphs int) string {
	var b strings.Builder
	for i := range paragraphs {
		fmt.Fprintf(&b, "Kapitel %d\n", i+1)
		fmt.Fprintf(&b, "%s\n", strings.Repeat(fmt.Sprintf("Die Totalprothese im Abschnitt %d wird nach der Abformung und der Kieferrelationsbestimmung hergestellt. ", i), 6))
		b.WriteString("Seite 1 von 99\n")
	}
	return b.String()
}

func TestChunkTextRespectsSizeAndDropsRepeatedFooters(t *testing.T) {
	chunks := chunkText(longScript(40))
	require.Greater(t, len(chunks), 1)
	for _, c := range chunks {
		assert.LessOrEqual(t, len([]rune(c)), chunkChars)
	}
	joined := strings.Join(chunks, "\n")
	assert.Equal(t, 1, strings.Count(joined, "Seite 1 von 99"))
	assert.Contains(t, joined, "Kapitel 40")
}

func TestChunkTextSplitsOverlongLines(t *testing.T) {
	line := strings.Repeat("Kariesprophylaxe mit Fluorid ist wirksam. ", 400)
	for _, c := range chunkText(line) {
		assert.LessOrEqual(t, len([]rune(c)), chunkChars)
	}
}

func TestSampleChunksSpreadsEvenly(t *testing.T) {
	var chunks []string
	for i := range 40 {
		chunks = append(chunks, fmt.Sprint(i))
	}
	got := sampleChunks(chunks, maxChunks)
	require.Len(t, got, maxChunks)
	assert.Equal(t, "0", got[0])
	assert.Equal(t, "39", got[len(got)-1])

	short := chunks[:5]
	assert.Equal(t, short, sampleChunks(short, maxChunks))
}

func TestFactsOfExam(t *testing.T) {
	text := "Altklausur Zahnerhaltung WS 22/23\n" + sampleExam()
	f := factsOf("altklausur-ze.pdf", text, 4, testNow)

	assert.Equal(t, 4, f.pages)
	assert.Equal(t, typeExam, f.docType)
	assert.Equal(t, "WS 22/23", f.semester)
	assert.Equal(t, len(topics)*2, f.questions)
}

func TestDocTypeDistinguishesTestatAndProtocol(t *testing.T) {
	assert.Equal(t, typeTestat, docType("testat-anatomie.pdf", ""))
	assert.Equal(t, typeProtocol, docType("gedächtnisprotokoll-physikum.pdf", ""))
	assert.Equal(t, typeScript, docType("vorlesung.pdf", ""))
	assert.Equal(t, "", docType("scan.pdf", "nichts"))
}

func TestRenderAlwaysHasAllLabels(t *testing.T) {
	html := render(fields{facts: facts{docType: typeScript}})

	for _, l := range []string{labelPages, labelType, labelSubject, labelSemester, labelPeople, labelDescription, labelTopics} {
		assert.Contains(t, html, "<strong>"+l+":</strong>")
	}
	assert.NotContains(t, html, labelSolutions)
	assert.NotContains(t, html, labelQuestions)
	assert.Contains(t, html, "<strong>Seitenanzahl:</strong> nicht angegeben")
}

func TestRenderExamFields(t *testing.T) {
	html := render(fields{
		facts:       facts{pages: 12, docType: typeExam, semester: "WS 24/25", questions: 40},
		subject:     "Prothetik",
		people:      "Prof. Dr. Muster",
		solutions:   "teilweise",
		description: "Altklausur mit Fragen zur Totalprothese.",
		topics:      []string{"Totalprothese", "<b>Abformung</b>"},
	})

	assert.Contains(t, html, "<strong>Seitenanzahl:</strong> 12")
	assert.Contains(t, html, "<strong>Lösungen enthalten:</strong> teilweise")
	assert.Contains(t, html, "<strong>Fragen/Aufgaben:</strong> ca. 40")
	assert.Contains(t, html, "<li>Totalprothese</li>")
	assert.NotContains(t, html, "<b>")

	order := []string{labelPages, labelType, labelSubject, labelSemester, labelPeople, labelSolutions, labelQuestions, labelDescription, labelTopics}
	last := -1
	for _, l := range order {
		i := strings.Index(html, "<strong>"+l+":")
		require.Greater(t, i, last, l)
		last = i
	}
}

func TestRenderPreviewEscapesHTML(t *testing.T) {
	html := renderPreview(facts{pages: 2}, []string{"<script>alert(1)</script>"})
	assert.NotContains(t, html, "<script>")
	assert.Contains(t, html, "<strong>Seitenanzahl:</strong> 2")
	assert.Contains(t, html, "<strong>Stichworte:</strong>")
}

func TestMergeTopicsRanksByFrequency(t *testing.T) {
	got := mergeTopics([]*chunkNotes{
		{Topics: []string{"Abformung", "Totalprothese"}},
		nil,
		{Topics: []string{"totalprothese", " - Kieferrelation", "Einleitung"}},
		{Topics: []string{"Totalprothese", "unbekannt"}},
	})
	assert.Equal(t, []string{"Totalprothese", "Abformung", "Kieferrelation", "Einleitung"}, got)
}

func TestMergeSolutions(t *testing.T) {
	yes, no := &chunkNotes{Solutions: true}, &chunkNotes{}
	assert.Equal(t, "ja", mergeSolutions([]*chunkNotes{yes, yes}))
	assert.Equal(t, "nein", mergeSolutions([]*chunkNotes{no, nil}))
	assert.Equal(t, "teilweise", mergeSolutions([]*chunkNotes{yes, no}))
	assert.Equal(t, "", mergeSolutions(nil))
}

func TestMergePeopleDropsInventedNames(t *testing.T) {
	text := "Klausur Prothetik bei Prof. Dr. Muster an der Universität Musterstadt"
	got := mergePeople([]*chunkNotes{
		{Lecturer: "Prof. Dr. Erfunden", University: "Universität Musterstadt"},
		{Lecturer: "Prof. Dr. Muster", University: "Charité"},
	}, text)
	assert.Equal(t, "Prof. Dr. Muster, Universität Musterstadt", got)

	assert.Equal(t, "", mergePeople([]*chunkNotes{{Lecturer: "Dr. Niemand"}}, text))
}

func TestBuildFieldsChecksOverview(t *testing.T) {
	text := "Altklausur Prothetik. Die Fragen sind für das Staatsexamen und werden mit der Lösung besprochen, die bei der Totalprothese wichtig ist."
	f := facts{docType: typeExam}
	notes := []*chunkNotes{{Topics: []string{"Totalprothese"}, Solutions: true}}

	_, ok := buildFields(f, &overview{Description: "zu kurz"}, notes, text)
	assert.False(t, ok)

	_, ok = buildFields(f, &overview{Description: "This is an old exam and it is about the complete denture that is used for the patients."}, notes, text)
	assert.False(t, ok, "english description for a german document")

	fl, ok := buildFields(f, &overview{
		DocType:     "Sonstiges",
		Subject:     "unbekannt",
		Description: "Eine Altklausur aus der Prothetik mit Fragen und Lösungen zur Totalprothese.",
	}, notes, text)
	require.True(t, ok)
	assert.Equal(t, typeExam, fl.docType, "Sonstiges does not replace a detected type")
	assert.Equal(t, "", fl.subject)
	assert.Equal(t, []string{"Totalprothese"}, fl.topics, "falls back to chunk topics")
	assert.Equal(t, "ja", fl.solutions)

	fl, ok = buildFields(facts{}, &overview{
		DocType:     "Skript/Vorlesung",
		Description: "Ein Skript aus der Prothetik mit den Grundlagen und der Lösung für die Totalprothese.",
		Topics:      []string{"Totalprothese", "Totalprothese", "Abformung"},
	}, notes, text)
	require.True(t, ok)
	assert.Equal(t, typeScript, fl.docType)
	assert.Equal(t, []string{"Totalprothese", "Abformung"}, fl.topics)
}

func TestStoredSummarySurvivesPageBreaks(t *testing.T) {
	cases := map[string]struct{ legacy, current string }{
		"text layer": {"Anamnese\nBefund\nSpeicheltest", "Anamnese\n\fBefund\n\fSpeicheltest\n\f"},
		"pdftotext":  {"Anamnese\n\nBefund", "Anamnese\n\f\nBefund\n\f"},
		"rasterised": {"Anamnese\n\n\n\nSpeicheltest", "Anamnese\n\f\n\fSpeicheltest\n\f"},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			a := &asset.Asset{Summary: opt.New(asset.Summary{HTML: "<p>x</p>", Hash: hashOf(c.legacy)})}

			_, ok := stored(a, strings.TrimSpace(c.current))
			assert.True(t, ok)
		})
	}

	a := &asset.Asset{Summary: opt.New(asset.Summary{HTML: "<p>x</p>", Hash: hashOf("Anamnese")})}
	_, ok := stored(a, "Kariesrisiko\n\f")
	assert.False(t, ok)
}
