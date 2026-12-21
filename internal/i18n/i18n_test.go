package i18n

import "testing"

func TestResolve(t *testing.T) {
	cases := []struct {
		tag  string
		want Lang
	}{
		{"zh", LangZH},
		{"zh-Hans", LangZH},
		{"zh-Hans-CN", LangZH},
		{"zh_CN", LangZH},
		{"zh-TW", LangZH},
		{"en", LangEN},
		{"en-US", LangEN},
		{"ja-JP", LangEN},
		{"", LangEN},
	}
	for _, tc := range cases {
		if got := Resolve(tc.tag); got != tc.want {
			t.Errorf("Resolve(%q) = %q, want %q", tc.tag, got, tc.want)
		}
	}
	if ResolveMode(ModeEN, "zh-Hans-CN") != LangEN {
		t.Fatal("explicit EN should override system ZH")
	}
	if ResolveMode(ModeZH, "en-US") != LangZH {
		t.Fatal("explicit ZH should override system EN")
	}
	if ResolveMode(ModeSystem, "zh-Hans-CN") != LangZH {
		t.Fatal("system mode should follow ZH")
	}
}
