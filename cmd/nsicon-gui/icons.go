package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/line"
)

var (
	mark        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 40"><rect x="1" y="5" width="16" height="16" rx="3"/><rect x="1" y="23" width="16" height="16" rx="3"/><rect x="19" y="23" width="16" height="16" rx="3"/><rect x="21" y="3" width="16" height="16" rx="3" transform="rotate(22 29 11)"/></svg>`))
	gridIcon    = line.LayoutGrid()
	trayIcon    = line.Download()
	globeIcon   = line.Globe()
	folderIcon  = line.Folder()
	refreshIcon = line.Sync()
	downIcon    = line.ArrowDown()
	checkIcon   = line.Check()
	leftIcon    = line.ChevronLeft()
	rightIcon   = line.ChevronRight()
)

// Trigger Kubai from the entire control (including its text and padding).
// Each call to View mounts a separate player, even for shared definitions.
func buttonIcon(button ui.Element, glyph *line.Icon, size float32, foreground func(hover bool) s.Color) {
	over := ui.NewSignal(false)
	button.OnHover(over.Set)
	color := ui.NewMemo(func() s.Color { return foreground(over.Get()) })
	glyph.View(ui.Current(), line.Options{Size: size, Ink: color, Hover: over, Still: true})
}

func standaloneIcon(glyph *line.Icon, size float32, color s.Color) {
	glyph.View(ui.Current(), line.Options{Size: size, Color: color})
}
