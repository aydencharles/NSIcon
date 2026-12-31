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
			navItem(d.scope, allIcons, gridIcon, func() string { return locale(d.window).Number(d.total.Get()) })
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
		ui.Column().Style(s.Padding(12, 14, 12), s.Gap(6)).Children(func() {
			d.downloadButton()
			d.settingsButton()
			d.indexCard()
		})
	})
}

func (d *desktop) header() {
	ui.Row().Style(row, s.Padding(43, 0, 20), s.NoShrink(true)).Children(func() {
		title := func() string { return scopeName(d.window, d.scope.Get()) }
		ui.Text(title).ContentTransition(fadeText).Style(heading, stretch, s.MinWidth(143)).Tooltip(title)
		ui.Box().Style(s.Width(290), s.MinWidth(160), s.Shrink(1)).Children(func() { searchInput(d.query) })
		ui.Dynamic(func() {
			if d.batch.active.Get() {
				d.batchActions()
				return
			}
			actionButton(tr("gui.folder"), folderIcon, false, d.openFolder)
			ui.Show(func() bool { return d.total.Get() > 0 && d.scope.Get() != downloaded }, func() {
				actionButton(tr("batch.select"), batchIcon, false, func() { d.batch.active.Set(true) }).Disabled(d.busy)
			})
			actionButton(tr("gui.sync"), refreshIcon, true, func() { d.openSetup(false) }).Disabled(d.syncBlocked)
		})
	})
	divider()
}

func (d *desktop) gallery(items []catalog.Entry) {
	// Typing filters immediately; only navigation and paging bring the grid in.
	motion := galleryMotion
	if d.query.Peek() != "" {
		motion = s.Attr{}
	}
	ui.ScrollView().Style(stretch, motion, s.PaddingY(func() float32 {
		if d.batch.active.Get() {
			return 12
		}
		return 30
	})).Children(func() {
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
		ui.Box().Style(stretch)
		if pages > 0 {
			pagination(page, pages, goTo)
		}
	})
}

func (d *desktop) card(e catalog.Entry) {
	local := ui.NewMemo(func() bool { return d.saved.Get().has(e) })
	ui.Dynamic(func() {
		saved := local.Get()
		if d.batch.active.Get() {
			d.batchCard(e, saved)
			return
		}
		gameCard(e, saved, func() bool { return d.busy.Get() || d.center.pending(e) },
			func() { d.draw(d.lib, e, saved) },
			func() { d.copyID(e.ID) },
			func(source ui.Point) {
				if saved {
					mygo.Shell.ShowItemInFolder(d.lib.Path(e))
				} else if d.enqueue(e) {
					d.flyDownload(e, source, 1)
				}
			},
		)
	})
}
