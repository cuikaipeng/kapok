package i18n

import "strings"

// Lang is a resolved UI display language supported by Kapok.
type Lang string

const (
	LangEN Lang = "en"
	LangZH Lang = "zh-Hans"
)

// LangMode is the user's persisted language preference.
const (
	ModeSystem = "system"
	ModeEN     = "en"
	ModeZH     = "zh-Hans"
)

// Resolve maps a BCP-47 locale tag (such as "zh-Hans-CN", "zh-TW", "en-US")
// to one of Kapok's supported display languages.
func Resolve(tag string) Lang {
	t := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(tag, "_", "-")))
	if t == "zh" || strings.HasPrefix(t, "zh-") {
		return LangZH
	}
	return LangEN
}

// ResolveMode resolves the effective display language from user mode ("system", "en", "zh-Hans")
// and the operating system locale tag.
func ResolveMode(mode, systemLocale string) Lang {
	switch mode {
	case ModeEN:
		return LangEN
	case ModeZH:
		return LangZH
	default:
		return Resolve(systemLocale)
	}
}

// Strings holds all localized UI copy for Kapok.
type Strings struct {
	Lang Lang

	// Titlebar & tooltips
	ToggleSidebar  string
	NewDocument    string
	RegexFindTip   string
	SplitEditorTip string
	DiffViewTip    string
	SwitchThemeTip string
	InspectorTip   string
	CommandPalTip  string
	SettingsTip    string
	CloseTabPrefix string
	Untitled       string

	// Sidebar
	FilesTab        string
	OutlineTab      string
	SidebarViewLbl  string
	OpenDocsHeader  string
	WorkspaceHeader string
	OpenFileBtn     string
	OpenFolderBtn   string
	DropFolderHint  string
	NoOutlineTitle  string
	NoOutlineDesc   string

	// Diff view
	DiffTitle      string
	DiffSplit      string
	DiffUnified    string
	DiffLayoutLbl  string
	BackToEdit     string
	NoChangesTitle string
	NoChangesDesc  string

	// Regex find bar
	RegexPlaceholder   string
	ReplacePlaceholder string
	RegexModeTip       string
	CaseSensitiveTip   string
	WholeWordTip       string
	RegexSyntaxErr     string
	NoMatches          string
	PrevMatch          string
	NextMatch          string
	CloseFindBar       string
	ReplaceAll         string

	// Inspector
	InspectorTitle    string
	CloseInspectorTip string
	OverviewCard      string
	StatLines         string
	StatWords         string
	StatChars         string
	StatBytes         string
	SelectedFmt       string
	UnicodeCard       string
	UnicodeEmptyHint  string
	UnicodeCategory   string
	EncodingCard      string
	CurrentEncoding   string
	LineEndingLabel   string
	EncodingCompatOK  string
	EncodingIncompat  string
	ConvertToUTF8Btn  string
	QuickTypoCard     string
	FontSizeLabel     string
	AutoWrapLabel     string
	LineNumbersLabel  string
	InvisiblesLabel   string
	IndentGuidesLabel string
	AutoSpaceCJKLabel string
	AutoSaveLabel     string
	AutoSaveDesc      string

	// Status bar
	CursorPosFmt     string
	MultiCursorFmt   string
	SelectedCharsFmt string
	DocStatsFmt      string
	LangPickerTip    string
	EncPickerTip     string
	EolPickerTip     string
	WrapPickerTip    string
	ConvertEncMenu   string
	ReopenEncMenu    string
	WrapOn           string
	WrapOff          string
	IndentWrapFmt    string
	PlainText        string

	// Settings window navigation & categories
	SettingsTitle        string
	SettingsSubtitle     string
	NavAppearance        string
	NavToolbar           string
	NavLanguage          string
	NavEditor            string
	NavUpdates           string
	ToolbarSection       string
	ToolbarDesc          string
	ToolbarDragHint      string
	ToolbarPreviewLabel  string
	ToolbarTrayLabel     string
	ToolbarTrayAllAdded  string
	ToolbarTrayEmptyHint string
	ToolbarDropHere      string
	ToolbarDropRemove    string
	ToolbarResetBtn      string
	ToolbarMoveUpTip     string
	ToolbarMoveDownTip   string
	ToolbarPinnedBadge   string
	ToolbarBtnSearch     string
	ToolbarBtnSplit      string
	ToolbarBtnDiff       string
	ToolbarBtnInspector  string
	ToolbarBtnCommand    string
	ToolbarBtnSettings   string
	ToolbarSettingsDesc  string
	ToolbarSearchDesc    string
	ToolbarSplitDesc     string
	ToolbarDiffDesc      string
	ToolbarInspectorDesc string
	ToolbarCommandDesc   string
	AppearanceModeTitle  string
	AppearanceDesc       string
	ThemeFamilyHeader    string
	ThemeFamilyHint      string
	ModeSystemLabel      string
	ModeLightLabel       string
	ModeDarkLabel        string
	SystemFollowingFmt   string
	LightTag             string
	DarkTag              string
	LanguageSection      string
	LanguageLabel        string
	LanguageDesc         string
	LangSystemOpt        string
	LangEnglishOpt       string
	LangChineseOpt       string
	TypographySection    string
	FontFamilyLabel      string
	FontFamilyDesc       string
	FontSystemDefault    string
	FontSystemDesc       string
	FontBundledBadge     string
	FontSystemGroup      string
	FontScanLocalBtn     string
	FontNoLocalHint      string
	FontSizeDesc         string
	LineHeightLabel      string
	LineHeightDesc       string
	TabSizeLabel         string
	TabSizeDesc          string
	AutoWrapDesc         string
	LineNumbersDesc      string
	InvisiblesDesc       string
	IndentGuidesDesc     string
	BracketColorsLabel   string
	BracketColorsDesc    string
	AutoSpaceCJKDesc     string
	StatusBarLabel       string
	StatusBarDesc        string

	// Updates section & dialog
	UpdatesSection       string
	CurrentVersionFmt    string
	AutoCheckUpdates     string
	AutoCheckUpdatesDesc string
	AutoDownloadUpdates  string
	AutoDownloadDesc     string
	CheckUpdatesBtn      string
	CheckingUpdates      string
	LastCheckedNever     string
	LastCheckedFmt       string
	UpdateStatusIdle     string
	UpdateStatusChecking string
	UpdateStatusLatest   string
	UpdateStatusAvailFmt string
	UpdateStatusNoRel    string
	UpdateStatusErrFmt   string
	UpdateDialogTitle    string
	UpdateOpenReleaseBtn string
	UpdateInstallBtn     string
	UpdateCloseBtn       string

	// Command palette
	PaletteLabel       string
	PalettePlaceholder string
	PaletteEmpty       string

	// Native Menu & Commands
	MenuFile           string
	MenuText           string
	MenuView           string
	MenuTheme          string
	MenuOpenFile       string
	MenuOpenFolder     string
	MenuSave           string
	MenuSaveAs         string
	MenuAutoSave       string
	MenuCloseTab       string
	MenuPreferences    string
	MenuCheckUpdates   string
	MenuQuickFind      string
	MenuRegexFind      string
	MenuGoToLine       string
	MenuToggleComment  string
	MenuMoveLinesUp    string
	MenuMoveLinesDown  string
	MenuDuplicateLine  string
	MenuSpaceCJK       string
	MenuAutoSpaceCJK   string
	MenuSortLines      string
	MenuUniqueLines    string
	MenuReverseLines   string
	MenuTrimTrailing   string
	MenuPrettyJSON     string
	MenuMinifyJSON     string
	MenuNormalizeNFC   string
	MenuNormalizeNFD   string
	MenuCommandPalette string
	MenuToggleSidebar  string
	MenuToggleInspect  string
	MenuToggleStatus   string
	MenuSplitEditor    string
	MenuDiffView       string
	MenuSoftWrap       string
	MenuInvisibles     string
	MenuLineNumbers    string
	MenuZoomIn         string
	MenuZoomOut        string
	MenuZoomReset      string
	MenuFollowSystem   string
	MenuAlwaysLight    string
	MenuAlwaysDark     string

	// Unsaved dialogs (window close & single tab close)
	UnsavedTitle       string
	UnsavedMessage     string
	UnsavedDetail      string
	UnsavedTabTitleFmt string
	UnsavedTabDetail   string
	SaveBtn            string
	DontSaveBtn        string
	CancelBtn          string
	DiscardQuitBtn     string

	// Toasts & command details
	ToastOpenFailed      string
	ToastOpenedFmt       string
	ToastFolderFailed    string
	ToastFolderLoadedFmt string
	ToastIncompatSaveFmt string
	ToastSaveFailed      string
	ToastSavedFmt        string
	ToastEncIncompatFmt  string
	ToastEncConvertedFmt string
	ToastReopenFailed    string
	ToastReopenedFmt     string
	ToastSelectionFmt    string
	ToastAppliedFmt      string
	ToastFailedFmt       string
	ToastNoMatches       string
	ToastReplacedFmt     string
	ToastThemeSwitched   string
	ToastLightDefaultSet string
	ToastDarkDefaultSet  string
	ToastAppearanceSet   string
	ToastEOLSet          string
	ToastLanguageSet     string
	ToastFontSwitched    string
	ToastCheckingUpd     string
	ToastUpToDateFmt     string
	ToastUpdateAvailFmt  string
	ToastUpdateErrFmt    string
	CmdNewDetail         string
	CmdOpenDetail        string
	CmdFolderDetail      string
	CmdSaveDetail        string
	CmdSaveAsDetail      string
	CmdFindDetail        string
	CmdRegexDetail       string
	CmdSplitDetail       string
	CmdDiffDetail        string
	CmdSpaceCJKDetail    string
	CmdThemePrefix       string
	CmdThemeCurrent      string

	// Welcome document
	WelcomeContent string
}

