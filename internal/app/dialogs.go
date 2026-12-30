package app

import (
	"fmt"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
	"github.com/egoist/mygo/ui/editor"

	"github.com/cuikaipeng/kapok/assets"
	"github.com/cuikaipeng/kapok/internal/core"
	"github.com/cuikaipeng/kapok/internal/i18n"
	"github.com/cuikaipeng/kapok/internal/theme"
)

type toolbarDrag struct {
	id      string
	fromBar bool
}

var (
	sysMonoOnce  sync.Once
	sysMonoFonts []string
)

func installedSystemMonoFonts() []string {
	sysMonoOnce.Do(func() {
		for _, f := range ui.FontFamilies() {
			if f.Monospaced && !f.Registered && f.Name != "" {
				sysMonoFonts = append(sysMonoFonts, f.Name)
			}
		}
	})
	return sysMonoFonts
}

var brandIcon *ui.Bitmap

func getBrandIcon() *ui.Bitmap {
	if brandIcon == nil {
		if bm, err := ui.DecodeBitmapScaled(assets.IconPNG, 128); err == nil {
			brandIcon = bm
		}
	}
	return brandIcon
}

// pillChoiceBtn renders a selectable chip button with explicit Hover and Pressed
// overrides so selected accent pills never lose their background color when hovered.
func pillChoiceBtn(label func() string, active func() bool, grow bool, onClick func()) ui.Element {
	return ui.Button(label).Style(s.Dynamic(func() s.Attr {
		st := s.Of(
			s.Padding(5, 11),
			s.FontSize(12),
			s.Radius(7),
			s.Cursor(s.CursorPointer),
			s.BorderWidth(1),
		)
		if grow {
			st = s.Of(st, s.Grow(1), s.MinWidth(0))
		}
		if active() {
			return s.Of(st,
				s.Background(s.Palette.Accent),
				s.TextColor(s.Palette.AccentText),
				s.BorderColor(s.Palette.Accent),
				s.FontWeight(s.Medium),
				s.Hover(
					s.Background(s.Palette.AccentHover),
					s.BorderColor(s.Palette.AccentHover),
					s.TextColor(s.Palette.AccentText),
				),
				s.Pressed(
					s.Background(s.Palette.AccentPressed),
					s.BorderColor(s.Palette.AccentPressed),
					s.TextColor(s.Palette.AccentText),
				),
			)
		}
		return s.Of(st,
			s.Background(s.Palette.Background),
			s.TextColor(s.Palette.Text),
			s.BorderColor(s.Palette.Border),
			s.Hover(
				s.Background(s.Palette.SurfaceHover),
				s.BorderColor(s.Palette.BorderStrong),
				s.TextColor(s.Palette.Text),
			),
			s.Pressed(
				s.Background(s.Palette.SurfacePressed),
				s.BorderColor(s.Palette.BorderStrong),
				s.TextColor(s.Palette.Text),
			),
		)
	})).OnClick(onClick)
}

// segmentedTabs renders a clean macOS-style segmented tab control with reactive
// labels and bidirectional signal sync.
func segmentedTabs(selectedIdx func() int, labelsFn func() []string, ariaLabelFn func() string, fill bool, onSelect func(int)) {
	idxSig := ui.NewSignal(selectedIdx())
	ui.Effect(func() {
		idxSig.Set(selectedIdx())
	})
	ui.Dynamic(func() {
		labels := labelsFn()
		aria := ariaLabelFn()
		ui.Untrack(func() struct{} {
			seg := ui.Segmented(idxSig, labels...)
			if fill {
				seg.FillEqually()
			}
			seg.Label(aria)
			padV, padH, fontSize, radius, innerRadius := float32(7), float32(14), float32(12.5), float32(9), float32(6.5)
			if !fill {
				padV, padH, fontSize, radius, innerRadius = 4, 10, 12, 7.5, 5.5
			}
			seg.Style(
				s.Padding(3),
				s.Gap(3),
				s.Radius(radius),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			)
			for i := range len(labels) {
				seg.Choice(i).Style(
					s.Padding(padV, padH),
					s.Radius(innerRadius),
					s.FontSize(fontSize),
					s.TextColor(s.Palette.TextMuted),
					s.BorderWidth(1),
					s.BorderColor(s.Transparent),
					s.Cursor(s.CursorPointer),
					s.Hover(
						s.Background(s.Palette.SurfaceHover),
						s.TextColor(s.Palette.Text),
					),
					s.Checked(
						s.Background(s.LightDark(s.Palette.Background, s.Palette.SurfacePressed)),
						s.BorderColor(s.Palette.Border),
						s.TextColor(s.Palette.Text),
						s.FontWeight(s.Semibold),
						s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.10)}),
					),
				)
			}
			seg.OnChange(func() {
				onSelect(idxSig.Peek())
			})
			return struct{}{}
		})
	})
}

func appearanceModeToIdx(mode string) int {
	switch mode {
	case core.AppearanceLight:
		return 1
	case core.AppearanceDark:
		return 2
	default:
		return 0
	}
}

func langModeToIdx(mode string) int {
	switch mode {
	case i18n.ModeEN:
		return 1
	case i18n.ModeZH:
		return 2
	default:
		return 0
	}
}

