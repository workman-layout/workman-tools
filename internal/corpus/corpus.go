// Package corpus cleans up text before it is analyzed.
package corpus

import "strings"

// Unwrap undoes hard line wrapping, as in Project Gutenberg texts. Within a
// paragraph (lines separated by a single newline), the line breaks are
// replaced by one space. Blank lines, which separate paragraphs, are kept.
// Carriage returns are removed and trailing spaces at line ends are trimmed.
func Unwrap(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	lines := strings.Split(text, "\n")
	var b strings.Builder
	b.Grow(len(text))
	for i, line := range lines {
		line = strings.TrimRight(line, " \t")
		b.WriteString(line)
		if i == len(lines)-1 {
			break
		}
		next := strings.TrimSpace(lines[i+1])
		// Keep the break when this line or the next is blank; otherwise the
		// line was wrapped mid-paragraph.
		if line == "" || next == "" {
			b.WriteByte('\n')
		} else {
			b.WriteByte(' ')
		}
	}
	return b.String()
}
