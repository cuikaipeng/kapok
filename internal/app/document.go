package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/cuikaipeng/kapok/internal/core"
	"github.com/cuikaipeng/kapok/internal/i18n"
	"github.com/cuikaipeng/kapok/internal/theme"
)

var docSeq atomic.Uint64

// Document represents an open editor tab backed by a persistent rope Buffer.
type Document struct {
	ID         string
	Path       *ui.Signal[string]
	Title      *ui.Signal[string]
	Encoding   *ui.Signal[core.EncodingID]
	LangName   *ui.Signal[string]
	LineEnding *ui.Signal[string]

	Buffer    *editor.Buffer
	DiffBase  *editor.Buffer
	Primary   *editor.State
	Secondary *editor.State
	Diff      *editor.DiffState

	Modified *ui.Memo[bool]

	DiskRaw   []byte
	IsWelcome bool

	// Tracks last version/length processed by live CJK-Latin auto-spacing
	// so backspace/delete never fights the user and edits never loop.
	lastAutoSpaceVer uint64
	lastAutoSpaceLen int
}

func nextDocID() string {
	return fmt.Sprintf("doc-%d", docSeq.Add(1))
}

func newDocument(title, path, text string, enc core.EncodingID, lang *editor.Language, preset *theme.Preset, cfg core.Settings) *Document {
	buf := editor.NewBuffer(text)
	if lang != nil {
		buf.SetLanguage(lang)
	}
	base := editor.NewBuffer(text)
	if lang != nil {
		base.SetLanguage(lang)
	}

	langName := "Plain Text"
	if lang != nil {
		langName = lang.Name
	}

	primary := &editor.State{
		Buffer:          buf,
		GutterDigits:    2,
		GutterPadding:   8,
		NoFolding:       true,
		NoScrollPastEnd: true,
		Label:           title,
	}
	secondary := &editor.State{
		Buffer:          buf,
		GutterDigits:    2,
		GutterPadding:   8,
		NoFolding:       true,
		NoScrollPastEnd: true,
		Label:           title + " (Split)",
	}
	diff := &editor.DiffState{
		Old:           base,
		New:           buf,
		Editable:      true,
		HunkActions:   true,
		LineSelection: true,
		Inline:        editor.DiffInlineWordAlt,
	}

	d := &Document{
		ID:               nextDocID(),
		Path:             ui.NewSignal(path),
		Title:            ui.NewSignal(title),
		Encoding:         ui.NewSignal(enc),
		LangName:         ui.NewSignal(langName),
		LineEnding:       ui.NewSignal(displayLineEnding(buf)),
		Buffer:           buf,
		DiffBase:         base,
		Primary:          primary,
		Secondary:        secondary,
		Diff:             diff,
		lastAutoSpaceVer: buf.Version(),
		lastAutoSpaceLen: buf.Len(),
	}
	d.Modified = ui.NewMemo(func() bool {
		d.Primary.Version()
		return d.Buffer.Modified()
	})
	d.ApplyAppearance(preset, cfg)
	return d
}

// NewWelcomeDocument creates a calm localized initial welcome document.
func NewWelcomeDocument(lang i18n.Lang, preset *theme.Preset, cfg core.Settings) *Document {
	mdLang := editor.LanguageFor("Welcome.md")
	d := newDocument("Welcome.md", "", i18n.For(lang).WelcomeContent, core.EncUTF8, mdLang, preset, cfg)
	d.IsWelcome = true
	return d
}

// RefreshWelcomeLanguage updates an unmodified Welcome document when the display language switches.
func (d *Document) RefreshWelcomeLanguage(lang i18n.Lang) {
	if !d.IsWelcome || d.Buffer.Modified() {
		return
	}
	text := i18n.For(lang).WelcomeContent
	d.Buffer.Reset(text)
	d.DiffBase.Reset(text)
	d.lastAutoSpaceVer = d.Buffer.Version()
	d.lastAutoSpaceLen = d.Buffer.Len()
	d.Primary.Refresh()
	d.Secondary.Refresh()
	d.Diff.Refresh()
}

// NewUntitledDocument creates an empty untitled document.
func NewUntitledDocument(index int, baseTitle string, preset *theme.Preset, cfg core.Settings) *Document {
	if baseTitle == "" {
		baseTitle = "Untitled"
	}
	title := baseTitle
	if index > 1 {
		title = fmt.Sprintf("%s %d", baseTitle, index)
	}
	return newDocument(title, "", "", core.EncUTF8, nil, preset, cfg)
}

