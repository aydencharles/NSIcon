package main

import (
	"context"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

func view(lib *library.Library, initial *catalog.Catalog, status *notice, draw artwork, options desktopOptions) {
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	first := len(initial.Entries) == 0 && firstVisit(lib.Dir)
	options.prefs = options.prefs.normalized()
	ui.Current().SetMotion(options.prefs.motion())
	d := &desktop{
		lib: lib, ctx: ctx, window: ui.Current(), draw: draw, options: options,
		settingsOpen: ui.NewSignal(false), settingsErr: ui.NewSignal[error](nil), pageSize: ui.NewSignal(options.prefs.PageSize),
		center: newDownloadCenter(), db: ui.NewSignal(initial), saved: ui.NewSignal(scanSaved(lib, initial)),
		attempt: ui.NewSignal[*syncAttempt](nil), modal: ui.NewSignal(first), guided: first,
		status: ui.NewSignal(status), scope: ui.NewSignal(allIcons), query: ui.NewSignal(""),
	}
	d.busy = ui.NewMemo(func() bool {
		a := d.attempt.Get()
		return a != nil && a.err == nil
	})
	d.total = ui.NewMemo(func() int { return len(d.db.Get().Select("", "")) })
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(paper), s.TextColor(ink), s.FontSize(14)).Children(func() {
		d.sidebar()
		ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(border))
		// Passive content moves the window. MyGo gives controls first chance at a press.
		ui.Column().DragWindow().Style(stretch, s.Height(s.Fill), s.PaddingX(gutter)).Children(func() {
			d.header()
			ui.Dynamic(d.results)
		})
	})
	d.downloadFlights()
	d.downloadDialog()
	d.syncDialog()
	d.settingsDialog()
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
		message := "gui.noMatch"
		if len(db.Entries) == 0 {
			message = "gui.empty"
		} else if scope == downloaded && q == "" {
			message = "gui.noDownloads"
		}
		ui.Column().Style(stretch, s.Align(s.Center), s.Justify(s.Center), s.Gap(14)).Children(func() {
			if len(db.Entries) == 0 && d.modal.Get() {
				return
			}
			if len(db.Entries) == 0 && d.busy.Get() {
				ui.Spinner().Label(tr("gui.busy")).Style(s.Width(36), s.Height(36), s.TextColor(red))
				ui.Text(d.statusText).Style(s.FontSize(16), s.TextColor(secondary))
				return
			}
			standaloneIcon(gridIcon, 42, stroke)
			ui.Text(tr(message)).Style(s.FontSize(16), s.TextColor(secondary))
			if len(db.Entries) == 0 {
				actionButton(tr("welcome.reopen"), nil, false, func() { d.openSetup(true) }).Disabled(d.busy)
			}
		})
		d.footer(0, 0, 0, nil)
		return
	}
	page := ui.NewSignal(1)
	pageSize := d.pageSize.Get()
	pages := (len(results) + pageSize - 1) / pageSize
	ui.Dynamic(func() {
		n := page.Get()
		start := (n - 1) * pageSize
		d.gallery(results[start:min(start+pageSize, len(results))])
		d.footer(len(results), n, pages, page.Set)
	})
}
