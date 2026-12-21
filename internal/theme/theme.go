package theme

import (
	"runtime"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Preset bundles a cohesive UI chrome theme and syntax-highlighted editor theme
// for a specific polarity (Light or Dark) of a theme Family.
type Preset struct {
	ID          string // Family ID, e.g. "kapok-paper"
	Name        string
	NameEN      string
	Subtitle    string
	SubtitleEN  string
	Dark        bool
	ChromeBg    string // hex string for native window BackgroundColor
	Swatches    [4]style.Color
	UI          *ui.Theme
	Editor      *editor.Theme
	SidebarBg   style.Color
	TitlebarBg  style.Color
	StatusBarBg style.Color
	Hairline    style.Color
}

// DisplayName returns the localized theme family name.
func (p *Preset) DisplayName(zh bool) string {
	if zh || p.NameEN == "" {
		return p.Name
	}
	return p.NameEN
}

// DisplaySubtitle returns the localized theme family subtitle.
func (p *Preset) DisplaySubtitle(zh bool) string {
	if zh || p.SubtitleEN == "" {
		return p.Subtitle
	}
	return p.SubtitleEN
}

// Family pairs a cohesive Light variant and Dark variant under one theme identity.
// Selecting "木棉宣纸 / Kapok Paper" keeps the same aesthetic identity across both
// Light and Dark system appearances.
type Family struct {
	ID         string
	Name       string
	NameEN     string
	Subtitle   string
	SubtitleEN string
	Light      *Preset
	Dark       *Preset
}

// DisplayName returns the localized family name.
func (f *Family) DisplayName(zh bool) string {
	if zh || f.NameEN == "" {
		return f.Name
	}
	return f.NameEN
}

// DisplaySubtitle returns the localized family subtitle.
func (f *Family) DisplaySubtitle(zh bool) string {
	if zh || f.SubtitleEN == "" {
		return f.Subtitle
	}
	return f.SubtitleEN
}

// Variant returns the Light or Dark preset for this family.
func (f *Family) Variant(dark bool) *Preset {
	if dark {
		return f.Dark
	}
	return f.Light
}

type paletteSpec struct {
	id, name, nameEN, subtitle, subtitleEN string
	dark                                   bool

	bg, sidebar, surface, surfaceHover, surfacePressed string
	border, borderStrong                               string
	text, textMuted                                    string
	accent, accentHover, accentPressed, accentText     string
	danger, warning, success                           string

	activeLine, lineNumber, activeLineNum string
	gutterBorder, matchingBracket         string
	selectionHex                          string
	selectionAlpha                        float32
	matchAlpha, curMatchAlpha             float32
	added, deleted, modified              string

	// Syntax token hex colors.
	kw, typ, fn, prop, num, str, esc, reg, cmt, op, punct, tag, attr, meta, head, link, code string
}

func defaultUIFontSize() float32 {
	if runtime.GOOS == "darwin" {
		return 13
	}
	return 13.5
}

func buildPreset(p paletteSpec) *Preset {
	bg := style.Hex(p.bg)
	sidebar := style.Hex(p.sidebar)
	surface := style.Hex(p.surface)
	border := style.Hex(p.border)
	text := style.Hex(p.text)
	muted := style.Hex(p.textMuted)
	accent := style.Hex(p.accent)
	selBase := style.Hex(p.selectionHex)
	selection := selBase.Alpha(p.selectionAlpha)

	scrollbar := style.RGBA(0, 0, 0, 0.22)
	if p.dark {
		scrollbar = style.RGBA(255, 255, 255, 0.24)
	}

	uiTheme := &ui.Theme{
		Dark:            p.dark,
		Background:      bg,
		Surface:         surface,
		SurfaceHover:    style.Hex(p.surfaceHover),
		SurfacePressed:  style.Hex(p.surfacePressed),
		Border:          border,
		BorderStrong:    style.Hex(p.borderStrong),
		Text:            text,
		TextMuted:       muted,
		Accent:          accent,
		AccentHover:     style.Hex(p.accentHover),
		AccentPressed:   style.Hex(p.accentPressed),
		AccentText:      style.Hex(p.accentText),
		InactiveAccent:  muted,
		Danger:          style.Hex(p.danger),
		Warning:         style.Hex(p.warning),
		Success:         style.Hex(p.success),
		Selection:       selection,
		Focus:           accent.Alpha(0.45),
		FocusRingWidth:  2,
		FocusRingOffset: 1,
		Scrollbar:       scrollbar,
		ScrollbarWidth:  6,
		Inverse:         text,
		InverseText:     bg,
		Radius:          7,
		FontSize:        defaultUIFontSize(),
		Spacing:         4,
	}

	ed := &editor.Theme{
		Background:        bg,
		Text:              text,
		LineNumber:        style.Hex(p.lineNumber),
		ActiveLineNumber:  style.Hex(p.activeLineNum),
		ActiveLine:        style.Hex(p.activeLine),
		GutterBorder:      style.Hex(p.gutterBorder),
		Selection:         selection,
		InactiveSelection: selBase.Alpha(p.selectionAlpha * 0.5),
		Cursor:            accent,
		StickyBorder:      border,
		MatchingBracket:   style.Hex(p.matchingBracket),
		Match:             style.Hex(p.warning).Alpha(p.matchAlpha),
		CurrentMatch:      accent.Alpha(p.curMatchAlpha),
		Occurrence:        text.Alpha(0.08),
		IndentGuide:       border.Alpha(0.55),
		ActiveIndentGuide: muted.Alpha(0.55),
		WrapGuide:         border.Alpha(0.5),
		Whitespace:        muted.Alpha(0.42),
		Error:             style.Hex(p.danger),
		Warning:           style.Hex(p.warning),
		Info:              accent,
		Hint:              muted,
		Added:             style.Hex(p.added),
		Deleted:           style.Hex(p.deleted),
		Modified:          style.Hex(p.modified),
	}

	if p.dark {
		ed.Brackets = [4]style.Color{style.Hex("#E5C07B"), style.Hex("#D986B5"), style.Hex("#7CC4E0"), style.Hex("#8AC89B")}
	} else {
		ed.Brackets = [4]style.Color{style.Hex("#9B6B1E"), style.Hex("#B5477A"), style.Hex("#2E6D9E"), style.Hex("#397D54")}
	}

	setTok := func(k editor.TokenKind, hex string) {
		ed.Tokens[k].Color = style.Hex(hex)
	}
	setTok(editor.TokenKeyword, p.kw)
	setTok(editor.TokenType, p.typ)
	setTok(editor.TokenFunction, p.fn)
	setTok(editor.TokenVariable, p.text)
	setTok(editor.TokenProperty, p.prop)
	setTok(editor.TokenConstant, p.num)
	setTok(editor.TokenNumber, p.num)
	setTok(editor.TokenString, p.str)
	setTok(editor.TokenEscape, p.esc)
	setTok(editor.TokenRegexp, p.reg)
	setTok(editor.TokenComment, p.cmt)
	setTok(editor.TokenOperator, p.op)
	setTok(editor.TokenPunctuation, p.punct)
	setTok(editor.TokenTag, p.tag)
	setTok(editor.TokenAttribute, p.attr)
	setTok(editor.TokenMeta, p.meta)
	setTok(editor.TokenHeading, p.head)
	setTok(editor.TokenLink, p.link)
	setTok(editor.TokenCode, p.code)
	setTok(editor.TokenInserted, p.added)
	setTok(editor.TokenDeleted, p.deleted)
	setTok(editor.TokenInvalid, p.danger)

	ed.Tokens[editor.TokenComment].Italic = true
	ed.Tokens[editor.TokenHeading].Bold = true
	ed.Tokens[editor.TokenStrong].Bold = true
	ed.Tokens[editor.TokenEmphasis].Italic = true
	ed.Tokens[editor.TokenLink].Underline = true

	return &Preset{
		ID:          p.id,
		Name:        p.name,
		NameEN:      p.nameEN,
		Subtitle:    p.subtitle,
		SubtitleEN:  p.subtitleEN,
		Dark:        p.dark,
		ChromeBg:    p.bg,
		Swatches:    [4]style.Color{bg, sidebar, accent, text},
		UI:          uiTheme,
		Editor:      ed,
		SidebarBg:   sidebar,
		TitlebarBg:  sidebar,
		StatusBarBg: sidebar,
		Hairline:    border,
	}
}

func makeFamily(id, name, nameEN, subtitle, subtitleEN string, lightSpec, darkSpec paletteSpec) *Family {
	lightSpec.id, lightSpec.name, lightSpec.nameEN, lightSpec.subtitle, lightSpec.subtitleEN, lightSpec.dark =
		id, name, nameEN, subtitle, subtitleEN, false
	darkSpec.id, darkSpec.name, darkSpec.nameEN, darkSpec.subtitle, darkSpec.subtitleEN, darkSpec.dark =
		id, name, nameEN, subtitle, subtitleEN, true
	return &Family{
		ID:         id,
		Name:       name,
		NameEN:     nameEN,
		Subtitle:   subtitle,
		SubtitleEN: subtitleEN,
		Light:      buildPreset(lightSpec),
		Dark:       buildPreset(darkSpec),
	}
}

var families = []*Family{
	// 1. Kapok Paper — Warm Ivory Paper (Light) ↔ Roasted Ink Charcoal & Vermilion (Dark)
	makeFamily("kapok-paper", "木棉宣纸", "Kapok Paper", "暖白宣纸与烟墨朱红", "Warm Paper & Smoked Ink",
		paletteSpec{
			bg: "#FAF8F4", sidebar: "#F3EFE8", surface: "#EFEAE1", surfaceHover: "#E6E0D5", surfacePressed: "#DCD5C8",
			border: "#E5DFD4", borderStrong: "#CFC6B8",
			text: "#252320", textMuted: "#7E776E",
			accent: "#D8533E", accentHover: "#C24531", accentPressed: "#A93927", accentText: "#FFFFFF",
			danger: "#C93B3B", warning: "#B87518", success: "#2F855A",
			activeLine: "#F3EFE7", lineNumber: "#AFA79B", activeLineNum: "#3E3A34",
			gutterBorder: "#ECE6DC", matchingBracket: "#D8533E",
			selectionHex: "#D8533E", selectionAlpha: 0.16, matchAlpha: 0.28, curMatchAlpha: 0.34,
			added: "#318B5B", deleted: "#D64949", modified: "#C97F24",
			kw: "#C44536", typ: "#9E5E1E", fn: "#6B4E9B", prop: "#2B6A8E", num: "#1D7470",
			str: "#3C7A4D", esc: "#B55D1E", reg: "#2E7D6A", cmt: "#9A9286", op: "#8B5E4B",
			punct: "#6E675F", tag: "#B6433A", attr: "#9A6222", meta: "#7B5199",
			head: "#23201C", link: "#2B6A8E", code: "#A44634",
		},
		paletteSpec{
			bg: "#191715", sidebar: "#211E1B", surface: "#292522", surfaceHover: "#332E2A", surfacePressed: "#3D3732",
			border: "#322D28", borderStrong: "#4A433C",
			text: "#ECE7DF", textMuted: "#9A9186",
			accent: "#EE7459", accentHover: "#F58870", accentPressed: "#DC5F44", accentText: "#191715",
			danger: "#F06E6E", warning: "#E5B254", success: "#6BC48D",
			activeLine: "#221F1C", lineNumber: "#686058", activeLineNum: "#D9D1C7",
			gutterBorder: "#292521", matchingBracket: "#EE7459",
			selectionHex: "#EE7459", selectionAlpha: 0.24, matchAlpha: 0.28, curMatchAlpha: 0.42,
			added: "#6BC48D", deleted: "#F06E6E", modified: "#E5A854",
			kw: "#F28672", typ: "#EBB875", fn: "#C9A8F5", prop: "#84C0E8", num: "#7ED0C4",
			str: "#9AD092", esc: "#EBB875", reg: "#7DD4B4", cmt: "#7C7369", op: "#E59A84",
			punct: "#A89F95", tag: "#F28B79", attr: "#E6B87A", meta: "#C9A8F5",
			head: "#F7F3EC", link: "#84C0E8", code: "#F29C7E",
		},
	),

	// 2. Pure White — CotEditor-inspired Crisp Pure White (Light) ↔ Pure Neutral Charcoal (Dark)
	makeFamily("pure-white", "纯净素白", "Pure White", "经典纯白画布与中性深炭", "Crisp White & Pure Charcoal",
		paletteSpec{
			bg: "#FFFFFF", sidebar: "#F5F5F7", surface: "#F2F2F5", surfaceHover: "#E8E8EE", surfacePressed: "#DCDCE4",
			border: "#E5E5EA", borderStrong: "#C7C7CC",
			text: "#1D1D1F", textMuted: "#6E6E73",
			accent: "#006CE0", accentHover: "#005CC2", accentPressed: "#004CA3", accentText: "#FFFFFF",
			danger: "#D72C2C", warning: "#B86B00", success: "#248A3D",
			activeLine: "#F4F7FB", lineNumber: "#AEAEB2", activeLineNum: "#1D1D1F",
			gutterBorder: "#EBEBEF", matchingBracket: "#006CE0",
			selectionHex: "#007AFF", selectionAlpha: 0.18, matchAlpha: 0.28, curMatchAlpha: 0.34,
			added: "#248A3D", deleted: "#D72C2C", modified: "#006CE0",
			kw: "#9B2393", typ: "#2B6A75", fn: "#265EA8", prop: "#326D74", num: "#1C00CF",
			str: "#C41A16", esc: "#A54A14", reg: "#24735D", cmt: "#4E7D55", op: "#48484A",
			punct: "#636366", tag: "#9B2393", attr: "#7A4A16", meta: "#643820",
			head: "#111111", link: "#006CE0", code: "#B5263B",
		},
		paletteSpec{
			bg: "#1E1E1E", sidebar: "#252526", surface: "#2C2C2E", surfaceHover: "#36363A", surfacePressed: "#424247",
			border: "#38383C", borderStrong: "#525258",
			text: "#ECECEC", textMuted: "#98989D",
			accent: "#4DA3FF", accentHover: "#69B3FF", accentPressed: "#3490F2", accentText: "#0B1624",
			danger: "#FF6961", warning: "#FFB340", success: "#52D17A",
			activeLine: "#262628", lineNumber: "#636366", activeLineNum: "#E5E5EA",
			gutterBorder: "#2C2C2E", matchingBracket: "#4DA3FF",
			selectionHex: "#4DA3FF", selectionAlpha: 0.26, matchAlpha: 0.28, curMatchAlpha: 0.42,
			added: "#52D17A", deleted: "#FF6961", modified: "#4DA3FF",
			kw: "#FC5FA3", typ: "#5DD8FF", fn: "#67B7A4", prop: "#7CC4F2", num: "#D0BF69",
			str: "#FC6A5D", esc: "#E5B468", reg: "#6CD4B5", cmt: "#6F9973", op: "#B4B4BA",
			punct: "#98989D", tag: "#FC5FA3", attr: "#D0BF69", meta: "#FFA14F",
			head: "#F5F5F7", link: "#5DD8FF", code: "#FC6A5D",
		},
	),

	// 3. Porcelain Mist — Cool Airy Celadon (Light) ↔ Deep Celadon Slate (Dark)
	makeFamily("porcelain-mist", "青瓷薄雾", "Porcelain Mist", "清透青瓷与深海松青", "Airy Celadon & Deep Sea",
		paletteSpec{
			bg: "#F6FAFA", sidebar: "#EDF4F4", surface: "#E5EFEF", surfaceHover: "#DAE7E7", surfacePressed: "#CEE0E0",
			border: "#D8E5E5", borderStrong: "#B8CCCC",
			text: "#1C2729", textMuted: "#6B7E82",
			accent: "#1D6F69", accentHover: "#175C57", accentPressed: "#124A46", accentText: "#FFFFFF",
			danger: "#C73E47", warning: "#B5781B", success: "#28845B",
			activeLine: "#EDF4F4", lineNumber: "#96AAAE", activeLineNum: "#26393C",
			gutterBorder: "#E1ECEC", matchingBracket: "#1D6F69",
			selectionHex: "#1D6F69", selectionAlpha: 0.16, matchAlpha: 0.28, curMatchAlpha: 0.32,
			added: "#2B8860", deleted: "#CE4A52", modified: "#2E7DA3",
			kw: "#1B6B73", typ: "#2E5B94", fn: "#5C4B99", prop: "#276C80", num: "#9E5C23",
			str: "#2E7A56", esc: "#B25E22", reg: "#1F7872", cmt: "#869A9E", op: "#4E6A70",
			punct: "#5F7478", tag: "#1E6F67", attr: "#8E5D28", meta: "#664E9E",
			head: "#173336", link: "#1E6E75", code: "#1D6660",
		},
		paletteSpec{
			bg: "#131C1E", sidebar: "#192426", surface: "#212E31", surfaceHover: "#29393C", surfacePressed: "#314448",
			border: "#28373A", borderStrong: "#3F5459",
			text: "#E0ECEE", textMuted: "#849DA1",
			accent: "#59C2BA", accentHover: "#72D1CA", accentPressed: "#44ADA5", accentText: "#111B1D",
			danger: "#EB757D", warning: "#E3B866", success: "#62C794",
			activeLine: "#1A2629", lineNumber: "#546D72", activeLineNum: "#C4DCDF",
			gutterBorder: "#202E31", matchingBracket: "#59C2BA",
			selectionHex: "#59C2BA", selectionAlpha: 0.22, matchAlpha: 0.26, curMatchAlpha: 0.40,
			added: "#62C794", deleted: "#EB757D", modified: "#6CB6DE",
			kw: "#68C9C3", typ: "#7FB6E8", fn: "#B5A3F2", prop: "#77C9D6", num: "#E6AD75",
			str: "#8CD1A6", esc: "#E6B475", reg: "#68D4C2", cmt: "#637E82", op: "#8CB5BD",
			punct: "#8FA8AD", tag: "#68C9C3", attr: "#E3B875", meta: "#B5A3F2",
			head: "#ECF5F6", link: "#77C9D6", code: "#68C9C3",
		},
	),

	// 3. Morning Linen — Sunlit Cream Paper (Light) ↔ Warm Espresso Study (Dark)
	makeFamily("morning-linen", "晨光亚麻", "Morning Linen", "温润书页与暖棕灯影", "Sunlit Cream & Warm Umber",
		paletteSpec{
			bg: "#FCF7EE", sidebar: "#F5EDDF", surface: "#EFE5D4", surfaceHover: "#E6DAC5", surfacePressed: "#DCCEB5",
			border: "#E6DAC6", borderStrong: "#CEBE9F",
			text: "#2C241B", textMuted: "#847563",
			accent: "#BE6329", accentHover: "#A55320", accentPressed: "#8D4519", accentText: "#FFFFFF",
			danger: "#BD3C37", warning: "#A87014", success: "#3B7E4E",
			activeLine: "#F5EEE1", lineNumber: "#B3A490", activeLineNum: "#46392B",
			gutterBorder: "#ECE2D0", matchingBracket: "#BE6329",
			selectionHex: "#BE6329", selectionAlpha: 0.17, matchAlpha: 0.30, curMatchAlpha: 0.34,
			added: "#3E8453", deleted: "#C4453E", modified: "#BA7B23",
			kw: "#B04628", typ: "#8E621C", fn: "#664C8C", prop: "#2D657A", num: "#2E7464",
			str: "#48783C", esc: "#A85622", reg: "#3A7A62", cmt: "#9B8D7A", op: "#825B3E",
			punct: "#736553", tag: "#A7482A", attr: "#8F6020", meta: "#754E8A",
			head: "#2A1F14", link: "#2D657A", code: "#9E4F22",
		},
		paletteSpec{
			bg: "#1D1813", sidebar: "#251F19", surface: "#2E261F", surfaceHover: "#382F26", surfacePressed: "#43382D",
			border: "#372E25", borderStrong: "#524538",
			text: "#EFE6D8", textMuted: "#A2927D",
			accent: "#E38D4F", accentHover: "#EDA068", accentPressed: "#CE793C", accentText: "#1C1611",
			danger: "#EA736A", warning: "#E8BE63", success: "#7BC286",
			activeLine: "#26201A", lineNumber: "#6E6152", activeLineNum: "#DECDB8",
			gutterBorder: "#2D261F", matchingBracket: "#E38D4F",
			selectionHex: "#E38D4F", selectionAlpha: 0.24, matchAlpha: 0.28, curMatchAlpha: 0.42,
			added: "#7BC286", deleted: "#EA736A", modified: "#E5B460",
			kw: "#EA8866", typ: "#E8BD6B", fn: "#C2A3E8", prop: "#7FB9CE", num: "#7CC7B3",
			str: "#A4C97E", esc: "#E8B06B", reg: "#7EC7A8", cmt: "#80715E", op: "#D99C73",
			punct: "#AE9E8A", tag: "#EA8866", attr: "#E8BD6B", meta: "#C2A3E8",
			head: "#FAF3E8", link: "#7FB9CE", code: "#E69B63",
		},
	),

	// 4. Nordic Fjord — Arctic Snow (Light) ↔ Calm Fjord Slate (Dark)
	makeFamily("nordic-fjord", "北欧冰峡", "Nordic Fjord", "静谧霜雪与峡湾蓝灰", "Arctic Snow & Fjord Slate",
		paletteSpec{
			bg: "#F6F8FB", sidebar: "#ECF0F6", surface: "#E4E9F2", surfaceHover: "#D9E0EC", surfacePressed: "#CED7E6",
			border: "#D8E0EC", borderStrong: "#B8C4D8",
			text: "#222938", textMuted: "#6B7890",
			accent: "#3B6FA8", accentHover: "#2F5E92", accentPressed: "#254E7C", accentText: "#FFFFFF",
			danger: "#C94A54", warning: "#B57D24", success: "#3B845D",
			activeLine: "#EDF1F8", lineNumber: "#96A3B8", activeLineNum: "#2E394D",
			gutterBorder: "#E1E7F2", matchingBracket: "#3B6FA8",
			selectionHex: "#3B6FA8", selectionAlpha: 0.17, matchAlpha: 0.28, curMatchAlpha: 0.34,
			added: "#3E8961", deleted: "#CC525B", modified: "#3B77B5",
			kw: "#3B659E", typ: "#2E7880", fn: "#4E5FA8", prop: "#2F6C9E", num: "#8C4E85",
			str: "#497A42", esc: "#A86C24", reg: "#2E7B78", cmt: "#8593AA", op: "#526C91",
			punct: "#62708A", tag: "#3B659E", attr: "#2E7880", meta: "#8C4E85",
			head: "#1D2638", link: "#2F6C9E", code: "#2F6D82",
		},
		paletteSpec{
			bg: "#1E2430", sidebar: "#232A38", surface: "#2A3344", surfaceHover: "#333D52", surfacePressed: "#3B475E",
			border: "#323C50", borderStrong: "#4A5872",
			text: "#E5E9F0", textMuted: "#8F9BB0",
			accent: "#7CC4DF", accentHover: "#93D2EA", accentPressed: "#62B1CF", accentText: "#18202B",
			danger: "#E0727A", warning: "#E8C37D", success: "#8CC497",
			activeLine: "#262E3D", lineNumber: "#5B677E", activeLineNum: "#D0D7E5",
			gutterBorder: "#2B3445", matchingBracket: "#7CC4DF",
			selectionHex: "#7CC4DF", selectionAlpha: 0.24, matchAlpha: 0.26, curMatchAlpha: 0.40,
			added: "#8CC497", deleted: "#E0727A", modified: "#7CC4DF",
			kw: "#81A1C1", typ: "#8FBCBB", fn: "#88C0D0", prop: "#A7C4E0", num: "#B48EAD",
			str: "#A3BE8C", esc: "#EBCB8B", reg: "#8FBCBB", cmt: "#6C7991", op: "#81A1C1",
			punct: "#9AA6BC", tag: "#81A1C1", attr: "#8FBCBB", meta: "#B48EAD",
			head: "#ECEFF4", link: "#88C0D0", code: "#8FBCBB",
		},
	),

	// 5. Forest Moss — Birch Mist (Light) ↔ Mossy Pine Dusk (Dark)
	makeFamily("forest-moss", "松林苔影", "Forest Moss", "淡雾桦木与沉静松绿", "Birch Mist & Pine Dusk",
		paletteSpec{
			bg: "#F6F9F6", sidebar: "#ECF2ED", surface: "#E4ECE5", surfaceHover: "#D9E4DA", surfacePressed: "#CDDBCF",
			border: "#D7E3D9", borderStrong: "#B7CBB9",
			text: "#1F2922", textMuted: "#697C6F",
			accent: "#2E7B55", accentHover: "#246645", accentPressed: "#1C5338", accentText: "#FFFFFF",
			danger: "#C44743", warning: "#AD761B", success: "#2E7B55",
			activeLine: "#EDF3EE", lineNumber: "#94A89A", activeLineNum: "#2A3B30",
			gutterBorder: "#DFEBE1", matchingBracket: "#2E7B55",
			selectionHex: "#2E7B55", selectionAlpha: 0.16, matchAlpha: 0.28, curMatchAlpha: 0.34,
			added: "#2E8058", deleted: "#C84E4A", modified: "#387B94",
			kw: "#B54A3E", typ: "#8F651D", fn: "#2C7352", prop: "#2F6C7A", num: "#7A4C8C",
			str: "#4A7836", esc: "#A3671E", reg: "#297A6A", cmt: "#84988A", op: "#6F644C",
			punct: "#5F7265", tag: "#B54A3E", attr: "#8F651D", meta: "#7A4C8C",
			head: "#1B2E22", link: "#2F6C7A", code: "#2A6E4E",
		},
		paletteSpec{
			bg: "#1A201D", sidebar: "#202724", surface: "#27302C", surfaceHover: "#303B36", surfacePressed: "#394640",
			border: "#2E3934", borderStrong: "#44544C",
			text: "#E2EAE5", textMuted: "#8B9C93",
			accent: "#70BA92", accentHover: "#86CBA5", accentPressed: "#5AA57D", accentText: "#161D1A",
			danger: "#E47872", warning: "#DFB868", success: "#70BA92",
			activeLine: "#222A26", lineNumber: "#57685F", activeLineNum: "#C8D6CE",
			gutterBorder: "#28322D", matchingBracket: "#70BA92",
			selectionHex: "#70BA92", selectionAlpha: 0.23, matchAlpha: 0.26, curMatchAlpha: 0.40,
			added: "#70BA92", deleted: "#E47872", modified: "#7EB6C9",
			kw: "#E08B7A", typ: "#DFB868", fn: "#8AC8A5", prop: "#89BFC9", num: "#C49BD1",
			str: "#A3CA86", esc: "#DFB868", reg: "#7BC7B5", cmt: "#6A7C72", op: "#D99A82",
			punct: "#97A89E", tag: "#E08B7A", attr: "#DFB868", meta: "#C49BD1",
			head: "#EAF2ED", link: "#89BFC9", code: "#8AC8A5",
		},
	),

	// 6. Graphite Ink — Swiss Pure Paper (Light) ↔ Velvet Obsidian Slate (Dark)
	makeFamily("graphite-ink", "墨砚灰调", "Graphite Ink", "纯粹极简与深邃青砚", "Swiss Paper & Obsidian Ink",
		paletteSpec{
			bg: "#FAFAFC", sidebar: "#F2F3F7", surface: "#EAEBF1", surfaceHover: "#DFE1EA", surfacePressed: "#D4D7E3",
			border: "#E1E3EC", borderStrong: "#C4C8D6",
			text: "#1E2028", textMuted: "#6F7485",
			accent: "#4A5CD1", accentHover: "#3D4EBD", accentPressed: "#3141A6", accentText: "#FFFFFF",
			danger: "#CC3D47", warning: "#B57818", success: "#28845A",
			activeLine: "#F1F2F8", lineNumber: "#9DA2B4", activeLineNum: "#282C38",
			gutterBorder: "#E8EAF2", matchingBracket: "#4A5CD1",
			selectionHex: "#4A5CD1", selectionAlpha: 0.16, matchAlpha: 0.28, curMatchAlpha: 0.34,
			added: "#2B885E", deleted: "#D1454F", modified: "#4A6CD1",
			kw: "#C03C54", typ: "#995B1C", fn: "#5A4AC7", prop: "#2661A6", num: "#1D7075",
			str: "#2E7A4E", esc: "#A85D1C", reg: "#247A6A", cmt: "#8A90A2", op: "#5F667A",
			punct: "#686E80", tag: "#C03C54", attr: "#995B1C", meta: "#5A4AC7",
			head: "#1B1E29", link: "#2661A6", code: "#4A5CD1",
		},
		paletteSpec{
			bg: "#161920", sidebar: "#1C2029", surface: "#232834", surfaceHover: "#2B3140", surfacePressed: "#333A4C",
			border: "#2A303E", borderStrong: "#3F485C",
			text: "#E4E8F0", textMuted: "#8B95A8",
			accent: "#7C8FF2", accentHover: "#93A3F7", accentPressed: "#6579E6", accentText: "#131620",
			danger: "#F06B6B", warning: "#E5B454", success: "#62C28B",
			activeLine: "#1E222C", lineNumber: "#555F73", activeLineNum: "#C8D0DF",
			gutterBorder: "#232834", matchingBracket: "#7C8FF2",
			selectionHex: "#7C8FF2", selectionAlpha: 0.25, matchAlpha: 0.26, curMatchAlpha: 0.42,
			added: "#5EC087", deleted: "#EC6E6E", modified: "#7C8FF2",
			kw: "#F28694", typ: "#E9B675", fn: "#B6A4F7", prop: "#7EC0F2", num: "#85D0C7",
			str: "#98D19A", esc: "#E9B675", reg: "#7AD4B4", cmt: "#687387", op: "#A2ABC0",
			punct: "#9AA4B8", tag: "#F28694", attr: "#E6B87A", meta: "#B6A4F7",
			head: "#F2F5FA", link: "#7EC0F2", code: "#9AAAF7",
		},
	),
}

// Families returns all curated Light+Dark theme families.
func Families() []*Family {
	out := make([]*Family, len(families))
	copy(out, families)
	return out
}

// FamilyByID resolves id to a theme family (migrating legacy single-polarity IDs cleanly).
func FamilyByID(id string) *Family {
	switch id {
	case "midnight-ink":
		id = "graphite-ink"
	case "nordic-frost":
		id = "nordic-fjord"
	case "forest-dusk":
		id = "forest-moss"
	}
	for _, f := range families {
		if f.ID == id {
			return f
		}
	}
	return families[0]
}

// Resolve returns the Light or Dark Preset for the given theme family ID.
func Resolve(familyID string, dark bool) *Preset {
	return FamilyByID(familyID).Variant(dark)
}
