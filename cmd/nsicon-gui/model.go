package main

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

const (
	allIcons   = "全部图标"
	downloaded = "已下载"
)

type desktop struct {
	lib                  *library.Library
	ctx                  context.Context
	window               *ui.Context
	db                   *ui.Signal[*catalog.Catalog]
	saved                *ui.Signal[*downloads]
	busy, modal          *ui.Signal[bool]
	status, scope, query *ui.Signal[string]
	draw                 artwork
}

type downloads struct {
	entries []catalog.Entry
	paths   map[string]bool
}

// Keep both regional variants of an ID, even when only one is the preferred result.
func scanSaved(lib *library.Library, db *catalog.Catalog) *downloads {
	found := &downloads{paths: map[string]bool{}}
	for _, region := range db.Regions {
		if !catalog.ValidRegion(region) {
			continue
		}
		files, _ := os.ReadDir(filepath.Join(lib.Dir, "icons", region))
		for _, file := range files {
			id, ok := strings.CutSuffix(file.Name(), ".jpg")
			if ok && catalog.ValidID(id) && file.Type().IsRegular() {
				if info, err := file.Info(); err == nil && info.Size() > 0 {
					found.paths[region+"/"+id] = true
				}
			}
		}
	}
	for _, e := range db.Entries {
		if found.has(e) {
			found.entries = append(found.entries, e)
		}
	}
	return found
}

func (saved *downloads) has(e catalog.Entry) bool { return saved.paths[e.Region+"/"+e.ID] }

func (saved *downloads) search(q string) []catalog.Entry {
	q = strings.ToLower(strings.TrimSpace(q))
	var result []catalog.Entry
	for _, e := range saved.entries {
		if strings.Contains(strings.ToLower(e.Name), q) || strings.Contains(strings.ToLower(e.ID), q) {
			result = append(result, e)
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func regionName(code string) string {
	switch code {
	case "HK.zh":
		return "中国香港"
	case "CN.zh":
		return "中国大陆"
	case "US.en":
		return "美国"
	case "JP.ja":
		return "日本"
	case "TW.zh":
		return "中国台湾"
	case "KR.ko":
		return "韩国"
	case "GB.en":
		return "英国"
	default:
		return code
	}
}

func count(n int) string {
	text := strconv.Itoa(n)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}

// One-based values, with zero marking an omitted range.
func pageNumbers(current, pages int) []int {
	if pages < 1 {
		return nil
	}
	if pages == 1 {
		return []int{1}
	}
	left := max(2, min(current-1, pages-2))
	right := min(pages-1, max(current+1, 3))
	out := []int{1}
	if left > 2 {
		out = append(out, 0)
	}
	for n := left; n <= right; n++ {
		out = append(out, n)
	}
	if right < pages-1 {
		out = append(out, 0)
	}
	return append(out, pages)
}
