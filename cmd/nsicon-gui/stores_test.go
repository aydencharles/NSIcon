package main

import (
	"slices"
	"strings"
	"testing"

	"nsicon/internal/catalog"
	"nsicon/internal/i18n"
)

func TestStoreLabels(t *testing.T) {
	if _, err := catalog.Regions(strings.Join(storefronts, ",")); err != nil {
		t.Fatal(err)
	}
	for _, l := range []i18n.Locale{i18n.English, i18n.Chinese} {
		seen := map[string]bool{}
		for _, code := range storefronts {
			name := localStore(l, code)
			if name.place == "" || name.place == code || name.language == "" || seen[name.String()] {
				t.Errorf("%s %s: missing or ambiguous store name %q", l, code, name)
			}
			seen[name.String()] = true
		}
	}
}

func TestStoreSelection(t *testing.T) {
	if got := initialStores(i18n.Chinese, nil); !slices.Equal(got, []string{"HK.zh"}) {
		t.Fatal(got)
	}
	existing := []string{"HK.zh", "TW.zh", "US.en"}
	selected := initialStores(i18n.English, existing)
	selected = preferStore(selected, "US.en")
	selected = toggleStore(selected, "HK.zh")
	if !slices.Equal(selected, []string{"US.en", "TW.zh"}) || !slices.Equal(existing, []string{"HK.zh", "TW.zh", "US.en"}) {
		t.Fatal("selection changed the live catalog or lost order", selected, existing)
	}
	options := storeOptions(selected)
	if !slices.Equal(options[:2], selected) || !slices.Contains(options, "HK.zh") {
		t.Fatal(options)
	}
}
