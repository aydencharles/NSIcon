package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
)

func (d *desktop) openFolder() {
	folder := filepath.Join(d.lib.Dir, "icons")
	err := os.MkdirAll(folder, 0755)
	if err == nil {
		err = mygo.Shell.OpenPath(folder)
	}
	if err != nil {
		d.notify("gui.openFailed", err)
	}
}

func (d *desktop) copyID(id string) {
	mygo.Clipboard.WriteText(id)
	d.notify("gui.copied", id)
}

func (d *desktop) sync(regions []string, done func(error)) {
	if d.syncBlocked() {
		return
	}
	d.busy.Set(true)
	d.notify("gui.syncing", regions[0])
	go func() {
		c, err := d.lib.Sync(d.ctx, strings.Join(regions, ","), "", func(region string) {
			d.window.Post(func() { d.notify("gui.syncing", region) })
		})
		var files *downloads
		if err == nil {
			files = scanSaved(d.lib, c)
		}
		d.window.Post(func() {
			d.busy.Set(false)
			defer done(err)
			if err != nil {
				d.notify("gui.syncFailed", err)
				return
			}
			d.scope.Set(allIcons)
			d.query.Set("")
			d.db.Set(c)
			d.saved.Set(files)
			d.notify("gui.complete", nil)
		})
	}()
}
