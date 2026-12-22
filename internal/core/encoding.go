package core

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	xunicode "golang.org/x/text/encoding/unicode"
)

// EncodingID uniquely identifies a supported text encoding.
type EncodingID string

const (
	EncUTF8        EncodingID = "utf-8"
	EncUTF8BOM     EncodingID = "utf-8-bom"
	EncUTF16LE     EncodingID = "utf-16le"
	EncUTF16BE     EncodingID = "utf-16be"
	EncGB18030     EncodingID = "gb18030"
	EncGBK         EncodingID = "gbk"
	EncBig5        EncodingID = "big5"
	EncShiftJIS    EncodingID = "shift_jis"
	EncEUCJP       EncodingID = "euc-jp"
	EncISO2022JP   EncodingID = "iso-2022-jp"
	EncEUCKR       EncodingID = "euc-kr"
	EncWindows1252 EncodingID = "windows-1252"
	EncISO88591    EncodingID = "iso-8859-1"
)

// EncodingInfo describes a supported text encoding.
type EncodingInfo struct {
	ID    EncodingID
	Name  string
	Group string
	BOM   []byte
	enc   encoding.Encoding
}

var supportedEncodings = []EncodingInfo{
	{ID: EncUTF8, Name: "UTF-8", Group: "Unicode"},
	{ID: EncUTF8BOM, Name: "UTF-8 with BOM", Group: "Unicode", BOM: []byte{0xEF, 0xBB, 0xBF}},
	{ID: EncUTF16LE, Name: "UTF-16 LE", Group: "Unicode", BOM: []byte{0xFF, 0xFE}, enc: xunicode.UTF16(xunicode.LittleEndian, xunicode.ExpectBOM)},
	{ID: EncUTF16BE, Name: "UTF-16 BE", Group: "Unicode", BOM: []byte{0xFE, 0xFF}, enc: xunicode.UTF16(xunicode.BigEndian, xunicode.ExpectBOM)},
	{ID: EncGB18030, Name: "GB 18030", Group: "Chinese", enc: simplifiedchinese.GB18030},
	{ID: EncGBK, Name: "GBK", Group: "Chinese", enc: simplifiedchinese.GBK},
	{ID: EncBig5, Name: "Big5", Group: "Chinese", enc: traditionalchinese.Big5},
	{ID: EncShiftJIS, Name: "Shift JIS", Group: "Japanese", enc: japanese.ShiftJIS},
	{ID: EncEUCJP, Name: "EUC-JP", Group: "Japanese", enc: japanese.EUCJP},
	{ID: EncISO2022JP, Name: "ISO-2022-JP", Group: "Japanese", enc: japanese.ISO2022JP},
	{ID: EncEUCKR, Name: "EUC-KR", Group: "Korean", enc: korean.EUCKR},
	{ID: EncWindows1252, Name: "Windows-1252", Group: "Western", enc: charmap.Windows1252},
	{ID: EncISO88591, Name: "ISO-8859-1", Group: "Western", enc: charmap.ISO8859_1},
}

// Encodings returns all supported text encodings in display order.
func Encodings() []EncodingInfo {
	out := make([]EncodingInfo, len(supportedEncodings))
	copy(out, supportedEncodings)
	return out
}

// LookupEncoding returns the EncodingInfo for id, falling back to UTF-8.
func LookupEncoding(id EncodingID) EncodingInfo {
	for _, info := range supportedEncodings {
		if info.ID == id {
			return info
		}
	}
	return supportedEncodings[0]
}