// OpenFileDocument reads path, auto-detects its encoding & syntax language, and builds a Document.
func OpenFileDocument(path string, preset *theme.Preset, cfg core.Settings) (*Document, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	text, enc, err := core.DetectAndDecode(raw)
	if err != nil {
		return nil, err
	}
	name := filepath.Base(abs)
	lang := editor.LanguageForText(name, text)
	d := newDocument(name, abs, text, enc, lang, preset, cfg)
	d.DiskRaw = raw
	return d, nil
}

// LoadGitBaseAsync checks if the file is tracked by Git and swaps DiffBase to HEAD so
// Git gutter bars illuminate automatically without blocking UI rendering.
func (d *Document) LoadGitBaseAsync(win *mygo.Window) {
	path := d.Path.Peek()
	if path == "" {
		return
	}
	go func() {
		headText, ok := core.GitHeadContent(path)
		if !ok {
			return
		}
		apply := func() {
			d.DiffBase.Reset(headText)
			if l := d.Buffer.Language(); l != nil {
				d.DiffBase.SetLanguage(l)
			}
			// Only show gutter change bars for real Git-tracked files.
			d.Primary.DiffBase = d.DiffBase
			d.Secondary.DiffBase = d.DiffBase
			d.Primary.Refresh()
			d.Secondary.Refresh()
			d.Diff.Refresh()
		}
		if win != nil {
			win.Update(apply)
		} else {
			apply()
		}
	}()
}

// ApplyAppearance updates editor font, wrap, invisibles, theme, and indent guides.
func (d *Document) ApplyAppearance(preset *theme.Preset, cfg core.Settings) {
	ln := editor.LineNumbersOn
	if !cfg.ShowLineNumbers {
		ln = editor.LineNumbersOff
	}
	ws := editor.WhitespaceSelection
	if cfg.ShowInvisibles {
		ws = editor.WhitespaceAll
	}
	font := editor.Font{Family: cfg.FontFamily, Size: cfg.FontSize}
	for _, st := range []*editor.State{d.Primary, d.Secondary} {
		st.Theme = preset.Editor
		st.Font = font
		st.LineHeight = cfg.LineHeight
		st.TabSize = cfg.TabSize
		st.Indent = editor.IndentDetect
		st.SoftWrap = cfg.SoftWrap
		st.LineNumbers = ln
		st.Whitespace = ws
		st.NoIndentGuides = !cfg.ShowIndentGuides
		st.BracketColors = cfg.BracketColors
		st.NoStickyScroll = true
		st.NoScrollPastEnd = true
		st.Refresh()
	}
	d.Diff.Theme = preset.Editor
	d.Diff.Font = font
	d.Diff.LineHeight = cfg.LineHeight
	d.Diff.TabSize = cfg.TabSize
	d.Diff.Wrap = cfg.SoftWrap
	d.Diff.Refresh()
}

// MaybeAutoSpaceLive inserts missing CJK-Latin spaces on the active line after
// typing or pasting when auto-spacing is enabled, without interfering with IME
// composition, selections, or deletions.
func (d *Document) MaybeAutoSpaceLive() {
	ver := d.Buffer.Version()
	curLen := d.Buffer.Len()
	if ver == d.lastAutoSpaceVer {
		return
	}
	prevLen := d.lastAutoSpaceLen
	d.lastAutoSpaceVer = ver
	d.lastAutoSpaceLen = curLen

	// Only act on insertions (never re-insert spaces after Backspace/Delete)
	// and never mutate the buffer while an IME is actively composing.
	if curLen <= prevLen || d.Primary.Composing() {
		return
	}
	sels := d.Primary.Selections()
	if len(sels) != 1 || sels[0].Anchor != sels[0].Head {
		return
	}
	caret := sels[0].Head
	pos := d.Buffer.Pos(caret)
	lineText := d.Buffer.Line(pos.Line)

	spaced, newCol, changed := core.SpaceCJKLine(lineText, pos.Col)
	if !changed {
		return
	}
	lineStart := d.Buffer.Offset(editor.Pos{Line: pos.Line, Col: 0})
	d.Buffer.Edit(editor.Edit{
		Start: lineStart,
		End:   lineStart + len(lineText),
		Text:  spaced,
	})
	d.lastAutoSpaceVer = d.Buffer.Version()
	d.lastAutoSpaceLen = d.Buffer.Len()
	newOffset := lineStart + newCol
	d.Primary.Select(newOffset, newOffset)
	d.Primary.Refresh()
	d.Secondary.Refresh()
}

