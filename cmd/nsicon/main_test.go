package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nsicon/internal/catalog"
	"nsicon/internal/i18n"
)

func TestOfflineCLI(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	invoke := func(cmd string, args ...string) error {
		out.Reset()
		return run(context.Background(), append([]string{cmd, "-dir", dir}, args...), &out, io.Discard)
	}
	data := `{"123":{"id":"01007EF00011E000","name":"Test","iconUrl":"https://img-eshop.cdn.nintendo.net/i/` + strings.Repeat("a", 64) + `.jpg"}}`
	if err := os.WriteFile(filepath.Join(dir, "HK.zh.json"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := invoke("sync", "-from", dir); err != nil {
		t.Fatal(err)
	}
	if err := invoke("list", "-json", "-query", "test"); err != nil {
		t.Fatal(err)
	}
	var list []catalog.Entry
	if err := json.Unmarshal(out.Bytes(), &list); err != nil || len(list) != 1 || list[0].ID != "01007EF00011E000" {
		t.Fatalf("%s %v", out.String(), err)
	}
	selected, err := pick(i18n.English, list, []string{"01007ef00011e000", "01007EF00011E000"})
	if err != nil || len(selected) != 1 {
		t.Fatal(selected, err)
	}
	for _, args := range [][]string{nil, {"-all", "01007EF00011E000"}, {"-all", "-jobs", "0"}, {"-region", "CN.zh", "-all"}, {"01007EF00011E000", "0100000000010000"}} {
		if err := invoke("download", args...); err == nil {
			t.Fatalf("accepted invalid arguments %q", args)
		}
	}
}

func TestLocalizedCLI(t *testing.T) {
	t.Setenv("NSICON_LANG", "zh-CN")
	dir := t.TempDir()
	var out, log bytes.Buffer
	check := func(want string, fail bool, args ...string) {
		t.Helper()
		out.Reset()
		log.Reset()
		err := run(context.Background(), args, &out, &log)
		if (err != nil && err != flag.ErrHelp) != fail || !strings.Contains(out.String()+log.String(), want) {
			t.Fatalf("%q: err=%v, stdout=%q stderr=%q", args, err, out.String(), log.String())
		}
	}
	check("游戏图标采集", false, "-h")
	check("icon downloader", false, "--lang=en", "--help")
	check("Maximum results", false, "list", "-lang", "en", "-h")
	check("不支持语言", true, "-lang", "fr", "list")
	check("未知选项 -xyz", true, "list", "-xyz")
	check("选项 -limit 的值无效", true, "list", "-limit", "abc")
	check("选项 -lang 缺少参数", true, "list", "-lang")
	check("No local catalog", true, "-lang", "en", "list", "-dir", dir)
	check("地区无效或重复", true, "-lang", "en", "sync", "-lang", "zh-CN", "-regions", "HK.zh,HK.zh")
	path := filepath.Join(dir, "HK.zh.json")
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	check("HK.zh: No Switch applications", true, "sync", "-lang", "en", "-dir", dir, "-from", dir)
	data := `{"123":{"id":"01007EF00011E000","name":"遊戲","iconUrl":"https://img-eshop.cdn.nintendo.net/i/` + strings.Repeat("a", 64) + `.jpg"}}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	check("已索引 1 个 Title ID", false, "sync", "-dir", dir, "-from", dir)
	for _, format := range []string{"-json", "-json=false"} {
		check("遊戲", false, "list", "-dir", dir, format)
		zh := out.String()
		check("遊戲", false, "list", "-lang", "en", "-dir", dir, format)
		if out.String() != zh || log.Len() != 0 {
			t.Fatal("interface language altered exported records")
		}
	}
	check("Concurrency must be between 1 and 12", true, "download", "-lang", "en", "-dir", dir, "-all", "-jobs", "0")
}
