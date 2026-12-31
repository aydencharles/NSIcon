package main

import (
	_ "embed"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/line"
)

//go:embed assets/nsicon.svg
var markSVG []byte

var (
	mark        = ui.MustParseSVG(markSVG)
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
