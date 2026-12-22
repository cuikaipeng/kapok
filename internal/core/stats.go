package core

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/unicode/runenames"
)

// DocumentStats holds live text metrics displayed in the Inspector and Status Bar.
type DocumentStats struct {
	Lines      int
	Words      int
	Chars      int
	Bytes      int
	NonWSChars int
}

// ComputeStats calculates line, word, character, and byte counts for text.
func ComputeStats(text string) DocumentStats {
	if text == "" {
		return DocumentStats{Lines: 1}
	}
	var w StatsWriter
	_, _ = w.WriteString(text)
	return w.Stats()
}

// StatsWriter computes DocumentStats incrementally as bytes or strings are streamed into it
// (e.g. via editor.Buffer.WriteTo), avoiding full-document string or []byte allocations on large files.
type StatsWriter struct {
	st     DocumentStats
	inWord bool
	seen   bool
	rem    [utf8.UTFMax]byte
	remLen int
}

// WriteString implements io.StringWriter so rope.Text.WriteTo streams string chunks
// with zero heap allocations.
func (w *StatsWriter) WriteString(s string) (int, error) {
	if len(s) == 0 {
		return 0, nil
	}
	w.seen = true
	w.st.Bytes += len(s)

	data := s
	if w.remLen > 0 {
		for len(data) > 0 && w.remLen < utf8.UTFMax {
			w.rem[w.remLen] = data[0]
			w.remLen++
			data = data[1:]
			for w.remLen > 0 && utf8.FullRune(w.rem[:w.remLen]) {
				r, sz := utf8.DecodeRune(w.rem[:w.remLen])
				w.st, w.inWord = stepStatsRune(w.st, w.inWord, r)
				copy(w.rem[:], w.rem[sz:w.remLen])
				w.remLen -= sz
			}
			if w.remLen == 0 {
				break
			}
		}
	}

	i := 0
	for i < len(data) {
		b := data[i]
		if b < utf8.RuneSelf {
			w.st.Chars++
			if b == '\n' {
				w.st.Lines++
				w.inWord = false
			} else if b == ' ' || b == '\t' || b == '\r' || b == '\v' || b == '\f' {
				w.inWord = false
			} else {
				w.st.NonWSChars++
				if !w.inWord {
					w.st.Words++
					w.inWord = true
				}
			}
			i++
			continue
		}
		if !utf8.FullRuneInString(data[i:]) {
			w.remLen = copy(w.rem[:], data[i:])
			break
		}
		r, sz := utf8.DecodeRuneInString(data[i:])
		w.st, w.inWord = stepStatsRune(w.st, w.inWord, r)
		i += sz
	}
	return len(s), nil
}

// Write implements io.Writer, handling UTF-8 runes split across arbitrary chunk boundaries.
func (w *StatsWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	w.seen = true
	w.st.Bytes += len(p)

	data := p
	if w.remLen > 0 {
		for len(data) > 0 && w.remLen < utf8.UTFMax {
			w.rem[w.remLen] = data[0]
			w.remLen++
			data = data[1:]
			for w.remLen > 0 && utf8.FullRune(w.rem[:w.remLen]) {
				r, sz := utf8.DecodeRune(w.rem[:w.remLen])
				w.st, w.inWord = stepStatsRune(w.st, w.inWord, r)
				copy(w.rem[:], w.rem[sz:w.remLen])
				w.remLen -= sz
			}
			if w.remLen == 0 {
				break
			}
		}
	}

	i := 0
	for i < len(data) {
		b := data[i]
		if b < utf8.RuneSelf {
			w.st.Chars++
			if b == '\n' {
				w.st.Lines++
				w.inWord = false
			} else if b == ' ' || b == '\t' || b == '\r' || b == '\v' || b == '\f' {
				w.inWord = false
			} else {
				w.st.NonWSChars++
				if !w.inWord {
					w.st.Words++
					w.inWord = true
				}
			}
			i++
			continue
		}
		if !utf8.FullRune(data[i:]) {
			w.remLen = copy(w.rem[:], data[i:])
			break
		}
		r, sz := utf8.DecodeRune(data[i:])
		w.st, w.inWord = stepStatsRune(w.st, w.inWord, r)
		i += sz
	}
	return len(p), nil
}