// themeFamilyCard renders a unified Light+Dark theme card whose miniature editor preview
// dynamically reflects the current active polarity (Light or Dark), plus twin Light/Dark
// swatch dots indicating the paired designs inside this theme family.
func (a *App) themeFamilyCard(f *theme.Family) {
	isSelected := func() bool { return a.ThemeID.Get() == f.ID }
	curPreset := func() *theme.Preset { return f.Variant(a.EffectiveDark()) }

	card := ui.Column().
		Label(func() string { return f.DisplayName(a.IsZH()) }).
		Role(ui.RoleButton).
		Focusable().
		OnClick(func() { a.SelectTheme(f.ID) }).
		Style(s.Dynamic(func() s.Attr {
			if isSelected() {
				return s.Of(
					s.Width(s.Fill),
					s.Padding(9),
					s.Gap(8),
					s.Radius(10),
					s.Background(s.Palette.Surface),
					s.BorderWidth(2),
					s.BorderColor(s.Palette.Accent),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
					s.Pressed(s.Background(s.Palette.SurfacePressed), s.BorderColor(s.Palette.Accent)),
				)
			}
			return s.Of(
				s.Width(s.Fill),
				s.Padding(10),
				s.Gap(8),
				s.Radius(10),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.BorderStrong)),
				s.Pressed(s.Background(s.Palette.SurfacePressed), s.BorderColor(s.Palette.BorderStrong)),
			)
		}))

	card.Children(func() {
		// Miniature live editor preview box rendered in this family's active Light/Dark variant.
		ui.Row().Style(s.Dynamic(func() s.Attr {
			p := curPreset()
			return s.Of(
				s.Width(s.Fill),
				s.Height(46),
				s.Radius(6),
				s.Background(p.UI.Background),
				s.BorderWidth(1),
				s.BorderColor(p.Hairline),
				s.Overflow(s.Clip),
			)
		})).Children(func() {
			ui.Column().Style(s.Dynamic(func() s.Attr {
				p := curPreset()
				return s.Of(
					s.Width(28),
					s.Height(s.Fill),
					s.Background(p.SidebarBg),
					s.Padding(8, 6),
					s.Gap(5),
					s.BorderWidth(0, 1, 0, 0),
					s.BorderColor(p.Hairline),
				)
			})).Children(func() {
				ui.Box().Style(s.Dynamic(func() s.Attr {
					p := curPreset()
					return s.Of(s.Width(s.Fill), s.Height(3), s.Radius(2), s.Background(p.UI.Accent))
				}))
				ui.Box().Style(s.Dynamic(func() s.Attr {
					p := curPreset()
					return s.Of(s.Width(12), s.Height(3), s.Radius(2), s.Background(p.UI.TextMuted.Alpha(0.45)))
				}))
				ui.Box().Style(s.Dynamic(func() s.Attr {
					p := curPreset()
					return s.Of(s.Width(15), s.Height(3), s.Radius(2), s.Background(p.UI.TextMuted.Alpha(0.3)))
				}))
			})
			ui.Column().Style(s.Grow(1), s.Padding(7, 10), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Gap(4)).Children(func() {
					ui.Box().Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Width(26), s.Height(4), s.Radius(2), s.Background(curPreset().Editor.Tokens[editor.TokenKeyword].Color))
					}))
					ui.Box().Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Width(42), s.Height(4), s.Radius(2), s.Background(curPreset().Editor.Tokens[editor.TokenFunction].Color))
					}))
				})
				ui.Row().Style(s.Gap(4), s.Padding(0, 0, 0, 12)).Children(func() {
					ui.Box().Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Width(30), s.Height(4), s.Radius(2), s.Background(curPreset().Editor.Tokens[editor.TokenType].Color))
					}))
					ui.Box().Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Width(48), s.Height(4), s.Radius(2), s.Background(curPreset().Editor.Tokens[editor.TokenString].Color))
					}))
				})
				ui.Row().Style(s.Gap(4), s.Padding(0, 0, 0, 12)).Children(func() {
					ui.Box().Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Width(58), s.Height(4), s.Radius(2), s.Background(curPreset().Editor.Tokens[editor.TokenComment].Color.Alpha(0.75)))
					}))
				})
				ui.Row().Style(s.Gap(4)).Children(func() {
					ui.Box().Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Width(20), s.Height(4), s.Radius(2), s.Background(curPreset().Editor.Tokens[editor.TokenNumber].Color))
					}))
					ui.Box().Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Width(32), s.Height(4), s.Radius(2), s.Background(curPreset().UI.Text.Alpha(0.6)))
					}))
				})
			})
		})

		// Clean single-line footer: Theme name + Light/Dark pair dots + selected check.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(func() string { return f.DisplayName(a.IsZH()) }).
				Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			ui.Row().Style(s.Align(s.Center), s.Gap(3), s.NoShrink(true)).Children(func() {
				ui.Box().Style(
					s.Width(10), s.Height(10), s.Radius(5),
					s.Background(f.Light.UI.Background),
					s.BorderWidth(1), s.BorderColor(f.Light.UI.BorderStrong),
				)
				ui.Box().Style(
					s.Width(10), s.Height(10), s.Radius(5),
					s.Background(f.Dark.UI.Background),
					s.BorderWidth(1), s.BorderColor(f.Dark.UI.BorderStrong),
				)
			})
			ui.Show(isSelected, func() {
				ui.Box().Style(
					s.Width(17), s.Height(17), s.Radius(9),
					s.Background(s.Palette.Accent),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				).Children(func() {
					ui.Icon(getIcon(icCheck)).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.AccentText))
				})
			})
		})
	})
}

// SettingsView renders Kapok's standalone two-column Settings window (left category
// navigation + right scrollable configuration pane, closed via native window controls).
func (a *App) SettingsView() {
	c := ui.Current()
	bar := c.TitleBar()

	closeWin := func() {
		if a.SettingsWindow != nil {
			a.SettingsWindow.Close()
		}
	}
	ui.Shortcut(ui.Cmd, ui.KeyW, closeWin)
	ui.Shortcut(0, ui.KeyEscape, closeWin)

	sectionTitle := func() string {
		tr := a.T()
		switch a.SettingsSection.Get() {
		case SettingsSecToolbar:
			return tr.ToolbarSection
		case SettingsSecLanguage:
			return tr.LanguageSection
		case SettingsSecEditor:
			return tr.TypographySection
		case SettingsSecUpdates:
			return tr.UpdatesSection
		default:
			return tr.NavAppearance
		}
	}

	ui.Themed(a.UITheme).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			// Left Navigation Rail.
			ui.Column().Style(s.Dynamic(func() s.Attr {
				p := a.Theme.Get()
				return s.Of(
					s.Width(196),
					s.Height(s.Fill),
					s.NoShrink(true),
					s.Background(p.SidebarBg),
					s.BorderWidth(0, 1, 0, 0),
					s.BorderColor(p.Hairline),
				)
			})).Children(func() {
				// Top inset drag region keeping macOS window traffic lights clear.
				ui.Box().DragWindow().Style(s.Dynamic(func() s.Attr {
					h := max(bar.Get().Height, 38)
					return s.Of(s.Width(s.Fill), s.Height(h), s.NoShrink(true))
				}))

				// Quiet brand lockup.
				ui.Row().DragWindow().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(9), s.Padding(4, 16, 16, 16)).Children(func() {
					if bm := getBrandIcon(); bm != nil {
						ui.Image(bm).Style(s.Width(30), s.Height(30), s.NoShrink(true))
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
						ui.Text("Kapok").Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.SingleLine(true))
						ui.Text("v"+AppVersion).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					})
				})

				// Category list.
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, 10), s.Gap(3)).Children(func() {
					a.settingsNavItem(SettingsSecAppearance, icPalette, func() string { return a.T().NavAppearance })
					a.settingsNavItem(SettingsSecToolbar, icToolbar, func() string { return a.T().NavToolbar })
					a.settingsNavItem(SettingsSecLanguage, icGlobe, func() string { return a.T().NavLanguage })
					a.settingsNavItem(SettingsSecEditor, icType, func() string { return a.T().NavEditor })
					a.settingsNavItem(SettingsSecUpdates, icRefresh, func() string { return a.T().NavUpdates })
				})

				// Bottom empty space remains draggable.
				ui.Box().DragWindow().Style(s.Width(s.Fill), s.Grow(1))
			})

			// Right Detail Pane.
			ui.Column().Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Height(s.Fill),
				s.Background(s.Palette.Background),
			).Children(func() {
				// Quiet drag header displaying current section title (no "Done" button).
				ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
					p := a.Theme.Get()
					h := max(bar.Get().Height, 44)
					return s.Of(
						s.Width(s.Fill),
						s.Height(h),
						s.NoShrink(true),
						s.Align(s.Center),
						s.Padding(0, 24),
						s.BorderWidth(0, 0, 1, 0),
						s.BorderColor(p.Hairline),
					)
				})).Children(func() {
					ui.Text(sectionTitle).Style(s.FontSize(14.5), s.FontWeight(s.Semibold))
				})

				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(18, 22, 22, 22), s.Gap(16)).Children(func() {
						ui.Dynamic(func() {
							sec := a.SettingsSection.Get()
							ui.Untrack(func() struct{} {
								switch sec {
								case SettingsSecToolbar:
									a.settingsToolbarSection()
								case SettingsSecLanguage:
									a.settingsLanguageSection()
								case SettingsSecEditor:
									a.settingsEditorSection()
								case SettingsSecUpdates:
									a.settingsUpdatesSection(c)
								default:
									a.settingsAppearanceSection()
								}
								return struct{}{}
							})
						})
					})
				})
			})
		})
	})
}

