package assets

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed fonts/JetBrainsMono-Regular.ttf
var jetBrainsMonoRegular []byte

//go:embed fonts/JetBrainsMono-Bold.ttf
var jetBrainsMonoBold []byte

//go:embed fonts/FiraCode-Regular.ttf
var firaCodeRegular []byte

//go:embed fonts/FiraCode-Bold.ttf
var firaCodeBold []byte

//go:embed fonts/IBMPlexMono-Regular.ttf
var ibmPlexMonoRegular []byte

//go:embed fonts/IBMPlexMono-Bold.ttf
var ibmPlexMonoBold []byte

//go:embed fonts/SourceCodePro-Regular.ttf
var sourceCodeProRegular []byte

//go:embed fonts/SourceCodePro-Bold.ttf
var sourceCodeProBold []byte

//go:embed fonts/Hack-Regular.ttf
var hackRegular []byte

//go:embed fonts/Hack-Bold.ttf
var hackBold []byte

// BundledFont describes a curated open-source monospace font embedded in Kapok.
type BundledFont struct {
	Family  string
	License string
	DescZH  string
	DescEN  string
	Regular []byte
	Bold    []byte
}

// DisplayDesc returns the localized description for this font.
func (f BundledFont) DisplayDesc(zh bool) string {
	if zh {
		return f.DescZH
	}
	return f.DescEN
}

var bundledFonts = []BundledFont{
	{
		Family:  "JetBrains Mono",
		License: "OFL 1.1",
		DescZH:  "字高舒展、字符辨识度极高的现代编程字体",
		DescEN:  "Tall x-height and crisp modern coding clarity",
		Regular: jetBrainsMonoRegular,
		Bold:    jetBrainsMonoBold,
	},
	{
		Family:  "Fira Code",
		License: "OFL 1.1",
		DescZH:  "广受欢迎的开源编程字体，线条清秀柔和",
		DescEN:  "Beloved open-source coding font with refined curves",
		Regular: firaCodeRegular,
		Bold:    firaCodeBold,
	},
	{
		Family:  "IBM Plex Mono",
		License: "OFL 1.1",
		DescZH:  "几何编辑美感，兼具长文写作与代码气质",
		DescEN:  "Editorial geometric precision for prose and code",
		Regular: ibmPlexMonoRegular,
		Bold:    ibmPlexMonoBold,
	},
	{
		Family:  "Source Code Pro",
		License: "OFL 1.1",
		DescZH:  "Adobe 经典均衡等宽，温和通透久看护眼",
		DescEN:  "Adobe's balanced, airy workhorse monospace",
		Regular: sourceCodeProRegular,
		Bold:    sourceCodeProBold,
	},
	{
		Family:  "Hack",
		License: "MIT",
		DescZH:  "紧凑锐利，小字号与高密度文本依然清晰",
		DescEN:  "Compact, razor-sharp legibility at every size",
		Regular: hackRegular,
		Bold:    hackBold,
	},
}

// BundledFonts returns the curated open-source editor fonts shipped inside Kapok.
func BundledFonts() []BundledFont {
	out := make([]BundledFont, len(bundledFonts))
	copy(out, bundledFonts)
	return out
}

var (
	fontsMu         sync.Mutex
	registeredFonts = map[string]bool{}
)

// EnsureFontRegistered lazily registers a single bundled open-source font family
// on demand, avoiding copying unused TTF binaries into CoreText/CFData memory at startup.
// Passing "" (System Default) or an OS-installed font name is a zero-cost no-op.
func EnsureFontRegistered(family string) {
	if family == "" {
		return
	}
	fontsMu.Lock()
	defer fontsMu.Unlock()
	if registeredFonts[family] {
		return
	}
	for _, f := range bundledFonts {
		if f.Family == family {
			_ = ui.RegisterFont(f.Regular, f.Family)
			_ = ui.RegisterFont(f.Bold, f.Family)
			registeredFonts[family] = true
			return
		}
	}
}

// RegisterBundledFonts registers any not-yet-registered embedded open-source fonts
// (called lazily when opening the Settings font picker so every preview renders its true face).
func RegisterBundledFonts() {
	fontsMu.Lock()
	defer fontsMu.Unlock()
	for _, f := range bundledFonts {
		if registeredFonts[f.Family] {
			continue
		}
		_ = ui.RegisterFont(f.Regular, f.Family)
		_ = ui.RegisterFont(f.Bold, f.Family)
		registeredFonts[f.Family] = true
	}
}
