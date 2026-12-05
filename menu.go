package main

import "fmt"

type menuItem struct {
	name string
	mk   func(a *App) Scene
	icon func(x, y float64)
}

type Menu struct{ items []menuItem }

func (m *Menu) Idle() bool { return true }

func mc(id int, x, y, rot float64) { drawCard(id, x, y, 0.5, rot, 1, 1) }

func newMenu() *Menu {
	return &Menu{items: []menuItem{
		{"Texas Hold'em", newHoldem, func(x, y float64) { mc(51, x-18, y, -0.14); mc(50, x+18, y, 0.14) }},
		{"Blackjack", newBJ, func(x, y float64) { mc(51, x-20, y, 0); mc(35, x+20, y, 0) }},
		{"Blackjack+", newBJPlus, func(x, y float64) {
			mc(51, x-34, y, 0)
			mc(35, x+6, y, 0)
			otxtRaw("+", x+62, y-4, 44, cGold, 0)
		}},
		{"Video Poker", newVP, func(x, y float64) {
			for i, c := range []int{47, 48, 49, 50, 51} {
				mc(c, x+float64(i-2)*30, y, 0)
			}
		}},
		{"Three Card Poker", newTCP, func(x, y float64) { mc(10, x-34, y, -0.2); mc(23, x, y-4, 0); mc(36, x+34, y, 0.2) }},
		{"Five Card Draw", newDraw5, func(x, y float64) {
			for i, c := range []int{12, 25, 38, 11, 24} {
				mc(c, x+float64(i-2)*26, y+float64((i-2)*(i-2))*2, float64(i-2)*0.1)
			}
		}},
		{"Baccarat", newBac, func(x, y float64) { mc(20, x-44, y, 0); mc(52, x+44, y, 0); otxtRaw("9", x, y, 34, cGold, 0) }},
		{"Casino War", newWar, func(x, y float64) { mc(37, x-44, y, 0); mc(11, x+44, y, 0); otxtRaw("VS", x, y, 26, cWhite, 0) }},
		{"Hi-Lo", newHiLo, func(x, y float64) {
			mc(31, x, y, 0)
			poly(cGold, x+48, y-6, x+78, y-6, x+63, y-30)
			poly(rgb(255, 120, 120), x-48, y+6, x-78, y+6, x-63, y+30)
		}},
		{"Red Dog", newRedDog, func(x, y float64) { mc(3, x-58, y, 0); mc(52, x, y, 0); mc(48, x+58, y, 0) }},
		{"Watattac", newWatattac, func(x, y float64) {
			mc(52, x-50, y, -0.12)
			mc(20, x, y-4, 0)
			mc(52, x+50, y, 0.12)
			otxtRaw("20", x, y+22, 30, cGold, 0)
		}},
		{"Crazy 8s", newCrazy8, func(x, y float64) { mc(32, x-36, y, -0.16); mc(45, x, y-5, 0); mc(19, x+36, y, 0.16) }},
		{"Roulette", newRoulette, func(x, y float64) {
			circle(x, y, 40, rgb(92, 52, 20))
			for i := 0; i < 12; i++ {
				c := rgb(190, 20, 20)
				if i%2 == 1 {
					c = rgb(22, 22, 22)
				}
				if i == 0 {
					c = rgb(20, 140, 50)
				}
				wedge(x, y, 14, 34, float64(i)*0.5236, float64(i+1)*0.5236, c)
			}
			circle(x, y, 14, rgb(210, 180, 90))
			circle(x+24, y-10, 4.5, cWhite)
		}},
		{"Slots", newSlots, func(x, y float64) {
			rrect(x-66, y-30, 132, 60, 8, cWhite)
			rrectS(x-66, y-30, 132, 60, 8, 3, cGold)
			for i := -1; i <= 1; i++ {
				drawSym(5, x+float64(i)*42, y, 54)
			}
		}},
		{"Craps", newCraps, func(x, y float64) { die(x-26, y+4, 46, 5, -0.2); die(x+28, y-4, 46, 2, 0.25) }},
		{"Keno", newKeno, func(x, y float64) {
			for i, n := range []string{"7", "21", "64"} {
				cx := x + float64(i-1)*46
				circle(cx, y, 21, []col{rgb(205, 20, 20), rgb(30, 90, 200), cGold}[i])
				circle(cx, y, 14, cWhite)
				txt(n, cx, y, 16, cBlack, 0)
			}
		}},
	}}
}

func (m *Menu) Frame(a *App) {
	otxt("GAMBLR", 640, 50, 62, cGold, 0)
	txt("no stakes  ·  just buckaroos", 640, 94, 18, rgba(255, 255, 255, 170), 0)
	a.topBarMenu()
	if a.button("Shop", 22, 20, 150, 52, true) {
		a.setScene(&Shop{})
		return
	}
	for i, it := range m.items {
		const tw = 190.0
		x, y := 46+float64(i%6)*200, 122+float64(i/6)*178
		if rem := len(m.items) % 6; rem != 0 && i >= len(m.items)-rem {
			x += float64(6-rem) * 200 / 2
		}
		hov := a.hot(x, y, tw, 164)
		if hov {
			y -= 4
		}
		sprite(fmt.Sprint("tile|", i, hov, curSkin), x-4, y-4, tw+8, 178, func() {
			x, y := 4.0, 4.0
			rrect(x, y+6, tw, 164, 16, rgba(0, 0, 0, 80))
			rrect(x, y, tw, 164, 16, rgb(12, 74, 30))
			if hov {
				rrect(x, y, tw, 164, 16, rgb(20, 100, 42))
				rrectS(x, y, tw, 164, 16, 3.5, cGold)
			} else {
				rrectS(x, y, tw, 164, 16, 2, rgba(255, 215, 80, 110))
			}
			it.icon(x+tw/2, y+62)
			otxtRaw(it.name, x+tw/2, y+136, 19, cWhite, 0)
		})
		if hov && a.click {
			sfx("click")
			a.setScene(it.mk(a))
			return
		}
	}
	st, _ := updStatus()
	s := "v" + Version
	if st != "" {
		s += "  ·  " + st
	}
	txt(s, 43, 690, 16, rgba(255, 255, 255, 150), -1)
	txt("F11 fullscreen  ·  Esc back to lobby", 1237, 690, 16, rgba(255, 255, 255, 150), 1)
}
