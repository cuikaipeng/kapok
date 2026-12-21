package core

import "testing"

func TestSpaceCJK(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"使用Kapok编辑器", "使用 Kapok 编辑器"},
		{"共13种编码和6套主题", "共 13 种编码和 6 套主题"},
		{"2026年12月21日发布v1版本", "2026 年 12 月 21 日发布 v1 版本"},
		{"Hello木棉World", "Hello 木棉 World"},
		{"中文，标点。English!", "中文，标点。English!"},
		{"已经 有 空格 Kapok 123 了", "已经 有 空格 Kapok 123 了"},
		{"访问 https://github.com/cuikaipeng/kapok 查看", "访问 https://github.com/cuikaipeng/kapok 查看"},
		{"行内代码 `中文abc123` 不应改动，但外面的中文abc要加空格", "行内代码 `中文abc123` 不应改动，但外面的中文 abc 要加空格"},
		{"```go\n// 代码块里的中文abc不改\n```\n正文中文abc要改", "```go\n// 代码块里的中文abc不改\n```\n正文中文 abc 要改"},
	}
	for _, tc := range cases {
		got := SpaceCJK(tc.in)
		if got != tc.want {
			t.Errorf("SpaceCJK(%q)\n got: %q\nwant: %q", tc.in, got, tc.want)
		}
		// Must be strictly idempotent.
		if again := SpaceCJK(got); again != got {
			t.Errorf("SpaceCJK not idempotent on %q -> %q", got, again)
		}
	}
}

func TestSpaceCJKLineCaretAdjustment(t *testing.T) {
	// Typing "K" right after "木棉" (6 bytes): caret is at end (7 bytes).
	line := "木棉K"
	spaced, newCol, changed := SpaceCJKLine(line, len(line))
	if !changed || spaced != "木棉 K" || newCol != len("木棉 K") {
		t.Fatalf("got (%q, %d, %v), want (%q, %d, true)", spaced, newCol, changed, "木棉 K", len("木棉 K"))
	}
	// Caret positioned BEFORE the boundary should stay unchanged.
	spaced2, newCol2, changed2 := SpaceCJKLine("木棉K", 3) // after "木"
	if !changed2 || spaced2 != "木棉 K" || newCol2 != 3 {
		t.Fatalf("got (%q, %d, %v), want (%q, 3, true)", spaced2, newCol2, changed2, "木棉 K")
	}
}
