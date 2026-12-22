package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/cuikaipeng/kapok/internal/core"
)

// View renders the entire Kapok native UI window.
func (a *App) View() {
	c := ui.Current()
	a.notify = func(msg string) { c.Toast(msg) }
	a.openURL = func(url string) { c.OpenURL(url) }
	a.postUI = c.Post

	a.registerShortcuts()

	// Sync native window title & edited dot when active document or dirty state changes.
	ui.Effect(func() {
		doc := a.Current()
		if doc == nil {
			return
		}
		title := doc.Title.Get()
		edited := doc.Modified.Get()
		if a.Window != nil {
			winTitle := title + " — Kapok"
			if edited {
				winTitle = "• " + winTitle
			}
			a.Window.SetTitle(winTitle)
			a.Window.SetDocumentEdited(edited)
		}
	})

	// Live CJK-Latin auto-spacing hook: observes edits on the active document when enabled.
	ui.Effect(func() {
		on := a.AutoSpaceCJK.Get()
		doc := a.Current()
		if doc == nil {
			return
		}
		doc.Primary.Version()
		doc.Primary.Composing()
		ui.Untrack(func() struct{} {
			if on {
				doc.MaybeAutoSpaceLive()
			} else {
				// Keep cursor tracking synced when toggle is turned off so toggling it
				// back on does not retroactively mutate older lines until next keystroke.
				doc.lastAutoSpaceVer = doc.Buffer.Version()
				doc.lastAutoSpaceLen = doc.Buffer.Len()
			}
			return struct{}{}
		})
	})

	// Debounced Auto-Save hook: quietly saves disk-backed documents shortly after edits settle,
	// and flushes the previous tab immediately when switching tabs.
	var prevAutoSaveDoc *Document
	ui.Effect(func() {
		on := a.AutoSave.Get()
		doc := a.Current()
		if doc != nil {
			doc.Primary.Version()
			doc.Primary.Composing()
		}
		ui.Untrack(func() struct{} {
			if prevAutoSaveDoc != nil && prevAutoSaveDoc != doc && on {
				a.AutoSaveDoc(prevAutoSaveDoc)
			}
			prevAutoSaveDoc = doc
			if on && doc != nil && doc.Path.Peek() != "" && doc.Buffer.Modified() && !doc.Primary.Composing() {
				a.ScheduleAutoSave(doc)
			}
			return struct{}{}
		})
	})

	// Persist session state (unsaved drafts, caret, scroll offset, language/encoding)
	// with a gentle debounce so restarts, crashes, and macOS reboots never lose context.
	ui.Effect(func() {
		doc := a.Current()
		if doc == nil {
			return
		}
		doc.Primary.Version()
		doc.Primary.Cursor()
		doc.Primary.ScrollY()
		doc.LangName.Get()
		doc.Encoding.Get()
		ui.Untrack(func() struct{} {
			if !a.sessionActive && doc.IsWelcome && !doc.Buffer.Modified() {
				return struct{}{}
			}
			if doc.Buffer.Modified() || !doc.IsWelcome {
				a.sessionActive = true
			}
			a.SchedulePersistSession()
			return struct{}{}
		})
	})

	// Keep regex matches synchronized when the advanced regex bar is open.
	ui.Effect(func() {
		if !a.RegexFindOpen.Get() {
			return
		}
		a.RegexQuery.Get()
		a.RegexUseRegex.Get()
		a.RegexCase.Get()
		a.RegexWord.Get()
		if doc := a.Current(); doc != nil {
			doc.Primary.Version()
		}
		ui.Untrack(func() struct{} {
			a.RunRegexSearch()
			return struct{}{}
		})
	})

	// Root themed container: switches all native chrome & popovers instantaneously.
	root := ui.Themed(a.UITheme).
		Style(s.Width(s.Fill), s.Height(s.Fill)).
		OnFileDrop(func(files []string) { a.OpenPaths(files) })

	root.Children(func() {
		a.buildTitlebar(c)
		a.buildWorkspace()
		ui.Show(a.ShowStatusBar, func() {
			a.buildStatusBar()
		})
		a.buildCommandPalette()
		a.buildUpdateDialog()
		a.buildUnsavedCloseDialog()
	})
}

func (a *App) registerShortcuts() {
	ui.Shortcut(ui.Cmd, ui.KeyN, func() { a.NewDocument() })
	ui.Shortcut(ui.Cmd, ui.KeyO, func() { a.OpenFileDialog() })
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyO, func() { a.OpenFolderDialog() })
	ui.Shortcut(ui.Cmd, ui.KeyS, func() { a.SaveActive() })
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyS, func() { a.SaveActiveAs() })
	ui.Shortcut(ui.Cmd, ui.KeyW, func() { a.CloseActive() })
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyP, func() { a.Palette.Open.Set(true) })
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyF, func() { a.RunCommand("search.regex") })
	ui.Shortcut(ui.Cmd, ui.KeyBackslash, func() { a.RunCommand("view.sidebar") })
	ui.Shortcut(ui.Cmd, ui.KeyI, func() { a.RunCommand("view.inspector") })
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.OpenSettings() })
	ui.Shortcut(ui.Cmd, ui.KeyEqual, func() { a.ZoomDelta(1) })
	ui.Shortcut(ui.Cmd, ui.KeyMinus, func() { a.ZoomDelta(-1) })
	ui.Shortcut(ui.Cmd, ui.Key0, func() { a.ZoomReset() })
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyBracketLeft, func() { a.SwitchTabDelta(-1) })
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyBracketRight, func() { a.SwitchTabDelta(1) })
}