func (a *App) settingsNavItem(idx int, icon iconKey, label func() string) {
	isActive := func() bool { return a.SettingsSection.Get() == idx }
	ui.Row().
		Label(label).
		Role(ui.RoleTab).
		Focusable().
		OnClick(func() { a.SettingsSection.Set(idx) }).
		Style(s.Dynamic(func() s.Attr {
			st := s.Of(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Gap(9),
				s.Padding(8, 10),
				s.Radius(8),
				s.Cursor(s.CursorPointer),
			)
			if isActive() {
				return s.Of(st,
					s.Background(s.Palette.Accent.Alpha(0.14)),
					s.TextColor(s.Palette.Accent),
					s.Hover(s.Background(s.Palette.Accent.Alpha(0.20))),
					s.Pressed(s.Background(s.Palette.Accent.Alpha(0.26))),
				)
			}
			return s.Of(st,
				s.TextColor(s.Palette.Text),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Pressed(s.Background(s.Palette.SurfacePressed)),
			)
		})).
		Children(func() {
			ui.Icon(getIcon(icon)).Style(s.Dynamic(func() s.Attr {
				col := s.Palette.TextMuted
				if isActive() {
					col = s.Palette.Accent
				}
				return s.Of(s.Width(15), s.Height(15), s.NoShrink(true), s.TextColor(col))
			}))
			ui.Text(label).Style(s.Dynamic(func() s.Attr {
				w := s.Weight(400)
				if isActive() {
					w = s.Semibold
				}
				return s.Of(s.FontSize(13), s.FontWeight(w), s.SingleLine(true), s.Grow(1))
			}))
		})
}

func (a *App) settingsAppearanceSection() {
	// Section 1: Appearance Mode segmented tabs (Follow System | Light | Dark).
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(func() string { return a.T().AppearanceModeTitle }).
				Style(s.FontSize(13), s.FontWeight(s.Semibold), s.Grow(1))
			ui.Show(func() bool { return a.AppearanceMode.Get() == core.AppearanceSystem }, func() {
				ui.Text(func() string {
					tr := a.T()
					cur := tr.LightTag
					if a.SystemDark.Get() {
						cur = tr.DarkTag
					}
					return fmt.Sprintf(tr.SystemFollowingFmt, cur)
				}).Style(
					s.FontSize(11),
					s.TextColor(s.Palette.TextMuted),
					s.Padding(2, 8),
					s.Radius(6),
					s.Background(s.Palette.Surface),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.NoShrink(true),
				)
			})
		})
		segmentedTabs(
			func() int { return appearanceModeToIdx(a.AppearanceMode.Get()) },
			func() []string {
				tr := a.T()
				return []string{tr.ModeSystemLabel, tr.ModeLightLabel, tr.ModeDarkLabel}
			},
			func() string { return a.T().AppearanceModeTitle },
			true,
			func(idx int) {
				switch idx {
				case 1:
					a.SetAppearanceMode(core.AppearanceLight)
				case 2:
					a.SetAppearanceMode(core.AppearanceDark)
				default:
					a.SetAppearanceMode(core.AppearanceSystem)
				}
			},
		)
	})

	// Section 2: Unified Light+Dark Theme Families (2-column grid).
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(func() string { return a.T().ThemeFamilyHeader }).
				Style(s.FontSize(13), s.FontWeight(s.Semibold), s.Grow(1))
			ui.Text(func() string {
				if a.EffectiveDark() {
					return a.T().DarkTag
				}
				return a.T().LightTag
			}).Style(
				s.FontSize(11),
				s.FontWeight(s.Medium),
				s.TextColor(s.Palette.TextMuted),
				s.Padding(2, 8),
				s.Radius(6),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.NoShrink(true),
			)
		})

		fams := theme.Families()
		for row := 0; row < len(fams); row += 2 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				ui.Box().Style(s.Width(0), s.Grow(1), s.MinWidth(0)).Children(func() {
					a.themeFamilyCard(fams[row])
				})
				ui.Box().Style(s.Width(0), s.Grow(1), s.MinWidth(0)).Children(func() {
					if row+1 < len(fams) {
						a.themeFamilyCard(fams[row+1])
					}
				})
			})
		}
	})
}