var enStrings = &Strings{
	Lang: LangEN,

	ToggleSidebar:  "Toggle Sidebar",
	NewDocument:    "New Document",
	RegexFindTip:   "Advanced Regex Find & Replace",
	SplitEditorTip: "Split Editor",
	DiffViewTip:    "Changes Diff View",
	SwitchThemeTip: "Appearance & Themes",
	InspectorTip:   "Document & Character Inspector",
	CommandPalTip:  "Command Palette",
	SettingsTip:    "Preferences & Themes",
	CloseTabPrefix: "Close ",
	Untitled:       "Untitled",

	FilesTab:        "Files",
	OutlineTab:      "Outline",
	SidebarViewLbl:  "Sidebar View",
	OpenDocsHeader:  "OPEN DOCUMENTS",
	WorkspaceHeader: "FOLDER",
	OpenFileBtn:     "Open File",
	OpenFolderBtn:   "Folder",
	DropFolderHint:  "Drop files or a folder here, or browse from disk.",
	NoOutlineTitle:  "No Outline Symbols",
	NoOutlineDesc:   "Headings and symbols are extracted automatically for Markdown, Go, Rust, Python, JS/TS, JSON, YAML, and TOML.",

	DiffTitle:      "Changes",
	DiffSplit:      "Side by Side",
	DiffUnified:    "Unified",
	DiffLayoutLbl:  "Diff Layout",
	BackToEdit:     "Back to Editor",
	NoChangesTitle: "No Changes",
	NoChangesDesc:  "Edit the document to view live line and word diffs against the saved file or Git HEAD.",

	RegexPlaceholder:   "Find (full regex with lookahead/lookbehind, e.g. (?<=\\$)\\d+)",
	ReplacePlaceholder: "Replace (supports $1, $2 backreferences in regex mode)",
	RegexModeTip:       "Regular Expression (regexp2)",
	CaseSensitiveTip:   "Match Case",
	WholeWordTip:       "Whole Word",
	RegexSyntaxErr:     "Syntax error",
	NoMatches:          "0 matches",
	PrevMatch:          "Prev",
	NextMatch:          "Next",
	CloseFindBar:       "Close Find Bar",
	ReplaceAll:         "Replace All",

	InspectorTitle:    "Inspector",
	CloseInspectorTip: "Hide Inspector",
	OverviewCard:      "Overview",
	StatLines:         "Lines",
	StatWords:         "Words",
	StatChars:         "Chars",
	StatBytes:         "Size",
	SelectedFmt:       "%d chars · %d words · %d lines selected",
	UnicodeCard:       "Unicode Character",
	UnicodeEmptyHint:  "Move the caret onto any character to inspect it.",
	UnicodeCategory:   "Category",
	EncodingCard:      "Encoding & Compatibility",
	CurrentEncoding:   "Encoding",
	LineEndingLabel:   "Line End",
	EncodingCompatOK:  "All characters are compatible",
	EncodingIncompat:  "%d incompatible characters found",
	ConvertToUTF8Btn:  "Convert to UTF-8 for Lossless Save",
	QuickTypoCard:     "Typography",
	FontSizeLabel:     "Font Size",
	AutoWrapLabel:     "Soft Wrap",
	LineNumbersLabel:  "Line Numbers",
	InvisiblesLabel:   "Invisibles",
	IndentGuidesLabel: "Indent Guides",
	AutoSpaceCJKLabel: "Auto-Space CJK & Latin",
	AutoSaveLabel:     "Auto Save",
	AutoSaveDesc:      "Automatically save changes to existing files shortly after you stop typing",

	CursorPosFmt:     "Ln %d, Col %d",
	MultiCursorFmt:   " · %d cursors",
	SelectedCharsFmt: " · %d selected",
	DocStatsFmt:      "%d lines · %d words · %d chars",
	LangPickerTip:    "Switch Syntax Language",
	EncPickerTip:     "Change or Reopen Encoding",
	EolPickerTip:     "Convert Line Endings",
	WrapPickerTip:    "Toggle Soft Wrap",
	ConvertEncMenu:   "Convert Save Encoding To",
	ReopenEncMenu:    "Reopen With Encoding",
	WrapOn:           "Wrap",
	WrapOff:          "No Wrap",
	IndentWrapFmt:    "Spaces %d · %s",
	PlainText:        "Plain Text",

	SettingsTitle:        "Settings",
	SettingsSubtitle:     "Kapok Preferences",
	NavAppearance:        "Appearance",
	NavToolbar:           "Toolbar",
	NavLanguage:          "Language",
	NavEditor:            "Editor",
	NavUpdates:           "Updates",
	ToolbarSection:       "Titlebar Toolbar",
	ToolbarDesc:          "Drag buttons up to enable or reorder; drag down to hide",
	ToolbarDragHint:      "Drag buttons up into the titlebar to show or reorder; drag down to remove",
	ToolbarPreviewLabel:  "Titlebar",
	ToolbarTrayLabel:     "Available Buttons",
	ToolbarTrayAllAdded:  "All buttons are on the toolbar",
	ToolbarTrayEmptyHint: "Drag any button from the titlebar down here to remove it",
	ToolbarDropHere:      "Drop buttons here",
	ToolbarDropRemove:    "Release to remove from toolbar",
	ToolbarResetBtn:      "Reset Default",
	ToolbarMoveUpTip:     "Move earlier (left)",
	ToolbarMoveDownTip:   "Move later (right)",
	ToolbarPinnedBadge:   "Always On",
	ToolbarBtnSearch:     "Find & Replace",
	ToolbarBtnSplit:      "Split View",
	ToolbarBtnDiff:       "Diff View",
	ToolbarBtnInspector:  "Inspector",
	ToolbarBtnCommand:    "Commands",
	ToolbarBtnSettings:   "Settings",
	ToolbarSettingsDesc:  "Always pinned on the far right so you can always access Settings",
	ToolbarSearchDesc:    "Open the advanced regex find & replace bar",
	ToolbarSplitDesc:     "Edit the current document in two synchronized panes",
	ToolbarDiffDesc:      "Compare edits against the saved file or Git HEAD",
	ToolbarInspectorDesc: "Toggle document stats, Unicode character, and encoding inspector",
	ToolbarCommandDesc:   "Open the fuzzy-searchable command palette",
	AppearanceModeTitle:  "Appearance Mode",
	AppearanceDesc:       "Follow system light/dark mode automatically or pin a preferred mode",
	ThemeFamilyHeader:    "Theme",
	ThemeFamilyHint:      "Each theme includes paired Light & Dark designs that adapt automatically",
	ModeSystemLabel:      "System",
	ModeLightLabel:       "Light",
	ModeDarkLabel:        "Dark",
	SystemFollowingFmt:   "Following OS (%s)",
	LightTag:             "Light",
	DarkTag:              "Dark",
	LanguageSection:      "Language",
	LanguageLabel:        "Display Language",
	LanguageDesc:         "Defaults to your system language; switches immediately without restarting",
	LangSystemOpt:        "Follow System",
	LangEnglishOpt:       "English",
	LangChineseOpt:       "简体中文",
	TypographySection:    "Editor & Typography",
	FontFamilyLabel:      "Editor Font",
	FontFamilyDesc:       "Choose from built-in open-source coding fonts or any installed monospace font",
	FontSystemDefault:    "System Default",
	FontSystemDesc:       "Native platform monospace font",
	FontBundledBadge:     "Open Source",
	FontSystemGroup:      "Installed Monospace Fonts",
	FontScanLocalBtn:     "Scan Local Monospace Fonts",
	FontNoLocalHint:      "No additional local monospace fonts found",
	FontSizeDesc:         "Monospace editor font size (10 – 28 pt)",
	LineHeightLabel:      "Line Height",
	LineHeightDesc:       "Breathable vertical rhythm for prose and code",
	TabSizeLabel:         "Indent Width",
	TabSizeDesc:          "Columns per tab stop",
	AutoWrapDesc:         "Wrap long lines to fit the editor viewport",
	LineNumbersDesc:      "Show line numbers and Git change markers in the gutter",
	InvisiblesDesc:       "Render spaces as dots and tabs as subtle arrows",
	IndentGuidesDesc:     "Draw quiet vertical guides for indentation levels",
	BracketColorsLabel:   "Rainbow Brackets",
	BracketColorsDesc:    "Color nested brackets by depth",
	AutoSpaceCJKDesc:     "Automatically insert a space between CJK characters and Latin letters/digits while typing",
	StatusBarLabel:       "Show Status Bar",
	StatusBarDesc:        "Display caret position, stats, and quick pickers at the bottom",

	UpdatesSection:       "Software Updates",
	CurrentVersionFmt:    "Current Version: v%s",
	AutoCheckUpdates:     "Check for Updates Automatically",
	AutoCheckUpdatesDesc: "Quietly check for newer releases in the background on launch",
	AutoDownloadUpdates:  "Install Updates Automatically",
	AutoDownloadDesc:     "Download and stage signed release updates in the background",
	CheckUpdatesBtn:      "Check Now",
	CheckingUpdates:      "Checking…",
	LastCheckedNever:     "Last checked: Never",
	LastCheckedFmt:       "Last checked: %s",
	UpdateStatusIdle:     "Ready to check",
	UpdateStatusChecking: "Checking for updates…",
	UpdateStatusLatest:   "Kapok is up to date",
	UpdateStatusAvailFmt: "New version v%s available",
	UpdateStatusNoRel:    "No published releases found yet",
	UpdateStatusErrFmt:   "Check failed: %s",
	UpdateDialogTitle:    "Software Update",
	UpdateOpenReleaseBtn: "Open Release Page",
	UpdateInstallBtn:     "Install & Relaunch",
	UpdateCloseBtn:       "Close",

	PaletteLabel:       "Command Palette",
	PalettePlaceholder: "Type a command, theme, or action…",
	PaletteEmpty:       "No matching commands",

	MenuFile:           "File",
	MenuText:           "Text",
	MenuView:           "View",
	MenuTheme:          "Theme",
	MenuOpenFile:       "Open File…",
	MenuOpenFolder:     "Open Folder…",
	MenuSave:           "Save",
	MenuSaveAs:         "Save As…",
	MenuAutoSave:       "Auto Save",
	MenuCloseTab:       "Close Tab",
	MenuPreferences:    "Preferences…",
	MenuCheckUpdates:   "Check for Updates…",
	MenuQuickFind:      "Find",
	MenuRegexFind:      "Advanced Regex Find & Replace",
	MenuGoToLine:       "Go to Line…",
	MenuToggleComment:  "Toggle Line Comment",
	MenuMoveLinesUp:    "Move Lines Up",
	MenuMoveLinesDown:  "Move Lines Down",
	MenuDuplicateLine:  "Duplicate Lines Down",
	MenuSpaceCJK:       "Insert Spaces Between CJK & Latin",
	MenuAutoSpaceCJK:   "Auto-Space CJK & Latin While Typing",
	MenuSortLines:      "Sort Lines (A → Z)",
	MenuUniqueLines:    "Remove Duplicate Lines",
	MenuReverseLines:   "Reverse Line Order",
	MenuTrimTrailing:   "Trim Trailing Whitespace",
	MenuPrettyJSON:     "Format JSON",
	MenuMinifyJSON:     "Minify JSON",
	MenuNormalizeNFC:   "Unicode Normalize (NFC)",
	MenuNormalizeNFD:   "Unicode Normalize (NFD)",
	MenuCommandPalette: "Command Palette…",
	MenuToggleSidebar:  "Toggle Sidebar",
	MenuToggleInspect:  "Toggle Inspector",
	MenuToggleStatus:   "Toggle Status Bar",
	MenuSplitEditor:    "Split Editor",
	MenuDiffView:       "Changes Diff View",
	MenuSoftWrap:       "Soft Wrap",
	MenuInvisibles:     "Show Invisible Characters",
	MenuLineNumbers:    "Show Line Numbers",
	MenuZoomIn:         "Zoom In",
	MenuZoomOut:        "Zoom Out",
	MenuZoomReset:      "Reset Zoom",
	MenuFollowSystem:   "Appearance: Follow System",
	MenuAlwaysLight:    "Appearance: Always Light",
	MenuAlwaysDark:     "Appearance: Always Dark",

	UnsavedTitle:       "Unsaved Changes",
	UnsavedMessage:     "Discard unsaved changes before closing?",
	UnsavedDetail:      "Cancel to return and save your documents with Cmd/Ctrl+S.",
	UnsavedTabTitleFmt: "Save changes to “%s” before closing?",
	UnsavedTabDetail:   "Your unsaved edits will be lost if you close this tab without saving.",
	SaveBtn:            "Save",
	DontSaveBtn:        "Don't Save",
	CancelBtn:          "Cancel",
	DiscardQuitBtn:     "Discard & Quit",

	ToastOpenFailed:      "Could not open: ",
	ToastOpenedFmt:       "Opened %s (%s)",
	ToastFolderFailed:    "Failed to open folder: ",
	ToastFolderLoadedFmt: "Loaded folder: %s",
	ToastIncompatSaveFmt: "%d incompatible characters for %s — check Inspector or switch to UTF-8",
	ToastSaveFailed:      "Save failed: ",
	ToastSavedFmt:        "Saved %s",
	ToastEncIncompatFmt:  "Encoding set to %s (%d incompatible characters)",
	ToastEncConvertedFmt: "Save encoding set to %s",
	ToastReopenFailed:    "Decode failed: ",
	ToastReopenedFmt:     "Reopened as %s",
	ToastSelectionFmt:    "Applied to selection: %s",
	ToastAppliedFmt:      "Applied: %s",
	ToastFailedFmt:       "%s failed: %s",
	ToastNoMatches:       "No matches found",
	ToastReplacedFmt:     "Replaced %d matches",
	ToastThemeSwitched:   "Theme: %s",
	ToastLightDefaultSet: "Light theme set to %s (activates automatically in Light mode)",
	ToastDarkDefaultSet:  "Dark theme set to %s (activates automatically in Dark mode)",
	ToastAppearanceSet:   "Appearance: %s",
	ToastEOLSet:          "Line endings converted to %s",
	ToastLanguageSet:     "Language: %s",
	ToastFontSwitched:    "Font: %s",
	ToastCheckingUpd:     "Checking for updates…",
	ToastUpToDateFmt:     "You're up to date (v%s)",
	ToastUpdateAvailFmt:  "Update available: v%s",
	ToastUpdateErrFmt:    "Update check failed: %s",
	CmdNewDetail:         "Open a blank document tab",
	CmdOpenDetail:        "Open text or source files from disk",
	CmdFolderDetail:      "Browse a directory tree in the sidebar",
	CmdSaveDetail:        "Write with active encoding and line endings",
	CmdSaveAsDetail:      "Save document to a new path",
	CmdFindDetail:        "Open inline quick find bar",
	CmdRegexDetail:       "Supports lookahead, lookbehind, and $1 backreferences",
	CmdSplitDetail:       "Edit the same buffer side by side",
	CmdDiffDetail:        "Compare edits against saved file or Git HEAD",
	CmdSpaceCJKDetail:    "Add spaces between CJK ideographs and ASCII letters/digits",
	CmdThemePrefix:       "Theme: ",
	CmdThemeCurrent:      " · Active",

	WelcomeContent: `# Kapok · A Clean, Airy Cross-Platform Text Editor

Welcome to **Kapok** — a lightweight plain-text and code editor built with Go and MyGo's native GPU UI engine for macOS, Windows, and Linux.

## Highlights

- **Unified Light & Dark Themes**: Pick from 7 curated theme families — each includes paired Light and Dark designs that follow your OS appearance automatically (` + "`Cmd/Ctrl + ,`" + `).
- **Serious Text Engineering**:
  - Auto-detect & convert **13 text encodings** (UTF-8, BOM, UTF-16, GB18030, GBK, Big5, Shift JIS, EUC-JP, etc.) with an **Incompatible Characters** inspector.
  - Real-time **Unicode Character Inspector** at the caret (` + "`Cmd/Ctrl + I`" + `).
  - Full **Regex Find & Replace** (` + "`Cmd/Ctrl + Shift + F`" + `) supporting lookbehind, lookahead, and backreferences.
  - Optional **Auto-Space CJK & Latin** toggle for clean mixed Chinese/English prose.
- **Built-in Updates & Multi-Language**: Automatic & manual update checks, plus live English / Chinese UI following your system locale.

## Key Shortcuts

| Shortcut | Action |
| :--- | :--- |
| ` + "`Cmd/Ctrl + N`" + ` | New Document |
| ` + "`Cmd/Ctrl + O`" + ` | Open File |
| ` + "`Cmd/Ctrl + S`" + ` | Save |
| ` + "`Cmd/Ctrl + F`" + ` | Quick Find |
| ` + "`Cmd/Ctrl + Shift + F`" + ` | Advanced Regex Find & Replace |
| ` + "`Cmd/Ctrl + G`" + ` | Go to Line |
| ` + "`Cmd/Ctrl + Shift + P`" + ` | Command Palette |
| ` + "`Cmd/Ctrl + \\`" + ` | Toggle Sidebar (Files / Outline) |
| ` + "`Cmd/Ctrl + I`" + ` | Toggle Inspector (Stats / Encoding / Unicode) |
| ` + "`Cmd/Ctrl + ,`" + ` | Preferences, Themes, Language & Updates |
`,
}