// Save writes the document to targetPath (or its existing Path) in its active encoding and line endings.
func (d *Document) Save(targetPath string, replaceUnsupported bool) error {
	if targetPath == "" {
		targetPath = d.Path.Peek()
	}
	if targetPath == "" {
		return fmt.Errorf("no target path specified")
	}
	var rawText strings.Builder
	if _, err := d.Buffer.WriteTo(&rawText); err != nil {
		return err
	}
	enc := d.Encoding.Peek()
	encoded, err := core.EncodeWith(rawText.String(), enc, replaceUnsupported)
	if err != nil {
		return err
	}
	if err := os.WriteFile(targetPath, encoded, 0o644); err != nil {
		return err
	}
	abs, err := filepath.Abs(targetPath)
	if err != nil {
		abs = targetPath
	}
	d.Path.Set(abs)
	d.Title.Set(filepath.Base(abs))
	d.IsWelcome = false
	d.DiskRaw = encoded
	d.Buffer.MarkSaved()

	if d.Buffer.Language() == nil {
		if lang := editor.LanguageForText(filepath.Base(abs), d.Buffer.String()); lang != nil {
			d.SetLanguage(lang.Name)
		}
	}
	d.Primary.Refresh()
	d.Secondary.Refresh()
	return nil
}

// ReopenWithEncoding re-decodes the original bytes on disk with a different encoding.
func (d *Document) ReopenWithEncoding(enc core.EncodingID) error {
	raw := d.DiskRaw
	if len(raw) == 0 && d.Path.Peek() != "" {
		var err error
		raw, err = os.ReadFile(d.Path.Peek())
		if err != nil {
			return err
		}
		d.DiskRaw = raw
	}
	if len(raw) == 0 {
		d.Encoding.Set(enc)
		return nil
	}
	decoded, err := core.DecodeWith(raw, enc)
	if err != nil {
		return err
	}
	d.Buffer.Reset(decoded)
	d.lastAutoSpaceVer = d.Buffer.Version()
	d.lastAutoSpaceLen = d.Buffer.Len()
	d.Encoding.Set(enc)
	d.LineEnding.Set(displayLineEnding(d.Buffer))
	d.Primary.Refresh()
	d.Secondary.Refresh()
	return nil
}

// SetLanguage updates syntax highlighting for this document.
func (d *Document) SetLanguage(name string) {
	var lang *editor.Language
	if name != "" && name != "Plain Text" {
		lang = editor.LanguageNamed(name)
	}
	d.Buffer.SetLanguage(lang)
	d.DiffBase.SetLanguage(lang)
	if lang != nil {
		d.LangName.Set(lang.Name)
	} else {
		d.LangName.Set("Plain Text")
	}
	d.Primary.Refresh()
	d.Secondary.Refresh()
	d.Diff.Refresh()
}

// SetLineEnding converts every line ending in the buffer to ending ("\n", "\r\n", or "\r").
func (d *Document) SetLineEnding(ending string) {
	d.Buffer.SetLineEnding(ending)
	d.LineEnding.Set(displayLineEnding(d.Buffer))
	d.Primary.Refresh()
	d.Secondary.Refresh()
}

// ReplaceAllText replaces the entire buffer content as a single undoable edit.
func (d *Document) ReplaceAllText(next string) {
	if next == d.Buffer.String() {
		return
	}
	d.Buffer.Edit(editor.Edit{Start: 0, End: d.Buffer.Len(), Text: next})
	d.lastAutoSpaceVer = d.Buffer.Version()
	d.lastAutoSpaceLen = d.Buffer.Len()
	d.Primary.Refresh()
	d.Secondary.Refresh()
}

func displayLineEnding(b *editor.Buffer) string {
	if b.MixedLineEndings() {
		return "Mixed"
	}
	switch b.LineEnding() {
	case "\r\n":
		return "CRLF"
	case "\r":
		return "CR"
	default:
		return "LF"
	}
}
