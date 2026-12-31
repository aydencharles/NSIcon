package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"

	"nsicon/internal/catalog"
	"nsicon/internal/command"
	"nsicon/internal/i18n"
	"nsicon/internal/library"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out, log io.Writer) (err error) {
	fs := command.New("nsicon", i18n.Environment())
	defer func() {
		if err != nil && err != flag.ErrHelp {
			fmt.Fprintln(log, fs.Lang.T("app.error", fs.Lang.Error(err)))
		}
	}()
	err = fs.Parse(args)
	if err == flag.ErrHelp || (err == nil && (fs.NArg() == 0 || fs.Arg(0) == "help")) {
		fmt.Fprintln(out, fs.Lang.T("cli.usage"))
		return nil
	}
	if err != nil {
		return err
	}
	args = fs.Args()
	cmd := args[0]
	fs = command.New("nsicon "+cmd, fs.Lang)
	dir := fs.String("dir", "data", "app.dir")
	parse := func() error {
		if err := fs.Parse(args[1:]); err != nil {
			if err == flag.ErrHelp {
				fs.Help(log)
			}
			return err
		}
		if cmd != "download" && fs.NArg() != 0 {
			return errors.New(fs.Lang.T("app.extra", fs.Arg(0)))
		}
		return nil
	}
	switch cmd {
	case "sync":
		regions := fs.String("regions", "HK.zh", "cli.regions")
		from := fs.String("from", "", "cli.from")
		if err := parse(); err != nil {
			return err
		}
		c, err := library.New(*dir).Sync(ctx, *regions, *from, func(region string) { fmt.Fprintln(log, fs.Lang.T("cli.sync", region)) })
		if err != nil {
			return err
		}
		fmt.Fprintln(out, fs.Lang.T("cli.indexed", len(c.Select("", "")), len(c.Entries)))
		return nil
	case "list", "download":
		region := fs.String("region", "", "cli.region")
		var limit, jobs int
		var query string
		var asJSON, all, force bool
		if cmd == "list" {
			fs.IntVar(&limit, "limit", 20, "cli.limit")
			fs.StringVar(&query, "query", "", "cli.query")
			fs.BoolVar(&asJSON, "json", false, "cli.json")
		} else {
			fs.IntVar(&jobs, "jobs", 4, "cli.jobs")
			fs.IntVar(&limit, "limit", 0, "cli.downloadLimit")
			fs.BoolVar(&all, "all", false, "cli.all")
			fs.BoolVar(&force, "force", false, "cli.force")
		}
		if err := parse(); err != nil {
			return err
		}
		if limit < 0 {
			return errors.New(fs.Lang.T("cli.negative"))
		}
		if cmd == "download" {
			if all == (fs.NArg() > 0) {
				return errors.New(fs.Lang.T("cli.exclusive"))
			}
			if !all && limit != 0 {
				return errors.New(fs.Lang.T("cli.limitRequiresAll"))
			}
		}
		lib := library.New(*dir)
		c, err := lib.Load()
		if os.IsNotExist(err) {
			return errors.New(fs.Lang.T("cli.noCatalog"))
		}
		if err != nil {
			return err
		}
		if *region != "" && !slices.Contains(c.Regions, *region) {
			return errors.New(fs.Lang.T("cli.unknownRegion", *region, c.Regions))
		}
		entries := c.Select(*region, query)
		if limit > 0 && limit < len(entries) {
			entries = entries[:limit]
		}
		if cmd == "list" {
			if asJSON {
				return json.NewEncoder(out).Encode(entries)
			}
			for _, e := range entries {
				if _, err := fmt.Fprintf(out, "%s\t%s\t%s\t%s\n", e.ID, e.Region, e.Name, e.IconURL); err != nil {
					return err
				}
			}
			return nil
		}
		if !all {
			entries, err = pick(fs.Lang, entries, fs.Args())
			if err != nil {
				return err
			}
		}
		n := 0
		s, err := lib.Download(ctx, entries, jobs, force, func(r library.Result) {
			n++
			if r.Err != nil {
				fmt.Fprintf(log, "[%d/%d] %s\n", n, len(entries), fs.Lang.T("cli.failed", r.Entry.ID, fs.Lang.Error(r.Err)))
				return
			}
			action := "cli.saved"
			if r.Skipped {
				action = "cli.skipped"
			}
			fmt.Fprintf(log, "[%d/%d] %s\n", n, len(entries), fs.Lang.T(action, lib.Path(r.Entry)))
		})
		fmt.Fprintln(out, fs.Lang.T("cli.summary", s.Saved, s.Skipped, s.Failed))
		return err
	default:
		return errors.New(fs.Lang.T("cli.unknownCommand", cmd))
	}
}

func pick(lang i18n.Locale, entries []catalog.Entry, ids []string) ([]catalog.Entry, error) {
	byID := make(map[string]catalog.Entry, len(entries))
	for _, e := range entries {
		byID[e.ID] = e
	}
	var selected []catalog.Entry
	seen := map[string]bool{}
	for _, raw := range ids {
		id := strings.ToUpper(strings.TrimSpace(raw))
		if seen[id] {
			continue
		}
		if !catalog.ValidID(id) {
			return nil, errors.New(lang.T("cli.invalidID", raw))
		}
		e, ok := byID[id]
		if !ok {
			return nil, errors.New(lang.T("cli.notFound", id))
		}
		selected = append(selected, e)
		seen[id] = true
	}
	return selected, nil
}
