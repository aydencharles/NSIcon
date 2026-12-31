package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"nsicon/internal/catalog"
)

func (d *desktop) openFolder() {
	folder := filepath.Join(d.lib.Dir, "icons")
	err := os.MkdirAll(folder, 0755)
	if err == nil {
		err = mygo.Shell.OpenPath(folder)
	}
	if err != nil {
		d.status.Set(err.Error())
	}
}

func (d *desktop) copyID(id string) {
	mygo.Clipboard.WriteText(id)
	d.status.Set("已复制 " + id)
}

func (d *desktop) sync(regions string) {
	d.busy.Set(true)
	go func() {
		c, err := d.lib.Sync(d.ctx, regions, "", func(region string) {
			d.window.Post(func() { d.status.Set("正在同步 " + region + " …") })
		})
		var files *downloads
		if err == nil {
			files = scanSaved(d.lib, c)
		}
		d.window.Post(func() {
			d.busy.Set(false)
			if err != nil {
				d.status.Set("同步失败 · " + err.Error())
				return
			}
			d.scope.Set(allIcons)
			d.query.Set("")
			d.db.Set(c)
			d.saved.Set(files)
			d.status.Set("同步完成 · " + strings.Join(c.Regions, " / "))
		})
	}()
}

func (d *desktop) save(e catalog.Entry) {
	d.busy.Set(true)
	d.status.Set("正在下载 " + e.Name)
	go func() {
		_, err := d.lib.Save(d.ctx, e, false)
		d.window.Post(func() {
			d.busy.Set(false)
			if err != nil {
				d.status.Set("下载失败 · " + err.Error())
				return
			}
			files := d.saved.Peek()
			if !files.has(e) {
				files.paths[e.Region+"/"+e.ID] = true
				files.entries = append(files.entries, e)
				d.saved.Notify()
			}
			d.status.Set("已保存 " + d.lib.Path(e))
		})
	}()
}
