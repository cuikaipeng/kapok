package core

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// SortLines sorts lines in text alphabetically (ascending, optionally case-insensitive).
func SortLines(text string, caseInsensitive bool) string {
	lines := strings.Split(text, "\n")
	slices.SortFunc(lines, func(a, b string) int {
		if caseInsensitive {
			return strings.Compare(strings.ToLower(a), strings.ToLower(b))
		}
		return strings.Compare(a, b)
	})
	return strings.Join(lines, "\n")
}

// UniqueLines removes duplicate lines while preserving first-occurrence order.
func UniqueLines(text string) string {
	lines := strings.Split(text, "\n")
	seen := make(map[string]struct{}, len(lines))
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if _, ok := seen[l]; ok {
			continue
		}
		seen[l] = struct{}{}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// ReverseLines reverses the order of lines in text.
func ReverseLines(text string) string {
	lines := strings.Split(text, "\n")
	slices.Reverse(lines)
	return strings.Join(lines, "\n")
}

// TrimTrailingWhitespace strips trailing spaces and tabs from every line.
func TrimTrailingWhitespace(text string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	return strings.Join(lines, "\n")
}

// NormalizeNFC normalizes Unicode text to Canonical Decomposition followed by Canonical Composition (NFC).
func NormalizeNFC(text string) string { return norm.NFC.String(text) }

// NormalizeNFD normalizes Unicode text to Canonical Decomposition (NFD).
func NormalizeNFD(text string) string { return norm.NFD.String(text) }

// PrettyJSON formats JSON text with 2-space indentation.
func PrettyJSON(text string) (string, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(text), "", "  "); err != nil {
		return text, err
	}
	return buf.String(), nil
}

// MinifyJSON removes insignificant whitespace from JSON text.
func MinifyJSON(text string) (string, error) {
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(text)); err != nil {
		return text, err
	}
	return buf.String(), nil
}