func (a *App) toolbarButtonMeta(id string) (iconKey, func() string) {
	switch id {
	case "search":
		return icSearch, func() string { return a.T().ToolbarBtnSearch }
	case "split":
		return icSplit, func() string { return a.T().ToolbarBtnSplit }
	case "diff":
		return icDiff, func() string { return a.T().ToolbarBtnDiff }
	case "inspector":
		return icInspector, func() string { return a.T().ToolbarBtnInspector }
	case "command":
		return icCommand, func() string { return a.T().ToolbarBtnCommand }
	default:
		return icSettings, func() string { return a.T().ToolbarBtnSettings }
	}
}

type barSlotRef struct {
	id string
	el ui.Element
}

// settingsToolbarSection implements an exclusive macOS "Customize Toolbar…" experience:
//   - Top zone = live titlebar (only enabled buttons + pinned Settings on the far right).
//     Dragging horizontally or from below shows an exact vertical Accent insertion caret
//     between slots and drops directly at that index without scrambling order.
//   - Bottom zone = unused buttons ONLY (pixel-aligned 3-column grid with zero duplicates;
//     clean empty state when all buttons are already on the titlebar).
func (a *App) settingsToolbarSection() {
	dropSlot := ui.NewSignal(-1)
	draggingBarID := ui.NewSignal("")
	trayDragOver := ui.NewSignal(false)

	var (
		barRow     ui.Element
		settingsEl ui.Element
		barSlots   []barSlotRef
	)

	calcSlot := func(x float32) int {
		for i, sl := range barSlots {
			r := sl.el.Bounds()
			if r.W <= 0 {
				continue
			}
			if x < r.X+r.W/2 {
				return i
			}
		}
		return len(barSlots)
	}

	// Top Zone: Active Titlebar Bar (single unified drop & horizontal reorder zone).
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(func() string { return a.T().ToolbarPreviewLabel }).
				Style(s.FontSize(13), s.FontWeight(s.Semibold), s.Grow(1))
			ui.Button(func() string { return a.T().ToolbarResetBtn }).
				Style(s.Padding(4, 10), s.FontSize(11.5), s.NoShrink(true)).
				OnClick(func() { a.ResetToolbarButtons() })
		})

		barRow = ui.Row().
			Label(func() string { return a.T().ToolbarDropHere }).
			OnDragOver(func(_ toolbarDrag, over bool) {
				if !over {
					dropSlot.Set(-1)
				}
			}).
			OnDragMove(func(_ toolbarDrag, at ui.Point) {
				dropSlot.Set(calcSlot(at.X))
			}).
			OnDrop(func(v toolbarDrag, at ui.Point) {
				slot := calcSlot(at.X)
				dropSlot.Set(-1)
				draggingBarID.Set("")
				a.SetToolbarButtonAtVisibleIndex(v.id, slot)
			}).
			DrawOver(func(p *ui.Painter, r ui.Rect) {
				slot := dropSlot.Get()
				if slot < 0 {
					return
				}
				barOrigin := barRow.Bounds()
				var lineX float32
				switch {
				case len(barSlots) == 0:
					sr := settingsEl.Bounds()
					if sr.W > 0 {
						lineX = r.X + (sr.X - barOrigin.X) - 7
					} else {
						lineX = r.X + r.W - 56
					}
				case slot <= 0:
					first := barSlots[0].el.Bounds()
					lineX = r.X + (first.X - barOrigin.X) - 5.5
				case slot >= len(barSlots):
					last := barSlots[len(barSlots)-1].el.Bounds()
					lineX = r.X + (last.X + last.W - barOrigin.X) + 2.5
				default:
					left := barSlots[slot-1].el.Bounds()
					right := barSlots[slot].el.Bounds()
					lineX = r.X + ((left.X+left.W+right.X)/2 - barOrigin.X) - 1.5
				}
				barH := float32(34)
				barY := r.Y + (r.H-barH)/2
				accent := a.Theme.Get().UI.Accent
				p.Fill(ui.Rect{X: lineX - 2, Y: barY - 2, W: 7, H: barH + 4}, accent.Alpha(0.22), 3.5)
				p.Fill(ui.Rect{X: lineX, Y: barY, W: 3, H: barH}, accent, 1.5)
			}).
			Style(s.Dynamic(func() s.Attr {
				p := a.Theme.Get()
				st := s.Of(
					s.Width(s.Fill),
					s.Height(60),
					s.Radius(11),
					s.Align(s.Center),
					s.Padding(0, 14),
					s.Gap(8),
					s.Background(p.TitlebarBg),
					s.BorderWidth(1),
					s.BorderColor(p.Hairline),
				)
				if dropSlot.Get() >= 0 {
					return s.Of(st,
						s.BorderWidth(2),
						s.BorderColor(s.Palette.Accent.Alpha(0.75)),
						s.Background(s.Palette.Accent.Alpha(0.06)),
					)
				}
				return st
			}))

		barRow.Children(func() {
			// Decorative left sidebar icon & tab pill placeholder.
			ui.Box().Style(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				ui.Icon(getIcon(icSidebar)).Style(s.Width(14), s.Height(14))
			})
			ui.Row().Style(s.Dynamic(func() s.Attr {
				p := a.Theme.Get()
				return s.Of(
					s.Height(28), s.Padding(0, 10), s.Radius(6),
					s.Align(s.Center), s.Gap(6),
					s.Background(p.UI.Background),
					s.BorderWidth(1), s.BorderColor(p.Hairline),
				)
			})).Children(func() {
				ui.Box().Style(s.Width(48), s.Height(5), s.Radius(3), s.Background(s.Palette.TextMuted.Alpha(0.35)))
			})
			ui.Box().Style(s.Grow(1))

			// Active customizable right-side buttons (drag left/right to reorder, down/off to remove).
			ui.Dynamic(func() {
				items := a.ToolbarButtons.Get()
				ui.Untrack(func() struct{} {
					barSlots = barSlots[:0]
					for _, item := range items {
						if !item.Visible {
							continue
						}
						id := item.ID
						ic, titleFn := a.toolbarButtonMeta(id)
						dragging := ui.NewSignal(false)
						el := ui.Box().
							Label(func() string { return a.T().ToolbarPreviewLabel + ": " + titleFn() }).
							Tooltip(titleFn).
							Drag(toolbarDrag{id: id, fromBar: true}).
							OnDragging(func(on bool) {
								dragging.Set(on)
								if on {
									draggingBarID.Set(id)
								} else if draggingBarID.Peek() == id {
									draggingBarID.Set("")
								}
							}).
							OnDragMissed(func(_ ui.Point) {
								dropSlot.Set(-1)
								draggingBarID.Set("")
								a.SetToolbarButtonVisible(id, false)
							}).
							Style(s.Dynamic(func() s.Attr {
								st := s.Of(
									s.Width(36), s.Height(36), s.Radius(8),
									s.Align(s.Center), s.Justify(s.Center),
									s.NoShrink(true),
									s.Cursor(s.CursorGrab),
									s.TextColor(s.Palette.Text),
									s.Background(s.Palette.Background),
									s.BorderWidth(1), s.BorderColor(s.Palette.Border),
									s.Hover(s.BorderColor(s.Palette.BorderStrong), s.Background(s.Palette.SurfaceHover)),
								)
								if dragging.Get() {
									return s.Of(st, s.Opacity(0.28), s.Cursor(s.CursorGrabbing))
								}
								return st
							}))
						el.Children(func() {
							ui.Icon(getIcon(ic)).Style(s.Width(16), s.Height(16))
						})
						barSlots = append(barSlots, barSlotRef{id: id, el: el})
					}
					if len(barSlots) == 0 {
						ui.Box().Style(
							s.Height(36), s.Padding(0, 14), s.Radius(8),
							s.Align(s.Center), s.Justify(s.Center),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.Background(s.Palette.Background.Alpha(0.55)),
						).Children(func() {
							ui.Text(func() string { return a.T().ToolbarDropHere }).
								Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
						})
					}
					return struct{}{}
				})
			})

			// Permanently pinned Settings button on the far right (cannot be hidden or dragged away).
			settingsEl = ui.Box().
				Tooltip(func() string { return a.T().ToolbarBtnSettings + " · " + a.T().ToolbarPinnedBadge }).
				Style(
					s.Width(36), s.Height(36), s.Radius(8),
					s.Align(s.Center), s.Justify(s.Center),
					s.NoShrink(true),
					s.TextColor(s.Palette.Accent),
					s.Background(s.Palette.Accent.Alpha(0.14)),
					s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.4)),
				)
			settingsEl.Children(func() {
				ui.Icon(getIcon(icSettings)).Style(s.Width(16), s.Height(16))
			})
		})

		ui.Text(func() string { return a.T().ToolbarDragHint }).
			Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
	})

	// Bottom Zone: Unused Buttons Palette ONLY (no duplicates of buttons already on the top bar).
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(func() string {
				if trayDragOver.Get() {
					return a.T().ToolbarDropRemove
				}
				return a.T().ToolbarTrayLabel
			}).Style(s.Dynamic(func() s.Attr {
				col := s.Palette.Text
				if trayDragOver.Get() {
					col = s.Palette.Danger
				}
				return s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(col))
			}))
		})

		ui.Column().
			Label(func() string { return a.T().ToolbarDropRemove }).
			OnDragOver(func(v toolbarDrag, over bool) {
				trayDragOver.Set(over && v.fromBar)
			}).
			OnDrop(func(v toolbarDrag, _ ui.Point) {
				trayDragOver.Set(false)
				draggingBarID.Set("")
				if v.fromBar {
					a.SetToolbarButtonVisible(v.id, false)
				}
			}).
			Style(s.Dynamic(func() s.Attr {
				st := s.Of(
					s.Width(s.Fill),
					s.MinHeight(124),
					s.Padding(14),
					s.Gap(10),
					s.Radius(12),
					s.Background(s.Palette.Surface),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				)
				if trayDragOver.Get() {
					return s.Of(st,
						s.BorderWidth(2),
						s.BorderColor(s.Palette.Danger.Alpha(0.65)),
						s.Background(s.Palette.Danger.Alpha(0.06)),
					)
				}
				if draggingBarID.Get() != "" {
					return s.Of(st, s.BorderColor(s.Palette.BorderStrong))
				}
				return st
			})).Children(func() {
			ui.Dynamic(func() {
				items := a.ToolbarButtons.Get()
				visMap := make(map[string]bool, len(items))
				for _, it := range items {
					visMap[it.ID] = it.Visible
				}
				var hiddenIDs []string
				for _, def := range core.DefaultToolbarButtons() {
					if !visMap[def.ID] {
						hiddenIDs = append(hiddenIDs, def.ID)
					}
				}
				ui.Untrack(func() struct{} {
					if len(hiddenIDs) == 0 {
						// Clean empty state when every optional button is already on the titlebar.
						ui.Column().Style(
							s.Width(s.Fill), s.Grow(1), s.MinHeight(94),
							s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
						).Children(func() {
							ui.Box().Style(s.Dynamic(func() s.Attr {
								if trayDragOver.Get() {
									return s.Of(
										s.Width(32), s.Height(32), s.Radius(16),
										s.Align(s.Center), s.Justify(s.Center),
										s.Background(s.Palette.Danger.Alpha(0.14)),
										s.TextColor(s.Palette.Danger),
									)
								}
								return s.Of(
									s.Width(32), s.Height(32), s.Radius(16),
									s.Align(s.Center), s.Justify(s.Center),
									s.Background(s.Palette.Background),
									s.BorderWidth(1), s.BorderColor(s.Palette.Border),
									s.TextColor(s.Palette.TextMuted),
								)
							})).Children(func() {
								ui.Icon(getIcon(icCheck)).Style(s.Width(15), s.Height(15))
							})
							ui.Text(func() string {
								if trayDragOver.Get() {
									return a.T().ToolbarDropRemove
								}
								return a.T().ToolbarTrayAllAdded
							}).Style(s.Dynamic(func() s.Attr {
								col := s.Palette.Text
								if trayDragOver.Get() {
									col = s.Palette.Danger
								}
								return s.Of(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(col))
							}))
							ui.Show(func() bool { return !trayDragOver.Get() }, func() {
								ui.Text(func() string { return a.T().ToolbarTrayEmptyHint }).
									Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
							})
						})
						return struct{}{}
					}

					// Pixel-aligned 3-column grid: every cell slot has identical Width(0)+Grow(1)
					// with zero border/padding overhead, and inner tiles simply fill their slot.
					const cols = 3
					for row := 0; row < len(hiddenIDs); row += cols {
						ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
							for cIdx := 0; cIdx < cols; cIdx++ {
								i := row + cIdx
								ui.Box().Style(s.Width(0), s.Grow(1), s.MinWidth(0)).Children(func() {
									if i < len(hiddenIDs) {
										a.toolbarPaletteTile(hiddenIDs[i])
									}
								})
							}
						})
					}
					return struct{}{}
				})
			})
		})
	})
}

