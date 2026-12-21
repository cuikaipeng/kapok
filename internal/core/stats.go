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
	st := DocumentStats{
		Lines: 1,
		Bytes: len(text),
	}
	inWord := false
	for _, r := range text {
		st.Chars++
		if r == '\n' {
			st.Lines++
		}
		if unicode.IsSpace(r) {
			inWord = false
			continue
		}
		st.NonWSChars++
		// Treat CJK ideographs individually as words when counting mixed prose/code.
		if isCJKWordRune(r) {
			st.Words++
			inWord = false
			continue
		}
		if !inWord {
			st.Words++
			inWord = true
		}
	}
	return st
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
