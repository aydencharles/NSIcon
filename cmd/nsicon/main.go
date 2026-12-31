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
	"nsicon/internal/library"
)

const usage = `nsicon · Nintendo Switch 游戏图标采集

  nsicon sync     [-regions HK.zh,CN.zh,US.en] [-from 本地目录]
  nsicon list     [-query 关键词] [-region HK.zh] [-limit 20] [-json]
  nsicon download [-region HK.zh] [-jobs 4] [-force] TitleID [TitleID ...]
  nsicon download -all [-region HK.zh] [-limit 10] [-jobs 4]

各命令均支持 -dir 数据目录（默认 ./data）。选项应写在 Title ID 前。
使用 nsicon <命令> -h 查看参数。`

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out, log io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(out, usage)
		return nil
	}
	command := args[0]
	fs := flag.NewFlagSet("nsicon "+command, flag.ContinueOnError)
	fs.SetOutput(log)
	dir := fs.String("dir", "data", "索引和图标的存储目录")
	parse := func() error {
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if command != "download" && fs.NArg() != 0 {
			return fmt.Errorf("多余的参数 %s", fs.Arg(0))
		}
		return nil
	}
	switch command {
	case "sync":
		regions := fs.String("regions", "HK.zh", "按优先级排列的地区列表，逗号分隔。本次将替换整个索引")
		from := fs.String("from", "", "包含地区 JSON 文件的本地目录，留空则在线同步")
		if err := parse(); err != nil {
			return err
		}
		c, err := library.New(*dir).Sync(ctx, *regions, *from, func(region string) { fmt.Fprintln(log, "同步", region) })
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "已索引 %d 个 Title ID，共 %d 条地区记录\n", len(c.Select("", "")), len(c.Entries))
		return nil
	case "list", "download":
		region := fs.String("region", "", "只使用指定地区，默认按同步顺序选择")
		var limit, jobs int
		var query string
		var asJSON, all, force bool
		if command == "list" {
			fs.IntVar(&limit, "limit", 20, "输出条数，0 表示全部")
			fs.StringVar(&query, "query", "", "游戏名称或 Title ID 的一部分")
			fs.BoolVar(&asJSON, "json", false, "输出包含原图链接的 JSON 数组")
		} else {
			fs.IntVar(&jobs, "jobs", 4, "并发下载数，范围 1 到 12")
			fs.IntVar(&limit, "limit", 0, "仅配合 -all 使用，0 表示不限")
			fs.BoolVar(&all, "all", false, "下载所有匹配的 Title ID，可能占用大量磁盘空间")
			fs.BoolVar(&force, "force", false, "重新下载已有的有效图片")
		}
		if err := parse(); err != nil {
			return err
		}
		if limit < 0 {
			return fmt.Errorf("-limit 不能为负数")
		}
		if command == "download" {
			if all == (fs.NArg() > 0) {
				return fmt.Errorf("请指定 Title ID 或使用 -all，二者不能同时使用")
			}
			if !all && limit != 0 {
				return fmt.Errorf("下载条数限制只能配合 -all 使用")
			}
		}
		lib := library.New(*dir)
		c, err := lib.Load()
		if os.IsNotExist(err) {
			return fmt.Errorf("本地没有索引，请先运行 nsicon sync")
		}
		if err != nil {
			return err
		}
		if *region != "" && !slices.Contains(c.Regions, *region) {
			return fmt.Errorf("未同步地区 %q，已有地区 %v", *region, c.Regions)
		}
		entries := c.Select(*region, query)
		if limit > 0 && limit < len(entries) {
			entries = entries[:limit]
		}
		if command == "list" {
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
			entries, err = pick(entries, fs.Args())
			if err != nil {
				return err
			}
		}
		n := 0
		s, err := lib.Download(ctx, entries, jobs, force, func(r library.Result) {
			n++
			if r.Err != nil {
				fmt.Fprintf(log, "[%d/%d] %s 失败: %v\n", n, len(entries), r.Entry.ID, r.Err)
				return
			}
			action := "保存"
			if r.Skipped {
				action = "跳过"
			}
			fmt.Fprintf(log, "[%d/%d] %s %s\n", n, len(entries), action, lib.Path(r.Entry))
		})
		fmt.Fprintf(out, "已保存 %d，跳过 %d，失败 %d\n", s.Saved, s.Skipped, s.Failed)
		return err
	default:
		return fmt.Errorf("未知命令 %q，使用 nsicon -h 查看帮助", command)
	}
}

func pick(entries []catalog.Entry, ids []string) ([]catalog.Entry, error) {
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
			return nil, fmt.Errorf("无效的 Switch 基础应用 Title ID %q，选项应放在 ID 前", raw)
		}
		e, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("所选索引中没有 %s", id)
		}
		selected = append(selected, e)
		seen[id] = true
	}
	return selected, nil
}