// Stats returns the accumulated DocumentStats (safe to call without mutating w).
func (w *StatsWriter) Stats() DocumentStats {
	if !w.seen {
		return DocumentStats{Lines: 1}
	}
	out := w.st
	inWord := w.inWord
	rem := w.rem[:w.remLen]
	for len(rem) > 0 {
		r, sz := utf8.DecodeRune(rem)
		rem = rem[sz:]
		out, inWord = stepStatsRune(out, inWord, r)
	}
	out.Lines++
	return out
}

func stepStatsRune(st DocumentStats, inWord bool, r rune) (DocumentStats, bool) {
	st.Chars++
	if r == '\n' {
		st.Lines++
	}
	if unicode.IsSpace(r) {
		return st, false
	}
	st.NonWSChars++
	// Treat CJK ideographs individually as words when counting mixed prose/code.
	if isCJKWordRune(r) {
		st.Words++
		return st, false
	}
	if !inWord {
		st.Words++
		return st, true
	}
	return st, true
}

func isCJKWordRune(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) ||
		(r >= 0x3400 && r <= 0x4DBF) ||
		(r >= 0x3040 && r <= 0x30FF) ||
		(r >= 0xAC00 && r <= 0xD7AF)
}

// CharInfo holds detailed Unicode properties for the Character Inspector.
type CharInfo struct {
	Rune     rune
	Display  string
	Code     string // e.g. "U+6728"
	Name     string // e.g. "CJK UNIFIED IDEOGRAPH-6728"
	Category string // e.g. "Letter"
	UTF8Hex  string // e.g. "E6 9C A8"
	UTF16Hex string // e.g. "6728"
}

// InspectRune returns detailed Unicode metadata for a rune.
func InspectRune(r rune) CharInfo {
	var u8 [4]byte
	n := utf8.EncodeRune(u8[:], r)
	u8Parts := make([]string, n)
	for i := range n {
		u8Parts[i] = fmt.Sprintf("%02X", u8[i])
	}

	u16 := utf16.Encode([]rune{r})
	u16Parts := make([]string, len(u16))
	for i, v := range u16 {
		u16Parts[i] = fmt.Sprintf("%04X", v)
	}

	name := runenames.Name(r)
	if name == "" || name == "<control>" {
		name = controlCharName(r)
	}

	disp := string(r)
	switch r {
	case ' ':
		disp = "␣ (Space)"
	case '\t':
		disp = "⇥ (Tab)"
	case '\n':
		disp = "↵ (LF)"
	case '\r':
		disp = "↵ (CR)"
	default:
		if unicode.IsControl(r) {
			disp = fmt.Sprintf("Ctrl (0x%02X)", r)
		}
	}

	return CharInfo{
		Rune:     r,
		Display:  disp,
		Code:     fmt.Sprintf("U+%04X", r),
		Name:     name,
		Category: runeCategory(r),
		UTF8Hex:  strings.Join(u8Parts, " "),
		UTF16Hex: strings.Join(u16Parts, " "),
	}
}

// InspectAtOffset inspects the rune at or immediately preceding byte offset off.
func InspectAtOffset(text string, off int) (CharInfo, bool) {
	if text == "" {
		return CharInfo{}, false
	}
	if off < 0 {
		off = 0
	}
	if off >= len(text) {
		r, _ := utf8.DecodeLastRuneInString(text)
		if r == utf8.RuneError {
			return CharInfo{}, false
		}
		return InspectRune(r), true
	}
	r, _ := utf8.DecodeRuneInString(text[off:])
	if r == utf8.RuneError {
		return CharInfo{}, false
	}
	return InspectRune(r), true
}

func controlCharName(r rune) string {
	switch r {
	case '\t':
		return "CHARACTER TABULATION"
	case '\n':
		return "LINE FEED (LF)"
	case '\r':
		return "CARRIAGE RETURN (CR)"
	case 0:
		return "NULL"
	case 0x1B:
		return "ESCAPE"
	default:
		return "CONTROL / UNNAMED"
	}
}

func runeCategory(r rune) string {
	switch {
	case unicode.IsLetter(r):
		return "Letter"
	case unicode.IsDigit(r):
		return "Digit"
	case unicode.IsSpace(r):
		return "Whitespace"
	case unicode.IsPunct(r):
		return "Punctuation"
	case unicode.IsSymbol(r):
		return "Symbol"
	case unicode.IsMark(r):
		return "Mark"
	case unicode.IsControl(r):
		return "Control"
	default:
		return "Other"
	}
}
