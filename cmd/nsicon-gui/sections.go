package main

import (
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
			d.downloadButton()
			d.settingsButton()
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
		ui.Text(title).ContentTransition(fadeText).Style(heading, stretch, s.MinWidth(232))
		ui.Box().Style(s.Width(290), s.MinWidth(160), s.Shrink(1)).Children(func() { searchInput(d.query) })
		actionButton(tr("gui.folder"), folderIcon, false, d.openFolder)
		actionButton(tr("gui.sync"), refreshIcon, true, func() { d.openSetup(false) }).Disabled(d.syncBlocked)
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
		ui.Text(d.statusText).ContentTransition(fadeText).Style(muted, stretch).Tooltip(d.statusDetail)
		if pages > 0 {
			pagination(page, pages, goTo)
		}
	})
}

func (d *desktop) card(e catalog.Entry) {
	local := ui.NewMemo(func() bool { return d.saved.Get().has(e) })
	ui.Dynamic(func() {
		saved := local.Get()
		gameCard(e, saved, func() bool { return d.busy.Get() || d.center.pending(e) },
			func() { d.draw(d.lib, e, saved) },
			func() { d.copyID(e.ID) },
			func(source ui.Point) {
				if saved {
					mygo.Shell.ShowItemInFolder(d.lib.Path(e))
				} else if d.enqueue(e) {
					d.flyDownload(e, source)
				}
			},
		)
	})
}
