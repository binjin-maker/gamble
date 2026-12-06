package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type saveData struct {
	Bal     Cash     `json:"buckaroos"`
	Sound   bool     `json:"sound"`
	Seen    []string `json:"seen"`
	Skin    int      `json:"skin"`
	Owned   []int    `json:"owned"`
	Fx      int      `json:"fx"`
	OwnedFx []int    `json:"owned_fx"`
	Luck    int      `json:"luck"`
	Blue    Cash     `json:"starting"`
	Name    string   `json:"name"`
	Grace   int      `json:"grace"`
	Aug     []int    `json:"aug"`
	Slots   []int    `json:"slots"`
	Pulse   int      `json:"pulse"`
	GoldN   int      `json:"gold_n"`
	Short   bool     `json:"short_numbers"`
	NoLuck  bool     `json:"no_luck"`
	Techno  float64  `json:"techno_chip"`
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
	if err != nil {
		a.blue = a.bal // brand-new player: the first 500 is starting money
	}
	if err == nil {
		var s saveData
		if json.Unmarshal(b, &s) == nil {
			a.bal, a.sound = s.Bal, s.Sound
			for _, t := range s.Seen {
				a.seen[t] = true
			}
			for _, k := range s.Owned {
				if k >= 0 && k < len(skins) {
					a.owned[k] = true
				}
			}
			if a.owned[s.Skin] {
				a.skin = s.Skin
			}
			for _, k := range s.OwnedFx {
				if k >= 0 && k < len(effects) {
					a.ownedFx[k] = true
				}
			}
			if a.ownedFx[s.Fx] {
				a.fx = s.Fx
			}
			a.blue = max(0, min(s.Blue, a.bal))
			a.name = s.Name
			a.luckLv = max(0, min(s.Luck, len(luckLevels)-1))
			a.grace = max(0, min(s.Grace, len(graceLevels)-1))
			for i, r := range s.Aug {
				if i < len(a.aug) && r >= 0 && r <= 5 {
					a.aug[i] = r
				}
			}
			for i, t := range s.Slots {
				if i < 2 && t >= 0 && t < len(a.aug) && a.aug[t] > 0 && !(i == 1 && a.slots[0] == t) {
					a.slots[i] = t
				}
			}
			a.pulse, a.goldN = max(0, min(99, s.Pulse)), max(0, s.GoldN)
			shortNums = s.Short
			noLuck = s.NoLuck
			if s.Techno >= 1 {
				technoVal = Cash(s.Techno)
			}
		}
	}
	a.savedB, a.savedS, a.savedBl = a.bal, a.sound, a.blue
}

func (a *App) save() {
	a.savedB, a.savedS, a.savedBl = a.bal, a.sound, a.blue
	if a.hook != nil {
		return
	}
	p := savePath()
	os.MkdirAll(filepath.Dir(p), 0o755)
	var seen []string
	for t := range a.seen {
		seen = append(seen, t)
	}
	var owned []int
	for k := range a.owned {
		owned = append(owned, k)
	}
	var ofx []int
	for k := range a.ownedFx {
		ofx = append(ofx, k)
	}
	b, _ := json.Marshal(saveData{a.bal, a.sound, seen, a.skin, owned, a.fx, ofx, a.luckLv, a.blue, a.name, a.grace, a.aug[:], a.slots[:], a.pulse, a.goldN, shortNums, noLuck, float64(technoVal)})
	os.WriteFile(p, b, 0o644)
}