func (a *App) toolbarPaletteTile(id string) {
	ic, titleFn := a.toolbarButtonMeta(id)
	dragging := ui.NewSignal(false)

	ui.Column().
		Label(func() string { return a.T().ToolbarTrayLabel + ": " + titleFn() }).
		Drag(toolbarDrag{id: id, fromBar: false}).
		OnDragging(func(on bool) { dragging.Set(on) }).
		Style(s.Dynamic(func() s.Attr {
			st := s.Of(
				s.Width(s.Fill),
				s.Padding(13, 8),
				s.Gap(8),
				s.Radius(10),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(s.Palette.Background),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Cursor(s.CursorGrab),
				s.Hover(s.BorderColor(s.Palette.BorderStrong), s.Background(s.Palette.SurfaceHover)),
			)
			if dragging.Get() {
				return s.Of(st, s.Opacity(0.32), s.BorderColor(s.Palette.Accent), s.Cursor(s.CursorGrabbing))
			}
			return st
		})).Children(func() {
		ui.Box().Style(
			s.Width(38), s.Height(38), s.Radius(9),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.TextColor(s.Palette.Text),
		).Children(func() {
			ui.Icon(getIcon(ic)).Style(s.Width(17), s.Height(17))
		})
		ui.Text(titleFn).Style(s.FontSize(12), s.FontWeight(s.Medium), s.SingleLine(true))
	})
}

