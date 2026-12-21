package core

import (
	"strings"
	"unicode/utf8"
)

// SpaceCJK inserts a single ASCII space between CJK ideographs/Kana/Hangul and
// adjacent ASCII letters or digits (Pangu spacing), while preserving URLs,
// inline code spans, and existing whitespace. It is strictly idempotent.
func SpaceCJK(text string) string {
	if text == "" {
		return ""
	}
	lines := strings.Split(text, "\n")
	inFence := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		spaced, _, changed := SpaceCJKLine(line, 0)
		if changed {
			lines[i] = spaced
		}
	}
	return strings.Join(lines, "\n")
}

// SpaceCJKLine applies CJK-Latin spacing to a single line and adjusts caretByteCol
// so live auto-spacing while typing never shifts the user's cursor unexpectedly.
// Content inside backtick code spans (`...`) or URLs (http://, https://) is left untouched.
func SpaceCJKLine(line string, caretByteCol int) (string, int, bool) {
	if line == "" {
		return line, caretByteCol, false
	}
	if caretByteCol < 0 {
		caretByteCol = 0
	}
	if caretByteCol > len(line) {
		caretByteCol = len(line)
	}

	skip := protectedRanges(line)
	var b strings.Builder
	b.Grow(len(line) + 8)

	var prev rune
	var prevEnd int
	hasPrev := false
	newCaret := caretByteCol
	changed := false

	for off := 0; off < len(line); {
		r, size := utf8.DecodeRuneInString(line[off:])
		if hasPrev && !isProtected(skip, off) && !isProtected(skip, prevEnd-1) && needsCJKSpace(prev, r) {
			b.WriteByte(' ')
			changed = true
			if off <= caretByteCol {
				newCaret++
			}
		}
		b.WriteString(line[off : off+size])
		prev = r
		prevEnd = off + size
		hasPrev = true
		off += size
	}

	if !changed {
		return line, caretByteCol, false
	}
	return b.String(), newCaret, true
}

func needsCJKSpace(a, b rune) bool {
	return (isCJKChar(a) && isANSChar(b)) || (isANSChar(a) && isCJKChar(b))
}

// isCJKChar matches CJK Unified Ideographs, Hiragana, Katakana, and Hangul syllables
// (explicitly excluding full-width CJK punctuation such as ，。！？「」).
func isCJKChar(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || // CJK Unified Ideographs
		(r >= 0x3400 && r <= 0x4DBF) || // CJK Extension A
		(r >= 0xF900 && r <= 0xFAFF) || // CJK Compatibility Ideographs
		(r >= 0x3040 && r <= 0x309F) || // Hiragana
		(r >= 0x30A0 && r <= 0x30FF) || // Katakana
		(r >= 0xAC00 && r <= 0xD7AF) || // Hangul Syllables
		(r >= 0x20000 && r <= 0x2CEAF) // CJK Extensions B-E
}

// isANSChar matches ASCII alphanumeric characters.
func isANSChar(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

type byteSpan struct{ start, end int }

// protectedRanges marks inline backtick code spans and URLs so spacing won't corrupt them.
func protectedRanges(line string) []byteSpan {
	var spans []byteSpan
	// Inline code spans: `...`
	for i := 0; i < len(line); {
		if line[i] == '`' {
			j := strings.IndexByte(line[i+1:], '`')
			if j >= 0 {
				end := i + 1 + j + 1
				spans = append(spans, byteSpan{i, end})
				i = end
				continue
			}
		}
		i++
	}
	// URLs: http://... or https://...
	for _, prefix := range []string{"https://", "http://"} {
		idx := 0
		for {
			at := strings.Index(line[idx:], prefix)
			if at < 0 {
				break
			}
			start := idx + at
			end := start + len(prefix)
			for end < len(line) {
				r, sz := utf8.DecodeRuneInString(line[end:])
				if r <= ' ' || isCJKChar(r) || r == ')' || r == ']' || r == '>' || r == '"' || r == '\'' {
					break
				}
				end += sz
			}
			spans = append(spans, byteSpan{start, end})
			idx = end
		}
	}
	return spans
}

func isProtected(spans []byteSpan, pos int) bool {
	if pos < 0 {
		return false
	}
	for _, sp := range spans {
		if pos >= sp.start && pos < sp.end {
			return true
		}
	}
	return false
}
