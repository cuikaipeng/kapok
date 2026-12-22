package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncodingRoundTripAndDetect(t *testing.T) {
	samples := []struct {
		name string
		enc  EncodingID
		text string
	}{
		{"UTF8", EncUTF8, "Kapok 木棉 editor\nHello world"},
		{"UTF8BOM", EncUTF8BOM, "带 BOM 的 UTF-8 文件"},
		{"UTF16LE", EncUTF16LE, "UTF-16 Little Endian 文本"},
		{"UTF16BE", EncUTF16BE, "UTF-16 Big Endian 文本"},
		{"GB18030", EncGB18030, "简体中文 GB18030 编码测试"},
		{"ShiftJIS", EncShiftJIS, "日本語のシフトJISテスト"},
		{"EUCJP", EncEUCJP, "日本語のEUC-JPテスト"},
	}

	for _, tc := range samples {
		t.Run(tc.name, func(t *testing.T) {
			encoded, err := EncodeWith(tc.text, tc.enc, false)
			if err != nil {
				t.Fatalf("EncodeWith(%s) error: %v", tc.enc, err)
			}
			decoded, detected, err := DetectAndDecode(encoded)
			if err != nil {
				t.Fatalf("DetectAndDecode(%s) error: %v", tc.enc, err)
			}
			if decoded != tc.text {
				t.Fatalf("decoded mismatch: got %q, want %q (detected %s)", decoded, tc.text, detected)
			}
			if tc.enc == EncUTF8BOM || tc.enc == EncUTF16LE || tc.enc == EncUTF16BE || tc.enc == EncUTF8 {
				if detected != tc.enc {
					t.Fatalf("detected encoding = %s, want %s", detected, tc.enc)
				}
			}
		})
	}
}

func TestFindIncompatibleChars(t *testing.T) {
	// Emoji and CJK cannot be represented in ISO-8859-1.
	text := "Hello 木棉 🚀\nLine 2"
	issues := FindIncompatibleChars(text, EncISO88591, 50)
	if len(issues) != 3 {
		t.Fatalf("got %d incompatible chars, want 3: %+v", len(issues), issues)
	}
	if issues[0].Line != 1 || issues[0].Code != "U+6728" {
		t.Fatalf("first issue = %+v", issues[0])
	}
	// UTF-8 has zero incompatible characters.
	if got := FindIncompatibleChars(text, EncUTF8, 50); len(got) != 0 {
		t.Fatalf("UTF-8 should have 0 incompatible chars, got %d", len(got))
	}
}

func TestStatsAndUnicodeInspector(t *testing.T) {
	st := ComputeStats("Hello 木棉\nworld 123")
	if st.Lines != 2 || st.Words != 5 {
		t.Fatalf("stats = %+v, want Lines=2 Words=5", st)
	}
	info, ok := InspectAtOffset("Hello 木棉", 6)
	if !ok {
		t.Fatal("InspectAtOffset returned false")
	}
	if info.Code != "U+6728" || info.UTF8Hex != "E6 9C A8" {
		t.Fatalf("InspectAtOffset = %+v", info)
	}
	if !strings.Contains(info.Name, "CJK") {
		t.Fatalf("unexpected Unicode name: %q", info.Name)
	}
}

func TestStatsWriterChunked(t *testing.T) {
	sample := "Hello 木棉 🚀\nworld 123\r\n日本語とEnglish混合\t  end"
	want := ComputeStats(sample)
	raw := []byte(sample)
	for _, chunk := range []int{1, 2, 3, 5, 7, 13} {
		var sw, swStr StatsWriter
		for i := 0; i < len(raw); i += chunk {
			end := min(i+chunk, len(raw))
			if _, err := sw.Write(raw[i:end]); err != nil {
				t.Fatalf("chunk=%d write error: %v", chunk, err)
			}
			if _, err := swStr.WriteString(sample[i:end]); err != nil {
				t.Fatalf("chunk=%d writeString error: %v", chunk, err)
			}
		}
		if got := sw.Stats(); got != want {
			t.Fatalf("chunk=%d StatsWriter.Write=%+v, want %+v", chunk, got, want)
		}
		if got := swStr.Stats(); got != want {
			t.Fatalf("chunk=%d StatsWriter.WriteString=%+v, want %+v", chunk, got, want)
		}
	}
	var empty StatsWriter
	if got := empty.Stats(); got != (DocumentStats{Lines: 1}) {
		t.Fatalf("empty StatsWriter=%+v, want Lines=1", got)
	}
}

