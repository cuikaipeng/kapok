package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"github.com/cuikaipeng/kapok/assets"
	"github.com/cuikaipeng/kapok/internal/app"
	"github.com/cuikaipeng/kapok/internal/core"
	"github.com/cuikaipeng/kapok/internal/i18n"
)

func main() {
	// Favor a lean desktop memory footprint over server-style 2x heap growth.
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(50)
	}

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

	// Flush auto-save and persist open session synchronously on app quit and OS session end
	// (macOS reboot/logout/shutdown, Windows WM_ENDSESSION, Linux SIGTERM).
	var sessionEnding bool
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if e.SessionEnding {
			sessionEnding = true
		}
		if kapok.AutoSave.Peek() {
			kapok.AutoSaveAllDirty()
		}
		kapok.PersistSession()
	})
	mygo.App.OnQuitCanceled(func() {
		sessionEnding = false
	})
	mygo.App.OnQuit(func() {
		kapok.PersistSession()
	})

	// When Kapok sits inactive in the background, gently return idle Go heap pages to the OS:
	// - After 5s: lightweight FreeOSMemory() to release already-free spans immediately.
	// - After 60s of continuous background idle: run a single runtime.GC() + FreeOSMemory()
	//   (only if new allocations occurred since the last idle reclaim) so multi-day sessions
	//   stay lean with zero background polling overhead.
	// OnDidResignActive covers macOS; main window OnBlur/OnFocus covers Windows & Linux too.
	var (
		bgTrimMu        sync.Mutex
		bgTrimTimer     *time.Timer
		bgDeepTimer     *time.Timer
		lastDeepGCAlloc uint64
	)
	scheduleBgTrim := func() {
		bgTrimMu.Lock()
		if bgTrimTimer != nil {
			bgTrimTimer.Stop()
		}
		if bgDeepTimer != nil {
			bgDeepTimer.Stop()
		}
		bgTrimTimer = time.AfterFunc(5*time.Second, func() {
			debug.FreeOSMemory()
		})
		bgDeepTimer = time.AfterFunc(60*time.Second, func() {
			var ms runtime.MemStats
			runtime.ReadMemStats(&ms)
			bgTrimMu.Lock()
			changed := ms.TotalAlloc != lastDeepGCAlloc
			bgTrimMu.Unlock()
			if !changed {
				return
			}
			runtime.GC()
			debug.FreeOSMemory()
			runtime.ReadMemStats(&ms)
			bgTrimMu.Lock()
			lastDeepGCAlloc = ms.TotalAlloc
			bgTrimMu.Unlock()
		})
		bgTrimMu.Unlock()
	}
	cancelBgTrim := func() {
		bgTrimMu.Lock()
		if bgTrimTimer != nil {
			bgTrimTimer.Stop()
			bgTrimTimer = nil
		}
		if bgDeepTimer != nil {
			bgDeepTimer.Stop()
			bgDeepTimer = nil
		}
		bgTrimMu.Unlock()
	}
	mygo.App.OnDidResignActive(scheduleBgTrim)
	mygo.App.OnDidBecomeActive(cancelBgTrim)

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
		kapok.LoadGitBases()
		win.OnBlur(scheduleBgTrim)
		win.OnFocus(cancelBgTrim)

		// 4. Sync updater settings and kick off quiet background auto-check.
		kapok.SyncUpdaterPreferences()
		kapok.StartAutoUpdateCheck()

		// 5. Flush auto-save & session state on close; prompt for unsaved edits unless OS is ending the session.
		win.OnClose(func(e *mygo.CloseEvent) {
			if kapok.AutoSave.Peek() {
				kapok.AutoSaveAllDirty()
			}
			kapok.PersistSession()
			if sessionEnding || !kapok.HasUnsavedDocs() {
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
							d.MarkSaved()
						}
						kapok.PersistSession()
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
