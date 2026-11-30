package pdf_summary

import (
	"strings"
)

const (
	chunkChars = 4500
	maxChunks  = 12
)

// chunkText splits text into pieces of at most chunkChars runes at line
// boundaries. Short lines repeated across pages, such as running headers and
// footers, are kept only once.
func chunkText(text string) []string {
	seen := map[string]bool{}
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			continue
		}
		if len([]rune(line)) <= 120 {
			key := strings.ToLower(line)
			if seen[key] {
				continue
			}
			seen[key] = true
		}
		lines = append(lines, splitLong(line)...)
	}

	var chunks []string
	var b strings.Builder
	size := 0
	for _, line := range lines {
		n := len([]rune(line)) + 1
		if size > 0 && size+n > chunkChars {
			chunks = append(chunks, strings.TrimSpace(b.String()))
			b.Reset()
			size = 0
		}
		b.WriteString(line)
		b.WriteByte('\n')
		size += n
	}
	if size > 0 {
		chunks = append(chunks, strings.TrimSpace(b.String()))
	}
	return chunks
}

func splitLong(line string) []string {
	if len([]rune(line)) < chunkChars {
		return []string{line}
	}
	var out []string
	for _, s := range splitSentences(line) {
		r := []rune(s)
		for len(r) >= chunkChars {
			out = append(out, string(r[:chunkChars-1]))
			r = r[chunkChars-1:]
		}
		if len(r) > 0 {
			out = append(out, string(r))
		}
	}
	return out
}

// sampleChunks keeps at most max chunks spread evenly over the document,
// always including the first and the last.
func sampleChunks(chunks []string, max int) []string {
	if len(chunks) <= max {
		return chunks
	}
	if max <= 1 {
		return chunks[:max]
	}
	out := make([]string, 0, max)
	last := len(chunks) - 1
	for i := range max {
		out = append(out, chunks[(i*last+(max-1)/2)/(max-1)])
	}
	return out
}
