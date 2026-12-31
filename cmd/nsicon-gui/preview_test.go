package main

import (
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kubai087/kubai-icons/packages/mygo/line"

	"nsicon/internal/i18n"
	"nsicon/internal/library"
)

// Opt in to real, network-backed previews. The tester draws the MyGo view,
// excluding OS window controls, and never clicks a download or sync action.
func TestPreview(t *testing.T) {
	dir := os.Getenv("NSICON_PREVIEW_DIR")
	if dir == "" {
		t.Skip("set NSICON_PREVIEW_DIR to render previews")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	lib := library.New("../../data")
	db, err := lib.Load()
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTesterWith(func() { view(lib, db, nil, preview, desktopOptions{}) }, 1200, 800, ui.TesterOptions{Now: time.Now()})
	lang := i18n.Chinese
	if tag := os.Getenv("NSICON_PREVIEW_LANG"); tag != "" {
		lang = i18n.Match(tag)
	}
	tt.SetLocale(string(lang))
	defer tt.Close()
	capture := func(name string) {
		t.Helper()
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	settle := func(ticks int) {
		for range ticks {
			time.Sleep(50 * time.Millisecond)
			tt.Frame()
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	settle(95)
	capture("library")
	click(lang.T("batch.select"))
	tt.Advance(time.Second)
	page := db.Select("", "")
	saved := scanSaved(lib, db)
	picked := 0
	for i, e := range page[:min(len(page), pageSize)] {
		if i%2 == 0 && !saved.has(e) {
			click(lang.T("batch.item", e.Name, e.Region))
			picked++
		}
	}
	if picked == 0 {
		click(lang.T("batch.page"))
	}
	tt.MoveTo(ui.Point{X: 500, Y: 25})
	settle(12)
	tt.Advance(time.Second)
	capture("batch")
	tt.Resize(930, 590)
	tt.Advance(time.Second)
	capture("batch-compact")
	click(lang.T("gui.cancel"))
	tt.Advance(time.Second)
	settle(3)
	click(lang.T("gui.synced"))
	tt.Advance(650 * time.Millisecond)
	capture("index")
	click(lang.T("index.close"))
	tt.Advance(400 * time.Millisecond)
	click(lang.T("gui.sync"))
	tt.Advance(650 * time.Millisecond)
	capture("sync")
	click(lang.T("gui.cancel"))
	tt.Advance(400 * time.Millisecond)
	click(lang.T("settings.title"))
	tt.Advance(650 * time.Millisecond)
	capture("settings")
	click(lang.T("settings.close"))
	tt.Advance(400 * time.Millisecond)
	tt.Resize(1200, 800)
	click(lang.T("gui.downloaded"))
	settle(15)
	tt.Advance(500 * time.Millisecond)
	capture("downloaded")
	tt.Resize(930, 590)
	settle(3)
	capture("compact")
	if id := os.Getenv("NSICON_PREVIEW_ID"); id != "" {
		click(lang.T("gui.search"))
		tt.Type(id)
		settle(10)
		capture("regions")
	}
}

// TestMotionPreview encodes actual tester frames. Only this opt-in preview
// needs ffmpeg, and the application never invokes it.
func TestMotionPreview(t *testing.T) {
	output := os.Getenv("NSICON_MOTION_VIDEO")
	if output == "" {
		t.Skip("set NSICON_MOTION_VIDEO to export a silent MP4")
	}
	lib := library.New("../../data")
	db, err := lib.Load()
	if err != nil {
		t.Fatal(err)
	}
	const w, h = 1200, 800
	tt := ui.NewTester(func() { view(lib, db, nil, preview, desktopOptions{}) }, w, h)
	tt.SetLocale("zh-Hans")
	defer tt.Close()
	for range 90 {
		time.Sleep(50 * time.Millisecond)
		tt.Frame()
	}
	encodePreview(t, tt, output, w, h, 345, func(i int) error {
		var eventErr error
		switch i {
		case 22:
			eventErr = tt.Hover("打开目录")
		case 46:
			eventErr = tt.Hover("已下载")
		case 60:
			eventErr = tt.Click("已下载")
		case 113:
			eventErr = tt.Hover("同步索引")
		case 137:
			eventErr = tt.Click("同步索引")
		case 193:
			eventErr = tt.Hover("取消")
		case 214:
			eventErr = tt.Click("取消")
		case 245:
			eventErr = tt.Hover("全部图标")
		case 258:
			eventErr = tt.Click("全部图标")
		case 303:
			eventErr = tt.Hover("搜索")
		default:
			tt.Frame()
		}
		return eventErr
	})
}

// TestKubaiPreview uses the same buttonIcon as the app at a larger size.
// The tester hovers one control at a time. Kubai supplies every icon pose.
func TestKubaiPreview(t *testing.T) {
	output := os.Getenv("NSICON_ICON_VIDEO")
	if output == "" {
		t.Skip("set NSICON_ICON_VIDEO to export the icon showcase")
	}
	const w, h = 840, 530
	glyphs := []*line.Icon{folderIcon, refreshIcon, trayIcon, gridIcon, globeIcon, downIcon, leftIcon, checkIcon, rightIcon}
	labels := []string{"打开目录", "同步索引", "已下载", "全部图标", "地区", "下载原图", "上一页", "已保存", "下一页"}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(w), s.Height(h), s.Background(paper), s.TextColor(ink), s.Padding(28, 40), s.Gap(20)).Children(func() {
			ui.Row().Style(row).Children(func() {
				wordmark()
				ui.Box().Style(stretch)
				ui.Text("Kubai Icons  /  MyGo").Style(muted, s.FontSize(18))
			})
			ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(12)).Children(func() {
				for i, glyph := range glyphs {
					el := ui.ButtonBase().Label(labels[i]).Style(s.Height(130), s.Direction(s.Vertical), s.Gap(12), s.Background(rail), s.Radius(16), s.Hover(s.Background(tint), s.TextColor(red)), controlMotion)
					el.Children(func() {
						buttonIcon(el, glyph, 48, func(hover bool) s.Color {
							if hover {
								return red
							}
							return ink
						})
						ui.Text(labels[i]).Style(s.FontSize(16))
					})
				}
			})
		})
	}, w, h)
	defer tt.Close()
	encodePreview(t, tt, output, w, h, 450, func(i int) error {
		if i >= 12 && (i-12)%45 == 0 {
			index := (i - 12) / 45
			if index < len(labels) {
				return tt.Hover(labels[index])
			}
			tt.MoveTo(ui.Point{X: 10, Y: 10})
		} else {
			tt.Frame()
		}
		return nil
	})
}

func encodePreview(t *testing.T, tt *ui.Tester, output string, width, height, frames int, step func(int) error) {
	t.Helper()
	cmd := exec.Command("ffmpeg", "-loglevel", "error", "-y", "-f", "rawvideo", "-pix_fmt", "rgba", "-video_size", fmt.Sprintf("%dx%d", width, height), "-framerate", "60", "-i", "pipe:0", "-an", "-c:v", "libx264", "-preset", "veryfast", "-crf", "16", "-pix_fmt", "yuv420p", "-movflags", "+faststart", output)
	cmd.Stderr = os.Stderr
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		input.Close()
		if err := cmd.Wait(); err != nil {
			t.Error(err)
		}
	}()
	for i := range frames {
		if err := step(i); err != nil {
			t.Fatal(err)
		}
		if _, err := input.Write(tt.Image().Pix); err != nil {
			t.Fatal(err)
		}
	}
}