func TestOutlineExtraction(t *testing.T) {
	md := "# Title\n\n```go\n# not heading\n```\n\n## Section A\n### Sub B\n"
	items := ExtractOutline("Markdown", md)
	if len(items) != 3 {
		t.Fatalf("markdown outline = %+v, want 3", items)
	}
	if items[0].Title != "Title" || items[1].Level != 1 || items[2].Line != 7 {
		t.Fatalf("unexpected outline items: %+v", items)
	}

	goSrc := "package main\n\ntype App struct{}\n\nfunc (a *App) Run() {}\nfunc main() {}\n"
	goItems := ExtractOutline("Go", goSrc)
	if len(goItems) != 3 {
		t.Fatalf("go outline = %+v, want 3", goItems)
	}
}

func TestRegexSearchAndReplace(t *testing.T) {
	// Test lookbehind and backreferences via regexp2 (which stdlib regexp cannot do!).
	text := "price: $10, cost: $25, tag: 99"
	opts := SearchOptions{
		Query: `(?<=\$)\d+`,
		Regex: true,
	}
	matches, err := FindAllMatches(text, opts)
	if err != nil {
		t.Fatalf("FindAllMatches error: %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("matches = %+v, want 2", matches)
	}
	if text[matches[0].Start:matches[0].End] != "10" || text[matches[1].Start:matches[1].End] != "25" {
		t.Fatalf("matched wrong slices: %q, %q", text[matches[0].Start:matches[0].End], text[matches[1].Start:matches[1].End])
	}

	replaced, count, err := ReplaceAll("foo_bar baz_qux", SearchOptions{
		Query: `(\w+)_(\w+)`,
		Regex: true,
	}, "$2-$1")
	if err != nil {
		t.Fatalf("ReplaceAll error: %v", err)
	}
	if count != 2 || replaced != "bar-foo qux-baz" {
		t.Fatalf("ReplaceAll = (%q, %d), want (%q, 2)", replaced, count, "bar-foo qux-baz")
	}
}

func TestTransforms(t *testing.T) {
	if got := SortLines("b\na\nc", false); got != "a\nb\nc" {
		t.Fatalf("SortLines = %q", got)
	}
	if got := UniqueLines("a\nb\na\nc\nb"); got != "a\nb\nc" {
		t.Fatalf("UniqueLines = %q", got)
	}
	if got := TrimTrailingWhitespace("a  \nb\t \nc"); got != "a\nb\nc" {
		t.Fatalf("TrimTrailingWhitespace = %q", got)
	}
	pretty, err := PrettyJSON(`{"a":1,"b":[2,3]}`)
	if err != nil || !strings.Contains(pretty, "\n  \"a\": 1") {
		t.Fatalf("PrettyJSON = %q, err=%v", pretty, err)
	}
}

func TestSessionAtomicRoundTrip(t *testing.T) {
	dir := t.TempDir()
	sessPath := SessionPathForSettings(filepath.Join(dir, "settings.json"))

	// Missing session file reports ok=false.
	if _, ok := LoadSession(sessPath); ok {
		t.Fatalf("expected missing session file to return ok=false")
	}

	// Corrupt JSON reports ok=false without crashing.
	if err := os.WriteFile(sessPath, []byte("{bad-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := LoadSession(sessPath); ok {
		t.Fatalf("expected corrupt session file to return ok=false")
	}

	want := Session{
		Version:     1,
		ActiveIndex: 1,
		FolderPath:  filepath.Join(dir, "workspace"),
		Tabs: []SessionTab{
			{
				Path:     filepath.Join(dir, "notes.txt"),
				Title:    "notes.txt",
				LangName: "Plain Text",
				Encoding: EncUTF8,
				Caret:    42,
				ScrollY:  210.5,
			},
			{
				Title:        "未命名",
				LangName:     "Markdown",
				Encoding:     EncUTF8,
				Caret:        12,
				Dirty:        true,
				DraftContent: "# 临时想法\n测试内容",
				IsUntitled:   true,
			},
		},
	}
	if err := SaveSession(sessPath, want); err != nil {
		t.Fatalf("SaveSession error: %v", err)
	}
	got, ok := LoadSession(sessPath)
	if !ok {
		t.Fatalf("LoadSession returned ok=false after SaveSession")
	}
	if got.ActiveIndex != want.ActiveIndex || got.FolderPath != want.FolderPath || len(got.Tabs) != len(want.Tabs) {
		t.Fatalf("loaded session mismatch:\n got=%+v\nwant=%+v", got, want)
	}
	if got.Tabs[0].Path != want.Tabs[0].Path || got.Tabs[0].Caret != 42 || got.Tabs[0].ScrollY != 210.5 {
		t.Fatalf("tab[0] mismatch: %+v", got.Tabs[0])
	}
	if !got.Tabs[1].IsUntitled || !got.Tabs[1].Dirty || got.Tabs[1].DraftContent != want.Tabs[1].DraftContent {
		t.Fatalf("tab[1] mismatch: %+v", got.Tabs[1])
	}

	// Verify no temporary atomic-write files are left behind.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".session-") {
			t.Fatalf("leftover temp session file found: %s", e.Name())
		}
	}
}
