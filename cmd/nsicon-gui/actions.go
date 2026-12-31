package main

import (
	"os"
	"path/filepath"
	"slices"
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
	if len(regions) == 0 || d.syncBlocked() {
		return
	}
	regions = slices.Clone(regions)
	d.attempt.Set(&syncAttempt{regions: regions})
	d.notify("gui.syncing", regions[0])
	go func() {
		c, err := d.lib.Sync(d.ctx, strings.Join(regions, ","), "", func(region string) {
			index := slices.Index(regions, region)
			if index > 0 {
				d.window.Post(func() {
					d.attempt.Set(&syncAttempt{regions: regions, current: index})
					d.notify("gui.syncing", region)
				})
			}
		})
		var files *downloads
		if err == nil {
			files = scanSaved(d.lib, c)
		}
		d.window.Post(func() {
			if done != nil {
				defer done(err)
			}
			if err != nil {
				d.attempt.Set(&syncAttempt{regions: regions, err: err})
				d.notify("gui.syncFailed", err)
				return
			}
			d.scope.Set(allIcons)
			d.query.Set("")
			d.db.Set(c)
			d.saved.Set(files)
			d.attempt.Set(nil)
			d.notify("gui.complete", nil)
		})
	}()
}
