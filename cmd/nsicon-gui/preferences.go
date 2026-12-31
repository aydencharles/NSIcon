package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The app owns these preferences. MyGo already persists its chosen language.
type preferences struct {
	Theme        mygo.ThemeSource `json:"theme"`
	ReduceMotion bool             `json:"reduceMotion"`
	PageSize     int              `json:"pageSize"`
}

type desktopOptions struct {
	language    string
	setLanguage func(string)
	prefs       preferences
	setTheme    func(mygo.ThemeSource)
	save        func(preferences) error
}

func (p preferences) normalized() preferences {
	switch p.Theme {
	case mygo.ThemeLight, mygo.ThemeDark:
	default:
		p.Theme = mygo.ThemeSystem
	}
	switch p.PageSize {
	case 20, 50:
	default:
		p.PageSize = pageSize
	}
	return p
}

func loadPreferences(path string) preferences {
	var p preferences
	if data, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(data, &p) != nil {
			return preferences{}.normalized()
		}
	}
	return p.normalized()
}

func savePreferences(path string, p preferences) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".preferences-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}

func (p preferences) motion() ui.MotionSetting {
	if p.ReduceMotion {
		return ui.MotionReduced
	}
	return ui.MotionSystem
}

func (d *desktop) updatePreferences(p preferences) {
	old := d.options.prefs
	d.options.prefs = p
	if p.Theme != old.Theme && d.options.setTheme != nil {
		d.options.setTheme(p.Theme)
	}
	if p.ReduceMotion != old.ReduceMotion {
		d.window.SetMotion(p.motion())
	}
	d.pageSize.Set(p.PageSize)
	if d.options.save != nil {
		d.settingsErr.Set(d.options.save(p))
	}
}