// buildTitlebar draws the unified, airy drag titlebar with floating document tabs and quiet controls.
func (a *App) buildTitlebar(c *ui.Context) {
	bar := c.TitleBar()

	header := ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
		b := bar.Get()
		p := a.Theme.Get()
		leftPad := max(b.Left+8, 12)
		rightPad := max(b.Right+10, 12)
		h := max(b.Height, 42)
		return s.Of(
			s.Width(s.Fill),
			s.Height(h),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Gap(6),
			s.Padding(0, rightPad, 0, leftPad),
			s.Background(p.TitlebarBg),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(p.Hairline),
		)
	}))

	header.Children(func() {
		iconBtnDyn(icSidebar, func() string { return a.T().ToggleSidebar }, a.ShowSidebar.Get, func() { a.RunCommand("view.sidebar") })

		// Breathable document tab strip.
		ui.Row().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Height(s.Fill),
			s.Align(s.Center),
			s.Gap(4),
			s.Padding(0, 4),
		).Children(func() {
			ui.For(a.Docs, func(d *Document) string { return d.ID }, func(d *Document) {
				a.tabPill(d)
			})
			iconBtnDyn(icPlus, func() string { return a.T().NewDocument }, nil, func() { a.NewDocument() })
			ui.Box().DragWindow().Style(s.Grow(1), s.Height(s.Fill))
		})

		// Right-side customizable toolbar cluster (Settings button is always pinned at the end).
		ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
			ui.Dynamic(func() {
				items := a.ToolbarButtons.Get()
				ui.Untrack(func() struct{} {
					for _, item := range items {
						if !item.Visible {
							continue
						}
						a.renderToolbarButton(item.ID)
					}
					return struct{}{}
				})
			})
			iconBtnDyn(icSettings, func() string { return a.T().SettingsTip }, nil, func() { a.OpenSettings() })
		})
	})
}

func (a *App) tabPill(d *Document) {
	isActive := func() bool { return a.ActiveID.Get() == d.ID }
	pill := ui.Row().
		Label(d.Title.Get).
		Role(ui.RoleTab).
		Focusable().
		OnClick(func() { a.ActivateDoc(d.ID) }).
		Style(s.Dynamic(func() s.Attr {
			p := a.Theme.Get()
			st := s.Of(
				s.Align(s.Center),
				s.Gap(6),
				s.Height(28),
				s.MaxWidth(188),
				s.Padding(0, 8, 0, 11),
				s.Radius(7),
				s.Cursor(s.CursorPointer),
				s.NoShrink(true),
			)
			if isActive() {
				return s.Of(st,
					s.Background(p.UI.Background),
					s.BorderWidth(1),
					s.BorderColor(p.Hairline),
					s.TextColor(s.Palette.Text),
				)
			}
			return s.Of(st,
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			)
		}))

	pill.Children(func() {
		ui.Show(d.Modified.Get, func() {
			ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(s.Palette.Accent), s.NoShrink(true))
		})
		ui.Text(d.Title.Get).Style(s.Dynamic(func() s.Attr {
			w := s.Weight(400)
			if isActive() {
				w = s.Medium
			}
			return s.Of(s.FontSize(12), s.FontWeight(w), s.SingleLine(true))
		}))
		ui.Box().
			Label(func() string { return a.T().CloseTabPrefix + d.Title.Get() }).
			Role(ui.RoleButton).
			OnClick(func() { a.CloseDoc(d.ID) }).
			Style(
				s.Width(16), s.Height(16), s.Radius(4),
				s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
			).
			Children(func() {
				ui.Icon(getIcon(icClose)).Style(s.Width(10), s.Height(10))
			})
	})
}

func iconBtnDyn(k iconKey, tip func() string, active func() bool, onClick func()) ui.Element {
	el := ui.Box().
		Label(tip).
		Tooltip(tip).
		Role(ui.RoleButton).
		Focusable().
		OnClick(onClick).
		Style(s.Dynamic(func() s.Attr {
			st := s.Of(
				s.Width(28), s.Height(28), s.Radius(7),
				s.Align(s.Center), s.Justify(s.Center),
				s.NoShrink(true),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Pressed(s.Background(s.Palette.SurfacePressed)),
			)
			if active != nil && active() {
				return s.Of(st,
					s.Background(s.Palette.Accent.Alpha(0.14)),
					s.TextColor(s.Palette.Accent),
					s.Hover(s.Background(s.Palette.Accent.Alpha(0.22))),
					s.Pressed(s.Background(s.Palette.Accent.Alpha(0.28))),
				)
			}
			return s.Of(st, s.TextColor(s.Palette.TextMuted))
		}))
	el.Children(func() {
		ui.Icon(getIcon(k)).Style(s.Width(15), s.Height(15))
	})
	return el
}

func (a *App) renderToolbarButton(id string) {
	switch id {
	case "search":
		iconBtnDyn(icSearch, func() string { return a.T().RegexFindTip }, a.RegexFindOpen.Get, func() { a.RunCommand("search.regex") })
	case "split":
		iconBtnDyn(icSplit, func() string { return a.T().SplitEditorTip }, func() bool { return a.ViewMode.Get() == 1 }, func() { a.RunCommand("view.split") })
	case "diff":
		iconBtnDyn(icDiff, func() string { return a.T().DiffViewTip }, func() bool { return a.ViewMode.Get() == 2 }, func() { a.RunCommand("view.diff") })
	case "inspector":
		iconBtnDyn(icInspector, func() string { return a.T().InspectorTip }, a.ShowInspector.Get, func() { a.RunCommand("view.inspector") })
	case "command":
		iconBtnDyn(icCommand, func() string { return a.T().CommandPalTip }, nil, func() { a.Palette.Open.Set(true) })
	}
}