// DetectAndDecode inspects raw bytes (BOM, UTF-8 validity, ISO-2022 escape sequences,
// and multi-byte heuristics) and decodes them to a UTF-8 Go string.
func DetectAndDecode(raw []byte) (text string, enc EncodingID, err error) {
	if len(raw) == 0 {
		return "", EncUTF8, nil
	}
	// 1. Explicit BOM checks first.
	if bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) {
		s, err := DecodeWith(raw, EncUTF8BOM)
		return s, EncUTF8BOM, err
	}
	if bytes.HasPrefix(raw, []byte{0xFF, 0xFE}) {
		s, err := DecodeWith(raw, EncUTF16LE)
		return s, EncUTF16LE, err
	}
	if bytes.HasPrefix(raw, []byte{0xFE, 0xFF}) {
		s, err := DecodeWith(raw, EncUTF16BE)
		return s, EncUTF16BE, err
	}

	// 2. Heuristic for BOM-less UTF-16 (lots of NUL bytes on even or odd offsets).
	if guessed, ok := detectBOMlessUTF16(raw); ok {
		s, err := DecodeWith(raw, guessed)
		if err == nil {
			return s, guessed, nil
		}
	}

	// 3. Valid UTF-8 (covers ASCII and modern UTF-8).
	if utf8.Valid(raw) {
		// Check for ISO-2022-JP escape sequences embedded in 7-bit ASCII.
		if bytes.Contains(raw, []byte{0x1B, '$', 'B'}) || bytes.Contains(raw, []byte{0x1B, '$', '@'}) {
			if s, err := DecodeWith(raw, EncISO2022JP); err == nil {
				return s, EncISO2022JP, nil
			}
		}
		return string(raw), EncUTF8, nil
	}

	// 4. Score CJK and Western legacy encodings by round-trip fidelity & valid rune score.
	candidates := []EncodingID{EncGB18030, EncShiftJIS, EncEUCJP, EncBig5, EncEUCKR, EncWindows1252}
	bestID := EncWindows1252
	bestScore := -1
	bestText := ""
	for _, cand := range candidates {
		decoded, err := DecodeWith(raw, cand)
		if err != nil {
			continue
		}
		score := scoreDecodedText(decoded, cand)
		if score > bestScore {
			bestScore = score
			bestID = cand
			bestText = decoded
		}
	}
	if bestScore >= 0 {
		return bestText, bestID, nil
	}
	// Ultimate lossy fallback.
	return string(bytes.ToValidUTF8(raw, []byte("\uFFFD"))), EncUTF8, nil
}

func detectBOMlessUTF16(raw []byte) (EncodingID, bool) {
	n := min(len(raw), 512)
	if n < 4 || n%2 != 0 {
		return "", false
	}
	var evenNul, oddNul int
	for i := 0; i < n; i += 2 {
		if raw[i] == 0 {
			evenNul++
		}
		if raw[i+1] == 0 {
			oddNul++
		}
	}
	pairs := n / 2
	if oddNul > pairs/3 && evenNul < pairs/10 {
		return EncUTF16LE, true
	}
	if evenNul > pairs/3 && oddNul < pairs/10 {
		return EncUTF16BE, true
	}
	return "", false
}

func scoreDecodedText(s string, id EncodingID) int {
	if s == "" {
		return 0
	}
	replacements := strings.Count(s, "\uFFFD")
	if replacements > 0 {
		return -1
	}
	score := 100
	var cjk, kana, hangul, ctrl int
	for _, r := range s {
		switch {
		case r >= 0x4E00 && r <= 0x9FFF:
			cjk++
		case (r >= 0x3040 && r <= 0x30FF):
			kana++
		case (r >= 0xAC00 && r <= 0xD7AF):
			hangul++
		case r < 0x20 && r != '\n' && r != '\r' && r != '\t':
			ctrl++
		}
	}
	score -= ctrl * 30
	switch id {
	case EncShiftJIS, EncEUCJP:
		score += kana*8 + cjk*2
	case EncGB18030, EncGBK, EncBig5:
		score += cjk * 3
	case EncEUCKR:
		score += hangul * 6
	case EncWindows1252:
		score += 1
	}
	return score
}