var zhStrings = &Strings{
	Lang: LangZH,

	ToggleSidebar:  "切换侧边栏",
	NewDocument:    "新建文档",
	RegexFindTip:   "高级正则查找与替换",
	SplitEditorTip: "分屏双栏编辑",
	DiffViewTip:    "变更对比 (Diff)",
	SwitchThemeTip: "外观模式与主题",
	InspectorTip:   "文档与字符检查器",
	CommandPalTip:  "命令面板",
	SettingsTip:    "偏好设置与主题画廊",
	CloseTabPrefix: "关闭 ",
	Untitled:       "未命名",

	FilesTab:        "文件",
	OutlineTab:      "大纲",
	SidebarViewLbl:  "侧边栏视图",
	OpenDocsHeader:  "打开的文档",
	WorkspaceHeader: "工作区文件夹",
	OpenFileBtn:     "打开文件",
	OpenFolderBtn:   "文件夹",
	DropFolderHint:  "拖拽文件或文件夹到窗口，或点击下方浏览目录。",
	NoOutlineTitle:  "暂无大纲结构",
	NoOutlineDesc:   "在 Markdown、Go、Rust、Python、JS/TS、JSON、YAML 或 TOML 中将自动提取标题与符号。",

	DiffTitle:      "变更对比",
	DiffSplit:      "分栏对比",
	DiffUnified:    "合并视图",
	DiffLayoutLbl:  "差异布局",
	BackToEdit:     "返回编辑",
	NoChangesTitle: "暂无未保存或 Git 变更",
	NoChangesDesc:  "编辑当前文档即可在此实时查看行级与词级差异。",

	RegexPlaceholder:   "查找（支持前瞻/后顾等完整正则，如 (?<=\\$)\\d+）",
	ReplacePlaceholder: "替换为（正则模式下支持 $1、$2 反向引用）",
	RegexModeTip:       "正则表达式 (regexp2)",
	CaseSensitiveTip:   "区分大小写",
	WholeWordTip:       "全词匹配",
	RegexSyntaxErr:     "语法错误",
	NoMatches:          "0 匹配",
	PrevMatch:          "上一个",
	NextMatch:          "下一个",
	CloseFindBar:       "关闭正则查找条",
	ReplaceAll:         "全部替换",

	InspectorTitle:    "检查器",
	CloseInspectorTip: "收起检查器",
	OverviewCard:      "文档概览",
	StatLines:         "行数",
	StatWords:         "词数",
	StatChars:         "字符",
	StatBytes:         "字节",
	SelectedFmt:       "已选中 %d 字符 · %d 词 · %d 行",
	UnicodeCard:       "Unicode 字符检查器",
	UnicodeEmptyHint:  "将光标移至任意字符以查看详情",
	UnicodeCategory:   "分类",
	EncodingCard:      "编码与不兼容字符",
	CurrentEncoding:   "当前编码",
	LineEndingLabel:   "换行符",
	EncodingCompatOK:  "所有字符均与当前编码兼容",
	EncodingIncompat:  "发现 %d 处不兼容字符",
	ConvertToUTF8Btn:  "转为 UTF-8 以完整保存",
	QuickTypoCard:     "快捷排版",
	FontSizeLabel:     "字号",
	AutoWrapLabel:     "自动换行",
	LineNumbersLabel:  "显示行号",
	InvisiblesLabel:   "不可见字符",
	IndentGuidesLabel: "缩进参考线",
	AutoSpaceCJKLabel: "中英文自动加空格",
	AutoSaveLabel:     "自动保存",
	AutoSaveDesc:      "对已保存过的文件，在停止输入片刻后自动静默保存更改",

	CursorPosFmt:     "行 %d, 列 %d",
	MultiCursorFmt:   " · %d 光标",
	SelectedCharsFmt: " · 选中 %d 字符",
	DocStatsFmt:      "%d 行 · %d 词 · %d 字符",
	LangPickerTip:    "切换语法高亮",
	EncPickerTip:     "切换或重新解码文本编码",
	EolPickerTip:     "转换换行符",
	WrapPickerTip:    "切换自动换行",
	ConvertEncMenu:   "转换保存编码为",
	ReopenEncMenu:    "按编码重新读取",
	WrapOn:           "自动换行",
	WrapOff:          "不折行",
	IndentWrapFmt:    "缩进 %d · %s",
	PlainText:        "Plain Text",

	SettingsTitle:        "设置",
	SettingsSubtitle:     "Kapok 偏好设置",
	NavAppearance:        "外观",
	NavToolbar:           "工具栏",
	NavLanguage:          "语言",
	NavEditor:            "编辑与排版",
	NavUpdates:           "软件更新",
	ToolbarSection:       "工具栏",
	ToolbarDesc:          "从下方拖到上方顶栏即可开启并排序，拖回下方可隐藏",
	ToolbarDragHint:      "从下方拖入顶栏即可启用，顶栏内可左右拖拽排序，拖回下方可移除",
	ToolbarPreviewLabel:  "顶栏",
	ToolbarTrayLabel:     "可用按钮",
	ToolbarTrayAllAdded:  "所有按钮均已添加到顶栏",
	ToolbarTrayEmptyHint: "将上方顶栏中的按钮拖到此处即可隐藏",
	ToolbarDropHere:      "拖入按钮到此处",
	ToolbarDropRemove:    "松开即可移回此处",
	ToolbarResetBtn:      "恢复默认",
	ToolbarMoveUpTip:     "前移（靠左）",
	ToolbarMoveDownTip:   "后移（靠右）",
	ToolbarPinnedBadge:   "固定显示",
	ToolbarBtnSearch:     "正则查找",
	ToolbarBtnSplit:      "分屏编辑",
	ToolbarBtnDiff:       "变更对比",
	ToolbarBtnInspector:  "检查器",
	ToolbarBtnCommand:    "命令面板",
	ToolbarBtnSettings:   "设置",
	ToolbarSettingsDesc:  "始终固定在顶栏最右侧，不可隐藏",
	ToolbarSearchDesc:    "展开高级正则查找与替换栏",
	ToolbarSplitDesc:     "左右分屏同步编辑当前文档",
	ToolbarDiffDesc:      "查看当前修改与已保存版本 / Git 的差异",
	ToolbarInspectorDesc: "开关右侧文档统计、Unicode 字符与编码检查器",
	ToolbarCommandDesc:   "唤起模糊搜索命令面板",
	AppearanceModeTitle:  "外观模式",
	AppearanceDesc:       "默认自动跟随系统浅色 / 深色模式，也可手动固定外观",
	ThemeFamilyHeader:    "主题",
	ThemeFamilyHint:      "每套主题均内置配套的浅色与深色设计，切暗色时保持同一主题风格",
	ModeSystemLabel:      "跟随系统",
	ModeLightLabel:       "始终浅色",
	ModeDarkLabel:        "始终深色",
	SystemFollowingFmt:   "跟随系统（当前%s）",
	LightTag:             "浅色",
	DarkTag:              "深色",
	LanguageSection:      "界面语言",
	LanguageLabel:        "显示语言",
	LanguageDesc:         "默认跟随操作系统语言，切换后无需重启即刻生效",
	LangSystemOpt:        "跟随系统",
	LangEnglishOpt:       "English",
	LangChineseOpt:       "简体中文",
	TypographySection:    "编辑与排版",
	FontFamilyLabel:      "编辑器字体",
	FontFamilyDesc:       "内置多款精选开源等宽字体，开箱即用，也可选择本机已安装的等宽字体",
	FontSystemDefault:    "系统默认等宽",
	FontSystemDesc:       "跟随操作系统默认等宽字体",
	FontBundledBadge:     "内置开源",
	FontSystemGroup:      "系统已安装等宽字体",
	FontScanLocalBtn:     "扫描本机已安装等宽字体",
	FontNoLocalHint:      "未发现其他系统等宽字体",
	FontSizeDesc:         "等宽代码字体大小（10 – 28 pt）",
	LineHeightLabel:      "行高倍数",
	LineHeightDesc:       "舒展的行距让长文与代码阅读更轻松",
	TabSizeLabel:         "缩进宽度",
	TabSizeDesc:          "每个制表符对应的空格列数",
	AutoWrapDesc:         "按窗口宽度折行显示长文本",
	LineNumbersDesc:      "在左侧边槽展示行号与 Git 差异条",
	InvisiblesDesc:       "以轻柔点号与箭头标记空格与制表符",
	IndentGuidesDesc:     "清晰呈现代码缩进层级",
	BracketColorsLabel:   "彩色嵌套括号",
	BracketColorsDesc:    "按嵌套深度为括号着不同颜色",
	AutoSpaceCJKDesc:     "输入时自动在中文与英文字母/数字之间插入空格（盘古之白）",
	StatusBarLabel:       "显示底部状态栏",
	StatusBarDesc:        "显示光标位置、字数统计与快捷选择器",

	UpdatesSection:       "软件更新",
	CurrentVersionFmt:    "当前版本：v%s",
	AutoCheckUpdates:     "自动检查更新",
	AutoCheckUpdatesDesc: "启动后在后台静默检查是否有新版本发布",
	AutoDownloadUpdates:  "自动下载并安装更新",
	AutoDownloadDesc:     "在已签名发布版中自动后台下载并准备更新",
	CheckUpdatesBtn:      "立即检查更新",
	CheckingUpdates:      "检查中…",
	LastCheckedNever:     "上次检查：从未",
	LastCheckedFmt:       "上次检查：%s",
	UpdateStatusIdle:     "等待检查",
	UpdateStatusChecking: "正在检查新版本…",
	UpdateStatusLatest:   "已是最新版本",
	UpdateStatusAvailFmt: "发现新版本 v%s",
	UpdateStatusNoRel:    "仓库暂未发布正式 Release",
	UpdateStatusErrFmt:   "检查失败：%s",
	UpdateDialogTitle:    "软件更新",
	UpdateOpenReleaseBtn: "打开发布页面",
	UpdateInstallBtn:     "安装并重启",
	UpdateCloseBtn:       "关闭",

	PaletteLabel:       "命令面板",
	PalettePlaceholder: "输入命令、主题、语言或操作…",
	PaletteEmpty:       "没有匹配的命令",

	MenuFile:           "文件",
	MenuText:           "文本",
	MenuView:           "视图",
	MenuTheme:          "主题",
	MenuOpenFile:       "打开文件…",
	MenuOpenFolder:     "打开文件夹…",
	MenuSave:           "保存",
	MenuSaveAs:         "另存为…",
	MenuAutoSave:       "自动保存",
	MenuCloseTab:       "关闭标签页",
	MenuPreferences:    "偏好设置与主题…",
	MenuCheckUpdates:   "检查更新…",
	MenuQuickFind:      "快捷查找",
	MenuRegexFind:      "高级正则查找与替换",
	MenuGoToLine:       "跳转到行…",
	MenuToggleComment:  "切换行注释",
	MenuMoveLinesUp:    "向上移动行",
	MenuMoveLinesDown:  "向下移动行",
	MenuDuplicateLine:  "向下复制行",
	MenuSpaceCJK:       "中英文之间添加空格",
	MenuAutoSpaceCJK:   "输入时自动在中英文间加空格",
	MenuSortLines:      "按行排序 (A → Z)",
	MenuUniqueLines:    "去除重复行",
	MenuReverseLines:   "反转行顺序",
	MenuTrimTrailing:   "清除行尾空白",
	MenuPrettyJSON:     "格式化 JSON",
	MenuMinifyJSON:     "压缩 JSON",
	MenuNormalizeNFC:   "Unicode 规范化 (NFC)",
	MenuNormalizeNFD:   "Unicode 规范化 (NFD)",
	MenuCommandPalette: "命令面板…",
	MenuToggleSidebar:  "显示 / 隐藏左侧栏",
	MenuToggleInspect:  "显示 / 隐藏右侧检查器",
	MenuToggleStatus:   "显示 / 隐藏状态栏",
	MenuSplitEditor:    "分屏双栏编辑",
	MenuDiffView:       "变更对比视图 (Diff)",
	MenuSoftWrap:       "自动换行 (Soft Wrap)",
	MenuInvisibles:     "显示不可见字符",
	MenuLineNumbers:    "显示行号",
	MenuZoomIn:         "放大字体",
	MenuZoomOut:        "缩小字体",
	MenuZoomReset:      "重置字体大小",
	MenuFollowSystem:   "外观：跟随系统自动切换",
	MenuAlwaysLight:    "外观：始终浅色",
	MenuAlwaysDark:     "外观：始终深色",

	UnsavedTitle:       "存在未保存的更改",
	UnsavedMessage:     "关闭窗口前是否丢弃未保存的修改？",
	UnsavedDetail:      "你可以选择取消并返回按 Cmd/Ctrl+S 保存文档。",
	UnsavedTabTitleFmt: "关闭前是否保存对“%s”的更改？",
	UnsavedTabDetail:   "当前标签页有尚未保存的内容，如果不保存，所做的修改将会丢失。",
	SaveBtn:            "保存",
	DontSaveBtn:        "不保存",
	CancelBtn:          "取消",
	DiscardQuitBtn:     "不保存并退出",

	ToastOpenFailed:      "无法打开：",
	ToastOpenedFmt:       "已打开 %s (%s)",
	ToastFolderFailed:    "打开文件夹失败：",
	ToastFolderLoadedFmt: "已载入文件夹：%s",
	ToastIncompatSaveFmt: "存在 %d 个与 %s 不兼容的字符，请在检查器确认或切换为 UTF-8",
	ToastSaveFailed:      "保存失败：",
	ToastSavedFmt:        "已保存 %s",
	ToastEncIncompatFmt:  "已切换编码为 %s（发现 %d 处不兼容字符）",
	ToastEncConvertedFmt: "已切换保存编码为 %s",
	ToastReopenFailed:    "重新解码失败：",
	ToastReopenedFmt:     "已按 %s 重新读取",
	ToastSelectionFmt:    "已对选区执行：%s",
	ToastAppliedFmt:      "已执行：%s",
	ToastFailedFmt:       "%s 失败：%s",
	ToastNoMatches:       "未找到匹配项",
	ToastReplacedFmt:     "已替换 %d 处匹配",
	ToastThemeSwitched:   "已切换主题：%s",
	ToastLightDefaultSet: "已设浅色默认主题为 %s（系统浅色时自动生效）",
	ToastDarkDefaultSet:  "已设深色默认主题为 %s（系统深色时自动生效）",
	ToastAppearanceSet:   "外观模式：%s",
	ToastEOLSet:          "换行符已转为 %s",
	ToastLanguageSet:     "界面语言：%s",
	ToastFontSwitched:    "已切换字体：%s",
	ToastCheckingUpd:     "正在检查更新…",
	ToastUpToDateFmt:     "当前已是最新版本 (v%s)",
	ToastUpdateAvailFmt:  "发现新版本 v%s",
	ToastUpdateErrFmt:    "检查更新失败：%s",
	CmdNewDetail:         "打开一个空白标签页",
	CmdOpenDetail:        "从磁盘选择文本或代码文件",
	CmdFolderDetail:      "在左侧栏浏览目录文件树",
	CmdSaveDetail:        "写入当前编码与换行符",
	CmdSaveAsDetail:      "保存到新路径",
	CmdFindDetail:        "打开编辑器内置查找条",
	CmdRegexDetail:       "支持前瞻/后顾断言与反向引用 ($1)",
	CmdSplitDetail:       "同缓冲区左右同步编辑",
	CmdDiffDetail:        "与已保存版本或 Git HEAD 对比",
	CmdSpaceCJKDetail:    "在中文与英文字母、数字之间插入空格",
	CmdThemePrefix:       "切换主题：",
	CmdThemeCurrent:      " · 当前",

	WelcomeContent: `# Kapok · 轻盈纯粹的跨平台文本编辑器

欢迎使用 **Kapok（木棉）** —— 基于 Go 与 MyGo 原生 GPU 渲染引擎构建的轻量级文本与代码编辑器，支持 macOS、Windows 与 Linux。

## 核心亮点

- **跟随系统自动切换双模主题**：内置 7 套精选主题，每套均配套浅色与深色设计，切换暗色时保持同一主题风格（` + "`Cmd/Ctrl + ,`" + `）。
- **严谨的纯文本工程能力**：
  - 自动探测与转换 **13 种文本编码**（UTF-8 / BOM / UTF-16 / GB18030 / GBK / Big5 / Shift JIS / EUC-JP 等）及 **不兼容字符检查器**
  - 实时 **Unicode 字符检查器**（` + "`Cmd/Ctrl + I`" + `），查看码点、官方名称与 UTF-8 / UTF-16 字节序列
  - 支持前瞻/后顾与反向引用的 **高级正则查找替换**（` + "`Cmd/Ctrl + Shift + F`" + `）
  - 可选开启 **中英文之间自动加空格**（盘古之白），中英混排写作更清爽
- **自动更新与多语言**：支持后台自动检查与手动检查更新，界面默认跟随系统语言（支持简体中文 / English 实时切换）。

## 常用快捷键

| 快捷键 | 功能 |
| :--- | :--- |
| ` + "`Cmd/Ctrl + N`" + ` | 新建空白文档 |
| ` + "`Cmd/Ctrl + O`" + ` | 打开文件 |
| ` + "`Cmd/Ctrl + S`" + ` | 保存当前文档 |
| ` + "`Cmd/Ctrl + F`" + ` | 快捷查找（内置） |
| ` + "`Cmd/Ctrl + Shift + F`" + ` | 高级正则查找与替换 |
| ` + "`Cmd/Ctrl + G`" + ` | 跳转到指定行 |
| ` + "`Cmd/Ctrl + Shift + P`" + ` | 命令面板 |
| ` + "`Cmd/Ctrl + \\`" + ` | 显示 / 隐藏左侧栏（文件与大纲） |
| ` + "`Cmd/Ctrl + I`" + ` | 显示 / 隐藏右侧检查器（统计、编码、Unicode） |
| ` + "`Cmd/Ctrl + ,`" + ` | 偏好设置（主题、语言、排版与更新） |
`,
}

// For returns the localized string catalog for lang.
func For(lang Lang) *Strings {
	if lang == LangZH {
		return zhStrings
	}
	return enStrings
}
