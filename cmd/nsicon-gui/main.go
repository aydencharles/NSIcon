package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

// Finder does not start an app in its project directory. A local build in
// bin shares the CLI's project data; installed copies use Application Support.
func defaultDir() string {
	exe, err := os.Executable()
	if err == nil && strings.HasSuffix(filepath.ToSlash(exe), ".app/Contents/MacOS/nsicon-gui") {
		bin := filepath.Clean(filepath.Join(filepath.Dir(exe), "../../.."))
		if filepath.Base(bin) == "bin" {
			return filepath.Join(filepath.Dir(bin), "data")
		}
		if root, err := os.UserConfigDir(); err == nil {
			return filepath.Join(root, "NSIcon", "data")
		}
	}
	return "data"
}

func main() {
	dir := flag.String("dir", defaultDir(), "索引与图标目录")
	flag.Parse()
	root, err := filepath.Abs(*dir)
	if err != nil {
		log.Fatal(err)
	}
	lib := library.New(root)
	initial, err := lib.Load()
	status := ""
	if err != nil {
		initial = &catalog.Catalog{}
		status = "请先同步索引"
		if !os.IsNotExist(err) {
			status = err.Error()
		}
	}
	mygo.App.WhenReady(func() {
		options := mygo.WindowOptions{
			Title: "NS Game Icon Downloader",
			Width: 1200, Height: 800, MinWidth: 930, MinHeight: 590,
			Content: ui.View(func() { view(lib, initial, status, preview) }),
		}
		if runtime.GOOS == "darwin" {
			options.TitleBarStyle = mygo.TitleBarHidden
			options.TitleBarHeight = 40
		}
		mygo.NewWindow(options)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
