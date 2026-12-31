package main

import (
	"slices"
	"strings"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"nsicon/internal/i18n"
)

// Available storefronts from https://github.com/blawar/titledb.
// Keep this list local so picking regions never starts a network request.
var storefronts = strings.Fields(`
    HK.zh CN.zh US.en JP.ja KR.ko GB.en
    AR.en AR.es AT.de AU.en BE.fr BE.nl BG.en BR.en BR.pt CA.en CA.fr CH.de CH.fr CH.it
    CL.en CL.es CN.en CO.en CO.es CY.en CZ.en DE.de DK.en EE.en ES.es FI.en FR.fr GR.en
    HR.en HU.en IE.en IL.en IT.it JP.en LT.en LU.de LU.fr LV.en MT.en MX.en MX.es MY.en
    NL.nl NO.en NZ.en PE.en PE.es PH.en PL.en PT.pt RO.en RU.ru SE.en SG.en SI.en SK.en
    TH.en US.es ZA.en
`)

type storeName struct {
	place, language string
}

func (s storeName) String() string {
	if s.language == "" {
		return s.place
	}
	return s.place + " · " + s.language
}

func localStore(l i18n.Locale, code string) storeName {
	country, lang, _ := strings.Cut(code, ".")
	dict := display.English
	if l == i18n.Chinese {
		dict = display.SimplifiedChinese
	}
	place := l.Region(code)
	if place == code {
		if region, err := language.ParseRegion(country); err == nil {
			if name := dict.Regions().Name(region); name != "" {
				place = name
			}
		}
	}
	var name string
	switch code {
	case "CN.zh":
		name = l.T("stores.simplified")
	case "HK.zh", "TW.zh":
		name = l.T("stores.traditional")
	default:
		if tag, err := language.ParseBase(lang); err == nil {
			name = dict.Languages().Name(tag)
		}
	}
	return storeName{place, name}
}

func initialStores(l i18n.Locale, current []string) []string {
	if len(current) > 0 {
		return slices.Clone(current)
	}
	if l == i18n.Chinese {
		return []string{"HK.zh"}
	}
	return []string{"US.en"}
}

// Imported stores stay selectable even if TitleDB adds a region after release.
func storeOptions(selected []string) []string {
	options := slices.Clone(selected)
	for _, code := range storefronts {
		if !slices.Contains(selected, code) {
			options = append(options, code)
		}
	}
	return options
}

func toggleStore(selected []string, code string) []string {
	next := slices.Clone(selected)
	if i := slices.Index(next, code); i >= 0 {
		return slices.Delete(next, i, i+1)
	}
	return append(next, code)
}

func preferStore(selected []string, code string) []string {
	i := slices.Index(selected, code)
	if i <= 0 {
		return selected
	}
	next := slices.Clone(selected)
	copy(next[1:i+1], selected[:i])
	next[0] = code
	return next
}
