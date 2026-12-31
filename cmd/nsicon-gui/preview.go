package main

import (
	"context"
	"os"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

type artwork func(*library.Library, catalog.Entry, bool)

func preview(lib *library.Library, e catalog.Entry, saved bool) {
	if !saved {
		netimage.Image(e.IconURL, netimage.Options{MaxSide: 460}).Style(cover)
		return
	}
	local := ui.NewAsync(nil, func(ctx context.Context, _ int) (*ui.Bitmap, error) {
		data, err := os.ReadFile(lib.Path(e))
		if err != nil || ctx.Err() != nil {
			return nil, nil
		}
		image, _ := ui.DecodeBitmapScaled(data, 460)
		return image, nil
	})
	ui.Box().Style(cover, s.Background(s.Palette.Surface), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Dynamic(func() {
			if img := local.Get(); img != nil {
				ui.Image(img).Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(artRadius))
			} else {
				ui.Text(tr("gui.previewFailed")).Style(muted)
			}
		})
	})
}
