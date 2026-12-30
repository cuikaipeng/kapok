package assets

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"io"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed fonts/JetBrainsMono-Regular.ttf.gz
var jetBrainsMonoRegularGZ []byte

//go:embed fonts/JetBrainsMono-Bold.ttf.gz
var jetBrainsMonoBoldGZ []byte

//go:embed fonts/FiraCode-Regular.ttf.gz
var firaCodeRegularGZ []byte

//go:embed fonts/FiraCode-Bold.ttf.gz
var firaCodeBoldGZ []byte

//go:embed fonts/IBMPlexMono-Regular.ttf.gz
var ibmPlexMonoRegularGZ []byte

//go:embed fonts/IBMPlexMono-Bold.ttf.gz
var ibmPlexMonoBoldGZ []byte

//go:embed fonts/SourceCodePro-Regular.ttf.gz
var sourceCodeProRegularGZ []byte

//go:embed fonts/SourceCodePro-Bold.ttf.gz
var sourceCodeProBoldGZ []byte

//go:embed fonts/Hack-Regular.ttf.gz
var hackRegularGZ []byte

//go:embed fonts/Hack-Bold.ttf.gz
var hackBoldGZ []byte

// BundledFont describes a curated open-source monospace font embedded in Kapok.
type BundledFont struct {
	Family    string
	License   string
	DescZH    string
	DescEN    string
	regularGZ []byte
	boldGZ    []byte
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
		Family:    "JetBrains Mono",
		License:   "OFL 1.1",
		DescZH:    "字高舒展、字符辨识度极高的现代编程字体",
		DescEN:    "Tall x-height and crisp modern coding clarity",
		regularGZ: jetBrainsMonoRegularGZ,
		boldGZ:    jetBrainsMonoBoldGZ,
	},
	{
		Family:    "Fira Code",
		License:   "OFL 1.1",
		DescZH:    "广受欢迎的开源编程字体，线条清秀柔和",
		DescEN:    "Beloved open-source coding font with refined curves",
		regularGZ: firaCodeRegularGZ,
		boldGZ:    firaCodeBoldGZ,
	},
	{
		Family:    "IBM Plex Mono",
		License:   "OFL 1.1",
		DescZH:    "几何编辑美感，兼具长文写作与代码气质",
		DescEN:    "Editorial geometric precision for prose and code",
		regularGZ: ibmPlexMonoRegularGZ,
		boldGZ:    ibmPlexMonoBoldGZ,
	},
	{
		Family:    "Source Code Pro",
		License:   "OFL 1.1",
		DescZH:    "Adobe 经典均衡等宽，温和通透久看护眼",
		DescEN:    "Adobe's balanced, airy workhorse monospace",
		regularGZ: sourceCodeProRegularGZ,
		boldGZ:    sourceCodeProBoldGZ,
	},
	{
		Family:    "Hack",
		License:   "MIT",
		DescZH:    "紧凑锐利，小字号与高密度文本依然清晰",
		DescEN:    "Compact, razor-sharp legibility at every size",
		regularGZ: hackRegularGZ,
		boldGZ:    hackBoldGZ,
	},
}

// BundledFonts returns the curated open-source editor fonts shipped inside Kapok.
func BundledFonts() []BundledFont {
	out := make([]BundledFont, len(bundledFonts))
	copy(out, bundledFonts)
	return out
}

// IsBundledFont reports whether family is one of Kapok's embedded open-source fonts.
func IsBundledFont(family string) bool {
	for _, f := range bundledFonts {
		if f.Family == family {
			return true
		}
	}
	return false
}

var (
	fontsMu         sync.Mutex
	registeredFonts = map[string]bool{}
)

// IsFontRegistered reports whether a bundled font family has already been loaded into the text engine.
func IsFontRegistered(family string) bool {
	if family == "" {
		return true
	}
	fontsMu.Lock()
	ok := registeredFonts[family]
	fontsMu.Unlock()
	return ok
}

func gunzipFont(gz []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

func registerBundledLocked(f BundledFont) {
	if registeredFonts[f.Family] {
		return
	}
	if reg, err := gunzipFont(f.regularGZ); err == nil {
		_ = ui.RegisterFont(reg, f.Family)
	}
	if bold, err := gunzipFont(f.boldGZ); err == nil {
		_ = ui.RegisterFont(bold, f.Family)
	}
	registeredFonts[f.Family] = true
}

// EnsureFontRegistered lazily decompresses and registers a single bundled open-source
// font family on demand, avoiding copying unused TTF binaries into CoreText/DirectWrite memory.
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
			registerBundledLocked(f)
			return
		}
	}
}

// RegisterBundledFonts registers any not-yet-registered embedded open-source fonts.
func RegisterBundledFonts() {
	fontsMu.Lock()
	defer fontsMu.Unlock()
	for _, f := range bundledFonts {
		registerBundledLocked(f)
	}
}