// sidebarSpring drives critically-damped smooth slide animations for Left Sidebar & Right Inspector.
var sidebarSpring = ui.Animation{
	Spring: ui.SpringOptions{
		Duration: 240 * time.Millisecond,
		Bounce:   0,
	},
}

// buildWorkspace builds the smoothly animated Left Sidebar + Editor Canvas + Right Inspector,
// preserving drag-to-resize handles and double-click width reset on both sidebars.
func (a *App) buildWorkspace() {
	ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		a.animatedSidePane(a.ShowSidebar, a.SidebarWidth, 170, 360, 228, false, func(visible func() bool) {
			a.buildSidebar(visible)
		})
		ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			a.buildEditorStage()
		})
		a.animatedSidePane(a.ShowInspector, a.InspectorWidth, 220, 380, 272, true, func(visible func() bool) {
			a.buildInspector(visible)
		})
	})
}

func (a *App) animatedSidePane(
	open *ui.Signal[bool],
	width *ui.Signal[float32],
	minW, maxW, resetW float32,
	rightSide bool,
	content func(visible func() bool),
) {
	progress := ui.AnimateTo(func() float32 {
		if open.Get() {
			return 1
		}
		return 0
	}, sidebarSpring)
	visible := ui.NewMemo(func() bool { return open.Get() || progress.Get() > 0.002 })

	hovered := ui.NewSignal(false)
	dragging := ui.NewSignal(false)
	var dragStartW, dragStartX float32

	divider := func() {
		div := ui.Box().Style(s.Dynamic(func() s.Attr {
			t := max(float32(0), min(float32(1), progress.Get()))
			col := a.Theme.Get().Hairline
			if hovered.Get() || dragging.Get() {
				col = s.Palette.Accent
			}
			return s.Of(
				s.Width(1),
				s.Height(s.Fill),
				s.NoShrink(true),
				s.Background(col),
				s.Opacity(t),
			)
		}))
		div.Children(func() {
			// Invisible 7px drag grip straddling the 1px divider for effortless resizing.
			ui.Box().
				Style(
					s.Position(s.Absolute),
					s.Left(0),
					s.Width(7),
					s.Top(0),
					s.Bottom(0),
					s.X(-3),
					s.Cursor(s.CursorResizeEW),
				).
				OnHover(func(in bool) { hovered.Set(in) }).
				OnPointer(func(ev ui.PointerEvent) {
					if ev.Button != 0 && (ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove) {
						return
					}
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Clicks == 2 {
							width.Set(resetW)
							a.PersistSettings()
							return
						}
						dragStartW = width.Peek()
						dragStartX = ev.Window.X
						dragging.Set(true)
					case ui.PointerMove:
						if !dragging.Peek() {
							return
						}
						delta := ev.Window.X - dragStartX
						if rightSide {
							delta = -delta
						}
						next := max(minW, min(maxW, dragStartW+delta))
						width.Set(next)
					case ui.PointerRelease, ui.PointerCancel:
						if dragging.Peek() {
							dragging.Set(false)
							a.PersistSettings()
						}
					}
				})
		})
	}

	slideBox := func() {
		justify := s.End
		if rightSide {
			justify = s.Start
		}
		// Outer clipping box smoothly animates width 0 <-> targetW while inner content
		// keeps its fixed targetW so sidebar text & cards glide cleanly without squishing.
		ui.Row().Style(s.Dynamic(func() s.Attr {
			t := max(float32(0), min(float32(1), progress.Get()))
			w := width.Get() * t
			return s.Of(
				s.Width(w),
				s.Height(s.Fill),
				s.NoShrink(true),
				s.Overflow(s.Clip),
				s.Justify(justify),
			)
		})).Children(func() {
			ui.Box().Style(s.Dynamic(func() s.Attr {
				t := max(float32(0), min(float32(1), progress.Get()))
				return s.Of(
					s.Width(width.Get()),
					s.Height(s.Fill),
					s.NoShrink(true),
					s.Opacity(0.25+0.75*t),
				)
			})).Children(func() { content(visible.Get) })
		})
	}

	ui.Row().
		Hidden(func() bool { return !visible.Get() }).
		Style(s.Height(s.Fill), s.NoShrink(true)).
		Children(func() {
			if rightSide {
				divider()
				slideBox()
			} else {
				slideBox()
				divider()
			}
		})
}

// buildSidebar draws the quiet Files + Outline sidebar.
func (a *App) buildSidebar(visible func() bool) {
	ui.Column().Style(s.Dynamic(func() s.Attr {
		p := a.Theme.Get()
		return s.Of(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(p.SidebarBg),
			s.Padding(10, 8, 8, 8),
			s.Gap(10),
		)
	})).Children(func() {
		// Compact 2-mode segmented switch that updates cleanly on language change.
		ui.Dynamic(func() {
			tr := a.T()
			ui.Untrack(func() struct{} {
				ui.Segmented(a.SidebarTab, tr.FilesTab, tr.OutlineTab).FillEqually().Label(tr.SidebarViewLbl)
				return struct{}{}
			})
		})

		ui.Dynamic(func() {
			tab := a.SidebarTab.Get()
			ui.Untrack(func() struct{} {
				if tab == 0 {
					a.sidebarFilesPane()
				} else {
					a.sidebarOutlinePane(visible)
				}
				return struct{}{}
			})
		})
	})
}

