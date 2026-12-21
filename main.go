package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/kapok/assets"
	"github.com/cuikaipeng/kapok/internal/app"
	"github.com/cuikaipeng/kapok/internal/core"
	"github.com/cuikaipeng/kapok/internal/i18n"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	mygo.App.SetVersion(app.AppVersion)
	mygo.App.SetLanguages("en", "zh-Hans")

	kapok := app.New("")

	// Register MyGo's official Sparkle-style native updater plugin for signed release builds.
	mygo.Use(updater.New(updater.Options{
		Icon:                   assets.IconPNG,
		DisableAutomaticChecks: !kapok.AutoCheckUpdates.Peek(),
	}))
	kapok.UpdaterPluginActive = true

	// Forward CLI arguments from a second launch directly into the running window.
	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		var paths []string
		for _, arg := range args[1:] {
			if arg == "" || arg[0] == '-' {
				continue
			}
			if !filepath.IsAbs(arg) && workingDir != "" {
				arg = filepath.Join(workingDir, arg)
			}
			paths = append(paths, arg)
		}
		if kapok.Window != nil {
			kapok.Window.Update(func() {
				if len(paths) > 0 {
					kapok.OpenPaths(paths)
				}
				kapok.Window.Focus()
			})
		}
	})

	// Handle OS file-open events (Finder / Explorer / Desktop file association).
	mygo.App.OnOpenFile(func(path string) {
		if kapok.Window != nil {
			kapok.Window.Update(func() {
				kapok.OpenPaths([]string{path})
				kapok.Window.Focus()
			})
		} else {
			kapok.OpenPaths([]string{path})
		}
	})

	mygo.App.WhenReady(func() {
		// 1. Sync locale preference (defaults to OS language).
		if mode := kapok.LangMode.Peek(); mode != i18n.ModeSystem {
			mygo.App.SetLocale(mode)
		} else {
			mygo.App.SetLocale("")
		}
		kapok.OnSystemLocaleChanged(mygo.App.Locale())
		mygo.App.OnLocaleChanged(func(loc string) {
			if kapok.Window != nil {
				kapok.Window.Update(func() { kapok.OnSystemLocaleChanged(loc) })
			} else {
				kapok.OnSystemLocaleChanged(loc)
			}
		})

		// 2. Sync OS appearance mode (defaults to Follow System).
		switch kapok.AppearanceMode.Peek() {
		case core.AppearanceLight:
			mygo.Theme.SetSource(mygo.ThemeLight)
		case core.AppearanceDark:
			mygo.Theme.SetSource(mygo.ThemeDark)
		default:
			mygo.Theme.SetSource(mygo.ThemeSystem)
		}
		kapok.OnSystemAppearanceChanged(mygo.Theme.IsDark())
		kapok.ApplyResolvedTheme()
		mygo.Theme.OnUpdated(func() {
			dark := mygo.Theme.IsDark()
			if kapok.Window != nil {
				kapok.Window.Update(func() { kapok.OnSystemAppearanceChanged(dark) })
			} else {
				kapok.OnSystemAppearanceChanged(dark)
			}
		})

		// 3. Native menus & runtime Dock/taskbar icon.
		mygo.App.SetMenu(kapok.BuildMenu())
		_ = mygo.App.Dock.SetIcon(assets.IconPNG)

		preset := kapok.Theme.Peek()
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "Kapok",
			Width:           1180,
			Height:          760,
			MinWidth:        720,
			MinHeight:       460,
			StateKey:        "kapok-main",
			TitleBarStyle:   mygo.TitleBarHiddenInset,
			TitleBarHeight:  42,
			BackgroundColor: preset.ChromeBg,
			Content:         ui.View(kapok.View),
		})
		_ = win.SetIcon(assets.IconPNG)
		kapok.Window = win

		// 4. Sync updater settings and kick off quiet background auto-check.
		kapok.SyncUpdaterPreferences()
		kapok.StartAutoUpdateCheck()

		// 5. Flush auto-save on disk-backed files, then prompt if any remaining tab has unsaved edits.
		win.OnClose(func(e *mygo.CloseEvent) {
			if kapok.AutoSave.Peek() {
				kapok.AutoSaveAllDirty()
			}
			if !kapok.HasUnsavedDocs() {
				return
			}
			e.PreventDefault()
			tr := kapok.TPeek()
			go func() {
				res, err := mygo.Dialog.Message(mygo.MessageOptions{
					Parent:             win,
					Type:               mygo.MessageWarning,
					Title:              tr.UnsavedTitle,
					Message:            tr.UnsavedMessage,
					Detail:             tr.UnsavedDetail,
					Buttons:            []string{tr.CancelBtn, tr.DiscardQuitBtn},
					DefaultButton:      0,
					CancelButton:       0,
					DestructiveButtons: []int{1},
				})
				if err == nil && res.Button == 1 {
					win.Update(func() {
						for _, d := range kapok.Docs.Peek() {
							d.Buffer.MarkSaved()
						}
						win.Close()
					})
				}
			}()
		})

		// Close standalone Settings window if the main editor window closes.
		win.OnClosed(func() {
			if kapok.SettingsWindow != nil {
				kapok.SettingsWindow.Close()
			}
		})

		// 6. Open any files or folders passed on the command line.
		if len(os.Args) > 1 {
			var cliPaths []string
			for _, arg := range os.Args[1:] {
				if arg != "" && arg[0] != '-' {
					cliPaths = append(cliPaths, arg)
				}
			}
			if len(cliPaths) > 0 {
				win.Update(func() { kapok.OpenPaths(cliPaths) })
			}
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
