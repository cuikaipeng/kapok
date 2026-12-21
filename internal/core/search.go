package core

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dlclark/regexp2"
)

// SearchOptions configures plain-text or full PCRE/ICU-style regex searching.
type SearchOptions struct {
	Query         string
	Regex         bool
	CaseSensitive bool
	WholeWord     bool
}

// SearchMatch represents a single match in byte offsets of a UTF-8 string.
type SearchMatch struct {
	Start int
	End   int
}

// FindAllMatches finds all non-overlapping matches using regexp2 (supporting lookahead,
// lookbehind, and backreferences when Regex is true).
func FindAllMatches(text string, opts SearchOptions) ([]SearchMatch, error) {
	if opts.Query == "" || text == "" {
		return nil, nil
	}
	if !opts.Regex {
		return findPlain(text, opts), nil
	}
	re, err := compileRegexp2(opts)
	if err != nil {
		return nil, err
	}
	runeToByte := buildRuneToByteTable(text)
	var matches []SearchMatch
	m, err := re.FindStringMatch(text)
	for err == nil && m != nil {
		if m.Length > 0 {
			start := runeToByte[m.Index]
			end := runeToByte[m.Index+m.Length]
			matches = append(matches, SearchMatch{Start: start, End: end})
		}
		m, err = re.FindNextMatch(m)
	}
	if err != nil {
		return nil, err
	}
	return matches, nil
}

// ReplaceAll replaces all matches of opts in text with replacement.
// When opts.Regex is true, regexp2 backreferences ($1, ${name}, $&, etc.) are supported.
func ReplaceAll(text string, opts SearchOptions, replacement string) (result string, count int, err error) {
	if opts.Query == "" || text == "" {
		return text, 0, nil
	}
	if !opts.Regex {
		matches := findPlain(text, opts)
		if len(matches) == 0 {
			return text, 0, nil
		}
		var b strings.Builder
		last := 0
		for _, m := range matches {
			b.WriteString(text[last:m.Start])
			b.WriteString(replacement)
			last = m.End
		}
		b.WriteString(text[last:])
		return b.String(), len(matches), nil
	}

	re, err := compileRegexp2(opts)
	if err != nil {
		return text, 0, err
	}
	matches, err := FindAllMatches(text, opts)
	if err != nil {
		return text, 0, err
	}
	if len(matches) == 0 {
		return text, 0, nil
	}
	out, err := re.Replace(text, replacement, -1, -1)
	if err != nil {
		return text, 0, err
	}
	return out, len(matches), nil
}

func compileRegexp2(opts SearchOptions) (*regexp2.Regexp, error) {
	pattern := opts.Query
	if opts.WholeWord {
		pattern = `\b(?:` + pattern + `)\b`
	}
	flags := regexp2.RegexOptions(regexp2.Multiline | regexp2.Unicode)
	if !opts.CaseSensitive {
		flags |= regexp2.IgnoreCase
	}
	re, err := regexp2.Compile(pattern, flags)
	if err != nil {
		return nil, fmt.Errorf("invalid regex: %w", err)
	}
	re.MatchTimeout = 2 * time.Second
	return re, nil
}

func findPlain(text string, opts SearchOptions) []SearchMatch {
	haystack := text
	needle := opts.Query
	if !opts.CaseSensitive {
		// Case-insensitive search using regexp2 with escaped literal to stay Unicode-accurate.
		escaped := regexp2.Escape(opts.Query)
		reOpts := SearchOptions{
			Query:         escaped,
			Regex:         true,
			CaseSensitive: false,
			WholeWord:     opts.WholeWord,
		}
		ms, _ := FindAllMatches(text, reOpts)
		return ms
	}
	var out []SearchMatch
	start := 0
	for {
		idx := strings.Index(haystack[start:], needle)
		if idx < 0 {
			break
		}
		absStart := start + idx
		absEnd := absStart + len(needle)
		if !opts.WholeWord || isWholeWord(text, absStart, absEnd) {
			out = append(out, SearchMatch{Start: absStart, End: absEnd})
		}
		start = absEnd
	}
	return out
}

func isWholeWord(s string, start, end int) bool {
	if start > 0 {
		r, _ := utf8.DecodeLastRuneInString(s[:start])
		if isWordRune(r) {
			return false
		}
	}
	if end < len(s) {
		r, _ := utf8.DecodeRuneInString(s[end:])
		if isWordRune(r) {
			return false
		}
	}
	return true
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func buildRuneToByteTable(s string) []int {
	tbl := make([]int, 0, utf8.RuneCountInString(s)+1)
	for off := range s {
		tbl = append(tbl, off)
	}
	tbl = append(tbl, len(s))
	return tbl
}
