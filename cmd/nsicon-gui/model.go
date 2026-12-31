package main

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
	"nsicon/internal/library"
)

const (
	allIcons   = "all"
	downloaded = "downloaded"
)

type desktop struct {
	lib          *library.Library
	ctx          context.Context
	window       *ui.Context
	db           *ui.Signal[*catalog.Catalog]
	saved        *ui.Signal[*downloads]
	center       *downloadCenter
	batch        *batchSelection
	attempt      *ui.Signal[*syncAttempt]
	busy         *ui.Memo[bool]
	modal        *ui.Signal[bool]
	total        *ui.Memo[int]
	guided       bool
	indexAlert   *ui.Signal[bool]
	scope, query *ui.Signal[string]
	options      desktopOptions
	settingsOpen *ui.Signal[bool]
	settingsErr  *ui.Signal[error]
	pageSize     *ui.Signal[int]
	draw         artwork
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

func iconKey(e catalog.Entry) string { return e.Region + "/" + e.ID }

func (saved *downloads) has(e catalog.Entry) bool { return saved.paths[iconKey(e)] }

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
