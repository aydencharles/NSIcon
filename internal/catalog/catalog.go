// Package catalog parses TitleDB records and selects regional variants.
package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"
)

const Version = 1

var (
	regionPattern = regexp.MustCompile(`^[A-Z]{2}\.[a-z]{2}$`)
	idPattern     = regexp.MustCompile(`^0100[0-9A-F]{9}000$`)
	iconPattern   = regexp.MustCompile(`^https://img-eshop\.cdn\.nintendo\.net/i/[0-9a-fA-F]{64}\.jpg$`)
)

type Entry struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	IconURL string `json:"iconUrl"`
	Region  string `json:"region"`
}

type Catalog struct {
	Version int       `json:"version"`
	Updated time.Time `json:"updated"`
	Regions []string  `json:"regions"`
	Entries []Entry   `json:"entries"`
}

func ValidID(id string) bool         { return idPattern.MatchString(id) }
func ValidRegion(region string) bool { return regionPattern.MatchString(region) }

func (e Entry) Valid() bool {
	return ValidID(e.ID) && ValidRegion(e.Region) && iconPattern.MatchString(e.IconURL)
}

func Regions(input string) ([]string, error) {
	parts := strings.Split(input, ",")
	seen := make(map[string]bool)
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if !ValidRegion(part) || seen[part] {
			return nil, fmt.Errorf("地区无效或重复 %q，请使用 HK.zh,CN.zh,US.en 等格式", part)
		}
		parts[i], seen[part] = part, true
	}
	return parts, nil
}

// Parse streams a single region. The top-level keys are eShop IDs, not Title IDs.
func Parse(ctx context.Context, r io.Reader, region string) ([]Entry, error) {
	if !ValidRegion(region) {
		return nil, fmt.Errorf("地区无效 %q", region)
	}
	d := json.NewDecoder(r)
	token, err := d.Token()
	if err != nil {
		return nil, err
	}
	if token != json.Delim('{') {
		return nil, fmt.Errorf("TitleDB 顶层应为 JSON 对象")
	}
	var entries []Entry
	seen := make(map[string]bool)
	for d.More() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if _, err := d.Token(); err != nil {
			return nil, err
		}
		var e Entry
		if err := d.Decode(&e); err != nil {
			return nil, err
		}
		e.Region = region
		e.ID = strings.ToUpper(e.ID)
		if !e.Valid() || seen[e.ID] {
			continue
		}
		seen[e.ID] = true
		entries = append(entries, e)
	}
	if _, err := d.Token(); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, fmt.Errorf("TitleDB 末尾有多余数据")
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("没有找到带任天堂 CDN 图标的 Switch 应用")
	}
	return entries, nil
}

// Select keeps the first matching variant in sync order for each Title ID.
func (c *Catalog) Select(region, query string) []Entry {
	query = strings.ToLower(strings.TrimSpace(query))
	seen := make(map[string]bool)
	out := make([]Entry, 0)
	for _, e := range c.Entries {
		if seen[e.ID] || (region != "" && region != e.Region) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(e.Name), query) && !strings.Contains(strings.ToLower(e.ID), query) {
			continue
		}
		seen[e.ID] = true
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