// DecodeWith decodes raw bytes using the explicitly specified encoding.
func DecodeWith(raw []byte, id EncodingID) (string, error) {
	switch id {
	case EncUTF8:
		return string(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})), nil
	case EncUTF8BOM:
		return string(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})), nil
	case EncUTF16LE:
		dec := xunicode.UTF16(xunicode.LittleEndian, xunicode.UseBOM).NewDecoder()
		out, err := dec.Bytes(raw)
		return string(out), err
	case EncUTF16BE:
		dec := xunicode.UTF16(xunicode.BigEndian, xunicode.UseBOM).NewDecoder()
		out, err := dec.Bytes(raw)
		return string(out), err
	default:
		info := LookupEncoding(id)
		if info.enc == nil {
			return string(raw), nil
		}
		out, err := info.enc.NewDecoder().Bytes(raw)
		if err != nil {
			return "", err
		}
		return string(out), nil
	}
}

// EncodeWith converts a UTF-8 string into bytes in the target encoding.
// Returns an error if the text contains characters that cannot be represented
// unless replaceUnsupported is true (in which case '?' is substituted).
func EncodeWith(text string, id EncodingID, replaceUnsupported bool) ([]byte, error) {
	switch id {
	case EncUTF8:
		return []byte(text), nil
	case EncUTF8BOM:
		out := make([]byte, 0, len(text)+3)
		out = append(out, 0xEF, 0xBB, 0xBF)
		out = append(out, text...)
		return out, nil
	case EncUTF16LE:
		enc := xunicode.UTF16(xunicode.LittleEndian, xunicode.ExpectBOM).NewEncoder()
		return enc.Bytes([]byte(text))
	case EncUTF16BE:
		enc := xunicode.UTF16(xunicode.BigEndian, xunicode.ExpectBOM).NewEncoder()
		return enc.Bytes([]byte(text))
	default:
		info := LookupEncoding(id)
		if info.enc == nil {
			return []byte(text), nil
		}
		enc := info.enc.NewEncoder()
		if replaceUnsupported {
			enc = encoding.ReplaceUnsupported(enc)
		}
		return enc.Bytes([]byte(text))
	}
}

// IncompatibleChar marks a character that cannot be cleanly represented in a target encoding.
type IncompatibleChar struct {
	Offset int // byte offset in UTF-8 string
	Line   int // 1-based line number
	Col    int // 1-based rune column
	Rune   rune
	Code   string // e.g. "U+1F680"
	Reason string
}

// IsUnicodeEncoding reports whether id can encode every valid Unicode scalar value
// without loss, letting callers skip incompatible-character scans cleanly.
func IsUnicodeEncoding(id EncodingID) bool {
	switch id {
	case EncUTF8, EncUTF8BOM, EncUTF16LE, EncUTF16BE:
		return true
	default:
		return false
	}
}

// FindIncompatibleChars scans text for runes that cannot round-trip cleanly into id.
// This mirrors CotEditor's signature Incompatible Characters inspector.
func FindIncompatibleChars(text string, id EncodingID, limit int) []IncompatibleChar {
	if limit <= 0 {
		limit = 200
	}
	if IsUnicodeEncoding(id) {
		// All valid Unicode scalar values are representable in UTF-8 and UTF-16.
		return nil
	}
	info := LookupEncoding(id)
	if info.enc == nil {
		return nil
	}
	enc := info.enc.NewEncoder()
	var issues []IncompatibleChar
	line, col := 1, 1
	var buf [4]byte
	for off, r := range text {
		if r == '\n' {
			line++
			col = 1
			continue
		}
		n := utf8.EncodeRune(buf[:], r)
		if _, err := enc.Bytes(buf[:n]); err != nil {
			issues = append(issues, IncompatibleChar{
				Offset: off,
				Line:   line,
				Col:    col,
				Rune:   r,
				Code:   fmt.Sprintf("U+%04X", r),
				Reason: fmt.Sprintf("Cannot encode in %s", info.Name),
			})
			enc.Reset()
			if len(issues) >= limit {
				break
			}
		}
		col++
	}
	return issues
}
