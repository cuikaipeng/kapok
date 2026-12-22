package app

import (
	"bufio"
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
	DiffBase  *editor.Buffer    // lazily allocated only for Git-tracked files or Diff View
	Primary   *editor.State
	Secondary *editor.State     // lazily allocated only when entering Split View
	Diff      *editor.DiffState // lazily allocated only when entering Diff View

	Modified *ui.Memo[bool]
	saveRev  *ui.Signal[uint64] // bumped on MarkSaved/Reset so d.Modified reacts immediately without needing a caret move

	IsWelcome bool

	// Cached streaming stats keyed by Buffer.Version() so StatusBar & Inspector
	// share a single zero-copy scan per edit instead of calling Buffer.String().
	statsValid  bool
	statsVer    uint64
	statsCached core.DocumentStats

	// Tracks last version/length processed by live CJK-Latin auto-spacing
	// so backspace/delete never fights the user and edits never loop.
	lastAutoSpaceVer uint64
	lastAutoSpaceLen int

	// pendingScrollY stores a session-restored vertical scroll offset to apply
	// once the editor finishes its first layout pass.
	pendingScrollY   float64
	gitBaseRequested bool
}

func nextDocID() string {
	return fmt.Sprintf("doc-%d", docSeq.Add(1))
}

func newDocument(title, path, text string, enc core.EncodingID, lang *editor.Language, preset *theme.Preset, cfg core.Settings) *Document {
	buf := editor.NewBuffer(text)
	if lang != nil {
		buf.SetLanguage(lang)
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

	d := &Document{
		ID:               nextDocID(),
		Path:             ui.NewSignal(path),
		Title:            ui.NewSignal(title),
		Encoding:         ui.NewSignal(enc),
		LangName:         ui.NewSignal(langName),
		LineEnding:       ui.NewSignal(displayLineEnding(buf)),
		Buffer:           buf,
		Primary:          primary,
		saveRev:          ui.NewSignal(uint64(0)),
		lastAutoSpaceVer: buf.Version(),
		lastAutoSpaceLen: buf.Len(),
	}
	d.Modified = ui.NewMemo(func() bool {
		d.Primary.Version()
		d.saveRev.Get()
		return d.Buffer.Modified()
	})
	d.ApplyAppearance(preset, cfg)
	return d
}

// MarkSaved marks the current buffer content as clean and notifies reactive UI bindings
// (tab indicator dot, sidebar dot, native window edited state) immediately.
func (d *Document) MarkSaved() {
	d.Buffer.MarkSaved()
	d.notifySavedState()
}

func (d *Document) notifySavedState() {
	if d.saveRev != nil {
		d.saveRev.Set(d.saveRev.Peek() + 1)
	}
}

// EnsureSecondary lazily allocates the split-pane secondary editor state on first use.
func (d *Document) EnsureSecondary(preset *theme.Preset, cfg core.Settings) *editor.State {
	if d.Secondary != nil {
		return d.Secondary
	}
	st := &editor.State{
		Buffer:          d.Buffer,
		DiffBase:        d.Primary.DiffBase,
		GutterDigits:    2,
		GutterPadding:   8,
		NoFolding:       true,
		NoScrollPastEnd: true,
		Label:           d.Title.Peek() + " (Split)",
	}
	d.Secondary = st
	applyEditorStateAppearance(st, preset, cfg)
	return st
}

// EnsureDiff lazily allocates DiffBase and DiffState on first entry to Diff View.
func (d *Document) EnsureDiff(preset *theme.Preset, cfg core.Settings) *editor.DiffState {
	if d.DiffBase == nil {
		var baseText string
		if p := d.Path.Peek(); p != "" {
			if raw, err := os.ReadFile(p); err == nil {
				if decoded, err := core.DecodeWith(raw, d.Encoding.Peek()); err == nil {
					baseText = decoded
				}
			}
		}
		if baseText == "" && d.Path.Peek() == "" {
			baseText = d.Buffer.String()
		}
		base := editor.NewBuffer(baseText)
		if l := d.Buffer.Language(); l != nil {
			base.SetLanguage(l)
		}
		d.DiffBase = base
	}
	if d.Diff == nil {
		d.Diff = &editor.DiffState{
			Old:           d.DiffBase,
			New:           d.Buffer,
			Editable:      true,
			HunkActions:   true,
			LineSelection: true,
			Inline:        editor.DiffInlineWordAlt,
		}
		applyDiffAppearance(d.Diff, preset, cfg)
	}
	return d.Diff
}

// Stats computes and caches streaming document metrics for the current buffer version
// without materializing the entire document as a Go string.
func (d *Document) Stats() core.DocumentStats {
	ver := d.Buffer.Version()
	if d.statsValid && d.statsVer == ver {
		return d.statsCached
	}
	var sw core.StatsWriter
	_, _ = d.Buffer.WriteTo(&sw)
	st := sw.Stats()
	d.statsVer = ver
	d.statsCached = st
	d.statsValid = true
	return st
}

// Release drops heavy buffer and editor state references after a tab is closed so GC can
// reclaim large documents immediately.
func (d *Document) Release() {
	d.Diff = nil
	d.DiffBase = nil
	d.Secondary = nil
	if d.Primary != nil {
		d.Primary.DiffBase = nil
	}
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
	if d.DiffBase != nil {
		d.DiffBase.Reset(text)
	}
	d.lastAutoSpaceVer = d.Buffer.Version()
	d.lastAutoSpaceLen = d.Buffer.Len()
	d.statsValid = false
	d.notifySavedState()
	d.Primary.Refresh()
	if d.Secondary != nil {
		d.Secondary.Refresh()
	}
	if d.Diff != nil {
		d.Diff.Refresh()
	}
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
	sample := text
	if len(sample) > 4096 {
		sample = sample[:4096]
	}
	lang := editor.LanguageForText(name, sample)
	return newDocument(name, abs, text, enc, lang, preset, cfg), nil
}

// LoadGitBaseAsync checks if the file is tracked by Git and swaps DiffBase to HEAD so
// Git gutter bars illuminate automatically without blocking UI rendering.
func (d *Document) LoadGitBaseAsync(win *mygo.Window) {
	path := d.Path.Peek()
	if path == "" || d.gitBaseRequested {
		return
	}
	// Never mutate reactive editor state from a background goroutine before a window exists.
	if win == nil {
		return
	}
	d.gitBaseRequested = true
	go func() {
		headText, ok := core.GitHeadContent(path)
		if !ok {
			return
		}
		apply := func() {
			if d.DiffBase == nil {
				d.DiffBase = editor.NewBuffer(headText)
			} else {
				d.DiffBase.Reset(headText)
			}
			if l := d.Buffer.Language(); l != nil {
				d.DiffBase.SetLanguage(l)
			}
			// Only show gutter change bars for real Git-tracked files.
			d.Primary.DiffBase = d.DiffBase
			if d.Secondary != nil {
				d.Secondary.DiffBase = d.DiffBase
				d.Secondary.Refresh()
			}
			d.Primary.Refresh()
			if d.Diff != nil {
				d.Diff.Old = d.DiffBase
				d.Diff.Refresh()
			}
		}
		win.Update(apply)
	}()
}

// ApplyAppearance updates editor font, wrap, invisibles, theme, and indent guides.
func (d *Document) ApplyAppearance(preset *theme.Preset, cfg core.Settings) {
	applyEditorStateAppearance(d.Primary, preset, cfg)
	if d.Secondary != nil {
		applyEditorStateAppearance(d.Secondary, preset, cfg)
	}
	if d.Diff != nil {
		applyDiffAppearance(d.Diff, preset, cfg)
	}
}

func applyEditorStateAppearance(st *editor.State, preset *theme.Preset, cfg core.Settings) {
	ln := editor.LineNumbersOn
	if !cfg.ShowLineNumbers {
		ln = editor.LineNumbersOff
	}
	ws := editor.WhitespaceSelection
	if cfg.ShowInvisibles {
		ws = editor.WhitespaceAll
	}
	font := editor.Font{Family: cfg.FontFamily, Size: cfg.FontSize}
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

func applyDiffAppearance(diff *editor.DiffState, preset *theme.Preset, cfg core.Settings) {
	diff.Theme = preset.Editor
	diff.Font = editor.Font{Family: cfg.FontFamily, Size: cfg.FontSize}
	diff.LineHeight = cfg.LineHeight
	diff.TabSize = cfg.TabSize
	diff.Wrap = cfg.SoftWrap
	diff.Refresh()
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
	if d.Secondary != nil {
		d.Secondary.Refresh()
	}
}

// Save writes the document to targetPath (or its existing Path) in its active encoding and line endings.
func (d *Document) Save(targetPath string, replaceUnsupported bool) error {
	if targetPath == "" {
		targetPath = d.Path.Peek()
	}
	if targetPath == "" {
		return fmt.Errorf("no target path specified")
	}
	enc := d.Encoding.Peek()
	if enc == core.EncUTF8 || enc == core.EncUTF8BOM {
		// Stream UTF-8 directly to disk through a 64 KB buffer so saving huge files
		// never allocates full-file temporary strings or byte slices in RAM.
		f, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
		if err != nil {
			return err
		}
		bw := bufio.NewWriterSize(f, 64*1024)
		if enc == core.EncUTF8BOM {
			if _, err := bw.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
				_ = f.Close()
				return err
			}
		}
		if _, err := d.Buffer.WriteTo(bw); err != nil {
			_ = f.Close()
			return err
		}
		if err := bw.Flush(); err != nil {
			_ = f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	} else {
		var rawText strings.Builder
		if _, err := d.Buffer.WriteTo(&rawText); err != nil {
			return err
		}
		encoded, err := core.EncodeWith(rawText.String(), enc, replaceUnsupported)
		if err != nil {
			return err
		}
		if err := os.WriteFile(targetPath, encoded, 0o644); err != nil {
			return err
		}
	}
	abs, err := filepath.Abs(targetPath)
	if err != nil {
		abs = targetPath
	}
	d.Path.Set(abs)
	d.Title.Set(filepath.Base(abs))
	d.IsWelcome = false
	d.MarkSaved()

	if d.Buffer.Language() == nil {
		sample := d.Buffer.Slice(0, min(d.Buffer.Len(), 4096))
		if lang := editor.LanguageForText(filepath.Base(abs), sample); lang != nil {
			d.SetLanguage(lang.Name)
		}
	}
	d.Primary.Refresh()
	if d.Secondary != nil {
		d.Secondary.Refresh()
	}
	return nil
}

// ReopenWithEncoding re-decodes the original bytes on disk with a different encoding.
func (d *Document) ReopenWithEncoding(enc core.EncodingID) error {
	path := d.Path.Peek()
	if path == "" {
		d.Encoding.Set(enc)
		return nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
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
	d.statsValid = false
	d.notifySavedState()
	d.Encoding.Set(enc)
	d.LineEnding.Set(displayLineEnding(d.Buffer))
	d.Primary.Refresh()
	if d.Secondary != nil {
		d.Secondary.Refresh()
	}
	return nil
}

// SetLanguage updates syntax highlighting for this document.
func (d *Document) SetLanguage(name string) {
	var lang *editor.Language
	if name != "" && name != "Plain Text" {
		lang = editor.LanguageNamed(name)
	}
	d.Buffer.SetLanguage(lang)
	if d.DiffBase != nil {
		d.DiffBase.SetLanguage(lang)
	}
	if lang != nil {
		d.LangName.Set(lang.Name)
	} else {
		d.LangName.Set("Plain Text")
	}
	d.Primary.Refresh()
	if d.Secondary != nil {
		d.Secondary.Refresh()
	}
	if d.Diff != nil {
		d.Diff.Refresh()
	}
}

// SetLineEnding converts every line ending in the buffer to ending ("\n", "\r\n", or "\r").
func (d *Document) SetLineEnding(ending string) {
	d.Buffer.SetLineEnding(ending)
	d.LineEnding.Set(displayLineEnding(d.Buffer))
	d.statsValid = false
	d.notifySavedState()
	d.Primary.Refresh()
	if d.Secondary != nil {
		d.Secondary.Refresh()
	}
}

// ReplaceAllText replaces the entire buffer content as a single undoable edit.
func (d *Document) ReplaceAllText(next string) {
	if len(next) == d.Buffer.Len() && next == d.Buffer.String() {
		return
	}
	d.Buffer.Edit(editor.Edit{Start: 0, End: d.Buffer.Len(), Text: next})
	d.lastAutoSpaceVer = d.Buffer.Version()
	d.lastAutoSpaceLen = d.Buffer.Len()
	d.statsValid = false
	d.notifySavedState()
	d.Primary.Refresh()
	if d.Secondary != nil {
		d.Secondary.Refresh()
	}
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
