package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/draw"
	"image/png"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/line"
)

//go:embed assets/nsicon.svg
var markSVG []byte

var (
	mark           = ui.MustParseSVG(markSVG)
	gridIcon       = line.LayoutGrid()
	trayIcon       = line.ImageCheck()
	centerIcon     = line.Download()
	batchIcon      = line.ListChecks()
	globeIcon      = line.Globe()
	folderIcon     = line.Folder()
	refreshIcon    = line.Sync()
	indexAddIcon   = line.DatabasePlus()
	indexReadyIcon = line.DatabaseCheck()
	warningIcon    = line.TriangleAlert()
	retryIcon      = line.RotateCw()
	downIcon       = line.ArrowDown()
	checkIcon      = line.Check()
	leftIcon       = line.ChevronLeft()
	rightIcon      = line.ChevronRight()
	searchIcon     = line.Search()
	nextIcon       = line.ArrowRight()
	settingsIcon   = line.Settings()
	generalIcon    = line.Sliders()
	infoIcon       = line.Info()
	closeIcon      = line.X()
)

// A runtime PNG replaces the entire native Dock tile, including its frame.
// Let AppKit render the bundle icon. Only standalone builds need a backing.
func setDockIcon(exe string, set func([]byte) error) error {
	if inAppBundle(exe) {
		return nil
	}
	plate := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512">
		<rect x="49" y="49" width="414" height="414" rx="94" fill="#F4F4F6" stroke="#DEDEE3" stroke-width="2"/>
	</svg>`))
	tile := plate.Image(512, 512, nil)
	draw.Draw(tile, image.Rect(82, 82, 430, 430), mark.Image(348, 348, nil), image.Point{}, draw.Over)
	var data bytes.Buffer
	if err := png.Encode(&data, tile); err != nil {
		return err
	}
	return set(data.Bytes())
}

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
