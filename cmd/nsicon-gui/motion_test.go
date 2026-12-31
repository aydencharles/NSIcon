package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

func motionView(t *testing.T) *ui.Tester {
	lib := library.New(t.TempDir())
	db := &catalog.Catalog{Regions: []string{"HK.zh", "US.en"}, Entries: []catalog.Entry{
		{ID: "01007EF00011E000", Region: "HK.zh", Name: "First"},
		{ID: "0100000000010000", Region: "US.en", Name: "Second"},
	}}
	tt := ui.NewTester(func() {
		view(lib, db, nil, func(_ *library.Library, _ catalog.Entry, _ bool) { ui.Box().Style(cover) }, languageChoice{})
	}, 930, 590)
	tt.SetLocale("zh-Hans")
	t.Cleanup(tt.Close)
	tt.Advance(time.Second)
	return tt
}

// Sample a strip in the left padding, clear of glyphs and labels. This
// checks the highlight actually travels, rather than testing config values.
func highlightY(t *testing.T, tt *ui.Tester) int {
	t.Helper()
	img := tt.Image()
	sum, n := 0, 0
	for y := 100; y < 440; y++ {
		c := img.RGBAAt(17, y)
		if int(c.R)-int(c.G) > 16 {
			sum += y
			n++
		}
	}
	if n < 20 {
		t.Fatalf("selection disappeared (%d visible rows)", n)
	}
	return sum / n
}

func TestSelectionMotion(t *testing.T) {
	tt := motionView(t)
	start := highlightY(t, tt)
	if err := tt.Click("US.en"); err != nil {
		t.Fatal(err)
	}
	var samples []int
	for range 7 {
		tt.Frame()
		samples = append(samples, highlightY(t, tt))
	}
	tt.Advance(time.Second)
	end := highlightY(t, tt)
	t.Log(start, samples, end)
	if samples[1] <= start || samples[1] >= end || samples[6] <= samples[1] {
		t.Fatal("highlight did not move between rows")
	}
	if err := tt.Click("全部图标"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("已下载"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if got := highlightY(t, tt); got < start+36 || got > start+42 {
		t.Fatalf("interrupted motion ended at %d", got)
	}
	tt.SetReduceMotion(true)
	if err := tt.Click("US.en"); err != nil {
		t.Fatal(err)
	}
	if got := highlightY(t, tt); got != end {
		t.Fatalf("reduced motion: %d, expected %d", got, end)
	}
}

func TestDialogMotion(t *testing.T) {
	tt := motionView(t)
	if err := tt.Click("同步索引"); err != nil {
		t.Fatal(err)
	}
	first, ok := tt.Find("同步索引设置")
	if !ok {
		t.Fatal("dialog missing")
	}
	tt.Advance(64 * time.Millisecond)
	mid, _ := tt.Find("同步索引设置")
	tt.Advance(time.Second)
	final, _ := tt.Find("同步索引设置")
	t.Log(first, mid, final)
	if !(first.W < mid.W && mid.W < final.W) {
		t.Fatal("dialog did not ease in")
	}
	shade := func() uint8 { return tt.Image().RGBAAt(10, 450).R }
	open := shade()
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.Find("开始同步"); ok {
		t.Fatal("closing dialog still interactive")
	}
	tt.Advance(75 * time.Millisecond)
	leaving := shade()
	tt.Advance(time.Second)
	closed := shade()
	t.Log(open, leaving, closed)
	if !(open < leaving && leaving < closed) {
		t.Fatal("backdrop did not fade out")
	}
}