func (a *App) settingsLanguageSection() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text(func() string { return a.T().LanguageLabel }).
			Style(s.FontSize(13), s.FontWeight(s.Semibold))
		segmentedTabs(
			func() int { return langModeToIdx(a.LangMode.Get()) },
			func() []string {
				tr := a.T()
				return []string{tr.LangSystemOpt, tr.LangEnglishOpt, tr.LangChineseOpt}
			},
			func() string { return a.T().LanguageLabel },
			true,
			func(idx int) {
				switch idx {
				case 1:
					a.SetLanguageMode(i18n.ModeEN)
				case 2:
					a.SetLanguageMode(i18n.ModeZH)
				default:
					a.SetLanguageMode(i18n.ModeSystem)
				}
			},
		)
	})
}

func (a *App) fontChoiceCard(family string, nameFn func() string, badge string) {
	isSelected := func() bool { return a.FontFamily.Get() == family }
	ui.Column().
		Label(nameFn).
		Role(ui.RoleButton).
		Focusable().
		OnClick(func() { a.SetFontFamily(family) }).
		Style(s.Dynamic(func() s.Attr {
			if isSelected() {
				return s.Of(
					s.Grow(1), s.MinWidth(0), s.Padding(9), s.Gap(7), s.Radius(10),
					s.Background(s.Palette.Surface),
					s.BorderWidth(2), s.BorderColor(s.Palette.Accent),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
					s.Pressed(s.Background(s.Palette.SurfacePressed), s.BorderColor(s.Palette.Accent)),
				)
			}
			return s.Of(
				s.Grow(1), s.MinWidth(0), s.Padding(10), s.Gap(7), s.Radius(10),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.BorderStrong)),
				s.Pressed(s.Background(s.Palette.SurfacePressed), s.BorderColor(s.Palette.BorderStrong)),
			)
		})).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(nameFn).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.SingleLine(true), s.Grow(1))
			if badge != "" {
				ui.Text(badge).Style(
					s.FontSize(10), s.TextColor(s.Palette.TextMuted),
					s.Padding(2, 6), s.Radius(4),
					s.Background(s.Palette.Background),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.NoShrink(true),
				)
			}
			ui.Show(isSelected, func() {
				ui.Box().Style(
					s.Width(17), s.Height(17), s.Radius(9),
					s.Background(s.Palette.Accent),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				).Children(func() {
					ui.Icon(getIcon(icCheck)).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.AccentText))
				})
			})
		})

		// Live font specimen: renders in the chosen bundled font once registered,
		// without forcing CoreText/DirectWrite to load untouched fonts into memory.
		ui.Box().Style(
			s.Width(s.Fill), s.Padding(7, 9), s.Radius(6),
			s.Background(s.Palette.Background),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(`func Kapok() => "0O 1lI 木棉"`).Style(s.Dynamic(func() s.Attr {
				_ = a.FontFamily.Get()
				fontName := "monospace"
				if family != "" && assets.IsFontRegistered(family) {
					fontName = family
				}
				return s.Of(s.Font(fontName), s.FontSize(12), s.TextColor(s.Palette.Text), s.SingleLine(true))
			}))
		})
	})
}

