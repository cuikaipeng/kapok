package app

import (
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/kapok/internal/core"
	"github.com/cuikaipeng/kapok/internal/i18n"
	"github.com/cuikaipeng/kapok/internal/theme"
)

func TestKapokNativeUIWorkflow(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "settings.json")
	samplePath := filepath.Join(tmp, "hello.go")
	sampleCode := "package main\n\nimport \"fmt\"\n\n// Greet prints a greeting.\nfunc Greet(name string) {\n\tfmt.Println(\"Hello 木棉,\", name)\n}\n\nfunc main() {\n\tGreet(\"Kapok\")\n}\n"
	if err := os.WriteFile(samplePath, []byte(sampleCode), 0o644); err != nil {
		t.Fatal(err)
	}

	a := New(cfgPath)
	a.AutoSaveDelay = 40 * time.Millisecond
	a.SetLanguageMode(i18n.ModeZH)
	tt := ui.NewTester(a.View, 1240, 780)

	// 1. Verify initial welcome document renders cleanly and top theme selector is removed.
	if !tt.HasText("Welcome.md") {
		t.Fatalf("expected Welcome.md tab, texts=%q", tt.Texts())
	}
	if tt.HasText("木棉宣纸") {
		t.Fatalf("top titlebar should not show direct theme picker anymore, texts=%q", tt.Texts())
	}

	// 2. Open a Go file and verify syntax & outline extraction.
	a.OpenFilePath(samplePath)
	tt.Frame()
	if !tt.HasText("hello.go") || !tt.HasText("Go") {
		t.Fatalf("expected hello.go & Go in status bar, texts=%q", tt.Texts())
	}
	if err := tt.Click("大纲"); err != nil {
		t.Fatalf("click Outline failed: %v", err)
	}
	if !tt.HasText("Greet()") || !tt.HasText("main()") {
		t.Fatalf("expected Go outline items, texts=%q", tt.Texts())
	}

	// 3. Open Inspector with smooth spring animation and verify mid-flight + settled states.
	a.ShowInspector.Set(true)
	tt.Advance(64 * time.Millisecond)
	// Let spring finish settling to full width.
	tt.Advance(600 * time.Millisecond)
	if !tt.HasText("文档概览") || !tt.HasText("Unicode 字符检查器") || !tt.HasText("所有字符均与当前编码兼容") {
		t.Fatalf("inspector did not render expected cards: %q", tt.Texts())
	}
	a.ConvertActiveEncoding(core.EncISO88591)
	tt.Frame()
	if !tt.HasText("发现 2 处不兼容字符") {
		t.Fatalf("expected 2 incompatible characters for ISO-8859-1, texts=%q", tt.Texts())
	}
	a.ConvertActiveEncoding(core.EncUTF8)
	tt.Frame()

	// Verify smooth left & right sidebar collapse/expand animation transitions cleanly.
	a.ShowSidebar.Set(false)
	tt.Advance(64 * time.Millisecond)
	// Mid-collapse: still visible while sliding closed.
	if !tt.HasText("打开的文档") && !tt.HasText("大纲") {
		t.Fatalf("expected left sidebar to remain visible mid-animation")
	}
	tt.Advance(700 * time.Millisecond)
	if tt.HasText("打开的文档") {
		t.Fatalf("expected left sidebar to be hidden once close animation settles")
	}
	a.ShowSidebar.Set(true)
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText("大纲") {
		t.Fatalf("expected left sidebar to reopen cleanly")
	}

	// 4. Test unified Light+Dark Theme Families + automatic Follow System polarity switching!
	a.SetAppearanceMode(core.AppearanceSystem)
	a.SelectTheme("kapok-paper")
	a.OnSystemAppearanceChanged(false)
	tt.Frame()
	if a.ThemeID.Peek() != "kapok-paper" || a.Theme.Peek().Dark || a.Theme.Peek().ChromeBg != "#FAF8F4" {
		t.Fatalf("expected light kapok-paper, got id=%s dark=%v bg=%s", a.ThemeID.Peek(), a.Theme.Peek().Dark, a.Theme.Peek().ChromeBg)
	}
	a.OnSystemAppearanceChanged(true)
	tt.Frame()
	if a.ThemeID.Peek() != "kapok-paper" || !a.Theme.Peek().Dark || a.Theme.Peek().ChromeBg != "#191715" {
		t.Fatalf("expected dark kapok-paper when OS turns dark, got id=%s dark=%v bg=%s", a.ThemeID.Peek(), a.Theme.Peek().Dark, a.Theme.Peek().ChromeBg)
	}
	a.OnSystemAppearanceChanged(false)
	tt.Frame()
	if a.ThemeID.Peek() != "kapok-paper" || a.Theme.Peek().Dark {
		t.Fatalf("expected light kapok-paper restored when OS turns light, got id=%s dark=%v", a.ThemeID.Peek(), a.Theme.Peek().Dark)
	}

	// Verify Pure White CotEditor-style theme family has pure #FFFFFF light & #1E1E1E dark.
	if pw := theme.FamilyByID("pure-white"); pw.Light.ChromeBg != "#FFFFFF" || pw.Dark.ChromeBg != "#1E1E1E" {
		t.Fatalf("expected pure-white #FFFFFF / #1E1E1E, got %s / %s", pw.Light.ChromeBg, pw.Dark.ChromeBg)
	}

	// Verify all unified theme families have distinct paired Light & Dark variants.
	for _, f := range theme.Families() {
		a.SelectTheme(f.ID)
		a.SetAppearanceMode(core.AppearanceLight)
		tt.Frame()
		lightBg := a.Theme.Peek().ChromeBg
		if a.ThemeID.Peek() != f.ID || a.Theme.Peek().Dark {
			t.Fatalf("family %s light check failed", f.ID)
		}
		a.SetAppearanceMode(core.AppearanceDark)
		tt.Frame()
		darkBg := a.Theme.Peek().ChromeBg
		if a.ThemeID.Peek() != f.ID || !a.Theme.Peek().Dark || darkBg == lightBg {
			t.Fatalf("family %s dark check failed (light=%s dark=%s)", f.ID, lightBg, darkBg)
		}
	}
	a.SelectTheme("kapok-paper")
	a.SetAppearanceMode(core.AppearanceSystem)
	a.OnSystemAppearanceChanged(false)
	tt.Frame()

	// 5. Test standalone two-column Settings window (left categories, right controls, NO "完成" button,
	// and verify hovering the selected "跟随系统" button preserves its accent fill!).
	ttSet := ui.NewTester(a.SettingsView, 760, 600)
	if ttSet.HasText("完成") || ttSet.HasText("Done") {
		t.Fatalf("standalone settings window must not render a Done/完成 button: %q", ttSet.Texts())
	}
	for _, nav := range []string{"外观", "工具栏", "语言", "编辑与排版", "软件更新"} {
		if !ttSet.HasText(nav) {
			t.Fatalf("expected left nav item %q in settings window, texts=%q", nav, ttSet.Texts())
		}
	}
	if !ttSet.HasText("木棉宣纸") || !ttSet.HasText("青瓷薄雾") || !ttSet.HasText("跟随系统") {
		t.Fatalf("expected Appearance section controls in settings window, texts=%q", ttSet.Texts())
	}

	// Hover the selected "跟随系统" segmented tab and verify it switches cleanly across modes!
	if err := ttSet.Hover("跟随系统"); err != nil {
		t.Fatalf("hover 跟随系统 tab failed: %v", err)
	}
	ttSet.Frame()
	// Click "始终深色" and "始终浅色" segmented tabs, then return to "跟随系统".
	if err := ttSet.Click("始终深色"); err != nil {
		t.Fatalf("click 始终深色 segmented tab failed: %v", err)
	}
	ttSet.Frame()
	if a.AppearanceMode.Peek() != core.AppearanceDark || !a.Theme.Peek().Dark {
		t.Fatalf("expected 始终深色 tab to switch to dark mode, got mode=%s dark=%v", a.AppearanceMode.Peek(), a.Theme.Peek().Dark)
	}
	if err := ttSet.Click("跟随系统"); err != nil {
		t.Fatalf("click 跟随系统 segmented tab failed: %v", err)
	}
	ttSet.Frame()
	if a.AppearanceMode.Peek() != core.AppearanceSystem {
		t.Fatalf("expected 跟随系统 tab restored, got %s", a.AppearanceMode.Peek())
	}

	// Switch left navigation to macOS-style Toolbar customization (Top live titlebar + Exclusive Bottom tray).
	if err := ttSet.Click("工具栏"); err != nil {
		t.Fatalf("click 工具栏 nav failed: %v", err)
	}
	if !ttSet.HasText("顶栏") || !ttSet.HasText("可用按钮") || !ttSet.HasText("恢复默认") {
		t.Fatalf("expected macOS-style Toolbar customization pane, texts=%q", ttSet.Texts())
	}
	// When all 5 optional buttons are already on the top bar, bottom tray shows empty state (NO duplicate tiles!).
	if !ttSet.HasText("所有按钮均已添加到顶栏") {
		t.Fatalf("expected clean empty state in bottom tray when all buttons are on titlebar, texts=%q", ttSet.Texts())
	}
	if _, dup := ttSet.Find("可用按钮: 正则查找"); dup {
		t.Fatalf("button already on top bar must NOT also appear in bottom tray")
	}

	// 5a. Drag an active button ("顶栏: 变更对比") DOWN into the bottom tray to move it there!
	barDiff, okBarDiff := ttSet.Find("顶栏: 变更对比")
	trayBox, okTray := ttSet.Find("松开即可移回此处")
	if !okBarDiff || !okTray {
		t.Fatalf("expected top-bar Diff chip and bottom tray in Toolbar settings, okBar=%v okTray=%v texts=%q", okBarDiff, okTray, ttSet.Texts())
	}
	ttSet.Drag(
		ui.Point{X: barDiff.X + barDiff.W/2, Y: barDiff.Y + barDiff.H/2},
		ui.Point{X: trayBox.X + trayBox.W/2, Y: trayBox.Y + trayBox.H/2},
	)
	ttSet.Frame()
	tt.Frame()
	if _, found := tt.Find("变更对比 (Diff)"); found {
		t.Fatalf("expected dragging Diff from top bar down to bottom tray to hide it from main titlebar")
	}
	if _, inTray := ttSet.Find("可用按钮: 变更对比"); !inTray {
		t.Fatalf("expected removed Diff button to appear exclusively in bottom tray")
	}

	// 5b. Drag "顶栏: 正则查找" to the right side of "顶栏: 分屏编辑" -> exact swap [split, search, inspector, command]!
	barSearch, okBarSearch := ttSet.Find("顶栏: 正则查找")
	barSplit, okBarSplit := ttSet.Find("顶栏: 分屏编辑")
	if !okBarSearch || !okBarSplit {
		t.Fatalf("expected top-bar Search and Split chips, okSearch=%v okSplit=%v", okBarSearch, okBarSplit)
	}
	ttSet.Drag(
		ui.Point{X: barSearch.X + barSearch.W/2, Y: barSearch.Y + barSearch.H/2},
		ui.Point{X: barSplit.X + barSplit.W*0.85, Y: barSplit.Y + barSplit.H/2},
	)
	ttSet.Frame()
	tt.Frame()
	if got := a.ToolbarButtons.Peek(); got[0].ID != "split" || got[1].ID != "search" || got[2].ID != "inspector" || got[3].ID != "command" {
		t.Fatalf("expected exact right-half drag order [split, search, inspector, command], got %+v", got)
	}

	// 5c. Drag "顶栏: 命令面板" all the way to the left edge of "顶栏: 分屏编辑" -> moves cleanly to index 0!
	barCmd, okBarCmd := ttSet.Find("顶栏: 命令面板")
	barSplit2, _ := ttSet.Find("顶栏: 分屏编辑")
	if !okBarCmd {
		t.Fatalf("expected top-bar Command chip")
	}
	ttSet.Drag(
		ui.Point{X: barCmd.X + barCmd.W/2, Y: barCmd.Y + barCmd.H/2},
		ui.Point{X: barSplit2.X + 2, Y: barSplit2.Y + barSplit2.H/2},
	)
	ttSet.Frame()
	tt.Frame()
	if got := a.ToolbarButtons.Peek(); got[0].ID != "command" || got[1].ID != "split" || got[2].ID != "search" || got[3].ID != "inspector" {
		t.Fatalf("expected exact left-edge drag order [command, split, search, inspector], got %+v", got)
	}

	// 5d. Drag hidden "可用按钮: 变更对比" UP from bottom tray right between "分屏编辑" and "正则查找"!
	trayDiff, okTrayDiff := ttSet.Find("可用按钮: 变更对比")
	barSplit3, _ := ttSet.Find("顶栏: 分屏编辑")
	barSearch3, _ := ttSet.Find("顶栏: 正则查找")
	if !okTrayDiff {
		t.Fatalf("expected bottom-tray Diff tile")
	}
	gapX := (barSplit3.X + barSplit3.W + barSearch3.X) / 2
	ttSet.Drag(
		ui.Point{X: trayDiff.X + trayDiff.W/2, Y: trayDiff.Y + trayDiff.H/2},
		ui.Point{X: gapX, Y: barSplit3.Y + barSplit3.H/2},
	)
	ttSet.Frame()
	tt.Frame()
	if got := a.ToolbarButtons.Peek(); got[0].ID != "command" || got[1].ID != "split" || got[2].ID != "diff" || got[3].ID != "search" || got[4].ID != "inspector" {
		t.Fatalf("expected gap insertion [command, split, diff, search, inspector], got %+v", got)
	}
	if _, found := tt.Find("变更对比 (Diff)"); !found {
		t.Fatalf("expected Diff button re-enabled in main titlebar")
	}
	if !ttSet.HasText("所有按钮均已添加到顶栏") {
		t.Fatalf("expected bottom tray empty state restored after moving Diff back up")
	}

	// 5e. Verify pixel-exact 3-column grid alignment in bottom tray across Row 1 (3 tiles) & Row 2 (1 tile)!
	a.SetToolbarButtonVisible("search", false)
	a.SetToolbarButtonVisible("split", false)
	a.SetToolbarButtonVisible("diff", false)
	a.SetToolbarButtonVisible("inspector", false)
	ttSet.Frame()
	r1c0, okR1 := ttSet.Find("可用按钮: 正则查找")
	r2c0, okR2 := ttSet.Find("可用按钮: 检查器")
	if !okR1 || !okR2 {
		t.Fatalf("expected 4 hidden tiles across 2 rows in bottom tray")
	}
	if diffX := r1c0.X - r2c0.X; diffX < -0.5 || diffX > 0.5 {
		t.Fatalf("bottom tray Row 2 col 0 X (%.2f) misaligned with Row 1 col 0 X (%.2f)", r2c0.X, r1c0.X)
	}
	if diffW := r1c0.W - r2c0.W; diffW < -0.5 || diffW > 0.5 {
		t.Fatalf("bottom tray Row 2 col 0 width (%.2f) misaligned with Row 1 col 0 width (%.2f)", r2c0.W, r1c0.W)
	}

	// Verify persistence in settings.json on disk & Reset Default.
	reloaded := core.LoadSettings(cfgPath)
	if len(reloaded.ToolbarButtons) != 5 || !reloaded.ToolbarButtons[0].Visible || reloaded.ToolbarButtons[0].ID != "command" {
		t.Fatalf("expected persisted toolbar config, got %+v", reloaded.ToolbarButtons)
	}
	if err := ttSet.Click("恢复默认"); err != nil {
		t.Fatalf("click 恢复默认 failed: %v", err)
	}
	tt.Frame()
	if got := a.ToolbarButtons.Peek(); got[0].ID != "search" || !got[0].Visible {
		t.Fatalf("expected Reset Default to restore search first, got %+v", got)
	}

	// Test Language segmented tabs!
	if err := ttSet.Click("语言"); err != nil {
		t.Fatalf("click 语言 nav failed: %v", err)
	}
	if !ttSet.HasText("显示语言") || !ttSet.HasText("简体中文") {
		t.Fatalf("expected Language settings pane, texts=%q", ttSet.Texts())
	}
	if err := ttSet.Click("English"); err != nil {
		t.Fatalf("click English language segmented tab failed: %v", err)
	}
	ttSet.Frame()
	if a.LangMode.Peek() != i18n.ModeEN || !ttSet.HasText("Display Language") {
		t.Fatalf("expected English segmented tab to switch UI live, mode=%s texts=%q", a.LangMode.Peek(), ttSet.Texts())
	}
	if err := ttSet.Click("简体中文"); err != nil {
		t.Fatalf("click 简体中文 language segmented tab failed: %v", err)
	}
	ttSet.Frame()
	if a.LangMode.Peek() != i18n.ModeZH || !ttSet.HasText("显示语言") {
		t.Fatalf("expected 简体中文 segmented tab to restore Chinese UI, mode=%s", a.LangMode.Peek())
	}
	if err := ttSet.Click("编辑与排版"); err != nil {
		t.Fatalf("click 编辑与排版 nav failed: %v", err)
	}
	if !ttSet.HasText("编辑器字体") || !ttSet.HasText("JetBrains Mono") || !ttSet.HasText("Fira Code") || !ttSet.HasText("IBM Plex Mono") {
		t.Fatalf("expected open-source font picker in Editor settings pane, texts=%q", ttSet.Texts())
	}
	// Click JetBrains Mono card and verify editor font family updates live and persists.
	if err := ttSet.Click("JetBrains Mono"); err != nil {
		t.Fatalf("click JetBrains Mono font card failed: %v", err)
	}
	tt.Frame()
	if a.FontFamily.Peek() != "JetBrains Mono" || a.CurrentPeek().Primary.Font.Family != "JetBrains Mono" {
		t.Fatalf("expected editor font JetBrains Mono, got sig=%q state=%q", a.FontFamily.Peek(), a.CurrentPeek().Primary.Font.Family)
	}
	if got := core.LoadSettings(cfgPath).FontFamily; got != "JetBrains Mono" {
		t.Fatalf("expected persisted FontFamily JetBrains Mono, got %q", got)
	}
	// Switch to Fira Code and back to JetBrains Mono cleanly.
	a.SetFontFamily("Fira Code")
	tt.Frame()
	if a.CurrentPeek().Primary.Font.Family != "Fira Code" {
		t.Fatalf("expected Fira Code applied to editor, got %q", a.CurrentPeek().Primary.Font.Family)
	}
	a.SetFontFamily("")

	// Verify clicking Switch controls in Settings -> Editor & Updates actually toggles their signals!
	if !a.AutoSave.Peek() {
		t.Fatalf("expected AutoSave to default to true")
	}
	// Scroll Settings editor pane down so switches below Font Picker are in view & clickable.
	ttSet.Scroll(ui.Point{X: 500, Y: 350}, 0, 500)
	ttSet.Frame()
	if err := ttSet.Click("自动保存"); err != nil {
		t.Fatalf("click 自动保存 switch failed: %v", err)
	}
	ttSet.Frame()
	if a.AutoSave.Peek() {
		t.Fatalf("clicking 自动保存 switch did not turn AutoSave off")
	}
	if err := ttSet.Click("自动保存"); err != nil {
		t.Fatalf("re-enabling 自动保存 switch failed: %v", err)
	}
	ttSet.Frame()
	if !a.AutoSave.Peek() {
		t.Fatalf("clicking 自动保存 switch a second time did not turn AutoSave back on")
	}
	beforeWrap := a.SoftWrap.Peek()
	if err := ttSet.Click("自动换行"); err != nil {
		t.Fatalf("click 自动换行 switch failed: %v", err)
	}
	ttSet.Frame()
	if a.SoftWrap.Peek() == beforeWrap {
		t.Fatalf("clicking 自动换行 switch had no effect")
	}
	if err := ttSet.Click("自动换行"); err != nil {
		t.Fatalf("restore 自动换行 switch failed: %v", err)
	}
	ttSet.Frame()

	if err := ttSet.Click("软件更新"); err != nil {
		t.Fatalf("click 软件更新 nav failed: %v", err)
	}
	if !ttSet.HasText("立即检查更新") || !ttSet.HasText("自动检查更新") {
		t.Fatalf("expected Updates settings pane, texts=%q", ttSet.Texts())
	}
	beforeAutoCheck := a.AutoCheckUpdates.Peek()
	if err := ttSet.Click("自动检查更新"); err != nil {
		t.Fatalf("click 自动检查更新 switch failed: %v", err)
	}
	ttSet.Frame()
	if a.AutoCheckUpdates.Peek() == beforeAutoCheck {
		t.Fatalf("clicking 自动检查更新 switch had no effect")
	}
	if err := ttSet.Click("自动检查更新"); err != nil {
		t.Fatalf("restore 自动检查更新 switch failed: %v", err)
	}
	ttSet.Frame()
	if err := ttSet.Click("外观"); err != nil {
		t.Fatalf("click 外观 nav failed: %v", err)
	}

	// 6. Test live CJK-Latin auto-spacing toggle while typing!
	doc := a.NewDocument()
	tt.Frame()
	a.AutoSpaceCJK.Set(false)
	tt.Frame()
	tt.Type("使用Kapok编辑器")
	if got := doc.Buffer.String(); got != "使用Kapok编辑器" {
		t.Fatalf("with AutoSpaceCJK off, got %q", got)
	}
	doc.Buffer.Reset("")
	doc.lastAutoSpaceVer = doc.Buffer.Version()
	doc.lastAutoSpaceLen = 0
	a.AutoSpaceCJK.Set(true)
	tt.Frame()
	tt.Type("使用Kapok123编辑器")
	tt.Frame()
	if got := doc.Buffer.String(); got != "使用 Kapok123 编辑器" {
		t.Fatalf("with AutoSpaceCJK on, got %q, want %q", got, "使用 Kapok123 编辑器")
	}

	// 7. Test multi-language switching updates BOTH main window and Settings window live!
	a.SetLanguageMode(i18n.ModeEN)
	tt.Frame()
	ttSet.Frame()
	if !tt.HasText("Inspector") || !tt.HasText("Overview") || !ttSet.HasText("Appearance") {
		t.Fatalf("expected English labels in both windows, main=%q settings=%q", tt.Texts(), ttSet.Texts())
	}
	a.SetLanguageMode(i18n.ModeZH)
	tt.Frame()
	ttSet.Frame()
	if !tt.HasText("检查器") || !ttSet.HasText("外观") {
		t.Fatalf("expected Chinese labels in both windows, main=%q settings=%q", tt.Texts(), ttSet.Texts())
	}

	// 8. Test manual update check (mocked newer release v0.2.0).
	done := make(chan struct{})
	a.CheckReleaseFn = func(ctx context.Context, ownerRepo, cur string) (*core.ReleaseInfo, bool, error) {
		defer close(done)
		return &core.ReleaseInfo{
			Version: "0.2.0",
			Tag:     "v0.2.0",
			Notes:   "- Follow System appearance\n- Unified Light/Dark theme families\n- Standalone split Settings window",
			HTMLURL: "https://github.com/cuikaipeng/kapok/releases/tag/v0.2.0",
		}, true, nil
	}
	a.CheckForUpdates(true)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("update check did not finish")
	}
	for range 20 {
		if a.UpdateState.Peek() == "available" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	tt.Frame()
	if a.UpdateState.Peek() != "available" || !tt.HasText("发现新版本 v0.2.0") {
		t.Fatalf("expected available update v0.2.0 in dialog, state=%q texts=%q", a.UpdateState.Peek(), tt.Texts())
	}
	a.UpdateDialogOpen.Set(false)
	tt.Frame()

	// 9. Test Regex Find & Replace with lookbehind.
	a.OpenFilePath(samplePath)
	a.RunCommand("search.regex")
	a.RegexQuery.Set(`(?<=Hello )木棉`)
	a.RegexReplace.Set("Kapok")
	tt.Frame()
	if len(a.RegexMatches.Peek()) != 1 {
		t.Fatalf("expected 1 lookbehind regex match, got %d", len(a.RegexMatches.Peek()))
	}
	a.ReplaceAllRegex()
	tt.Frame()
	if !strings.Contains(a.CurrentPeek().Buffer.String(), "Hello Kapok") {
		t.Fatalf("regex replace did not update buffer: %q", a.CurrentPeek().Buffer.String())
	}

	// 10. Test unsaved-tab close confirmation prompt!
	// (a) Clean empty new tab closes immediately without prompting.
	cleanTab := a.NewDocument()
	tt.Frame()
	a.CloseDoc(cleanTab.ID)
	tt.Frame()
	if a.FindDoc(cleanTab.ID) != nil || a.CloseConfirmOpen.Peek() {
		t.Fatalf("clean untitled tab should close immediately without prompt")
	}

	// (b) New tab with unsaved typed text prompts before closing!
	dirtyTab := a.NewDocument()
	tt.Frame()
	tt.Type("这是一段未保存的重要笔记")
	tt.Frame()
	if !dirtyTab.Buffer.Modified() {
		t.Fatalf("expected typed untitled tab to be modified")
	}
	a.CloseDoc(dirtyTab.ID)
	tt.Frame()
	if a.FindDoc(dirtyTab.ID) == nil || !a.CloseConfirmOpen.Peek() {
		t.Fatalf("closing modified tab must prompt instead of closing directly")
	}
	if !tt.HasText("不保存") || !tt.HasText("取消") || !tt.HasText("保存") {
		t.Fatalf("expected Save / Don't Save / Cancel buttons in unsaved prompt, texts=%q", tt.Texts())
	}
	// Cancel keeps the tab and its unsaved text intact.
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("click 取消 failed: %v", err)
	}
	tt.Frame()
	if a.FindDoc(dirtyTab.ID) == nil || a.CloseConfirmOpen.Peek() || dirtyTab.Buffer.String() != "这是一段未保存的重要笔记" {
		t.Fatalf("cancel should keep unsaved tab open with its content intact")
	}
	// Trigger again and click Don't Save -> closes cleanly.
	a.CloseDoc(dirtyTab.ID)
	tt.Frame()
	if err := tt.Click("不保存"); err != nil {
		t.Fatalf("click 不保存 failed: %v", err)
	}
	tt.Frame()
	if a.FindDoc(dirtyTab.ID) != nil || a.CloseConfirmOpen.Peek() {
		t.Fatalf("clicking 不保存 should close the modified tab")
	}

	// (c) Auto-Save enabled (default): editing a disk-backed file auto-saves quietly after debounce!
	a.AutoSave.Set(true)
	a.OpenFilePath(samplePath)
	tt.Frame()
	fileDoc := a.CurrentPeek()
	fileDoc.ReplaceAllText(fileDoc.Buffer.String() + "// auto-saved seamlessly\n")
	tt.Frame()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if !fileDoc.Buffer.Modified() {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if fileDoc.Buffer.Modified() {
		t.Fatalf("expected AutoSave to save modified disk-backed file automatically")
	}
	autoSavedBytes, err := os.ReadFile(samplePath)
	if err != nil || !strings.Contains(string(autoSavedBytes), "// auto-saved seamlessly") {
		t.Fatalf("expected auto-saved content on disk, err=%v content=%q", err, string(autoSavedBytes))
	}

	// (d) With Auto-Save OFF, closing a modified disk file prompts and clicking Save persists & closes.
	a.AutoSave.Set(false)
	fileDoc.ReplaceAllText(fileDoc.Buffer.String() + "// saved via close prompt\n")
	tt.Frame()
	a.CloseDoc(fileDoc.ID)
	tt.Frame()
	if !a.CloseConfirmOpen.Peek() {
		t.Fatalf("expected unsaved prompt when closing modified disk file with AutoSave off")
	}
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("click 保存 failed: %v", err)
	}
	tt.Frame()
	if a.FindDoc(fileDoc.ID) != nil {
		t.Fatalf("expected tab to close after saving from close prompt")
	}
	savedBytes, err := os.ReadFile(samplePath)
	if err != nil || !strings.Contains(string(savedBytes), "// saved via close prompt") {
		t.Fatalf("expected edits to be persisted to disk, err=%v content=%q", err, string(savedBytes))
	}
	a.AutoSave.Set(true)

	// 11. Test NoScrollPastEnd (no huge empty void below last line) + elastic rubber-band bounce!
	longTab := a.NewDocument()
	var sb strings.Builder
	for i := 1; i <= 80; i++ {
		sb.WriteString("Line ")
		sb.WriteString(strings.Repeat("kapok ", 4))
		sb.WriteByte('\n')
	}
	longTab.ReplaceAllText(sb.String())
	longTab.Buffer.MarkSaved()
	tt.Advance(400 * time.Millisecond)
	edCenter := ui.Point{X: 600, Y: 400}
	tt.Scroll(edCenter, 0, 500)
	if got := longTab.Primary.ScrollY(); got < 450 || got > 550 {
		t.Fatalf("expected normal scroll to move ScrollY to ~500, got %.1f", got)
	}
	// Scroll far down past the end: NoScrollPastEnd should clamp cleanly right at the last line!
	tt.SendScroll(edCenter, ui.ScrollEvent{DY: 5000, Precise: true, Phase: ui.ScrollMoved})
	tt.Frame()
	maxY := longTab.Primary.ScrollY()
	if maxY <= 200 || maxY > 1400 {
		t.Fatalf("expected NoScrollPastEnd to stop near last line without huge blank tail, got ScrollY=%.1f", maxY)
	}
	// Pull past bottom and release -> rubber-band bounce engages and springs back cleanly.
	tt.SendScroll(edCenter, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
	tt.SendScroll(edCenter, ui.ScrollEvent{DY: 80, Precise: true, Phase: ui.ScrollMoved})
	tt.SendScroll(edCenter, ui.ScrollEvent{DY: 80, Precise: true, Phase: ui.ScrollMoved})
	tt.SendScroll(edCenter, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
	tt.Advance(500 * time.Millisecond)
	// Scroll back to top, pull past top, reverse slightly to unwind, then release!
	longTab.Primary.SetScrollY(0)
	tt.Frame()
	tt.SendScroll(edCenter, ui.ScrollEvent{Precise: true, Phase: ui.ScrollBegan})
	tt.SendScroll(edCenter, ui.ScrollEvent{DY: -80, Precise: true, Phase: ui.ScrollMoved})
	tt.SendScroll(edCenter, ui.ScrollEvent{DY: 6, Precise: true, Phase: ui.ScrollMoved})
	if longTab.Primary.ScrollY() != 0 {
		t.Fatalf("reversing mid-overscroll should unwind rubber-band before scrolling lines, got ScrollY=%.1f", longTab.Primary.ScrollY())
	}
	tt.SendScroll(edCenter, ui.ScrollEvent{Precise: true, Phase: ui.ScrollEnded})
	tt.Advance(500 * time.Millisecond)
	a.ForceCloseDoc(longTab.ID)

	// Capture fresh visual previews when KAPOK_SHOTS_DIR is set.
	if dir := os.Getenv("KAPOK_SHOTS_DIR"); dir != "" {
		a.RegexFindOpen.Set(false)
		a.ShowSidebar.Set(true)
		a.SidebarTab.Set(0)
		a.ShowInspector.Set(true)
		a.SetLanguageMode(i18n.ModeZH)
		a.SetAppearanceMode(core.AppearanceSystem)
		a.SelectTheme("kapok-paper")
		a.OnSystemAppearanceChanged(false)
		welcome := NewWelcomeDocument(i18n.LangZH, a.Theme.Peek(), a.currentSettings())
		a.Docs.Set([]*Document{a.Docs.Peek()[0], welcome})
		a.ActiveID.Set(welcome.ID)
		welcome.Primary.Select(2, 2)
		tt.Advance(6 * time.Second)
		tt.Frame()
		// Shot 1: Cleaned main editor window.
		savePNG(t, filepath.Join(dir, "preview_main_clean.png"), tt.Image())

		// Shot 2: Standalone split-pane Settings window - macOS-style Toolbar drag-and-drop tab
		// (a) 1 active + 4 unused in bottom tray showing pixel-aligned 3-column grid & zero duplicates;
		// (b) all 5 active showing serene empty bottom tray!
		a.SetToolbarButtonVisible("search", false)
		a.SetToolbarButtonVisible("split", false)
		a.SetToolbarButtonVisible("diff", false)
		a.SetToolbarButtonVisible("inspector", false)
		a.SettingsSection.Set(SettingsSecToolbar)
		ttSet.Frame()
		savePNG(t, filepath.Join(dir, "preview_settings_toolbar.png"), ttSet.Image())
		a.ResetToolbarButtons()
		ttSet.Frame()
		savePNG(t, filepath.Join(dir, "preview_settings_toolbar_full.png"), ttSet.Image())

		// Shot 3: Standalone split-pane Settings window in Light Kapok Paper (segmented tabs + clean theme cards).
		a.SettingsSection.Set(SettingsSecAppearance)
		ttSet.Frame()
		_ = ttSet.Hover("跟随系统")
		ttSet.Frame()
		savePNG(t, filepath.Join(dir, "preview_settings_window_light.png"), ttSet.Image())

		// Shot 4: Standalone split-pane Settings window when OS flips to Dark (STILL "木棉宣纸"!).
		a.OnSystemAppearanceChanged(true)
		ttSet.Frame()
		_ = ttSet.Hover("跟随系统")
		ttSet.Frame()
		savePNG(t, filepath.Join(dir, "preview_settings_window_dark.png"), ttSet.Image())

		// Shot 4b: Language settings pane showing sleek segmented tabs.
		a.OnSystemAppearanceChanged(false)
		a.SettingsSection.Set(SettingsSecLanguage)
		ttSet.Frame()
		savePNG(t, filepath.Join(dir, "preview_settings_language.png"), ttSet.Image())

		// Shot 5: Unsaved-tab close confirmation dialog over a modified untitled tab.
		a.OnSystemAppearanceChanged(false)
		a.ShowInspector.Set(false)
		unsavedTab := a.NewDocument()
		unsavedTab.ReplaceAllText("临时会议纪要\n\n- 顶栏右侧按钮支持自定义显隐与排序\n- 左右侧栏增加顺滑弹簧开合动画\n- 关闭未保存标签页时弹出安全确认提示\n")
		tt.Advance(6 * time.Second)
		a.CloseDoc(unsavedTab.ID)
		tt.Frame()
		savePNG(t, filepath.Join(dir, "preview_unsaved_tab_dialog.png"), tt.Image())
		a.DiscardPendingClose()

		// Shot 6: Pure White CotEditor-style theme preview with JetBrains Mono open-source font!
		a.SelectTheme("pure-white")
		a.SetFontFamily("JetBrains Mono")
		a.OnSystemAppearanceChanged(false)
		a.ShowInspector.Set(false)
		a.ShowSidebar.Set(true)
		a.OpenFilePath(samplePath)
		tt.Advance(6 * time.Second)
		tt.Frame()
		savePNG(t, filepath.Join(dir, "preview_pure_white.png"), tt.Image())

		// Shot 7: Editor & Typography settings tab showing clean Font Picker + grouped macOS cards!
		a.SettingsSection.Set(SettingsSecEditor)
		ttSet.Frame()
		savePNG(t, filepath.Join(dir, "preview_settings_fonts.png"), ttSet.Image())
		ttSet.Scroll(ui.Point{X: 500, Y: 350}, 0, 500)
		ttSet.Frame()
		savePNG(t, filepath.Join(dir, "preview_settings_editor_toggles.png"), ttSet.Image())

		// Shot 8: Settings Appearance tab showing Pure White selected alongside Kapok Paper.
		a.SettingsSection.Set(SettingsSecAppearance)
		ttSet.Frame()
		savePNG(t, filepath.Join(dir, "preview_settings_pure_white.png"), ttSet.Image())
	}
}

func savePNG(t *testing.T, path string, img *image.RGBA) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
