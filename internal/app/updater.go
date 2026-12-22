package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"github.com/cuikaipeng/kapok/internal/core"
)

const (
	// AppVersion is Kapok's semantic version (aligned with mygo.json).
	AppVersion = "0.1.2"
	// GitHubRepo is the upstream repository checked for new releases.
	GitHubRepo = "cuikaipeng/kapok"
)

// ReleaseCheckFunc checks for a newer release; overridable in tests.
type ReleaseCheckFunc func(ctx context.Context, ownerRepo, currentVersion string) (*core.ReleaseInfo, bool, error)

// SyncUpdaterPreferences pushes AutoCheckUpdates & AutoDownloadUpdates into MyGo's
// native updater plugin when running with the plugin active.
func (a *App) SyncUpdaterPreferences() {
	if !a.UpdaterPluginActive {
		return
	}
	updater.SetAutomaticChecks(a.AutoCheckUpdates.Peek())
	updater.SetAutomaticDownloads(a.AutoDownloadUpdates.Peek())
}

// StartAutoUpdateCheck kicks off a quiet background update check shortly after launch
// when AutoCheckUpdates is enabled. In signed release builds, plugins/updater manages
// background scheduling automatically; in local/dev builds, we check GitHub Releases quietly.
func (a *App) StartAutoUpdateCheck() {
	if !a.AutoCheckUpdates.Peek() {
		return
	}
	if mygo.Updater.Enabled() {
		// plugins/updater already runs its scheduled automatic check.
		return
	}
	go func() {
		time.Sleep(4 * time.Second)
		if !a.AutoCheckUpdates.Peek() {
			return
		}
		a.runReleaseCheck(false)
	}()
}

// CheckForUpdates triggers a manual (or programmatic) update check.
// In signed release builds (`mygo build` with updates key), it opens MyGo's native
// Sparkle-style update window; in dev/local builds, it checks GitHub Releases and
// presents Kapok's localized update dialog.
func (a *App) CheckForUpdates(manual bool) {
	if manual && a.UpdaterPluginActive && mygo.Updater.Enabled() {
		updater.CheckForUpdates()
		return
	}
	if manual {
		a.UpdateDialogOpen.Set(true)
	}
	go a.runReleaseCheck(manual)
}

// CheckForUpdatesInline triggers a manual update check whose progress and results
// display inline inside the standalone Settings window without opening a separate modal.
func (a *App) CheckForUpdatesInline() {
	if a.UpdaterPluginActive && mygo.Updater.Enabled() {
		updater.CheckForUpdates()
		return
	}
	go a.runReleaseCheck(true)
}

func (a *App) runReleaseCheck(manual bool) {
	apply := func(fn func()) {
		if a.Window != nil {
			a.Window.Update(fn)
		} else if a.postUI != nil {
			a.postUI(fn)
		} else {
			fn()
		}
	}

	apply(func() {
		a.UpdateState.Set("checking")
		a.UpdateError.Set("")
	})

	checkFn := a.CheckReleaseFn
	if checkFn == nil {
		checkFn = func(ctx context.Context, repo, cur string) (*core.ReleaseInfo, bool, error) {
			return core.CheckGitHubRelease(ctx, repo, cur, nil)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	ver := AppVersion
	if v := mygo.App.Version(); v != "" && v != "0.0.0" {
		ver = v
	}

	info, newer, err := checkFn(ctx, GitHubRepo, ver)
	checkedAt := time.Now().Format("15:04:05")

	apply(func() {
		a.UpdateLastChecked.Set(checkedAt)
		tr := a.TPeek()

		if err != nil {
			if errors.Is(err, core.ErrNoReleasesPublished) {
				a.UpdateState.Set("norelease")
				a.UpdateVersion.Set(ver)
				a.UpdateNotes.Set("")
				a.UpdateURL.Set("https://github.com/" + GitHubRepo + "/releases")
				if manual {
					a.toast(tr.UpdateStatusNoRel)
				}
				return
			}
			a.UpdateState.Set("error")
			a.UpdateError.Set(err.Error())
			if manual {
				a.toast(fmt.Sprintf(tr.ToastUpdateErrFmt, err.Error()))
			}
			return
		}

		if newer && info != nil {
			a.UpdateState.Set("available")
			a.UpdateVersion.Set(info.Version)
			a.UpdateNotes.Set(info.Notes)
			a.UpdateURL.Set(info.HTMLURL)
			a.toast(fmt.Sprintf(tr.ToastUpdateAvailFmt, info.Version))
			return
		}

		a.UpdateState.Set("latest")
		a.UpdateVersion.Set(ver)
		a.UpdateNotes.Set("")
		if info != nil && info.HTMLURL != "" {
			a.UpdateURL.Set(info.HTMLURL)
		} else {
			a.UpdateURL.Set("https://github.com/" + GitHubRepo + "/releases")
		}
		if manual {
			a.toast(fmt.Sprintf(tr.ToastUpToDateFmt, ver))
		}
	})
}