func (a *App) sidebarFilesPane() {
	ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Padding(2, 2)).Children(func() {
			// Open documents list.
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(2, 6)).Children(func() {
					ui.Text(func() string { return a.T().OpenDocsHeader }).
						Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.Grow(1))
					ui.Box().
						Label(func() string { return a.T().NewDocument }).
						Tooltip(func() string { return a.T().NewDocument }).
						Role(ui.RoleButton).
						OnClick(func() { a.NewDocument() }).
						Style(s.Width(20), s.Height(20), s.Radius(5), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover))).
						Children(func() { ui.Icon(getIcon(icPlus)).Style(s.Width(12), s.Height(12)) })
				})
				ui.For(a.Docs, func(d *Document) string { return d.ID }, func(d *Document) {
					active := func() bool { return a.ActiveID.Get() == d.ID }
					ui.Row().
						Label(d.Title.Get).
						Role(ui.RoleButton).
						Focusable().
						OnClick(func() { a.ActivateDoc(d.ID) }).
						Style(s.Dynamic(func() s.Attr {
							st := s.Of(
								s.Width(s.Fill),
								s.Align(s.Center),
								s.Gap(7),
								s.Padding(5, 8),
								s.Radius(6),
								s.Cursor(s.CursorPointer),
							)
							if active() {
								return s.Of(st,
									s.Background(s.Palette.Accent.Alpha(0.13)),
									s.TextColor(s.Palette.Accent),
									s.Hover(s.Background(s.Palette.Accent.Alpha(0.20))),
								)
							}
							return s.Of(st, s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)))
						})).Children(func() {
						ui.Icon(getIcon(icFile)).Style(s.Width(13), s.Height(13), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
						ui.Text(d.Title.Get).Style(s.FontSize(12.5), s.Grow(1), s.SingleLine(true))
						ui.Show(d.Modified.Get, func() {
							ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(s.Palette.Accent), s.NoShrink(true))
						})
					})
				})
			})

			// Folder section.
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(2, 6)).Children(func() {
					ui.Text(func() string {
						if r := a.FolderRoot.Get(); r != nil {
							return r.Name
						}
						return a.T().WorkspaceHeader
					}).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.SingleLine(true))
					ui.Box().
						Label(func() string { return a.T().MenuOpenFolder }).
						Tooltip(func() string { return a.T().MenuOpenFolder }).
						Role(ui.RoleButton).
						OnClick(func() { a.OpenFolderDialog() }).
						Style(s.Width(20), s.Height(20), s.Radius(5), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover))).
						Children(func() { ui.Icon(getIcon(icFolder)).Style(s.Width(12), s.Height(12)) })
				})

				ui.Dynamic(func() {
					root := a.FolderRoot.Get()
					ui.Untrack(func() struct{} {
						if root == nil {
							ui.Column().Style(s.Width(s.Fill), s.Padding(12, 8), s.Gap(8), s.Radius(8), s.Background(s.Palette.Surface)).Children(func() {
								ui.Text(func() string { return a.T().DropFolderHint }).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
								ui.Row().Style(s.Gap(6)).Children(func() {
									ui.Button(func() string { return a.T().OpenFileBtn }).Style(s.FontSize(11.5), s.Padding(4, 10)).OnClick(func() { a.OpenFileDialog() })
									ui.Button(func() string { return a.T().OpenFolderBtn }).Style(s.FontSize(11.5), s.Padding(4, 10)).OnClick(func() { a.OpenFolderDialog() })
								})
							})
							return struct{}{}
						}
						a.renderFileNodes(root.Children, 0)
						return struct{}{}
					})
				})
			})
		})
	})
}

func (a *App) renderFileNodes(nodes []*core.FileNode, depth int) {
	for _, n := range nodes {
		node := n
		padLeft := float32(8 + depth*12)
		if node.IsDir {
			open := ui.NewSignal(depth == 0)
			ui.Row().
				Role(ui.RoleButton).
				OnClick(func() { open.Set(!open.Peek()) }).
				Style(
					s.Width(s.Fill), s.Align(s.Center), s.Gap(6),
					s.Padding(4, 8, 4, padLeft), s.Radius(6),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Children(func() {
				ui.Text(func() string {
					if open.Get() {
						return "▾"
					}
					return "▸"
				}).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.Width(10))
				ui.Icon(getIcon(icFolder)).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
				ui.Text(node.Name).Style(s.FontSize(12.5), s.SingleLine(true), s.Grow(1))
			})
			ui.Show(open, func() {
				a.renderFileNodes(node.Children, depth+1)
			})
		} else {
			ui.Row().
				Role(ui.RoleButton).
				OnClick(func() { a.OpenFilePath(node.Path) }).
				Style(
					s.Width(s.Fill), s.Align(s.Center), s.Gap(6),
					s.Padding(4, 8, 4, padLeft+12), s.Radius(6),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Children(func() {
				ui.Icon(getIcon(icFile)).Style(s.Width(12.5), s.Height(12.5), s.TextColor(s.Palette.TextMuted))
				ui.Text(node.Name).Style(s.FontSize(12.5), s.SingleLine(true), s.Grow(1))
			})
		}
	}
}

func (a *App) sidebarOutlinePane(visible func() bool) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Dynamic(func() {
			if !visible() {
				return
			}
			doc := a.Current()
			if doc == nil {
				return
			}
			doc.Primary.Version()
			lang := doc.LangName.Get()
			items := core.ExtractOutline(lang, doc.Buffer.String())
			ui.Untrack(func() struct{} {
				if len(items) == 0 {
					ui.Column().Style(s.Width(s.Fill), s.Padding(16, 10), s.Gap(4)).Children(func() {
						ui.Text(func() string { return a.T().NoOutlineTitle }).Style(s.FontSize(12.5), s.FontWeight(s.Medium))
						ui.Text(func() string { return a.T().NoOutlineDesc }).
							Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
					})
					return struct{}{}
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for _, it := range items {
						item := it
						padLeft := float32(8 + min(item.Level, 4)*12)
						ui.Row().
							Role(ui.RoleButton).
							OnClick(func() {
								doc.Primary.GoTo(editor.Pos{Line: item.Line})
							}).
							Style(
								s.Width(s.Fill),
								s.Align(s.Center),
								s.Gap(6),
								s.Padding(5, 8, 5, padLeft),
								s.Radius(6),
								s.Cursor(s.CursorPointer),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
							).Children(func() {
							ui.Text(outlineBadge(item.Kind)).Style(
								s.FontSize(10), s.FontWeight(s.Semibold),
								s.TextColor(s.Palette.Accent), s.Width(18),
							)
							ui.Text(item.Title).Style(s.FontSize(12.5), s.Grow(1), s.SingleLine(true))
							ui.Text(fmt.Sprintf("%d", item.Line+1)).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
						})
					}
				})
				return struct{}{}
			})
		})
	})
}

