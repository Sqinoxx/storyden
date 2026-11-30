package pdf_summary

import (
	"sort"
	"strings"

	"github.com/Southclaws/storyden/app/services/summary_text"
)

const (
	maxTopics         = 8
	minDescRunes      = 30
	maxDescRunes      = 600
	maxTopicRunes     = 60
	maxSubjectRunes   = 60
	maxPersonRunes    = 80
	fallbackTopicsLen = 6
)

var placeholders = toSet(`unbekannt unklar keine keiner kein nicht angegeben n/a na none unknown -`)

func cleanValue(s string, max int) string {
	s = strings.Trim(strings.Join(strings.Fields(s), " "), " -•*.,;:\"'")
	if placeholders[strings.ToLower(s)] || strings.EqualFold(s, missing) {
		return ""
	}
	if len([]rune(s)) > max {
		return ""
	}
	return s
}

func cleanTopics(in []string, max int) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range in {
		t = cleanValue(t, maxTopicRunes)
		key := strings.ToLower(t)
		if t == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, t)
		if len(out) == max {
			break
		}
	}
	return out
}

// mergeTopics ranks the topics of all chunks by how many chunks named them.
func mergeTopics(notes []*chunkNotes) []string {
	type entry struct {
		text  string
		count int
		first int
	}
	byKey := map[string]*entry{}
	pos := 0
	for _, n := range notes {
		if n == nil {
			continue
		}
		for _, t := range cleanTopics(n.Topics, 5) {
			key := strings.ToLower(t)
			if e, ok := byKey[key]; ok {
				e.count++
				continue
			}
			byKey[key] = &entry{text: t, count: 1, first: pos}
			pos++
		}
	}

	entries := make([]*entry, 0, len(byKey))
	for _, e := range byKey {
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].count != entries[j].count {
			return entries[i].count > entries[j].count
		}
		return entries[i].first < entries[j].first
	})

	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.text
	}
	return out
}

func mergeSolutions(notes []*chunkNotes) string {
	total, yes := 0, 0
	for _, n := range notes {
		if n == nil {
			continue
		}
		total++
		if n.Solutions {
			yes++
		}
	}
	switch {
	case total == 0:
		return ""
	case yes == 0:
		return "nein"
	case yes == total:
		return "ja"
	default:
		return "teilweise"
	}
}

// mergePeople keeps only names that literally appear in the document, since
// small models like to invent a plausible lecturer or university.
func mergePeople(notes []*chunkNotes, text string) string {
	hay := strings.ToLower(text)
	pick := func(get func(*chunkNotes) string) string {
		counts := map[string]int{}
		var order []string
		for _, n := range notes {
			if n == nil {
				continue
			}
			v := cleanValue(get(n), maxPersonRunes)
			if len([]rune(v)) < 3 || !strings.Contains(hay, strings.ToLower(v)) {
				continue
			}
			if counts[v] == 0 {
				order = append(order, v)
			}
			counts[v]++
		}
		best := ""
		for _, v := range order {
			if counts[v] > counts[best] {
				best = v
			}
		}
		return best
	}

	var parts []string
	if l := pick(func(n *chunkNotes) string { return n.Lecturer }); l != "" {
		parts = append(parts, l)
	}
	if u := pick(func(n *chunkNotes) string { return n.University }); u != "" {
		parts = append(parts, u)
	}
	return strings.Join(parts, ", ")
}

// buildFields checks the model's overview against the document and combines
// it with the computed facts. It reports false when the overview is unusable
// and worth asking for again.
func buildFields(f facts, o *overview, notes []*chunkNotes, text string) (fields, bool) {
	desc := strings.Join(strings.Fields(o.Description), " ")
	if n := len([]rune(desc)); n < minDescRunes || n > maxDescRunes {
		return fields{}, false
	}
	if !summary_text.SameLanguage(desc, text) {
		return fields{}, false
	}

	if t := normaliseDocType(o.DocType); t != "" && (t != typeOther || f.docType == "") {
		f.docType = t
	}
	if f.docType == "" {
		f.docType = typeOther
	}

	topics := cleanTopics(o.Topics, maxTopics)
	if len(topics) == 0 {
		topics = cleanTopics(mergeTopics(notes), fallbackTopicsLen)
	}

	return fields{
		facts:       f,
		subject:     cleanValue(o.Subject, maxSubjectRunes),
		people:      mergePeople(notes, text),
		solutions:   mergeSolutions(notes),
		description: desc,
		topics:      topics,
	}, true
}
