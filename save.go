package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type saveData struct {
	Bal   int64 `json:"buckaroos"`
	Sound bool  `json:"sound"`
}

func savePath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "Gamblr", "save.json")
}

func (a *App) load() {
	b, err := os.ReadFile(savePath())
	if err == nil {
		var s saveData
		if json.Unmarshal(b, &s) == nil {
			a.bal, a.sound = s.Bal, s.Sound
		}
	}
	a.savedB, a.savedS = a.bal, a.sound
}

func (a *App) save() {
	a.savedB, a.savedS = a.bal, a.sound
	if a.hook != nil {
		return
	}
	p := savePath()
	os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.Marshal(saveData{a.bal, a.sound})
	os.WriteFile(p, b, 0o644)
}
