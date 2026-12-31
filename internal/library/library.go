// Package library owns the on-disk catalog and original icon files.
package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"nsicon/internal/catalog"
	"nsicon/internal/problem"
)

type Library struct {
	Dir    string
	client *http.Client
}

func New(dir string) *Library {
	return &Library{Dir: dir, client: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (l *Library) Load() (*catalog.Catalog, error) {
	f, err := os.Open(filepath.Join(l.Dir, "catalog.json"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var c catalog.Catalog
	if err := json.NewDecoder(f).Decode(&c); err != nil {
		return nil, err
	}
	if c.Version != catalog.Version || len(c.Entries) == 0 {
		return nil, problem.IncompatibleCatalog.New()
	}
	for _, e := range c.Entries {
		if !e.Valid() || !slices.Contains(c.Regions, e.Region) {
			return nil, problem.InvalidCatalogEntry.New()
		}
	}
	return &c, nil
}

func atomicWrite(path string, write func(io.Writer) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".nsicon-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = write(f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

// Sync replaces the catalog only after every requested region has been parsed.
func (l *Library) Sync(ctx context.Context, regions, sourceDir string, progress func(string)) (*catalog.Catalog, error) {
	names, err := catalog.Regions(regions)
	if err != nil {
		return nil, err
	}
	c := &catalog.Catalog{Version: catalog.Version, Regions: names}
	for _, region := range names {
		if progress != nil {
			progress(region)
		}
		var entries []catalog.Entry
		parse := func(r io.Reader) error {
			var err error
			entries, err = catalog.Parse(ctx, r, region)
			return err
		}
		if sourceDir != "" {
			f, openErr := os.Open(filepath.Join(sourceDir, region+".json"))
			if openErr != nil {
				return nil, openErr
			}
			err = parse(f)
			f.Close()
		} else {
			err = l.get(ctx, "https://raw.githubusercontent.com/blawar/titledb/master/"+region+".json", 5*time.Minute, parse)
		}
		if err != nil {
			return nil, problem.RegionSync.Wrap(err, region)
		}
		c.Entries = append(c.Entries, entries...)
	}
	c.Updated = time.Now().UTC()
	err = atomicWrite(filepath.Join(l.Dir, "catalog.json"), func(w io.Writer) error {
		if err := json.NewEncoder(w).Encode(c); err != nil {
			return err
		}
		return ctx.Err()
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (l *Library) get(ctx context.Context, url string, timeout time.Duration, read func(io.Reader) error) error {
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}
		var retry bool
		retry, err = l.attempt(ctx, url, timeout, read)
		if !retry || ctx.Err() != nil {
			break
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func (l *Library) attempt(ctx context.Context, url string, timeout time.Duration, read func(io.Reader) error) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("User-Agent", "nsicon/0.1")
	resp, err := l.client.Do(req)
	if err != nil {
		return true, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		status := resp.StatusCode
		return status == 408 || status == 429 || status >= 500, fmt.Errorf("HTTP %s (%s)", resp.Status, url)
	}
	err = read(resp.Body)
	return errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, context.DeadlineExceeded), err
}
