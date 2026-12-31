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
	"nsicon/internal/command"
	"nsicon/internal/i18n"
	"nsicon/internal/library"
)

func inAppBundle(exe string) bool {
	return strings.HasSuffix(filepath.ToSlash(exe), ".app/Contents/MacOS/nsicon-gui")
}

// Finder does not start an app in its project directory. A local build in
// bin shares the CLI's project data; installed copies use Application Support.
func defaultDir() string {
	exe, err := os.Executable()
	if err == nil && inAppBundle(exe) {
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
	flags := command.New("nsicon-gui", i18n.Environment())
	dir := flags.String("dir", defaultDir(), "app.dir")
	if err := flags.Parse(os.Args[1:]); err != nil {
		if err == flag.ErrHelp {
			flags.Help(os.Stdout)
			return
		}
		log.Fatal(flags.Lang.T("app.error", err.Error()))
	}
	if flags.NArg() > 0 {
		log.Fatal(flags.Lang.T("app.extra", flags.Arg(0)))
	}

	// MYGO_LOCALE is a one-run override, leaving the saved choice intact.
	if flags.Explicit || os.Getenv("NSICON_LANG") != "" {
		if err := os.Setenv("MYGO_LOCALE", platformTag(flags.Lang)); err != nil {
			log.Fatal(err)
		}
	}
	mygo.App.SetLanguages("en", simplified)
	root, err := filepath.Abs(*dir)
	if err != nil {
		log.Fatal(err)
	}
	configDir, configErr := os.UserConfigDir()
	settingsPath := filepath.Join(configDir, "NSIcon", "preferences.json")
	desktopConfig := desktopOptions{
		setLanguage: mygo.App.SetLocale, setTheme: mygo.Theme.SetSource,
		save: func(p preferences) error {
			if configErr != nil {
				return configErr
			}
			return savePreferences(settingsPath, p)
		},
	}
	if configErr == nil {
		desktopConfig.prefs = loadPreferences(settingsPath)
	}
	mygo.Theme.SetSource(desktopConfig.prefs.normalized().Theme)
	lib := library.New(root)
	initial, err := lib.Load()
	var status *notice
	if err != nil {
		initial = &catalog.Catalog{}
		status = &notice{key: "gui.firstSync"}
		if !os.IsNotExist(err) {
			status = &notice{key: "gui.loadFailed", value: err}
		}
	}
	mygo.App.WhenReady(func() {
		title := func(tag string) string { return i18n.Match(tag).T("gui.title") }
		options := mygo.WindowOptions{
			Title: title(mygo.App.Locale()),
			Width: 1200, Height: 800, MinWidth: 930, MinHeight: 590,
			Content: ui.View(func() {
				desktopConfig.language = mygo.App.ChosenLocale()
				view(lib, initial, status, preview, desktopConfig)
			}),
		}
		if runtime.GOOS == "darwin" {
			options.TitleBarStyle = mygo.TitleBarHidden
			exe, _ := os.Executable()
			if err := setDockIcon(exe, mygo.App.Dock.SetIcon); err != nil {
				log.Print(i18n.Match(mygo.App.Locale()).T("gui.dockFailed", err.Error()))
			}
		}
		window := mygo.NewWindow(options)
		off := mygo.App.OnLocaleChanged(func(tag string) { window.SetTitle(title(tag)) })
		window.OnClosed(off)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
