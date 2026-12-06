package main

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type menuItem struct {
	name string
	mk   func(a *App) Scene
	bg   col
	icon func(x, y float64) // x,y = centre of the art area
}

type Menu struct{ items []menuItem }

func (m *Menu) Idle() bool { return true }

const (
	tileW, tileH = 190.0, 164.0
)

func mc(id int, x, y, rot float64)      { drawCard(id, x, y, 0.5, rot, 1, 1) }
func mcs(id int, x, y, sc, rot float64) { drawCard(id, x, y, sc, rot, 1, 1) }

// tile-local helpers: art may spill past the tile, it gets trimmed to the rounded outline afterwards
func tileFill(c col, x0, y0, x1, y1 float64) { rect(x0, y0, x1-x0, y1-y0, c) }

func person(x, y float64, c col) {
	circle(x, y, 8, c)
	rrect(x-10, y+9, 20, 18, 8, c)
}

func newMenu() *Menu {
	gold := cGold
	return &Menu{items: []menuItem{
		{"Texas Hold'em", newHoldem, rgb(16, 36, 84), func(x, y float64) {
			rrect(x-84, y+4, 168, 70, 34, rgb(96, 58, 24))
			rrect(x-78, y+10, 156, 60, 28, rgb(20, 112, 52))
			mc(51, x-17, y-8, -0.14)
			mc(50, x+17, y-8, 0.14)
			chipRaw(x-62, y+32, 12, 5, false)
			chipRaw(x-50, y+38, 12, 100, false)
			chipRaw(x+60, y+34, 12, 25, false)
		}},
		{"Blackjack", newBJ, rgb(118, 14, 22), func(x, y float64) {
			mc(51, x-46, y+2, -0.14)
			mc(35, x-16, y, 0.06)
			otxtRaw("21", x+50, y+4, 50, gold, 0)
		}},
		{"Blackjack+", newBJPlus, rgb(72, 30, 124), func(x, y float64) {
			otxtRaw("21", x-40, y-12, 46, gold, 0)
			otxtRaw("+", x+6, y-16, 40, cWhite, 0)
			for i, c := range []col{rgb(255, 120, 120), rgb(120, 200, 255), rgb(255, 215, 80), rgb(140, 230, 150)} {
				person(x-48+float64(i)*32, y+26, c)
			}
			mc(51, x+62, y-12, 0.18)
		}},
		{"Video Poker", newVP, rgb(18, 58, 140), func(x, y float64) {
			rrect(x-82, y-50, 164, 100, 12, rgb(210, 170, 40))
			rrect(x-76, y-44, 152, 66, 8, rgb(8, 12, 34))
			for i, c := range []int{47, 48, 49, 50, 51} {
				mcs(c, x+float64(i-2)*28, y-11, 0.3, 0)
			}
			for i := 0; i < 5; i++ {
				c := rgb(230, 60, 40)
				if i == 1 || i == 3 {
					c = rgb(255, 225, 60)
				}
				rrect(x-70+float64(i)*28, y+28, 24, 14, 4, c)
			}
		}},
		{"Three Card Poker", newTCP, rgb(10, 108, 110), func(x, y float64) {
			otxtRaw("3", x-58, y+2, 66, gold, 0)
			mc(10, x-6, y+4, -0.22)
			mc(23, x+26, y-2, 0)
			mc(36, x+58, y+4, 0.22)
		}},
		{"Five Card Draw", newDraw5, rgb(104, 62, 28), func(x, y float64) {
			for i := 0; i < 6; i++ {
				line(x-95, y-52+float64(i)*22, x+95, y-48+float64(i)*22, 1.5, rgba(60, 30, 10, 120))
			}
			for i, c := range []int{51, 38, 25, 11, 37} {
				d := float64(i - 2)
				mc(c, x+d*27, y+d*d*3.5+2, d*0.17)
			}
		}},
		{"Baccarat", newBac, rgb(96, 18, 50), func(x, y float64) {
			for i, o := range []struct {
				l string
				c col
			}{{"P", rgb(30, 100, 210)}, {"B", rgb(205, 35, 35)}} {
				cx := x - 46 + float64(i)*92
				circle(cx, y+2, 36, cWhite)
				circle(cx, y+2, 32, o.c)
				otxtRaw(o.l, cx, y+2, 40, cWhite, 0)
			}
			rrect(x-22, y-11, 44, 26, 13, rgb(30, 150, 70))
			txt("TIE", x, y+2, 15, cWhite, 0)
		}},
		{"Casino War", newWar, rgb(52, 56, 68), func(x, y float64) {
			mc(37, x-40, y+2, 0.3)
			mc(11, x+40, y+2, -0.3)
			star(x, y, 34, rgb(255, 120, 20))
			star(x, y, 24, gold)
			star(x, y, 12, cWhite)
		}},
		{"Hi-Lo", newHiLo, rgb(24, 120, 62), func(x, y float64) {
			tileFill(rgb(150, 32, 32), x-120, y, x+120, y+140)
			mc(31, x, y, 0)
			poly(cWhite, x-72, y-18, x-22, y-18, x-47, y-48)
			rect(x-56, y-19, 18, 18, cWhite)
			poly(cWhite, x+22, y+20, x+72, y+20, x+47, y+50)
			rect(x+38, y+3, 18, 18, cWhite)
		}},
		{"Red Dog", newRedDog, rgb(206, 166, 104), func(x, y float64) {
			ear, fur, cream, ink := rgb(132, 30, 20), rgb(200, 52, 34), rgb(246, 214, 184), rgb(40, 22, 20)
			y += 2
			// collar
			rrect(x-26, y+26, 52, 16, 8, rgb(40, 90, 200))
			circle(x, y+41, 6, cGold)
			// floppy ears
			rrect(x-50, y-28, 24, 50, 12, ear)
			rrect(x+26, y-28, 24, 50, 12, ear)
			// head
			circle(x, y-2, 35, fur)
			circle(x+15, y-13, 12, rgb(226, 96, 66))
			// muzzle
			circle(x-10, y+13, 14, cream)
			circle(x+10, y+13, 14, cream)
			rrect(x-6, y+18, 12, 17, 6, rgb(236, 96, 120))
			circle(x-10, y+13, 14, cream)
			circle(x+10, y+13, 14, cream)
			line(x, y+8, x, y+16, 2, ink)
			rrect(x-8, y+1, 16, 11, 5.5, ink)
			circle(x-3, y+4, 2, rgba(255, 255, 255, 150))
			// eyes
			for _, s := range []float64{-1, 1} {
				circle(x+s*14, y-12, 5, ink)
				circle(x+s*14+1.5, y-13.5, 1.6, cWhite)
			}
		}},
		{"Watattac", newWatattac, rgb(222, 112, 18), func(x, y float64) {
			for i, r := range []float64{50, 39, 28} {
				c := col(cWhite)
				if i%2 == 1 {
					c = rgb(200, 30, 30)
				}
				circle(x, y+2, r, c)
			}
			circle(x, y+2, 28, rgb(200, 30, 30))
			otxtRaw("20", x, y+2, 32, cWhite, 0)
			mcs(52, x-66, y+14, 0.34, -0.3)
			mcs(52, x+66, y+14, 0.34, 0.3)
		}},
		{"Crazy 8s", newCrazy8, rgb(30, 30, 30), func(x, y float64) {
			cs := []col{rgb(214, 40, 40), rgb(244, 190, 20), rgb(40, 160, 70), rgb(40, 100, 210)}
			for i := 0; i < 8; i++ {
				wedge(x, y, 0.1, 190, float64(i)*math.Pi/4, float64(i+1)*math.Pi/4, cs[i%4])
			}
			circle(x, y, 44, rgba(0, 0, 0, 90))
			otxtRaw("8", x, y, 78, cWhite, 0)
		}},
		{"Scratch Tickets", newScratch, rgb(214, 44, 110), func(x, y float64) {
			rrect(x-70, y-44, 140, 92, 12, rgb(250, 214, 70))
			rrectS(x-70, y-44, 140, 92, 12, 3, rgb(200, 30, 60))
			for i := 0; i < 6; i++ {
				cx, cy := x-44+float64(i%3)*44, y-18+float64(i/3)*40
				rrect(cx-18, cy-15, 36, 30, 6, rgb(190, 196, 208))
			}
			rrect(x-18, y-33, 36, 30, 6, cWhite)
			txt("50", x, y-18, 17, rgb(40, 30, 10), 0)
			rrect(x+26, y+7, 36, 30, 6, cWhite)
			txt("50", x+44, y+22, 17, rgb(40, 30, 10), 0)
			line(x-52, y+34, x-36, y+10, 9, cWhite)
			circle(x-58, y+40, 14, rgb(200, 150, 20))
			circle(x-58, y+40, 10, rgb(250, 215, 80))
		}},
		{"Roulette", newRoulette, rgb(20, 22, 28), func(x, y float64) {
			circle(x, y+2, 54, rgb(200, 160, 60))
			circle(x, y+2, 50, rgb(92, 52, 20))
			for i := 0; i < 18; i++ {
				c := rgb(190, 20, 20)
				if i%2 == 1 {
					c = rgb(22, 22, 22)
				}
				if i == 0 {
					c = rgb(20, 150, 60)
				}
				wedge(x, y+2, 18, 44, float64(i)*math.Pi/9, float64(i+1)*math.Pi/9, c)
			}
			circle(x, y+2, 18, rgb(210, 180, 90))
			circle(x, y+2, 6, rgb(120, 80, 30))
			circle(x+30, y-12, 5, cWhite)
		}},
		{"Slots", newSlots, rgb(232, 172, 22), func(x, y float64) {
			for i := -1; i <= 1; i++ {
				otxtRaw("7", x+float64(i)*52, y+2, 84, rgb(225, 25, 25), 0)
			}
		}},
		{"Craps", newCraps, rgb(8, 86, 44), func(x, y float64) {
			ring(x, y+60, 120, 3, rgba(255, 255, 255, 90))
			ring(x, y+60, 100, 2, rgba(255, 255, 255, 60))
			dieRaw(x-32, y+8, 58, 5, -0.25)
			dieRaw(x+34, y-6, 58, 3, 0.3)
		}},
		{"Online", newNet, rgb(14, 70, 120), func(x, y float64) {
			circle(x, y+2, 46, rgb(70, 170, 235))
			ring(x, y+2, 46, 3, cWhite)
			for _, r := range []float64{16, 32} {
				p := &vector.Path{}
				p.MoveTo(X(x), Y(y-44))
				p.QuadTo(X(x-r*1.9), Y(y+2), X(x), Y(y+48))
				p.QuadTo(X(x+r*1.9), Y(y+2), X(x), Y(y-44))
				vector.StrokePath(scr, p, &vector.StrokeOptions{Width: L(2.2)}, pathOp(cWhite))
			}
			line(x-46, y+2, x+46, y+2, 2.2, cWhite)
			line(x-40, y-20, x+40, y-20, 2, cWhite)
			line(x-40, y+24, x+40, y+24, 2, cWhite)
			person(x-70, y+14, rgb(255, 215, 80))
			person(x+70, y+14, rgb(255, 120, 120))
		}},
		{"Keno", newKeno, rgb(40, 30, 112), func(x, y float64) {
			lit := map[int]bool{1: true, 5: true, 8: true, 12: true, 15: true, 19: true}
			for i := 0; i < 21; i++ {
				cx, cy := x-72+float64(i%7)*24, y-26+float64(i/7)*26
				if lit[i] {
					circle(cx, cy, 10, gold)
					circle(cx, cy, 6, cWhite)
				} else {
					circle(cx, cy, 9, rgba(255, 255, 255, 50))
				}
			}
		}},
	}}
}