func outlineBadge(kind string) string {
	switch kind {
	case "heading":
		return "#"
	case "func":
		return "fn"
	case "type":
		return "T"
	case "class":
		return "C"
	case "section":
		return "§"
	default:
		return "·"
	}
}

// buildEditorStage renders the optional Regex Find/Replace bar + active editor canvas.
func (a *App) buildEditorStage() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Show(a.RegexFindOpen, func() {
			a.buildRegexFindBar()
		})

		ui.Dynamic(func() {
			doc := a.Current()
			mode := a.ViewMode.Get()
			ui.Untrack(func() struct{} {
				if doc == nil {
					return struct{}{}
				}
				if y := doc.pendingScrollY; y > 0 && mode != 2 {
					doc.pendingScrollY = 0
					targetDoc := doc
					if a.postUI != nil {
						a.postUI(func() {
							targetDoc.Primary.SetScrollY(y)
						})
					}
				}
				switch mode {
				case 1:
					sec := doc.EnsureSecondary(a.Theme.Peek(), a.currentSettings())
					sp := ui.SplitPercent(a.SplitPercent,
						func() { a.elasticEditorView(doc.Primary, true) },
						func() { a.elasticEditorView(sec, false) },
					).Reset(50)
					sp.Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
				case 2:
					a.buildDiffView(doc)
				default:
					a.elasticEditorView(doc.Primary, true)
				}
				return struct{}{}
			})
		})
	})
}

// Editor elastic overscroll physics and wrapper live in elastic.go (elasticEditorView).

func (a *App) buildDiffView(doc *Document) {
	diff := doc.EnsureDiff(a.Theme.Peek(), a.currentSettings())
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Align(s.Center), s.Gap(10),
			s.Padding(6, 12),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(func() string { return a.T().DiffTitle }).Style(s.FontSize(12), s.FontWeight(s.Semibold))
			ui.Dynamic(func() {
				tr := a.T()
				ui.Untrack(func() struct{} {
					ui.Segmented(a.DiffLayout, tr.DiffSplit, tr.DiffUnified).Label(tr.DiffLayoutLbl)
					return struct{}{}
				})
			})
			ui.Text(func() string {
				add, del := diff.Stats()
				return fmt.Sprintf("+%d  −%d", add, del)
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.Box().Style(s.Grow(1))
			ui.Button(func() string { return a.T().BackToEdit }).Style(s.FontSize(11.5), s.Padding(3, 10)).OnClick(func() { a.ViewMode.Set(0) })
		})

		ui.Show(func() bool { return len(diff.Hunks()) == 0 && !diff.Comparing() }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
				ui.Text(func() string { return a.T().NoChangesTitle }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
				ui.Text(func() string { return a.T().NoChangesDesc }).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			ui.Dynamic(func() {
				layout := editor.DiffLayout(a.DiffLayout.Get())
				ui.Untrack(func() struct{} {
					diff.Layout = layout
					editor.DiffView(diff).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
					return struct{}{}
				})
			})
		})
	})
}

