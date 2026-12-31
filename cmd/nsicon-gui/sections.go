package main

import (
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
)

func (d *desktop) sidebar() {
	bar := ui.Current().TitleBar()
	ui.Column().Style(s.Width(railWidth), s.Height(s.Fill), s.Background(rail), s.NoShrink(true), s.PaddingX(8)).Children(func() {
		ui.Column().DragWindow().Style(s.Padding(0, 18, 32), s.PaddingTop(func() float32 { return max(48, bar.Get().Bottom+16) })).Children(wordmark)
		ui.ScrollView().Style(stretch).Children(func() {
			section := func(key string) { ui.Text(tr(key)).Style(muted, s.Padding(0, 10, 9)) }
			section("gui.library")
			total := ui.NewMemo(func() string { return locale(d.window).Number(len(d.db.Get().Select("", ""))) })
			navItem(d.scope, allIcons, gridIcon, total.Get)
			navItem(d.scope, downloaded, trayIcon, func() string { return locale(d.window).Number(len(d.saved.Get().entries)) })
			ui.Dynamic(func() {
				regions := d.db.Get().Regions
				if len(regions) == 0 {
					return
				}
				ui.Box().Style(s.Height(26))
				section("gui.regions")
				for _, code := range regions {
					navItem(d.scope, code, globeIcon, func() string {
						if locale(d.window).Region(code) == code {
							return ""
						}
						return code
					})
				}
			})
		})
		ui.Column().Style(s.Padding(18, 14, 24), s.Gap(6)).Children(func() {
			d.languagePicker()
			ui.Dynamic(func() {
				updated := d.db.Get().Updated
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					if updated.IsZero() {
						dot(stroke)
						ui.Text(tr("gui.unsynced"))
						return
					}
					dot(success)
					ui.Text(tr("gui.synced")).Style(s.FontWeight(s.Medium))
				})
				if !updated.IsZero() {
					ui.Text(func() string { return updated.Local().Format(locale(d.window).T("gui.updated")) }).Style(muted, s.PaddingLeft(18))
				}
			})
		})
	})
}

func (d *desktop) header() {
	ui.Row().Style(row, s.Padding(43, 0, 20), s.NoShrink(true)).Children(func() {
		title := func() string { return scopeName(d.window, d.scope.Get()) }
		ui.Text(title).ContentTransition(fadeText).Style(heading, stretch, s.MinWidth(232)).DragWindow()
		ui.Box().Style(s.Width(290), s.MinWidth(160), s.Shrink(1)).Children(func() { searchInput(d.query) })
		actionButton(tr("gui.folder"), folderIcon, false, d.openFolder)
		actionButton(tr("gui.sync"), refreshIcon, true, func() { d.modal.Set(true) }).Disabled(d.busy)
	})
	divider()
}

func (d *desktop) gallery(items []catalog.Entry) {
	// Typing filters immediately; only navigation and paging bring the grid in.
	motion := galleryMotion
	if d.query.Peek() != "" {
		motion = s.Attr{}
	}
	ui.ScrollView().Style(stretch, motion, s.PaddingY(30)).Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(columns, s.Fr(1))), s.GapX(17), s.GapY(31)).Children(func() {
			for _, e := range items {
				d.card(e)
			}
		})
	})
}

func (d *desktop) footer(total, page, pages int, goTo func(int)) {
	divider()
	ui.Row().Style(row, s.Height(68), s.NoShrink(true)).Children(func() {
		ui.Text(func() string { return locale(d.window).Icons(total) }).Style(muted, s.FontSize(14))
		ui.Show(d.busy, func() { ui.Spinner().Label(tr("gui.busy")).Style(s.Width(15), s.Height(15), s.TextColor(red)) })
		ui.Text(d.statusText).ContentTransition(fadeText).Style(muted, stretch).Tooltip(d.statusText)
		if pages > 0 {
			pagination(page, pages, goTo)
		}
	})
}

func (d *desktop) syncDialog() {
	ui.Dialog(d.modal, func(panel ui.Element) {
		panel.Label(tr("gui.syncDialog")).Style(dialogMotion, s.Width(490), s.Padding(26), s.Gap(15), s.Radius(17), s.Background(paper), s.TextColor(ink))
		input := strings.Join(d.db.Peek().Regions, ",")
		if input == "" {
			input = "HK.zh"
		}
		regions := ui.NewSignal(input)
		warning := ui.NewSignal[error](nil)
		submit := func() {
			value := regions.Peek()
			if _, err := catalog.Regions(value); err != nil {
				warning.Set(err)
				return
			}
			d.modal.Set(false)
			d.sync(value)
		}
		ui.Row().Style(row).Children(func() {
			ui.Box().Style(s.Width(48), s.Height(48), s.Radius(11), s.Background(tint), s.Align(s.Center), s.Justify(s.Center)).Children(func() { standaloneIcon(refreshIcon, 27, red) })
			ui.Text(tr("gui.sync")).Style(heading, s.FontSize(25))
		})
		ui.Text(tr("gui.regionHint")).Style(s.TextColor(secondary), s.FontSize(16))
		ui.TextInput(regions).OnSubmit(submit).Label(tr("gui.regionList")).Placeholder("HK.zh,CN.zh,US.en,JP.ja").Style(inputStyle, s.Height(42), s.FontSize(16), s.PaddingX(14)).Focus()
		ui.Text(tr("gui.replace")).Style(s.TextColor(secondary), s.FontSize(15))
		ui.Show(func() bool { return warning.Get() != nil }, func() {
			ui.Text(func() string { return locale(d.window).Error(warning.Get()) }).Style(s.TextColor(red), s.MaxLines(2))
		})
		ui.Row().Style(row, s.MarginTop(8), s.Justify(s.End)).Children(func() {
			actionButton(tr("gui.cancel"), nil, false, func() { d.modal.Set(false) }).Style(s.MinWidth(84))
			actionButton(tr("gui.start"), nil, true, submit)
		})
	})
}

func (d *desktop) card(e catalog.Entry) {
	local := ui.NewMemo(func() bool { return d.saved.Get().has(e) })
	ui.Dynamic(func() {
		saved := local.Get()
		gameCard(e, saved, d.busy,
			func() { d.draw(d.lib, e, saved) },
			func() { d.copyID(e.ID) },
			func() {
				if saved {
					mygo.Shell.ShowItemInFolder(d.lib.Path(e))
				} else {
					d.save(e)
				}
			},
		)
	})
}
