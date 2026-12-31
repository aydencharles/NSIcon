package main

import (
	"bytes"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/line"
)

func TestNativeIconMotion(t *testing.T) {
	for _, glyph := range []*line.Icon{gridIcon, trayIcon, globeIcon, folderIcon, refreshIcon, downIcon, checkIcon, leftIcon, rightIcon} {
		t.Run(glyph.Name(), func(t *testing.T) {
			builds := 0
			tt := ui.NewTester(func() {
				builds++
				ui.Row().Children(func() {
					for range 2 {
						parent := ui.ButtonBase().Style(s.Width(100), s.Height(56), s.Justify(s.Start), s.PaddingLeft(6))
						parent.Children(func() {
							buttonIcon(parent, glyph, 40, func(bool) s.Color { return ink })
						})
					}
				})
			}, 200, 60)
			defer tt.Close()
			tt.Advance(time.Second)
			baseline := tt.Image()
			// The cursor stays outside the painted icon, in its parent's padding.
			over := ui.Point{X: 84, Y: 28}
			away := ui.Point{X: 84, Y: 59}
			tt.MoveTo(over)
			changed := false
			for range 12 {
				tt.Advance(32 * time.Millisecond)
				current := tt.Image()
				if !bytes.Equal(current.Pix, baseline.Pix) {
					changed = true
				}
				if !sameRegion(current, baseline, image.Rect(100, 0, 200, 60)) {
					t.Fatal("shared icon animation leaked into another button")
				}
			}
			if !changed {
				t.Fatal("no visible native animation")
			}
			tt.MoveTo(away)
			tt.Frame()
			tt.MoveTo(over)
			tt.Frame()
			tt.MoveTo(away)
			tt.Advance(3 * time.Second)
			if tt.FrameRequested() || !bytes.Equal(baseline.Pix, tt.Image().Pix) {
				t.Fatal("icon did not settle after repeated hover")
			}
			if builds != 1 {
				t.Fatalf("view built %d times", builds)
			}
			tt.SetReduceMotion(true)
			tt.MoveTo(over)
			tt.Advance(100 * time.Millisecond)
			if tt.FrameRequested() || !bytes.Equal(baseline.Pix, tt.Image().Pix) {
				t.Fatal("line icon animated with reduced motion")
			}
		})
	}
}

func sameRegion(a, b *image.RGBA, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		i, j := a.PixOffset(r.Min.X, y), a.PixOffset(r.Max.X, y)
		if !bytes.Equal(a.Pix[i:j], b.Pix[i:j]) {
			return false
		}
	}
	return true
}
