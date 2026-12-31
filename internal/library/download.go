package library

import (
	"bytes"
	"context"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"nsicon/internal/catalog"
	"nsicon/internal/problem"
)

const MaxJobs = 12
const maxBytes = 12 << 20

func (l *Library) Path(e catalog.Entry) string {
	return filepath.Join(l.Dir, "icons", e.Region, e.ID+".jpg")
}

func readJPEG(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxBytes {
		return nil, problem.TooManyBytes.New(maxBytes >> 20)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, problem.InvalidJPEG.Wrap(err)
	}
	if cfg.Width > 4096 || cfg.Height > 4096 {
		return nil, problem.TooManyPixels.New()
	}
	if _, err := jpeg.Decode(bytes.NewReader(b)); err != nil {
		return nil, problem.CorruptJPEG.Wrap(err)
	}
	return b, nil
}

// Save returns true when an existing, decodable JPEG was reused.
func (l *Library) Save(ctx context.Context, e catalog.Entry, force bool) (bool, error) {
	if !e.Valid() {
		return false, problem.InvalidIcon.New()
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	path := l.Path(e)
	if !force {
		f, err := os.Open(path)
		if err == nil {
			_, err = readJPEG(f)
			f.Close()
			if err == nil {
				return true, nil
			}
		} else if !os.IsNotExist(err) {
			return false, err
		}
	}
	err := l.get(ctx, e.IconURL, 45*time.Second, func(r io.Reader) error {
		b, err := readJPEG(r)
		if err != nil {
			return err
		}
		return atomicWrite(path, func(w io.Writer) error {
			if _, err := w.Write(b); err != nil {
				return err
			}
			return ctx.Err()
		})
	})
	return false, err
}

type Result struct {
	Entry   catalog.Entry
	Skipped bool
	Err     error
}

type Summary struct{ Saved, Skipped, Failed int }

// Download reports results serially as workers finish. One failure does not cancel other items.
func (l *Library) Download(ctx context.Context, items []catalog.Entry, jobs int, force bool, report func(Result)) (Summary, error) {
	var s Summary
	if jobs < 1 || jobs > MaxJobs {
		return s, problem.InvalidJobs.New(MaxJobs)
	}
	queue := make(chan catalog.Entry)
	results := make(chan Result)
	var wg sync.WaitGroup
	for range min(jobs, len(items)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for e := range queue {
				skipped, err := l.Save(ctx, e, force)
				results <- Result{e, skipped, err}
			}
		}()
	}
	go func() {
		defer close(queue)
		for _, e := range items {
			select {
			case <-ctx.Done():
				return
			case queue <- e:
			}
		}
	}()
	go func() { wg.Wait(); close(results) }()
	for r := range results {
		switch {
		case r.Err != nil:
			s.Failed++
		case r.Skipped:
			s.Skipped++
		default:
			s.Saved++
		}
		if report != nil {
			report(r)
		}
	}
	if err := ctx.Err(); err != nil {
		return s, err
	}
	if s.Failed > 0 {
		return s, problem.DownloadFailures.New(s.Failed)
	}
	return s, nil
}
