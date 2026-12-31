package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nsicon/internal/catalog"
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
	selected, err := pick(list, []string{"01007ef00011e000", "01007EF00011E000"})
	if err != nil || len(selected) != 1 {
		t.Fatal(selected, err)
	}
	for _, args := range [][]string{nil, {"-all", "01007EF00011E000"}, {"-all", "-jobs", "0"}, {"-region", "CN.zh", "-all"}, {"01007EF00011E000", "0100000000010000"}} {
		if err := invoke("download", args...); err == nil {
			t.Fatalf("accepted invalid arguments %q", args)
		}
	}
}
