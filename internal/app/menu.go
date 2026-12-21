package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"github.com/cuikaipeng/kapok/internal/core"
	"github.com/cuikaipeng/kapok/internal/theme"
)

// BuildMenu constructs the localized cross-platform native application menu bar.
func (a *App) BuildMenu() *mygo.Menu {
	tr := a.TPeek()
	isZH := a.IsZHPeek()

	run := func(id string) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) {
			if a.Window != nil {
				a.Window.Update(func() { a.RunCommand(id) })
			} else {
				a.RunCommand(id)
			}
		}
	}
	edCmd := func(cmd editor.Command) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) {
			do := func() {
				if d := a.CurrentPeek(); d != nil {
					d.Primary.Run(cmd)
				}
			}
			if a.Window != nil {
				a.Window.Update(do)
			} else {
				do()
			}
		}
	}

	mode := a.AppearanceMode.Peek()
	themeItems := []*mygo.MenuItem{
		{Label: tr.MenuFollowSystem, Type: mygo.MenuItemCheckbox, Checked: mode == core.AppearanceSystem, Click: run("appearance.system")},
		{Label: tr.MenuAlwaysLight, Type: mygo.MenuItemCheckbox, Checked: mode == core.AppearanceLight, Click: run("appearance.light")},
		{Label: tr.MenuAlwaysDark, Type: mygo.MenuItemCheckbox, Checked: mode == core.AppearanceDark, Click: run("appearance.dark")},
		mygo.Separator(),
	}
	curTheme := a.ThemeID.Peek()
	for _, f := range theme.Families() {
		id := f.ID
		themeItems = append(themeItems, &mygo.MenuItem{
			Label:    f.DisplayName(isZH),
			Subtitle: f.DisplaySubtitle(isZH),
			Type:     mygo.MenuItemCheckbox,
			Checked:  curTheme == id,
			Click:    run("theme." + id),
		})
	}

	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{
			Label: tr.MenuFile,
			Submenu: []*mygo.MenuItem{
				{Label: tr.NewDocument, Accelerator: "CmdOrCtrl+N", Click: run("file.new")},
				{Label: tr.MenuOpenFile, Accelerator: "CmdOrCtrl+O", Click: run("file.open")},
				{Label: tr.MenuOpenFolder, Accelerator: "CmdOrCtrl+Shift+O", Click: run("file.openFolder")},
				mygo.Separator(),
				{Label: tr.MenuSave, Accelerator: "CmdOrCtrl+S", Click: run("file.save")},
				{Label: tr.MenuSaveAs, Accelerator: "CmdOrCtrl+Shift+S", Click: run("file.saveAs")},
				{Label: tr.MenuAutoSave, Type: mygo.MenuItemCheckbox, Checked: a.AutoSave.Peek(), Click: run("file.autoSave")},
				mygo.Separator(),
				{Label: tr.MenuCloseTab, Accelerator: "CmdOrCtrl+W", Click: run("file.close")},
				mygo.Separator(),
				{Label: tr.MenuPreferences, Accelerator: "CmdOrCtrl+,", Click: run("view.settings")},
				{Label: tr.MenuCheckUpdates, Click: run("app.checkUpdates")},
			},
		},
		{Role: mygo.RoleEditMenu},
		{
			Label: tr.MenuText,
			Submenu: []*mygo.MenuItem{
				{Label: tr.MenuQuickFind, Accelerator: "CmdOrCtrl+F", Click: run("search.find")},
				{Label: tr.MenuRegexFind, Accelerator: "CmdOrCtrl+Shift+F", Click: run("search.regex")},
				{Label: tr.MenuGoToLine, Accelerator: "CmdOrCtrl+G", Click: run("search.goto")},
				mygo.Separator(),
				{Label: tr.MenuToggleComment, Accelerator: "CmdOrCtrl+/", Click: edCmd(editor.ToggleComment)},
				{Label: tr.MenuMoveLinesUp, Click: edCmd(editor.MoveLinesUp)},
				{Label: tr.MenuMoveLinesDown, Click: edCmd(editor.MoveLinesDown)},
				{Label: tr.MenuDuplicateLine, Click: edCmd(editor.DuplicateLinesDown)},
				mygo.Separator(),
				{Label: tr.MenuSpaceCJK, Click: run("text.spaceCJK")},
				{Label: tr.MenuAutoSpaceCJK, Type: mygo.MenuItemCheckbox, Checked: a.AutoSpaceCJK.Peek(), Click: run("text.autoSpaceCJK")},
				mygo.Separator(),
				{Label: tr.MenuSortLines, Click: run("text.sort")},
				{Label: tr.MenuUniqueLines, Click: run("text.unique")},
				{Label: tr.MenuReverseLines, Click: run("text.reverse")},
				{Label: tr.MenuTrimTrailing, Click: run("text.trim")},
				mygo.Separator(),
				{Label: tr.MenuPrettyJSON, Click: run("text.jsonPretty")},
				{Label: tr.MenuMinifyJSON, Click: run("text.jsonMinify")},
				mygo.Separator(),
				{Label: tr.MenuNormalizeNFC, Click: run("text.nfc")},
				{Label: tr.MenuNormalizeNFD, Click: run("text.nfd")},
			},
		},
		{
			Label: tr.MenuView,
			Submenu: []*mygo.MenuItem{
				{Label: tr.MenuCommandPalette, Accelerator: "CmdOrCtrl+Shift+P", Click: func(*mygo.MenuItem, *mygo.Window) {
					if a.Window != nil {
						a.Window.Update(func() { a.Palette.Open.Set(true) })
					}
				}},
				mygo.Separator(),
				{Label: tr.MenuToggleSidebar, Accelerator: "CmdOrCtrl+\\", Click: run("view.sidebar")},
				{Label: tr.MenuToggleInspect, Accelerator: "CmdOrCtrl+I", Click: run("view.inspector")},
				{Label: tr.MenuToggleStatus, Click: run("view.statusbar")},
				mygo.Separator(),
				{Label: tr.MenuSplitEditor, Click: run("view.split")},
				{Label: tr.MenuDiffView, Click: run("view.diff")},
				mygo.Separator(),
				{Label: tr.MenuSoftWrap, Click: run("view.wrap")},
				{Label: tr.MenuInvisibles, Click: run("view.invisibles")},
				{Label: tr.MenuLineNumbers, Click: run("view.linenumbers")},
				mygo.Separator(),
				{Label: tr.MenuZoomIn, Accelerator: "CmdOrCtrl+=", Click: func(*mygo.MenuItem, *mygo.Window) {
					if a.Window != nil {
						a.Window.Update(func() { a.ZoomDelta(1) })
					}
				}},
				{Label: tr.MenuZoomOut, Accelerator: "CmdOrCtrl+-", Click: func(*mygo.MenuItem, *mygo.Window) {
					if a.Window != nil {
						a.Window.Update(func() { a.ZoomDelta(-1) })
					}
				}},
				{Label: tr.MenuZoomReset, Accelerator: "CmdOrCtrl+0", Click: func(*mygo.MenuItem, *mygo.Window) {
					if a.Window != nil {
						a.Window.Update(func() { a.ZoomReset() })
					}
				}},
			},
		},
		{
			Label:   tr.MenuTheme,
			Submenu: themeItems,
		},
		{Role: mygo.RoleWindowMenu},
	})
}
