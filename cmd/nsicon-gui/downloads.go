package main

import (
	"context"
	"errors"
	"slices"

	"github.com/egoist/mygo/ui"

	"nsicon/internal/catalog"
)

type downloadPhase int

const (
	queued downloadPhase = iota
	transferring
	completed
	failed
	canceled
)

type downloadJob struct {
	entry  catalog.Entry
	phase  *ui.Signal[downloadPhase]
	cancel context.CancelFunc
	err    error
}

type downloadCounts struct{ pending, failures, done, canceled int }

type downloadCenter struct {
	open    *ui.Signal[bool]
	jobs    *ui.Signal[[]*downloadJob]
	counts  *ui.Memo[downloadCounts]
	running *downloadJob
	target  ui.Element
	flights *ui.Signal[[]*downloadFlight]
	pulse   *ui.Animated
}

func newDownloadCenter() *downloadCenter {
	c := &downloadCenter{
		open:    ui.NewSignal(false),
		jobs:    ui.NewSignalFunc([]*downloadJob(nil), slices.Equal[[]*downloadJob]),
		flights: ui.NewSignalFunc([]*downloadFlight(nil), slices.Equal[[]*downloadFlight]),
		pulse:   ui.NewAnimated(1, quick),
	}
	c.counts = ui.NewMemo(func() downloadCounts {
		var n downloadCounts
		for _, job := range c.jobs.Get() {
			switch job.phase.Get() {
			case queued, transferring:
				n.pending++
			case failed:
				n.failures++
			case completed:
				n.done++
			case canceled:
				n.canceled++
			}
		}
		return n
	})
	return c
}

func (d *desktop) syncBlocked() bool {
	return d.busy.Get() || d.batch.active.Get() || d.center.counts.Get().pending > 0
}

func (c *downloadCenter) pending(e catalog.Entry) bool {
	for _, job := range c.jobs.Get() {
		if job.entry.ID == e.ID && job.entry.Region == e.Region {
			phase := job.phase.Get()
			return phase == queued || phase == transferring
		}
	}
	return false
}

func (d *desktop) enqueue(e catalog.Entry) bool {
	return len(d.enqueueMany([]catalog.Entry{e})) > 0
}

// Publish a whole batch in one update. Preserve the existing queue, replace
// retryable history, and deduplicate by region and Title ID in selection order.
func (d *desktop) enqueueMany(entries []catalog.Entry) []catalog.Entry {
	if d.busy.Peek() || len(entries) == 0 {
		return nil
	}
	c := d.center
	current := c.jobs.Peek()
	pending := make(map[string]bool, len(current))
	for _, job := range current {
		if phase := job.phase.Peek(); phase == queued || phase == transferring {
			pending[iconKey(job.entry)] = true
		}
	}
	saved := d.saved.Peek()
	added := make(map[string]bool, len(entries))
	var accepted []catalog.Entry
	for _, e := range entries {
		key := iconKey(e)
		if saved.has(e) || pending[key] || added[key] {
			continue
		}
		added[key] = true
		accepted = append(accepted, e)
	}
	if len(accepted) == 0 {
		return nil
	}
	jobs := make([]*downloadJob, 0, len(current)+len(accepted))
	for _, job := range current {
		if !added[iconKey(job.entry)] {
			jobs = append(jobs, job)
		}
	}
	for _, e := range accepted {
		jobs = append(jobs, &downloadJob{entry: e, phase: ui.NewSignal(queued)})
	}
	c.jobs.Set(jobs)
	// A retry from the download center can claim a selected icon.
	d.batch.remove(added)
	d.startNext()
	return accepted
}

func (d *desktop) startNext() {
	c := d.center
	if c.running != nil || d.ctx.Err() != nil {
		return
	}
	for _, job := range c.jobs.Peek() {
		if job.phase.Peek() != queued {
			continue
		}
		ctx, cancel := context.WithCancel(d.ctx)
		job.cancel = cancel
		c.running = job
		job.phase.Set(transferring)
		go func() {
			defer cancel()
			_, err := d.lib.Save(ctx, job.entry, false)
			d.window.Post(func() {
				c.running = nil
				job.cancel = nil
				switch {
				case err == nil:
					d.recordDownload(job.entry)
					job.phase.Set(completed)
				case errors.Is(err, context.Canceled):
					job.phase.Set(canceled)
				default:
					job.err = err
					job.phase.Set(failed)
				}
				d.startNext()
			})
		}()
		return
	}
}

func (job *downloadJob) stop() {
	switch job.phase.Peek() {
	case queued:
		job.phase.Set(canceled)
	case transferring:
		job.cancel()
	}
}

func (c *downloadCenter) remove(job *downloadJob) {
	c.jobs.Set(slices.DeleteFunc(slices.Clone(c.jobs.Peek()), func(j *downloadJob) bool { return j == job }))
}

func (c *downloadCenter) clearFinished() {
	c.jobs.Set(slices.DeleteFunc(slices.Clone(c.jobs.Peek()), func(job *downloadJob) bool {
		return job.phase.Peek() == completed || job.phase.Peek() == canceled
	}))
}

func (d *desktop) recordDownload(e catalog.Entry) {
	files := d.saved.Peek()
	if files.has(e) {
		return
	}
	// A retry from history can refer to a region removed by a later sync.
	if !slices.Contains(d.db.Peek().Regions, e.Region) {
		return
	}
	files.paths[iconKey(e)] = true
	files.entries = append(files.entries, e)
	d.saved.Notify()
}