func (a *App) buildRegexFindBar() {
	togglePill := func(label string, tip func() string, sig *ui.Signal[bool]) {
		ui.Box().
			Label(tip).Tooltip(tip).Role(ui.RoleButton).Focusable().
			OnClick(func() { sig.Set(!sig.Peek()) }).
			Style(s.Dynamic(func() s.Attr {
				st := s.Of(s.Padding(3, 7), s.Radius(5), s.Cursor(s.CursorPointer), s.NoShrink(true))
				if sig.Get() {
					return s.Of(st,
						s.Background(s.Palette.Accent),
						s.TextColor(s.Palette.AccentText),
						s.Hover(s.Background(s.Palette.AccentHover)),
						s.Pressed(s.Background(s.Palette.AccentPressed)),
					)
				}
				return s.Of(st,
					s.Background(s.Palette.SurfaceHover),
					s.TextColor(s.Palette.TextMuted),
					s.Hover(s.Background(s.Palette.SurfacePressed)),
				)
			})).Children(func() {
			ui.Text(label).Style(s.FontSize(11.5), s.FontWeight(s.Semibold))
		})
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(8, 12),
		s.Gap(6),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.TextInput(a.RegexQuery).Placeholder(func() string { return a.T().RegexPlaceholder }).
				OnSubmit(func() { a.StepRegexMatch(1) }).
				Style(s.Grow(1), s.MinWidth(180))
			togglePill(".*", func() string { return a.T().RegexModeTip }, a.RegexUseRegex)
			togglePill("Aa", func() string { return a.T().CaseSensitiveTip }, a.RegexCase)
			togglePill("\\b", func() string { return a.T().WholeWordTip }, a.RegexWord)
			ui.Text(func() string {
				tr := a.T()
				if errMsg := a.RegexError.Get(); errMsg != "" {
					return tr.RegexSyntaxErr
				}
				ms := a.RegexMatches.Get()
				if a.RegexQuery.Get() == "" {
					return ""
				}
				if len(ms) == 0 {
					return tr.NoMatches
				}
				return fmt.Sprintf("%d / %d", a.RegexIndex.Get()+1, len(ms))
			}).Style(s.Dynamic(func() s.Attr {
				col := s.Palette.TextMuted
				if a.RegexError.Get() != "" {
					col = s.Palette.Danger
				}
				return s.Of(s.FontSize(11.5), s.TextColor(col), s.MinWidth(56), s.TextAlign(s.End))
			}))
			ui.Button(func() string { return a.T().PrevMatch }).Style(s.FontSize(11.5), s.Padding(4, 9)).OnClick(func() { a.StepRegexMatch(-1) })
			ui.Button(func() string { return a.T().NextMatch }).Style(s.FontSize(11.5), s.Padding(4, 9)).OnClick(func() { a.StepRegexMatch(1) })
			iconBtnDyn(icClose, func() string { return a.T().CloseFindBar }, nil, func() { a.RegexFindOpen.Set(false) })
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.TextInput(a.RegexReplace).Placeholder(func() string { return a.T().ReplacePlaceholder }).
				OnSubmit(func() { a.ReplaceAllRegex() }).
				Style(s.Grow(1), s.MinWidth(180))
			ui.PrimaryButton(func() string { return a.T().ReplaceAll }).Style(s.FontSize(11.5), s.Padding(4, 12)).OnClick(func() { a.ReplaceAllRegex() })
		})
	})
}

// buildInspector renders the quiet right-side Document Stats, Unicode Character Inspector,
// Encoding & Incompatible Characters checker, and quick Typography controls.
func (a *App) buildInspector(visible func() bool) {
	ui.Column().Style(s.Dynamic(func() s.Attr {
		p := a.Theme.Get()
		return s.Of(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(p.SidebarBg),
			s.Padding(12, 10),
			s.Gap(10),
		)
	})).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T().InspectorTitle }).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.Grow(1))
			iconBtnDyn(icClose, func() string { return a.T().CloseInspectorTip }, nil, func() { a.RunCommand("view.inspector") })
		})

		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				a.inspectorStatsCard(visible)
				a.inspectorUnicodeCard(visible)
				a.inspectorEncodingCard(visible)
				a.inspectorQuickTypographyCard()
			})
		})
	})
}

func inspectorCardDyn(title func() string, body func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(11),
		s.Gap(8),
		s.Radius(10),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Text(title).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
		body()
	})
}

func (a *App) inspectorStatsCard(visible func() bool) {
	inspectorCardDyn(func() string { return a.T().OverviewCard }, func() {
		ui.Dynamic(func() {
			if !visible() {
				return
			}
			tr := a.T()
			doc := a.Current()
			if doc == nil {
				return
			}
			doc.Primary.Version()
			doc.Primary.Selections()
			st := doc.Stats()
			sel := doc.Primary.SelectedText()
			path := doc.Path.Get()
			ui.Untrack(func() struct{} {
				if path != "" {
					ui.Text(filepath.Dir(path)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				}
				statCell := func(label, val string) {
					ui.Column().Style(s.Grow(1), s.Padding(7, 8), s.Radius(7), s.Background(s.Palette.Surface), s.Gap(2)).Children(func() {
						ui.Text(val).Style(s.FontSize(14), s.FontWeight(s.Semibold))
						ui.Text(label).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
					})
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					statCell(tr.StatLines, fmt.Sprintf("%d", st.Lines))
					statCell(tr.StatWords, fmt.Sprintf("%d", st.Words))
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					statCell(tr.StatChars, fmt.Sprintf("%d", st.Chars))
					statCell(tr.StatBytes, formatBytes(st.Bytes))
				})
				if sel != "" {
					selStats := core.ComputeStats(sel)
					ui.Text(fmt.Sprintf(tr.SelectedFmt, selStats.Chars, selStats.Words, selStats.Lines)).
						Style(s.FontSize(11), s.TextColor(s.Palette.Accent))
				}
				return struct{}{}
			})
		})
	})
}

func inspectBufferAtOffset(b *editor.Buffer, off int) (core.CharInfo, bool) {
	n := b.Len()
	if n == 0 {
		return core.CharInfo{}, false
	}
	if off < 0 {
		off = 0
	}
	if off >= n {
		start := max(0, n-4)
		return core.InspectAtOffset(b.Slice(start, n), n-start)
	}
	end := min(n, off+4)
	return core.InspectAtOffset(b.Slice(off, end), 0)
}