func (a *App) settingsEditorSection() {
	// Keep bundled fonts and OS system font enumeration strictly on-demand so visiting
	// Editor settings (e.g. to toggle Auto-Save) never permanently loads 5 TTF families
	// or triggers a full CoreText system font scan into native heap memory.
	// Section 1: Open-Source Editor Font Picker (System Default + 5 bundled OFL fonts + on-demand local monospace).
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Text(func() string { return a.T().FontFamilyLabel }).
			Style(s.FontSize(13), s.FontWeight(s.Semibold))

		type fontOpt struct {
			family string
			nameFn func() string
			badge  string
		}
		opts := make([]fontOpt, 0, 1+len(assets.BundledFonts()))
		opts = append(opts, fontOpt{
			family: "",
			nameFn: func() string { return a.T().FontSystemDefault },
			badge:  "",
		})
		for _, bf := range assets.BundledFonts() {
			f := bf
			opts = append(opts, fontOpt{
				family: f.Family,
				nameFn: func() string { return f.Family },
				badge:  f.License,
			})
		}

		for row := 0; row < len(opts); row += 2 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				o1 := opts[row]
				a.fontChoiceCard(o1.family, o1.nameFn, o1.badge)
				if row+1 < len(opts) {
					o2 := opts[row+1]
					a.fontChoiceCard(o2.family, o2.nameFn, o2.badge)
				} else {
					ui.Box().Style(s.Grow(1), s.MinWidth(0))
				}
			})
		}

		// Local system monospace fonts: only enumerate CoreText/DirectWrite when explicitly requested
		// (or if the user already has a local system font active).
		curFam := a.FontFamily.Peek()
		initialLocal := curFam != "" && !assets.IsBundledFont(curFam)
		scannedLocal := ui.NewSignal(initialLocal)
		localFonts := ui.NewSignalFunc[[]string](nil, nil)
		if initialLocal {
			localFonts.Set(installedSystemMonoFonts())
		}

		ui.Column().Style(
			s.Width(s.Fill), s.Padding(11, 13), s.Gap(8), s.Radius(10),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(func() string { return a.T().FontSystemGroup }).
					Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.Grow(1))
				ui.Show(func() bool { return !scannedLocal.Get() }, func() {
					ui.Button(func() string { return a.T().FontScanLocalBtn }).
						Style(s.FontSize(11.5), s.Padding(4, 10)).
						OnClick(func() {
							localFonts.Set(installedSystemMonoFonts())
							scannedLocal.Set(true)
						})
				})
			})
			ui.Show(scannedLocal, func() {
				ui.Dynamic(func() {
					sysFonts := localFonts.Get()
					ui.Untrack(func() struct{} {
						if len(sysFonts) == 0 {
							ui.Text(func() string { return a.T().FontNoLocalHint }).
								Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
							return struct{}{}
						}
						ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(6)).Children(func() {
							limit := min(len(sysFonts), 12)
							for _, name := range sysFonts[:limit] {
								fam := name
								pillChoiceBtn(
									func() string { return fam },
									func() bool { return a.FontFamily.Get() == fam },
									false,
									func() { a.SetFontFamily(fam) },
								)
							}
						})
						return struct{}{}
					})
				})
			})
		})
	})

	// Section 2: Typography controls (clean single-line macOS grouped card).
	settingGroup(
		func() {
			settingRowCompact(func() string { return a.T().FontSizeLabel }, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Button("−").Style(s.Padding(4, 10), s.FontSize(12.5)).OnClick(func() { a.ZoomDelta(-1) })
					ui.Text(func() string { return fmt.Sprintf("%.0f pt", a.FontSize.Get()) }).
						Style(s.Width(46), s.TextAlign(s.Center), s.FontSize(12.5), s.FontWeight(s.Medium))
					ui.Button("+").Style(s.Padding(4, 10), s.FontSize(12.5)).OnClick(func() { a.ZoomDelta(1) })
				})
			})
		},
		func() {
			lhVals := []float32{1.4, 1.6, 1.8}
			settingRowCompact(func() string { return a.T().LineHeightLabel }, func() {
				segmentedTabs(
					func() int {
						cur := a.LineHeight.Get()
						for i, v := range lhVals {
							if cur == v {
								return i
							}
						}
						return 1
					},
					func() []string { return []string{"1.4×", "1.6×", "1.8×"} },
					func() string { return a.T().LineHeightLabel },
					false,
					func(idx int) {
						if idx >= 0 && idx < len(lhVals) {
							a.LineHeight.Set(lhVals[idx])
							a.SyncAllEditors()
						}
					},
				)
			})
		},
		func() {
			tsVals := []int{2, 4, 8}
			settingRowCompact(func() string { return a.T().TabSizeLabel }, func() {
				segmentedTabs(
					func() int {
						cur := a.TabSize.Get()
						for i, v := range tsVals {
							if cur == v {
								return i
							}
						}
						return 1
					},
					func() []string { return []string{"2", "4", "8"} },
					func() string { return a.T().TabSizeLabel },
					false,
					func(idx int) {
						if idx >= 0 && idx < len(tsVals) {
							a.TabSize.Set(tsVals[idx])
							a.SyncAllEditors()
						}
					},
				)
			})
		},
	)

	// Section 3: Editing & Display toggles (clean single-line macOS grouped card).
	settingGroup(
		func() {
			settingToggleCompact(func() string { return a.T().AutoSaveLabel }, a.AutoSave, a.OnAutoSaveChanged)
		},
		func() {
			settingToggleCompact(func() string { return a.T().AutoSpaceCJKLabel }, a.AutoSpaceCJK, a.PersistSettings)
		},
		func() {
			settingToggleCompact(func() string { return a.T().AutoWrapLabel }, a.SoftWrap, a.SyncAllEditors)
		},
		func() {
			settingToggleCompact(func() string { return a.T().LineNumbersLabel }, a.ShowLineNumbers, a.SyncAllEditors)
		},
		func() {
			settingToggleCompact(func() string { return a.T().InvisiblesLabel }, a.ShowInvisibles, a.SyncAllEditors)
		},
		func() {
			settingToggleCompact(func() string { return a.T().IndentGuidesLabel }, a.ShowIndentGuides, a.SyncAllEditors)
		},
		func() {
			settingToggleCompact(func() string { return a.T().BracketColorsLabel }, a.BracketColors, a.SyncAllEditors)
		},
		func() {
			settingToggleCompact(func() string { return a.T().StatusBarLabel }, a.ShowStatusBar, a.PersistSettings)
		},
	)
}

func (a *App) settingsUpdatesSection(c *ui.Context) {
	// Hero card with version, live check status, and action button.
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(15, 16),
		s.Gap(12),
		s.Radius(10),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
			if bm := getBrandIcon(); bm != nil {
				ui.Image(bm).Style(s.Width(40), s.Height(40), s.NoShrink(true))
			}
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(func() string { return fmt.Sprintf(a.T().CurrentVersionFmt, AppVersion) }).
					Style(s.FontSize(13.5), s.FontWeight(s.Semibold))
				ui.Text(func() string {
					tr := a.T()
					status := a.updateStatusText()
					last := a.UpdateLastChecked.Get()
					if last == "" {
						return status
					}
					return status + " · " + fmt.Sprintf(tr.LastCheckedFmt, last)
				}).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
			})
			ui.PrimaryButton(func() string {
				if a.UpdateState.Get() == "checking" {
					return a.T().CheckingUpdates
				}
				return a.T().CheckUpdatesBtn
			}).Style(s.Padding(6, 14), s.FontSize(12)).
				Disabled(func() bool { return a.UpdateState.Get() == "checking" }).
				OnClick(func() { a.CheckForUpdatesInline() })
		})

		ui.Show(func() bool { return a.UpdateNotes.Get() != "" || a.UpdateState.Get() == "available" }, func() {
			ui.Column().Style(
				s.Width(s.Fill), s.Padding(10, 12), s.Radius(8), s.Gap(8),
				s.Background(s.Palette.Background),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Show(func() bool { return a.UpdateNotes.Get() != "" }, func() {
					ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(140)).Children(func() {
						ui.Text(a.UpdateNotes.Get).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					})
				})
				ui.Show(func() bool { return a.UpdateState.Get() == "available" }, func() {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
						ui.PrimaryButton(func() string { return a.T().UpdateOpenReleaseBtn }).
							Style(s.Padding(5, 12), s.FontSize(12)).
							OnClick(func() { c.OpenURL(a.UpdateURL.Peek()) })
					})
				})
			})
		})
	})

	// Clean single-line switches for automatic update preferences.
	settingGroup(
		func() {
			settingToggleCompact(func() string { return a.T().AutoCheckUpdates }, a.AutoCheckUpdates, func() {
				a.SyncUpdaterPreferences()
				a.PersistSettings()
			})
		},
		func() {
			settingToggleCompact(func() string { return a.T().AutoDownloadUpdates }, a.AutoDownloadUpdates, func() {
				a.SyncUpdaterPreferences()
				a.PersistSettings()
			})
		},
	)
}

