package main

import (
	"context"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

func view(lib *library.Library, initial *catalog.Catalog, loadErr error, draw artwork, options desktopOptions) {
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	first := loadErr == nil && len(initial.Entries) == 0 && firstVisit(lib.Dir)
	options.prefs = options.prefs.normalized()
	ui.Current().SetMotion(options.prefs.motion())
	d := &desktop{
		lib: lib, ctx: ctx, window: ui.Current(), draw: draw, options: options,
		settingsOpen: ui.NewSignal(false), settingsErr: ui.NewSignal[error](nil), pageSize: ui.NewSignal(options.prefs.PageSize),
		center: newDownloadCenter(), batch: newBatchSelection(), db: ui.NewSignal(initial), saved: ui.NewSignal(scanSaved(lib, initial)),
		attempt: ui.NewSignal[*syncAttempt](nil), modal: ui.NewSignal(first), guided: first,
		indexAlert: ui.NewSignal(loadErr != nil), scope: ui.NewSignal(allIcons), query: ui.NewSignal(""),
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
	d.indexErrorDialog(loadErr)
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
		d.batchBar(nil)
		message := "gui.noMatch"
		if len(db.Entries) == 0 {
			message = "gui.empty"
		} else if scope == downloaded && q == "" {
			message = "gui.noDownloads"
		}
		ui.Column().Style(stretch, s.Align(s.Center), s.Justify(s.Center), s.Gap(14)).Children(func() {
			if len(db.Entries) == 0 && (d.modal.Get() || d.busy.Get()) {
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
		items := results[start:min(start+pageSize, len(results))]
		d.batchBar(items)
		d.gallery(items)
		d.footer(len(results), n, pages, page.Set)
	})
}