func (a *App) inspectorUnicodeCard(visible func() bool) {
	inspectorCardDyn(func() string { return a.T().UnicodeCard }, func() {
		ui.Dynamic(func() {
			if !visible() {
				return
			}
			tr := a.T()
			doc := a.Current()
			if doc == nil {
				return
			}
			doc.Primary.Version()
			off := doc.Primary.Cursor()
			info, ok := inspectBufferAtOffset(doc.Buffer, off)
			ui.Untrack(func() struct{} {
				if !ok {
					ui.Text(tr.UnicodeEmptyHint).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
					return struct{}{}
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Box().Style(
						s.Width(44), s.Height(44), s.Radius(9),
						s.Background(s.Palette.Surface),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border),
						s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					).Children(func() {
						glyph := info.Display
						if len([]rune(glyph)) > 2 {
							glyph = strings.Split(glyph, " ")[0]
						}
						ui.Text(glyph).Style(s.FontSize(20), s.FontWeight(s.Medium))
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(info.Code).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
						ui.Text(info.Name).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
					})
				})
				kvRow(tr.UnicodeCategory, info.Category)
				kvRow("UTF-8", info.UTF8Hex)
				kvRow("UTF-16", info.UTF16Hex)
				return struct{}{}
			})
		})
	})
}

func (a *App) inspectorEncodingCard(visible func() bool) {
	inspectorCardDyn(func() string { return a.T().EncodingCard }, func() {
		ui.Dynamic(func() {
			if !visible() {
				return
			}
			tr := a.T()
			doc := a.Current()
			if doc == nil {
				return
			}
			doc.Primary.Version()
			enc := doc.Encoding.Get()
			info := core.LookupEncoding(enc)
			var issues []core.IncompatibleChar
			if !core.IsUnicodeEncoding(enc) {
				issues = core.FindIncompatibleChars(doc.Buffer.String(), enc, 30)
			}
			ui.Untrack(func() struct{} {
				kvRow(tr.CurrentEncoding, info.Name)
				kvRow(tr.LineEndingLabel, doc.LineEnding.Get())

				if len(issues) == 0 {
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Padding(4, 0)).Children(func() {
						ui.Icon(getIcon(icCheck)).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.Success))
						ui.Text(tr.EncodingCompatOK).Style(s.FontSize(11.5), s.TextColor(s.Palette.Success))
					})
				} else {
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Padding(4, 0)).Children(func() {
						ui.Icon(getIcon(icWarning)).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.Warning))
						ui.Text(fmt.Sprintf(tr.EncodingIncompat, len(issues))).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Warning))
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
						for _, iss := range issues[:min(len(issues), 8)] {
							it := iss
							ui.Row().
								Role(ui.RoleButton).
								OnClick(func() {
									doc.Primary.Select(it.Offset, it.Offset+len(string(it.Rune)))
									doc.Primary.Refresh()
								}).
								Style(
									s.Width(s.Fill), s.Align(s.Center), s.Gap(6),
									s.Padding(4, 7), s.Radius(5),
									s.Background(s.Palette.Warning.Alpha(0.1)),
									s.Cursor(s.CursorPointer),
									s.Hover(s.Background(s.Palette.Warning.Alpha(0.18))),
								).Children(func() {
								ui.Text(string(it.Rune)).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.Width(20))
								ui.Text(it.Code).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Grow(1))
								ui.Text(fmt.Sprintf("L%d:%d", it.Line, it.Col)).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
							})
						}
					})
					ui.Button(tr.ConvertToUTF8Btn).Style(s.FontSize(11.5), s.Width(s.Fill), s.Padding(5, 8)).
						OnClick(func() { a.ConvertActiveEncoding(core.EncUTF8) })
				}
				return struct{}{}
			})
		})
	})
}

func (a *App) inspectorQuickTypographyCard() {
	inspectorCardDyn(func() string { return a.T().QuickTypoCard }, func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return a.T().FontSizeLabel }).Style(s.FontSize(12), s.Grow(1))
			ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
				ui.Button("−").Style(s.Padding(2, 8), s.FontSize(12)).OnClick(func() { a.ZoomDelta(-1) })
				ui.Text(func() string { return fmt.Sprintf("%.0f", a.FontSize.Get()) }).Style(s.Width(26), s.TextAlign(s.Center), s.FontSize(12))
				ui.Button("+").Style(s.Padding(2, 8), s.FontSize(12)).OnClick(func() { a.ZoomDelta(1) })
			})
		})
		miniSwitch := func(label func() string, sig *ui.Signal[bool], onChange func()) {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(label).Style(s.FontSize(12), s.Grow(1))
				ui.Switch(sig, "").Label(label).OnChange(func() {
					if onChange != nil {
						onChange()
					}
				})
			})
		}
		miniSwitch(func() string { return a.T().AutoSaveLabel }, a.AutoSave, a.OnAutoSaveChanged)
		miniSwitch(func() string { return a.T().AutoSpaceCJKLabel }, a.AutoSpaceCJK, a.PersistSettings)
		miniSwitch(func() string { return a.T().AutoWrapLabel }, a.SoftWrap, a.SyncAllEditors)
		miniSwitch(func() string { return a.T().LineNumbersLabel }, a.ShowLineNumbers, a.SyncAllEditors)
		miniSwitch(func() string { return a.T().InvisiblesLabel }, a.ShowInvisibles, a.SyncAllEditors)
		miniSwitch(func() string { return a.T().IndentGuidesLabel }, a.ShowIndentGuides, a.SyncAllEditors)
	})
}