func (m *Menu) Frame(a *App) {
	t := tbl()
	otxt("GAMBLR", 640, 50, 62, cGold, 0)
	txt(t.blurb, 640, 94, 18, rgba(255, 255, 255, 170), 0)
	a.topBarMenu()
	if a.button("Shop", 22, 20, 150, 52, true) {
		a.setScene(&Shop{})
		return
	}
	var items []menuItem
	for _, it := range m.items {
		if t.has(it.name) {
			items = append(items, it)
		}
	}
	rows := (len(items) + 5) / 6
	y0 := 122 + float64(3-rows)*89
	for i, it := range items {
		x, y := 46+float64(i%6)*200, y0+float64(i/6)*178
		if rem := len(items) % 6; rem != 0 && i >= len(items)-rem {
			x += float64(6-rem) * 200 / 2
		}
		hov := a.hot(x, y, tileW, tileH)
		if hov {
			y -= 4
		}
		sprite("tileshadow", x-4, y-4, tileW+8, tileH+14, func() { rrect(4, 10, tileW, tileH, 16, rgba(0, 0, 0, 90)) })
		sprite(fmt.Sprint("tile|", it.name, hov, curSkin), x-4, y-4, tileW+8, tileH+8, func() {
			rrect(4, 4, tileW, tileH, 16, it.bg)
			it.icon(4+tileW/2, 4+60)
			rect(4, 4+118, tileW, tileH-118, rgba(0, 0, 0, 110))
			if hov {
				rect(4, 4, tileW, tileH, rgba(255, 255, 255, 26))
			}
			// trim anything that spilled past the rounded tile
			op := pathOp(cWhite)
			op.Blend = ebiten.BlendDestinationIn
			vector.FillPath(scr, rrPath(4, 4, tileW, tileH, 16), nil, op)
			eraseRect(-20, -20, 24, tileH+60)
			eraseRect(4+tileW, -20, 40, tileH+60)
			eraseRect(-20, -20, tileW+60, 24)
			eraseRect(-20, 4+tileH, tileW+60, 40)
			if hov {
				rrectS(4, 4, tileW, tileH, 16, 3.5, cGold)
			} else {
				rrectS(4, 4, tileW, tileH, 16, 2, rgba(255, 255, 255, 70))
			}
			otxtRaw(it.name, 4+tileW/2, 4+141, 19, cWhite, 0)
		})
		if hov && a.click {
			sfx("click")
			rollBotSkins()
			a.setScene(it.mk(a))
			return
		}
	}
	// pick a room
	for i := range tables {
		x, open := 250+float64(i)*158, a.tableOpen(i)
		name := tables[i].name
		if !open {
			name += "  (locked)"
		}
		if i == curTable {
			psz := 18.0
			if w := txtW(name, psz); w > 126 {
				psz *= 126 / w
			}
			pill(name, x+75, 688, psz, cGold, cBlack)
		} else if a.button(name, x, 670, 150, 36, true) {
			if open {
				curTable = i
			} else {
				a.say(tables[i].lock)
			}
		}
	}
	st, _ := updStatus()
	s := "v" + Version
	if st != "" {
		s += "  ·  " + st
	}
	txt(s, 43, 690, 16, rgba(255, 255, 255, 150), -1)
	txt("F11 fullscreen", 1237, 690, 16, rgba(255, 255, 255, 150), 1)
	sl := "Short numbers: off"
	if shortNums {
		sl = "Short numbers: on"
	}
	if a.button(sl, 334, 18, 176, 28, true) {
		shortNums = !shortNums
		a.save()
	}
	ll := "Luck: on"
	if noLuck {
		ll = "Luck: off (fair play)"
	}
	if a.button(ll, 334, 50, 176, 28, true) {
		noLuck = !noLuck
		a.save()
	}
}