// buildUpdateDialog shows manual update check progress, release notes, and action buttons
// when triggered from the menu bar or Command Palette.
func (a *App) buildUpdateDialog() {
	ui.Dialog(a.UpdateDialogOpen, func(panel ui.Element) {
		panel.Label(a.TPeek().UpdateDialogTitle).Style(
			s.Width(440),
			s.MaxWidth(s.Percent(90)),
			s.Padding(20),
			s.Gap(14),
			s.Radius(14),
		)

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			if bm := getBrandIcon(); bm != nil {
				ui.Image(bm).Style(s.Width(36), s.Height(36), s.NoShrink(true))
			}
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(func() string { return a.T().UpdateDialogTitle }).Style(s.FontSize(15), s.FontWeight(s.Semibold))
				ui.Text(func() string { return fmt.Sprintf(a.T().CurrentVersionFmt, AppVersion) }).
					Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
			})
		})

		ui.Column().Style(
			s.Width(s.Fill), s.Padding(12), s.Radius(9), s.Gap(6),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(a.updateStatusText).Style(s.FontSize(13), s.FontWeight(s.Medium))
			ui.Show(func() bool { return a.UpdateNotes.Get() != "" }, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(160)).Children(func() {
					ui.Text(a.UpdateNotes.Get).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(func() string { return a.T().UpdateCloseBtn }).OnClick(func() { a.UpdateDialogOpen.Set(false) })
			ui.Show(func() bool { return a.UpdateState.Get() == "available" }, func() {
				ui.PrimaryButton(func() string { return a.T().UpdateOpenReleaseBtn }).OnClick(func() {
					if a.openURL != nil {
						a.openURL(a.UpdateURL.Peek())
					}
					a.UpdateDialogOpen.Set(false)
				})
			}, func() {
				ui.Button(func() string { return a.T().CheckUpdatesBtn }).
					Disabled(func() bool { return a.UpdateState.Get() == "checking" }).
					OnClick(func() { a.CheckForUpdates(true) })
			})
		})
	})
}

func (a *App) updateStatusText() string {
	tr := a.T()
	switch a.UpdateState.Get() {
	case "checking":
		return tr.UpdateStatusChecking
	case "latest":
		return tr.UpdateStatusLatest
	case "available":
		return fmt.Sprintf(tr.UpdateStatusAvailFmt, a.UpdateVersion.Get())
	case "norelease":
		return tr.UpdateStatusNoRel
	case "error":
		return fmt.Sprintf(tr.UpdateStatusErrFmt, a.UpdateError.Get())
	default:
		return tr.UpdateStatusIdle
	}
}

// settingGroup renders a macOS-style bordered Settings card with 1px hairline dividers
// between compact single-line rows.
func settingGroup(rows ...func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(10),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		for i, r := range rows {
			if i > 0 {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Padding(0, 14),
				).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
				})
			}
			r()
		}
	})
}

func settingRowCompact(title func() string, control func()) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Padding(10, 14),
		s.Gap(12),
	).Children(func() {
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Medium), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		control()
	})
}

func settingToggleCompact(title func() string, sig *ui.Signal[bool], onChange func()) {
	settingRowCompact(title, func() {
		ui.Switch(sig, "").Label(title).OnChange(func() {
			if onChange != nil {
				onChange()
			}
		})
	})
}

// buildUnsavedCloseDialog prompts the user when closing a tab with unsaved changes.
func (a *App) buildUnsavedCloseDialog() {
	ui.Dialog(a.CloseConfirmOpen, func(panel ui.Element) {
		panel.Label(a.TPeek().UnsavedTitle).Style(
			s.Width(432),
			s.MaxWidth(s.Percent(90)),
			s.Padding(20),
			s.Gap(16),
			s.Radius(14),
		)

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(12)).Children(func() {
			ui.Box().Style(
				s.Width(38), s.Height(38), s.Radius(10),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				s.Background(s.Palette.Warning.Alpha(0.14)),
				s.TextColor(s.Palette.Warning),
			).Children(func() {
				ui.Icon(getIcon(icWarning)).Style(s.Width(20), s.Height(20))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(5)).Children(func() {
				ui.Text(func() string {
					name := a.T().Untitled
					if d := a.PendingCloseDoc(); d != nil {
						name = d.Title.Get()
					}
					return fmt.Sprintf(a.T().UnsavedTabTitleFmt, name)
				}).Style(s.FontSize(14.5), s.FontWeight(s.Semibold))
				ui.Text(func() string { return a.T().UnsavedTabDetail }).
					Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Button(func() string { return a.T().DontSaveBtn }).
				Style(
					s.Padding(6, 13),
					s.FontSize(12.5),
					s.TextColor(s.Palette.Danger),
					s.BorderColor(s.Palette.Danger.Alpha(0.35)),
					s.Hover(s.Background(s.Palette.Danger.Alpha(0.12)), s.BorderColor(s.Palette.Danger.Alpha(0.55)), s.TextColor(s.Palette.Danger)),
					s.Pressed(s.Background(s.Palette.Danger.Alpha(0.20)), s.TextColor(s.Palette.Danger)),
				).
				OnClick(func() { a.DiscardPendingClose() })
			ui.Box().Style(s.Grow(1))
			ui.Button(func() string { return a.T().CancelBtn }).
				Style(s.Padding(6, 14), s.FontSize(12.5)).
				OnClick(func() { a.CancelPendingClose() })
			ui.PrimaryButton(func() string { return a.T().SaveBtn }).
				Style(s.Padding(6, 16), s.FontSize(12.5)).
				OnClick(func() { a.SaveAndClosePending() })
		})
	})
}

// buildCommandPalette mounts the searchable Command Palette modal.
func (a *App) buildCommandPalette() {
	command.Palette(a.Palette, a.Commands, a.RunCommand)
}
