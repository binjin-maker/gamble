package main

import (
	"fmt"
	"math"
)

type Shop struct {
	tab    int
	px, py [8]float64
	init   bool
}

func (s *Shop) Idle() bool { return true }

const shopW = 230.0

func shopPos(i int) (float64, float64) { return 43 + float64(i%5)*241, 150 + float64(i/5)*262 }

func shopTile(key string, x, y float64, eq bool, name string, art func()) {
	sprite(key, x-4, y-4, shopW+8, 262, func() {
		rrect(4, 10, shopW, 248, 16, rgba(0, 0, 0, 80))
		rrect(4, 4, shopW, 248, 16, rgb(12, 74, 30))
		if eq {
			rrectS(4, 4, shopW, 248, 16, 3.5, cGold)
		} else {
			rrectS(4, 4, shopW, 248, 16, 2, rgba(255, 215, 80, 110))
		}
		if art != nil {
			art()
		}
		otxtRaw(name, 4+shopW/2, 168, 23, cWhite, 0)
	})
}

// shopBuy draws the Equipped / Equip / Buy control; returns 1 to equip, 2 when bought.
func (a *App) shopBuy(x, y float64, own, eq bool, price int64) int {
	switch {
	case eq:
		pill("Equipped", x+shopW/2, y+218, 20, cGold, cBlack)
	case own:
		if a.button("Equip", x+shopW/2-80, y+196, 160, 44, true) {
			return 1
		}
	default:
		if a.button("Buy  "+fmtN(price), x+shopW/2-100, y+196, 200, 44, a.bal >= price) {
			a.bal -= price
			sfx("bigwin")
			return 2
		}
	}
	return 0
}

func (s *Shop) Frame(a *App) {
	if a.topBar("Shop") {
		a.setScene(a.menu)
		return
	}
	for i, n := range []string{"Card Skins", "Move Effects"} {
		x := 420 + float64(i)*230
		if s.tab == i {
			pill(n, x+105, 110, 24, cGold, cBlack)
		} else if a.button(n, x, 88, 210, 44, true) {
			s.tab = i
			a.parts = nil
			s.init = false
		}
	}
	if s.tab == 0 {
		for i, k := range skins {
			x, y := shopPos(i)
			eq := a.skin == i
			shopTile(fmt.Sprint("shop|", i, eq), x, y, eq, k.name, nil)
			drawCardS(i, 52, x+shopW/2-52, y+82, 0.7, -0.12, 1, 1)
			drawCardS(i, 37, x+shopW/2, y+80, 0.7, 0, 1, 1)
			drawCardS(i, 51, x+shopW/2+52, y+82, 0.7, 0.12, 1, 1)
			if r := a.shopBuy(x, y, a.owned[i], eq, k.price); r > 0 {
				a.owned[i] = true
				a.skin, curSkin = i, i
				a.save()
				if r == 2 {
					a.say(k.name + " unlocked!")
				}
			}
		}
		return
	}
	for i, e := range effects {
		x, y := shopPos(i)
		eq := a.fx == i
		shopTile(fmt.Sprint("shopfx|", i, eq), x, y, eq, e.name, nil)
		t := a.now*2.6 + float64(i)
		cx, cy := x+shopW/2+math.Cos(t)*76, y+84+math.Sin(t*2)*30
		if s.init {
			a.trailFx(i, s.px[i], s.py[i], cx, cy)
		}
		s.px[i], s.py[i] = cx, cy
		chip(cx, cy, 17, 25, false)
		if r := a.shopBuy(x, y, a.ownedFx[i], eq, e.price); r > 0 {
			a.ownedFx[i] = true
			a.fx = i
			a.save()
			if r == 2 {
				a.say(e.name + " unlocked!")
			}
		}
	}
	s.init = true
}