func kvRow(k, v string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(k).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(56))
		ui.Text(v).Style(s.FontSize(11.5), s.SingleLine(true), s.Grow(1))
	})
}

// buildStatusBar draws the whisper-quiet 28px bottom bar with clickable pickers.
func (a *App) buildStatusBar() {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		p := a.Theme.Get()
		return s.Of(
			s.Width(s.Fill),
			s.Height(28),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Gap(10),
			s.Padding(0, 12),
			s.Background(p.StatusBarBg),
			s.BorderWidth(1, 0, 0, 0),
			s.BorderColor(p.Hairline),
		)
	})).Children(func() {
		ui.Text(func() string {
			tr := a.T()
			doc := a.Current()
			if doc == nil {
				return ""
			}
			pos := doc.Primary.CursorPos()
			out := fmt.Sprintf(tr.CursorPosFmt, pos.Line+1, pos.Col+1)
			if sels := doc.Primary.Selections(); len(sels) > 1 {
				out += fmt.Sprintf(tr.MultiCursorFmt, len(sels))
			} else if selText := doc.Primary.SelectedText(); selText != "" {
				out += fmt.Sprintf(tr.SelectedCharsFmt, len([]rune(selText)))
			}
			return out
		}).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))

		ui.Text(func() string {
			tr := a.T()
			doc := a.Current()
			if doc == nil {
				return ""
			}
			doc.Primary.Version()
			st := doc.Stats()
			return fmt.Sprintf(tr.DocStatsFmt, st.Lines, st.Words, st.Chars)
		}).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))

		ui.Box().Style(s.Grow(1))

		statusPillDyn(func() string {
			if d := a.Current(); d != nil {
				return d.LangName.Get()
			}
			return a.T().PlainText
		}, func() string { return a.T().LangPickerTip }).PopoverMenuButton(func(m *ui.Menu) {
			cur := ""
			if d := a.CurrentPeek(); d != nil {
				cur = d.LangName.Peek()
			}
			m.Item("Plain Text").Checked(cur == "Plain Text").OnClick(func() {
				if d := a.CurrentPeek(); d != nil {
					d.SetLanguage("Plain Text")
				}
			})
			m.Separator()
			for _, l := range editor.Languages() {
				langName := l.Name
				m.Item(langName).Checked(cur == langName).OnClick(func() {
					if d := a.CurrentPeek(); d != nil {
						d.SetLanguage(langName)
					}
				})
			}
		})

		statusPillDyn(func() string {
			if d := a.Current(); d != nil {
				return core.LookupEncoding(d.Encoding.Get()).Name
			}
			return "UTF-8"
		}, func() string { return a.T().EncPickerTip }).PopoverMenuButton(func(m *ui.Menu) {
			tr := a.TPeek()
			cur := core.EncUTF8
			if d := a.CurrentPeek(); d != nil {
				cur = d.Encoding.Peek()
			}
			m.Submenu(tr.ConvertEncMenu, func(sub *ui.Menu) {
				for _, enc := range core.Encodings() {
					e := enc
					sub.Item(e.Name).Checked(cur == e.ID).OnClick(func() { a.ConvertActiveEncoding(e.ID) })
				}
			})
			m.Submenu(tr.ReopenEncMenu, func(sub *ui.Menu) {
				for _, enc := range core.Encodings() {
					e := enc
					sub.Item(e.Name).Checked(cur == e.ID).OnClick(func() { a.ReopenActiveEncoding(e.ID) })
				}
			})
		})

		statusPillDyn(func() string {
			if d := a.Current(); d != nil {
				return d.LineEnding.Get()
			}
			return "LF"
		}, func() string { return a.T().EolPickerTip }).PopoverMenuButton(func(m *ui.Menu) {
			tr := a.TPeek()
			cur := "LF"
			if d := a.CurrentPeek(); d != nil {
				cur = d.LineEnding.Peek()
			}
			m.Item("LF (Unix / macOS)").Checked(cur == "LF").OnClick(func() {
				if d := a.CurrentPeek(); d != nil {
					d.SetLineEnding("\n")
					a.toast(fmt.Sprintf(tr.ToastEOLSet, "LF"))
				}
			})
			m.Item("CRLF (Windows)").Checked(cur == "CRLF").OnClick(func() {
				if d := a.CurrentPeek(); d != nil {
					d.SetLineEnding("\r\n")
					a.toast(fmt.Sprintf(tr.ToastEOLSet, "CRLF"))
				}
			})
			m.Item("CR (Classic)").Checked(cur == "CR").OnClick(func() {
				if d := a.CurrentPeek(); d != nil {
					d.SetLineEnding("\r")
					a.toast(fmt.Sprintf(tr.ToastEOLSet, "CR"))
				}
			})
		})

		statusPillDyn(func() string {
			tr := a.T()
			wrap := tr.WrapOff
			if a.SoftWrap.Get() {
				wrap = tr.WrapOn
			}
			return fmt.Sprintf(tr.IndentWrapFmt, a.TabSize.Get(), wrap)
		}, func() string { return a.T().WrapPickerTip }).OnClick(func() { a.RunCommand("view.wrap") })
	})
}

func statusPillDyn(text, tip func() string) ui.Element {
	el := ui.Row().
		Label(tip).
		Tooltip(tip).
		Role(ui.RoleButton).
		Style(
			s.Align(s.Center),
			s.Padding(2, 7),
			s.Radius(5),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		)
	el.Children(func() {
		ui.Text(text).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	})
	return el
}

func formatBytes(n int) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
