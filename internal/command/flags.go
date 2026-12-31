// Package command shares language selection and localized flag help between
// the two executables. Flag descriptions are message keys, resolved after parsing.
package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"nsicon/internal/i18n"
)

type Flags struct {
	*flag.FlagSet
	Lang     i18n.Locale
	Explicit bool
}

func New(name string, lang i18n.Locale) *Flags {
	f := &Flags{FlagSet: flag.NewFlagSet(name, flag.ContinueOnError), Lang: lang}
	f.SetOutput(io.Discard)
	f.String("lang", "", "app.lang")
	return f
}

func (f *Flags) Parse(args []string) error {
	err := f.FlagSet.Parse(args)
	f.Visit(func(opt *flag.Flag) {
		if opt.Name == "lang" {
			f.Explicit = true
		}
	})
	if f.Explicit {
		tag := f.Lookup("lang").Value.String()
		l, ok := i18n.Parse(tag)
		if !ok {
			return errors.New(f.Lang.T("app.badLang", tag))
		}
		f.Lang = l
	}
	if err == nil || err == flag.ErrHelp {
		return err
	}

	// flag returns plain errors. Isolate its diagnostic conventions here.
	msg := err.Error()
	for prefix, key := range map[string]string{
		"flag provided but not defined: ": "app.unknownFlag",
		"flag needs an argument: ":        "app.missingValue",
		"bad flag syntax: ":               "app.invalidFlag",
	} {
		if value, ok := strings.CutPrefix(msg, prefix); ok {
			return errors.New(f.Lang.T(key, value))
		}
	}
	if strings.HasPrefix(msg, "invalid ") {
		if i := strings.LastIndex(msg, " -"); i >= 0 {
			name, _, _ := strings.Cut(msg[i+1:], ":")
			return errors.New(f.Lang.T("app.invalidValue", name))
		}
	}
	return err
}

func (f *Flags) Help(w io.Writer) {
	fmt.Fprintln(w, f.Lang.T("app.usage", f.Name()))
	f.VisitAll(func(opt *flag.Flag) {
		kind, _ := flag.UnquoteUsage(opt)
		label := "-" + opt.Name
		switch kind {
		case "string":
			label += " " + f.Lang.T("app.string")
		case "int":
			label += " " + f.Lang.T("app.int")
		case "":
		default:
			label += " " + kind
		}
		desc := f.Lang.T(opt.Usage)
		if v := opt.DefValue; v != "" && v != "false" && v != "0" {
			desc += " (" + f.Lang.T("app.default", v) + ")"
		}
		fmt.Fprintf(w, "  %-18s %s\n", label, desc)
	})
}
