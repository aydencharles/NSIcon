package main

import (
	"context"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

func view(lib *library.Library, initial *catalog.Catalog, status string, draw artwork) {
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	d := &desktop{
		lib: lib, ctx: ctx, window: ui.Current(), draw: draw,
		db: ui.NewSignal(initial), saved: ui.NewSignal(scanSaved(lib, initial)),
		busy: ui.NewSignal(false), modal: ui.NewSignal(false),
		status: ui.NewSignal(status), scope: ui.NewSignal(allIcons), query: ui.NewSignal(""),
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(paper), s.TextColor(ink), s.FontSize(14)).Children(func() {
		d.sidebar()
		ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(border))
		ui.Column().Style(stretch, s.Height(s.Fill), s.PaddingX(gutter)).Children(func() {
			d.header()
			ui.Dynamic(d.results)
		})
	})
	d.syncDialog()
}

func (d *desktop) results() {
	scope, q := d.scope.Get(), d.query.Get()
	db := d.db.Get()
	var results []catalog.Entry
	if scope == downloaded {
		results = d.saved.Get().search(q)
	} else {
		region := scope
		if scope == allIcons {
			region = ""
		}
		results = db.Select(region, q)
	}
	if len(results) == 0 {
		message := "没有符合条件的图标"
		if len(db.Entries) == 0 {
			message = "点击「同步索引」，载入 TitleDB 游戏列表"
		} else if scope == downloaded && q == "" {
			message = "尚未下载图标"
		}
		ui.Column().Style(stretch, s.Align(s.Center), s.Justify(s.Center), s.Gap(14)).Children(func() {
			standaloneIcon(gridIcon, 42, stroke)
			ui.Text(message).Style(s.FontSize(16), s.TextColor(secondary))
		})
		d.footer(0, 0, 0, nil)
		return
	}
	page := ui.NewSignal(1)
	pages := (len(results) + pageSize - 1) / pageSize
	ui.Dynamic(func() {
		n := page.Get()
		start := (n - 1) * pageSize
		d.gallery(results[start:min(start+pageSize, len(results))])
		d.footer(len(results), n, pages, page.Set)
	})
}
