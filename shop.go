package main

import (
	"fmt"
	"math"
)

type Shop struct {
	tab    int
	px, py [64]float64
	page   int
	init   bool
}

func (s *Shop) Idle() bool { return true }

func (s *Shop) Close(a *App) {
	a.crateTake() // a crate still spinning pays out anyway
	a.crate = nil
	a.name = cleanName(a.name)
	a.save()
}

const shopW = 230.0

func shopPos(i int) (float64, float64) { return 43 + float64(i%5)*241, 150 + float64(i/5)*262 }

func shopTile(key string, x, y, w, h float64, eq bool, name string) {
	sprite(fmt.Sprint(key, h), x-4, y-4, w+8, h+14, func() {
		rrect(4, 10, w, h, 16, rgba(0, 0, 0, 80))
		rrect(4, 4, w, h, 16, rgb(12, 74, 30))
		if eq {
			rrectS(4, 4, w, h, 16, 3.5, cGold)
		} else {
			rrectS(4, 4, w, h, 16, 2, rgba(255, 215, 80, 110))
		}
		sz := 23.0
		if tw := txtW(name, sz); tw > w-16 {
			sz *= (w - 16) / tw
		}
		otxtRaw(name, 4+w/2, h-80, sz, cWhite, 0)
	})
}

// shopBuy draws the Equipped / Equip / Buy control; returns 1 to equip, 2 when bought.
func (a *App) shopBuy(x, y, w, h float64, own, eq bool, price Cash) int {
	switch {
	case eq:
		pill("Equipped", x+w/2, y+h-30, 20, cGold, cBlack)
	case own:
		bw := min(160, w-16)
		if a.button("Equip", x+w/2-bw/2, y+h-52, bw, 44, true) {
			return 1
		}
	default:
		bw := min(200, w-16)
		if a.button("Buy  "+fmtT(price), x+w/2-bw/2, y+h-52, bw, 44, a.green() >= price) {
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
	for i, n := range []string{"Card Skins", "Move Effects", "Upgrades", "Augments"} {
		x := 292 + float64(i)*196
		if s.tab == i {
			pill(n, x+92, 110, 22, cGold, cBlack)
		} else if a.button(n, x, 88, 184, 44, true) {
			s.tab, s.page = i, 0
			a.parts = nil
			s.init = false
		}
	}
	txt("Online name", 38, 84, 13, rgba(255, 255, 255, 150), -1)
	if a.field(&a.name, 36, 92, 240, 36, 14, "Your online name") {
		a.focus = nil
	}
	if a.button("Wipe Data", 1096, 92, 150, 36, true) {
		a.confirm, a.quitAsk, a.wipeAsk = true, false, true
	}
	if a.blue > 0 {
		txt("The shop only takes green buckaroos. Blue starting money stays at the tables.", 640, 707, 14, rgb(150, 205, 255), 0)
	}
	if s.tab == 2 {
		s.upgrades(a)
		return
	}
	if s.tab == 3 {
		s.augments(a)
		return
	}
	const fw, fh = 164.0, 178.0
	// both lists come 21 to a page: three rows of seven
	pages := (len(effects) + 20) / 21
	if s.tab == 0 {
		pages = (len(skins) + 20) / 21
	}
	if a.button("<", 3, 380, 29, 70, s.page > 0) {
		s.page--
		a.parts, s.init = nil, false
	}
	if a.button(">", 1248, 380, 29, 70, s.page < pages-1) {
		s.page++
		a.parts, s.init = nil, false
	}
	txt(fmt.Sprintf("page %d / %d", s.page+1, pages), 1244, 707, 14, rgba(255, 255, 255, 170), 1)
	if s.tab == 0 {
		for i, k := range skins {
			if i/21 != s.page {
				continue
			}
			x, y := 36+float64(i%7)*174, 142+float64(i%21/7)*186
			eq := a.skin == i
			shopTile(fmt.Sprint("shop|", i, eq), x, y, fw, fh, eq, k.name)
			drawCardS(i, 52, x+fw/2-32, y+54, 0.38, -0.12, 1, 1)
			drawCardS(i, 37, x+fw/2, y+52, 0.38, 0, 1, 1)
			drawCardS(i, 51, x+fw/2+32, y+54, 0.38, 0.12, 1, 1)
			if skinLuck[i] > 0 {
				txt(fmt.Sprintf("+%d%% luck", skinLuck[i]), x+fw-9, y+15, 13, cGold, 1)
			}
			// which room owning it gets you into
			switch {
			case k.name == "Neon" || k.name == "Ice":
				txt("Club", x+10, y+15, 13, rgb(255, 130, 225), -1)
			case k.name == "Pure Gold" || k.name == "Diamond" || k.name == "Ruby":
				txt("VIP", x+10, y+15, 13, rgb(255, 232, 150), -1)
			case k.price >= 2000000000000:
				txt("Trillionaire", x+10, y+15, 13, rgb(150, 255, 200), -1)
			case k.price >= 10000000:
				txt("Billionaire", x+10, y+15, 13, rgb(170, 230, 255), -1)
			}
			if r := a.shopBuy(x, y, fw, fh, a.owned[i], eq, k.price); r > 0 {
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
	txt("Hover over an effect to see it", 36, 707, 14, rgba(255, 255, 255, 170), -1)
	for i, e := range effects {
		if i/21 != s.page {
			continue
		}
		k := i % 21
		x, y := 36+float64(k%7)*174, 142+float64(k/7)*186
		eq := a.fx == i
		shopTile(fmt.Sprint("shopfx|", i, eq), x, y, fw, fh, eq, e.name)
		// only the effect under the mouse plays: a whole page of them at once is too much to look at
		cx, cy := x+fw/2, y+54
		hov := a.mx >= x && a.mx < x+fw && a.my >= y && a.my < y+fh
		if hov {
			t := a.now*2.6 + float64(i)
			cx, cy = x+fw/2+math.Cos(t)*52, y+54+math.Sin(t*2)*20
		}
		// only move the trail's tail once the chip has travelled far enough to leave one
		if !s.init || !hov {
			s.px[i], s.py[i] = cx, cy
		} else if math.Hypot(cx-s.px[i], cy-s.py[i]) >= 3 {
			a.trailFx(i, s.px[i], s.py[i], cx, cy)
			s.px[i], s.py[i] = cx, cy
		}
		chip(cx, cy, 17, 25, false)
		if fxLuck[i] > 0 {
			txt(fmt.Sprintf("+%d%% luck", fxLuck[i]), x+fw-10, y+17, 15, cGold, 1)
		}
		if r := a.shopBuy(x, y, fw, fh, a.ownedFx[i], eq, e.price); r > 0 {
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

func upgradeTile(a *App, x float64, key, name string, lv, maxLv int, now, next string, price Cash, art func(), blurb []string) bool {
	const w, h, y = 520.0, 420.0, 160.0
	sprite(fmt.Sprint("upg|", key, lv), x-4, y-4, w+8, h+14, func() {
		rrect(4, 10, w, h, 18, rgba(0, 0, 0, 80))
		rrect(4, 4, w, h, 18, rgb(12, 74, 30))
		rrectS(4, 4, w, h, 18, 2, rgba(255, 215, 80, 110))
		art()
		otxtRaw(name, 4+w/2+50, 62, 36, cGold, 0)
		for i, l := range blurb {
			txt(l, 4+w/2, 150+float64(i)*26, 18, cWhite, 0)
		}
		for i := 0; i < maxLv; i++ {
			c := rgba(0, 0, 0, 120)
			if i < lv {
				c = cGold
			}
			rrect(4+w/2-float64(maxLv)*29+float64(i)*58+6, 232, 46, 14, 7, c)
		}
		txt("Now: "+now, 4+w/2, 276, 22, cWhite, 0)
		if next != "" {
			txt("Next: "+next, 4+w/2, 306, 22, cGold, 0)
		}
	})
	if lv >= maxLv {
		pill("Maxed out", x+w/2, y+h-52, 22, cGold, cBlack)
		return false
	}
	if a.button("Upgrade  "+fmtN(price), x+w/2-140, y+h-80, 280, 56, a.green() >= price) {
		a.bal -= price
		sfx("bigwin")
		return true
	}
	return false
}

func (s *Shop) upgrades(a *App) {
	lv := a.luckLv
	next, price := "", Cash(0)
	if lv+1 < len(luckLevels) {
		next, price = fmt.Sprintf("+%d%% luck", luckLevels[lv+1].pct), luckLevels[lv+1].price
	}
	if upgradeTile(a, 100, "luck", "Luck", lv, len(luckLevels)-1, fmt.Sprintf("+%d%% luck", luckLevels[lv].pct), next, price, func() {
		g := rgb(40, 180, 80)
		line(84, 78, 96, 112, 5, rgb(30, 130, 60))
		for _, p := range [][2]float64{{70, 50}, {98, 50}, {70, 78}, {98, 78}} {
			circle(p[0], p[1], 17, g)
		}
		circle(84, 64, 8, rgb(30, 140, 62))
	}, []string{"When a card is dealt to you, there's a chance the deck", "slips you a better one for that moment.", "Works in card games where you hold your own hand."}) {
		a.luckLv++
		a.save()
		a.say(fmt.Sprintf("Luck is now +%d%%", luckLevels[a.luckLv].pct))
	}
	gv := a.grace
	next, price = "", 0
	if gv+1 < len(graceLevels) {
		next, price = "start over with "+fmtN(graceLevels[gv+1].refill), graceLevels[gv+1].price
	}
	if upgradeTile(a, 660, "grace", "Gracefulness", gv, len(graceLevels)-1, "start over with "+fmtN(graceLevels[gv].refill), next, price, func() {
		wedge(84, 66, 0.1, 40, math.Pi, 2*math.Pi, rgb(230, 70, 70))
		wedge(84, 66, 0.1, 40, math.Pi*1.33, math.Pi*1.66, cWhite)
		line(44, 66, 84, 112, 2, cWhite)
		line(124, 66, 84, 112, 2, cWhite)
		line(84, 66, 84, 112, 2, cWhite)
		chipRaw(84, 114, 11, 100, false)
	}, []string{"Go broke more gracefully: the hand-out you get", "when you hit zero gets bigger.", "Each level costs more than it hands back."}) {
		a.grace++
		a.save()
		a.say("You now start over with " + fmtN(a.refill()))
	}
}
