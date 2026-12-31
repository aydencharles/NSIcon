package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/i18n"
	"nsicon/internal/library"
)

// Each request waits for an explicit response or cancellation.
func controlledDownloads(t *testing.T) chan []byte {
	t.Helper()
	responses := make(chan []byte, 4)
	prev := http.DefaultTransport
	http.DefaultTransport = titleDBTransport(func(req *http.Request) (*http.Response, error) {
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case data := <-responses:
			return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
		}
	})
	t.Cleanup(func() { http.DefaultTransport = prev })
	return responses
}

func TestDownloadCenter(t *testing.T) {
	responses := controlledDownloads(t)
	lib := library.New(t.TempDir())
	db := &catalog.Catalog{Regions: []string{"HK.zh"}}
	for i := range 3 {
		db.Entries = append(db.Entries, catalog.Entry{Region: "HK.zh", ID: fmt.Sprintf("0100%09X000", i), Name: fmt.Sprintf("Icon %d", i),
			IconURL: "https://img-eshop.cdn.nintendo.net/i/" + strings.Repeat("a", 64) + ".jpg"})
	}
	tt := ui.NewTester(func() {
		view(lib, db, nil, func(_ *library.Library, e catalog.Entry, _ bool) {
			ui.Box().Label("art "+e.Name).Style(cover, s.Background(soft))
		}, desktopOptions{})
	}, 930, 590)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Advance(time.Second)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 3 {
		click("Download " + db.Entries[i].ID)
	}
	if tt.HasText("Downloading") || tt.HasText("Working") {
		t.Fatal("download status leaked into the gallery")
	}
	start, _ := tt.Find("art Icon 2")
	tt.Advance(210 * time.Millisecond)
	mid, _ := tt.Find("art Icon 2")
	tt.Advance(time.Second)
	end, _ := tt.Find("art Icon 2")
	if !(mid.X < start.X && mid.W < end.W && end.W > 90) {
		t.Fatalf("flight did not move and finish: %v, %v, %v", start, mid, end)
	}
	clickGuide(t, tt, "Download center")
	tt.SetLocale(simplified)
	if !tt.HasExactText("下载中") || !tt.HasExactText("等待中") {
		t.Fatal(tt.Texts())
	}
	tt.SetLocale("en")
	if !tt.HasText("Pending 3") || !tt.HasExactText("Queued") || !tt.HasExactText("Downloading") {
		t.Fatal(tt.Texts())
	}
	// Cancel the running request. The next request fails and the third succeeds.
	click("Cancel")
	awaitGuide(t, tt, "Canceled")
	responses <- []byte("corrupt")
	awaitGuide(t, tt, "Failed 1")
	var jpegData bytes.Buffer
	if err := jpeg.Encode(&jpegData, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	responses <- jpegData.Bytes()
	awaitGuide(t, tt, "Completed 1")
	clickGuide(t, tt, "Clear finished")
	if !tt.HasExactText("Failed") || tt.HasExactText("Canceled") {
		t.Fatal(tt.Texts())
	}
	clickGuide(t, tt, "Try again")
	responses <- jpegData.Bytes()
	awaitGuide(t, tt, "Show file")
	clickGuide(t, tt, "Clear finished")
	if !tt.HasText("No downloads yet") {
		t.Fatal(tt.Texts())
	}
	clickGuide(t, tt, "Close download center")
	clickGuide(t, tt, "Downloaded")
	if !tt.HasText("Icon 1") || !tt.HasText("Icon 2") || tt.HasText("Icon 0") {
		t.Fatal(tt.Texts())
	}
	if _, err := os.Stat(lib.Path(db.Entries[1])); err != nil {
		t.Fatal(err)
	}
	clickGuide(t, tt, "All icons")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	click("Download " + db.Entries[0].ID)
	if r, _ := tt.Find("art Icon 0"); r.W < 90 {
		t.Fatal("motion not reduced")
	}
	responses <- jpegData.Bytes()
	awaitGuide(t, tt, "Saved "+db.Entries[0].ID)
}

// Render the real controls with a temporary library and locally saved JPEGs.
// The tester clock and the response channel make the video independent of CDN speed.
func TestDownloadPreview(t *testing.T) {
	dir := os.Getenv("NSICON_DOWNLOAD_PREVIEW")
	if dir == "" {
		t.Skip("set NSICON_DOWNLOAD_PREVIEW to render download center motion")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	original := library.New("../../data")
	db, err := original.Load()
	if err != nil {
		t.Fatal(err)
	}
	db.Entries = scanSaved(original, db).entries
	entries := db.Select("", "")
	if len(entries) < 3 {
		t.Fatal("need at least three locally saved titles")
	}
	files := map[string][]byte{}
	for _, e := range entries {
		files[e.ID], err = os.ReadFile(original.Path(e))
		if err != nil {
			t.Fatal(err)
		}
	}
	responses := controlledDownloads(t)
	lib := library.New(t.TempDir())
	const w, h = 1080, 680
	tt := ui.NewTester(func() {
		view(lib, db, nil, func(_ *library.Library, e catalog.Entry, _ bool) {
			img, err := ui.DecodeBitmapScaled(files[e.ID], 360)
			if err != nil {
				t.Fatal(err)
			}
			ui.Box().Style(cover).Children(func() {
				ui.Image(img).Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(artRadius))
			})
		}, desktopOptions{})
	}, w, h)
	defer tt.Close()
	lang := i18n.Chinese
	if tag := os.Getenv("NSICON_PREVIEW_LANG"); tag != "" {
		lang = i18n.Match(tag)
	}
	tt.SetLocale(platformTag(lang))
	tt.Advance(time.Second)
	encodePreview(t, tt, filepath.Join(dir, "downloads.mp4"), w, h, 270, func(i int) error {
		tt.Frame()
		switch i {
		case 10, 35, 60:
			return tt.Click(lang.T("gui.download", entries[(60-i)/25].ID))
		case 108:
			return tt.Click(lang.T("downloads.title"))
		case 142, 176, 209:
			index := map[int]int{142: 2, 176: 1, 209: 0}[i]
			responses <- files[entries[index].ID]
		case 155, 195:
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("center-%d.png", i)))
			if err != nil {
				return err
			}
			defer f.Close()
			return png.Encode(f, tt.Image())
		case 244:
			return tt.Click(lang.T("downloads.close"))
		}
		return nil
	})
}
