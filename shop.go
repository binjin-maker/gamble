package main

import "fmt"

type Shop struct{}

func (s *Shop) Idle() bool { return true }

func (s *Shop) Frame(a *App) {
	if a.topBar("Card Skins") {
		a.setScene(a.menu)
		return
	}
	txt("Skins change how your cards look in every game. Buy once, keep forever.", 640, 100, 19, rgba(255, 255, 255, 170), 0)
	for i, k := range skins {
		x, y := 43+float64(i%4)*301, 128+float64(i/4)*282
		own, eq := a.owned[i], a.skin == i
		sprite(fmt.Sprint("shop|", i, eq), x-4, y-4, 298, 276, func() {
			rrect(4, 10, 290, 262, 16, rgba(0, 0, 0, 80))
			rrect(4, 4, 290, 262, 16, rgb(12, 74, 30))
			if eq {
				rrectS(4, 4, 290, 262, 16, 3.5, cGold)
			} else {
				rrectS(4, 4, 290, 262, 16, 2, rgba(255, 215, 80, 110))
			}
			drawCardS(i, 52, 98, 92, 0.78, -0.12, 1, 1)
			drawCardS(i, 37, 150, 90, 0.78, 0, 1, 1)
			drawCardS(i, 51, 204, 92, 0.78, 0.12, 1, 1)
			otxtRaw(k.name, 149, 176, 24, cWhite, 0)
		})
		switch {
		case eq:
			pill("Equipped", x+145, y+226, 20, cGold, cBlack)
		case own:
			if a.button("Equip", x+65, y+202, 160, 48, true) {
				a.skin, curSkin = i, i
				a.save()
			}
		default:
			if a.button("Buy  "+fmtN(k.price), x+45, y+202, 200, 48, a.bal >= k.price) {
				a.bal -= k.price
				a.owned[i] = true
				a.skin, curSkin = i, i
				a.save()
				a.say(k.name + " unlocked!")
				sfx("bigwin")
			}
		}
	}
}
