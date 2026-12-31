package main

import (
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

func emptyView(lib *library.Library) *ui.Tester {
	return ui.NewTester(func() {
		view(lib, &catalog.Catalog{}, nil, func(_ *library.Library, _ catalog.Entry, _ bool) { ui.Box().Style(cover) }, desktopOptions{})
	}, 930, 590)
}

func clickGuide(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("%s: %v %q", label, err, tt.Texts())
	}
	tt.Advance(500 * time.Millisecond)
}

func TestWelcomeFirstVisit(t *testing.T) {
	lib := library.New(filepath.Join(t.TempDir(), "new"))
	tt := emptyView(lib)
	tt.SetLocale("zh-Hans")
	tt.Advance(time.Second)
	if !tt.HasText("欢迎使用 NSIcon") {
		t.Fatal(tt.Texts())
	}
	clickGuide(t, tt, "稍后再说")
	if tt.HasText("欢迎使用 NSIcon") {
		t.Fatal("welcome still visible")
	}
	tt.Close()
	tt = emptyView(lib)
	defer tt.Close()
	tt.SetLocale("en")
	if tt.HasText("Welcome to NSIcon") {
		t.Fatal("welcome repeated")
	}
	clickGuide(t, tt, "Show welcome guide")
	clickGuide(t, tt, "Choose regions")
	if !tt.Checked("United States · English") {
		t.Fatal(tt.Texts())
	}
	clickGuide(t, tt, "Hong Kong · Traditional Chinese")
	clickGuide(t, tt, "Selected (2)")
	if tt.HasText("Japan") {
		t.Fatal("unselected regions visible in selection")
	}
	clickGuide(t, tt, "Show all")
	clickGuide(t, tt, "Preferred region")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !tt.HasText("Hong Kong · Traditional Chinese") {
		t.Fatal("wrong preference", tt.Texts())
	}
	clickGuide(t, tt, "Back")
	tt.SetLocale("zh-Hans")
	clickGuide(t, tt, "选择地区")
	if !tt.Checked("美国 · 英语") || !tt.Checked("中国香港 · 繁体中文") {
		t.Fatal(tt.Texts())
	}
	clickGuide(t, tt, "美国 · 英语")
	clickGuide(t, tt, "中国香港 · 繁体中文")
	if !tt.HasText("请至少选择一个地区。") {
		t.Fatal(tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	clickGuide(t, tt, "同步索引")
	if !tt.HasText("开始同步") {
		t.Fatal(tt.Texts())
	}
	if _, err := os.Stat(filepath.Join(lib.Dir, "catalog.json")); !os.IsNotExist(err) {
		t.Fatal("should not sync on dismissal or bad input")
	}
}

func TestWelcomePreview(t *testing.T) {
	dir := os.Getenv("NSICON_WELCOME_PREVIEW")
	if dir == "" {
		t.Skip("set NSICON_WELCOME_PREVIEW to render first launch")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	tt := emptyView(library.New(t.TempDir()))
	defer tt.Close()
	capture := func(name string) {
		t.Helper()
		tt.Advance(time.Second)
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	tt.SetLocale("zh-Hans")
	capture("welcome")
	tt.SetLocale("en")
	tt.SetDark(true)
	capture("welcome-en-dark")
	tt.SetDark(false)
	tt.Resize(1200, 800)
	capture("welcome-en")
	tt.Resize(930, 590)
	clickGuide(t, tt, "Choose regions")
	capture("regions-en")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	tt.SetLocale("zh-Hans")
	clickGuide(t, tt, "查看使用引导")
	clickGuide(t, tt, "选择地区")
	clickGuide(t, tt, "美国 · 英语")
	capture("regions")
}

func TestWelcomeSkipsExistingLibrary(t *testing.T) {
	for _, valid := range []bool{true, false} {
		lib := library.New(t.TempDir())
		db := &catalog.Catalog{}
		if valid {
			db.Entries = []catalog.Entry{{ID: "01007EF00011E000", Region: "HK.zh", Name: "Existing"}}
		} else if err := os.WriteFile(filepath.Join(lib.Dir, "catalog.json"), []byte("broken"), 0600); err != nil {
			t.Fatal(err)
		}
		var loadErr error
		if !valid {
			_, loadErr = lib.Load()
		}
		tt := ui.NewTester(func() {
			view(lib, db, loadErr, func(_ *library.Library, _ catalog.Entry, _ bool) { ui.Box().Style(cover) }, desktopOptions{})
		}, 930, 590)
		tt.SetLocale("en")
		if tt.HasText("Welcome to NSIcon") {
			t.Fatal("existing library was treated as first launch")
		}
		if !valid {
			tt.Advance(time.Second)
			if !tt.HasText("Couldn’t load the catalog") {
				t.Fatal("missing recovery dialog", tt.Texts())
			}
			clickGuide(t, tt, "Choose regions")
			if !tt.HasText("Start sync") {
				t.Fatal("missing region picker after load failure", tt.Texts())
			}
		}
		tt.Close()
		if _, err := os.Stat(filepath.Join(lib.Dir, ".welcome-seen")); !os.IsNotExist(err) {
			t.Fatal("existing library changed")
		}
	}
}

type titleDBTransport func(*http.Request) (*http.Response, error)

func (f titleDBTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func awaitGuide(t *testing.T, tt *ui.Tester, want string) {
	t.Helper()
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
		tt.Frame()
		if strings.Contains(strings.Join(tt.Texts(), "|"), want) {
			tt.Advance(time.Second)
			return
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatalf("missing %q in %q", want, tt.Texts())
}

// Block the first request so progress and background dismissal are deterministic.
func TestWelcomeSync(t *testing.T) {
	for _, mode := range []string{"retry", "background"} {
		t.Run(mode, func(t *testing.T) {
			lib := library.New(t.TempDir())
			var calls atomic.Int32
			release := make(chan struct{})
			prev := http.DefaultTransport
			defer func() { http.DefaultTransport = prev }()
			http.DefaultTransport = titleDBTransport(func(req *http.Request) (*http.Response, error) {
				if req.URL.Host != "raw.githubusercontent.com" || !strings.HasSuffix(req.URL.Path, "/US.en.json") {
					t.Errorf("unexpected request %s", req.URL)
				}
				body := `{"1":{"id":"01007EF00011E000","name":"Test game","iconUrl":"https://img-eshop.cdn.nintendo.net/i/` + strings.Repeat("a", 64) + `.jpg"}}`
				if calls.Add(1) == 1 {
					select {
					case <-release:
					case <-req.Context().Done():
						return nil, req.Context().Err()
					}
					if mode == "retry" {
						body = "{}"
					}
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			tt := emptyView(lib)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Advance(time.Second)
			clickGuide(t, tt, "Choose regions")
			if calls.Load() != 0 {
				t.Fatal("sync started before confirmation")
			}
			clickGuide(t, tt, "Start sync")
			awaitGuide(t, tt, "Continue in background")
			if mode == "background" {
				clickGuide(t, tt, "Continue in background")
			}
			close(release)
			if mode == "retry" {
				awaitGuide(t, tt, "Try again")
				if !tt.Checked("United States · English") {
					t.Fatal("selection lost")
				}
				clickGuide(t, tt, "Try again")
				awaitGuide(t, tt, "Your catalog is ready")
				clickGuide(t, tt, "Browse icons")
			}
			awaitGuide(t, tt, "Test game")
			if tt.HasText("Browse icons") {
				t.Fatal("dialog reopened after background sync")
			}
			if db, err := lib.Load(); err != nil || len(db.Entries) != 1 {
				t.Fatalf("catalog was not saved: %v", err)
			}
		})
	}
}
