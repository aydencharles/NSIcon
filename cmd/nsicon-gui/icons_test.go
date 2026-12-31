package main

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/line"
)

func TestBundleKeepsNativeDockIcon(t *testing.T) {
	err := setDockIcon("/Applications/NSIcon.app/Contents/MacOS/nsicon-gui", func([]byte) error {
		t.Fatal("runtime override removed the system icon frame")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestStandaloneDockIcon(t *testing.T) {
	rejected := errors.New("Dock rejected icon")
	err := setDockIcon("/tmp/bin/nsicon-gui", func(data []byte) error {
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds() != image.Rect(0, 0, 512, 512) {
			t.Fatalf("unexpected Dock icon bounds: %v", img.Bounds())
		}
		if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
			t.Error("expected transparent corners")
		}
		for _, p := range []image.Point{{256, 70}, {70, 256}, {256, 442}, {442, 256}} {
			r, g, b, a := img.At(p.X, p.Y).RGBA()
			if a != 0xffff || min(r, g, b) < 0xe000 {
				t.Errorf("missing light background at %v", p)
			}
		}
		front, back := false, false
		for y := 0; y < 512; y += 16 {
			for x := 0; x < 512; x += 16 {
				r, g, b, a := img.At(x, y).RGBA()
				front = front || (a == 0xffff && r > 0xc000 && max(g, b) < 0x8000)
				back = back || (a == 0xffff && b > 0xc000 && max(r, g) < 0x8000)
			}
		}
		if !front || !back {
			t.Error("missing red or blue card")
		}
		return rejected
	})
	if !errors.Is(err, rejected) {
		t.Fatalf("expected Dock error, got %v", err)
	}
}

func TestNativeIconMotion(t *testing.T) {
	for _, glyph := range []*line.Icon{gridIcon, batchIcon, trayIcon, globeIcon, folderIcon, refreshIcon, downIcon, checkIcon, leftIcon, rightIcon} {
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
