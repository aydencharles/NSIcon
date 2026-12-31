package catalog

import (
	"context"
	"strings"
	"testing"
)

func TestParseAndSelect(t *testing.T) {
	url := "https://img-eshop.cdn.nintendo.net/i/" + strings.Repeat("a", 64) + ".jpg"
	source := strings.ReplaceAll(`{
 "a":{"id":"01007ef00011e000","name":"港版","iconUrl":"URL","region":null},
 "b":{"id":"01007EF00011E000","name":"duplicate","iconUrl":"URL"},
 "c":{"id":"04007EF00011E000","iconUrl":"URL"},
 "d":{"id":"01007EF00011E001","iconUrl":"URL"},
 "e":{"id":null,"iconUrl":"URL"},
 "f":{"id":"01007EF00012E000","iconUrl":"URL?redirect=1"},
 "g":{"id":"01007EF00013E000","iconUrl":"https://example.com/icon.jpg"},
 "h":{"id":"01007EF00014E000","iconUrl":null}
 }`, "URL", url)
	rows, err := Parse(context.Background(), strings.NewReader(source), "HK.zh")
	if err != nil || len(rows) != 1 || rows[0].ID != "01007EF00011E000" || rows[0].Name != "港版" {
		t.Fatalf("%+v %v", rows, err)
	}
	us := rows[0]
	us.Name, us.Region = "English", "US.en"
	c := Catalog{Entries: append(rows, us)}
	for _, tc := range []struct{ region, q, want string }{{"", "", "港版"}, {"US.en", "", "English"}, {"", "english", "English"}, {"", "7ef", "港版"}} {
		got := c.Select(tc.region, tc.q)
		if len(got) != 1 || got[0].Name != tc.want {
			t.Fatalf("%+v: %+v", tc, got)
		}
	}
	for _, bad := range []string{"[]", "{}", source + "{}", source[:len(source)-1]} {
		if _, err := Parse(context.Background(), strings.NewReader(bad), "HK.zh"); err == nil {
			t.Fatal("accepted invalid catalog")
		}
	}
}

func TestRegions(t *testing.T) {
	for _, bad := range []string{"", "../HK.zh", "CN.zh,", "US.en, US.en", "aa.BB"} {
		if _, err := Regions(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
