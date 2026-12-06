package main

import (
	"fmt"
	"math"
	"math/rand"
)

// Augments: parts you win from crates (sold in the Club only). Two can be fitted at once,
// never two of the same kind. They show as small devices on your cards. Off at online tables.

// crates: the dearer the crate, the better the odds; the top one has no Common or Rare at all
type crateTier struct {
	name  string
	price Cash
	odds  []float64 // by rarity, index 1-5
}

var crates = []crateTier{
	{"Standard", 50000, []float64{0, 0.50, 0.28, 0.14, 0.065, 0.015}},
	{"Premium", 500000, []float64{0, 0.25, 0.35, 0.25, 0.11, 0.04}},
	{"Elite", 5000000, []float64{0, 0.08, 0.27, 0.38, 0.20, 0.07}},
	{"Royal", 50000000, []float64{0, 0, 0, 0.55, 0.32, 0.13}},
	{"Imperial", 500000000, []float64{0, 0, 0, 0, 0.70, 0.30}},
}

var augNames = []string{"Forecaster", "Gold", "Pulse", "Gambler's"}
var rarNames = []string{"", "Common", "Rare", "Epic", "Legendary", "Mythic"}
var rarCols = []col{{}, rgb(190, 190, 190), rgb(80, 160, 255), rgb(180, 90, 255), rgb(255, 170, 40), rgb(255, 70, 90)}

var (
	foreLuck  = []int{0, 2, 5, 8, 12, 15}
	goldEvery = []int{0, 5, 4, 3, 2, 1}
	goldPct   = []Cash{0, 20, 20, 25, 30, 30}
	pulseGain = []int{0, 1, 2, 3, 4, 0}
	coinWin   = []float64{0, 0.5, 0.65, 0.7, 0.7, 0.7}
	coinLuck  = []int{0, 0, 0, 0, 5, 10}
)

type augItem struct{ t, r int }

type crateSpin struct {
	items []augItem
	price Cash
	t0    float64
	done  bool
}

// what a game has to offer for the two abilities you trigger yourself
type augGame interface {
	augTurn(a *App) bool            // a hand is on and it's your move
	augPulse(a *App) Cash           // every bot still in adds to the pot; returns how much
	augFold(a *App, me bool) string // fold you, or a random bot still in (its name, "" if none)
}

func augDesc(t, r int) string {
	switch t {
	case 0:
		return fmt.Sprintf("+%d%% luck, always on.", foreLuck[r])
	case 1:
		if r == 5 {
			return "Every win pays out 30% more."
		}
		return fmt.Sprintf("Every %s win pays out %.0f%% more.", []string{"", "", "second", "third", "fourth", "fifth"}[goldEvery[r]], goldPct[r])
	case 2:
		if r == 5 {
			return "Unlimited pulses. A pulse makes every bot add to the pot."
		}
		return fmt.Sprintf("+%d pulse charge per win. A pulse makes every bot add to the pot.", pulseGain[r])
	}
	s := fmt.Sprintf("Once a hand, flip a coin: %.0f%% a bot must fold, %.0f%% you must.", coinWin[r]*100, 100-coinWin[r]*100)
	if coinLuck[r] > 0 {
		s += fmt.Sprintf(" +%d%% luck.", coinLuck[r])
	}
	return s
}

// augR is the rarity of augment t if it's fitted, else 0.
func (a *App) augR(t int) int {
	if _, on := a.scene.(*Net); on {
		return 0
	}
	for _, s := range a.slots {
		if s == t {
			return a.aug[t]
		}
	}
	return 0
}

func (a *App) augLuck() int { return foreLuck[a.augR(0)] + coinLuck[a.augR(3)] }

// augWin runs when a round ends in profit.
func (a *App) augWin(profit Cash) {
	if r := a.augR(1); r > 0 {
		a.goldN++
		if a.goldN%goldEvery[r] == 0 {
			bonus := idiv(profit, 100)*goldPct[r] + idiv(imod(profit, 100)*goldPct[r], 100)
			a.bal += bonus
			a.lastBal += bonus
			a.say("Gold Augment: +" + fmtN(bonus))
		}
	}
	if r := a.augR(2); r > 0 {
		a.pulse = min(99, a.pulse+pulseGain[r])
	}
}

// augBar is the pair of ability buttons shown in games with bots.
func (a *App) augBar() {
	g, ok := a.scene.(augGame)
	if !ok {
		return
	}
	if a.scene.Idle() {
		a.coinUsed = false
	}
	x := 212.0 // clear of the top-left seat's cards
	if r := a.augR(2); r > 0 {
		lbl := fmt.Sprintf("Pulse (%d)", a.pulse)
		if r == 5 {
			lbl = "Pulse (unlimited)"
		}
		if a.button(lbl, x, 92, 170, 34, g.augTurn(a) && (r == 5 || a.pulse > 0)) {
			if n := g.augPulse(a); n > 0 {
				if r < 5 {
					a.pulse--
				}
				a.say("Pulse! The bots add " + fmtN(n) + " to the pot")
				sfx("bigwin")
			} else {
				a.say("Nobody left to pulse")
			}
		}
		x += 180
	}
	if r := a.augR(3); r > 0 {
		if a.button("Coin flip", x, 92, 150, 34, g.augTurn(a) && !a.coinUsed) {
			a.coinUsed = true
			if rand.Float64() < coinWin[r] {
				if n := g.augFold(a, false); n != "" {
					a.say("Heads! " + n + " has to fold")
					sfx("win")
				} else {
					a.say("Heads - but there's nobody left to fold")
				}
			} else {
				a.say("Tails. You have to fold")
				g.augFold(a, true)
			}
		}
	}
}

// augIcon draws the little device for augment t at rarity r.
func augIcon(x, y, sz float64, t, r int) {
	sprite(fmt.Sprint("aug|", t, r, sz), x-sz/2-1, y-sz/2-1, sz+2, sz+2, func() {
		u := sz / 20
		rrect(1, 1, sz, sz, 4*u, rarCols[r])
		rrect(1+1.6*u, 1+1.6*u, sz-3.2*u, sz-3.2*u, 3*u, rgb(18, 20, 28))
		cx, cy := 1+sz/2, 1+sz/2
		switch t {
		case 0: // a radar dish
			ring(cx, cy+1*u, 5.4*u, 1.3*u, rgb(90, 220, 255))
			circle(cx, cy+1*u, 1.8*u, rgb(200, 245, 255))
			line(cx, cy+1*u, cx+4.6*u, cy-5*u, 1.2*u, rgb(90, 220, 255))
		case 1: // a coin
			circle(cx, cy, 6*u, rgb(255, 200, 40))
			circle(cx, cy, 4.2*u, rgb(255, 236, 130))
			rect(cx-0.8*u, cy-2.8*u, 1.6*u, 5.6*u, rgb(200, 140, 0))
		case 2: // a heartbeat
			pts := []float64{-7, 0, -3.5, 0, -1.5, -5, 1, 5, 3, 0, 7, 0}
			for i := 0; i+3 < len(pts); i += 2 {
				line(cx+pts[i]*u, cy+pts[i+1]*u, cx+pts[i+2]*u, cy+pts[i+3]*u, 1.5*u, rgb(255, 80, 200))
			}
		default: // a two-faced coin
			circle(cx, cy, 6*u, rgb(240, 240, 245))
			wedge(cx, cy, 0, 6*u, -math.Pi/2, math.Pi/2, rgb(230, 50, 60))
			line(cx, cy-6*u, cx, cy+6*u, 1*u, rgb(18, 20, 28))
		}
		circle(1+sz-3.4*u, 1+3.4*u, 1.3*u, rarCols[r]) // status light
	})
}

// cardAugs draws your fitted devices along the bottom of one of your cards.
func (a *App) cardAugs(x, y, sc float64) {
	k := 0
	for _, t := range a.slots {
		if t >= 0 && a.aug[t] > 0 {
			augIcon(x-34*sc+float64(k)*19*sc, y+60*sc, 16*sc, t, a.aug[t])
			k++
		}
	}
}

func rollAug(odds []float64) augItem {
	r, x := 4, rand.Float64()
	for i := 5; i >= 1; i-- {
		if x < odds[i] {
			r = i
			break
		}
		x -= odds[i]
	}
	return augItem{rand.Intn(len(augNames)), r}
}

// crateTake puts the crate's prize in your collection (or sells back a part you don't need).
func (a *App) crateTake() {
	c := a.crate
	if c == nil || c.done {
		return
	}
	c.done = true
	it := c.items[len(c.items)-5]
	name := rarNames[it.r] + " " + augNames[it.t]
	if it.r > a.aug[it.t] {
		a.aug[it.t] = it.r
		a.say("You got the " + name + " Augment!")
		sfx("bigwin")
	} else {
		back := idiv(c.price, 4)
		a.bal += back
		a.say(name + " - you already have one as good. Sold for " + fmtN(back))
	}
	a.save()
}

// augments is the shop tab: the crate, the spin, and your two slots.
func (s *Shop) augments(a *App) {
	const iw = 132.0
	if c := a.crate; c != nil {
		t := a.now - c.t0
		stop := float64(len(c.items)-5) * iw
		p := math.Min(1, t/4.6)
		off := stop * (1 - math.Pow(1-p, 3.2))
		for i, it := range c.items {
			x := 640 + float64(i)*iw - off
			if x < -iw || x > 1280+iw {
				continue
			}
			sprite(fmt.Sprint("citem|", it.t, it.r), x-iw/2+4, 150, iw-8, 118, func() {
				rrect(0, 0, iw-8, 118, 10, rgb(14, 22, 18))
				rrectS(1, 1, iw-10, 116, 9, 3, rarCols[it.r])
				txt(augNames[it.t], (iw-8)/2, 86, 17, cWhite, 0)
				txt(rarNames[it.r], (iw-8)/2, 104, 13, rarCols[it.r], 0)
			})
			augIcon(x, 190, 48, it.t, it.r)
		}
		poly(cGold, 640-10, 140, 640+10, 140, 640, 156)
		poly(cGold, 640-10, 278, 640+10, 278, 640, 262)
		if p >= 1 && !c.done {
			a.crateTake()
		}
		if int(off/iw) != int((stop*(1-math.Pow(1-math.Min(1, (t-a.dt)/4.6), 3.2)))/iw) && !c.done {
			sfx("click")
		}
	} else {
		otxt("Augment Crates", 640, 176, 34, cGold, 0)
		txt("Every crate holds one augment part. Rarer parts are stronger, and dearer crates have better odds.", 640, 214, 17, rgba(255, 255, 255, 190), 0)
		txt("A part no better than the one you have is sold back for a quarter of the crate's price.", 640, 240, 15, rgba(255, 255, 255, 150), 0)
	}
	spinning := a.crate != nil && !a.crate.done
	for i, ct := range crates {
		x := 44 + float64(i)*240
		if curTable == 1 {
			if a.button(ct.name+"  ·  "+fmtN(ct.price), x, 280, 228, 44, !spinning && a.green() >= ct.price) {
				a.bal -= ct.price
				c := &crateSpin{t0: a.now, price: ct.price}
				for k := 0; k < 44; k++ {
					c.items = append(c.items, rollAug(ct.odds))
				}
				a.crate = c
				sfx("chip")
			}
		} else {
			txt(ct.name+"  ·  "+fmtN(ct.price), x+114, 302, 16, rgba(255, 255, 255, 130), 0)
		}
		// the odds, rarity by rarity
		ox := x + 114 - 92
		for r := 1; r <= 5; r++ {
			if ct.odds[r] > 0 {
				txt(fmt.Sprintf("%s %g%%", rarNames[r][:1], math.Round(ct.odds[r]*1000)/10), ox+float64(r-1)*46, 336, 12, rarCols[r], 0)
			}
		}
	}
	if curTable != 1 {
		txt("Crates are only sold in the Club. Walk in through the Club to buy one.", 640, 268, 16, rgb(255, 130, 225), 0)
	}
	used := 0
	for _, t := range a.slots {
		if t >= 0 {
			used++
		}
	}
	txt(fmt.Sprintf("Fitted %d / 2   ·   they show on your cards   ·   augments are off at online tables", used), 640, 364, 15, rgba(255, 255, 255, 170), 0)
	for t := range augNames {
		y := 384 + float64(t)*78
		r := a.aug[t]
		slot := -1
		for k, st := range a.slots {
			if st == t {
				slot = k
			}
		}
		sprite(fmt.Sprint("augrow|", t, r, slot >= 0), 150, y, 980, 72, func() {
			rrect(0, 0, 980, 68, 12, rgba(0, 0, 0, 110))
			c := rgba(255, 255, 255, 50)
			if slot >= 0 {
				c = cGold
			}
			rrectS(1, 1, 978, 66, 11, 2, c)
			if r == 0 {
				otxtRaw(augNames[t]+" Augment", 84, 24, 22, rgba(255, 255, 255, 120), -1)
				txt("Not found yet", 84, 48, 15, rgba(255, 255, 255, 110), -1)
				return
			}
			otxtRaw(augNames[t]+" Augment", 84, 24, 22, cWhite, -1)
			txt(rarNames[r], 86+txtW(augNames[t]+" Augment", 22)+14, 25, 17, rarCols[r], -1)
			txt(augDesc(t, r), 84, 48, 15, rgba(255, 255, 255, 200), -1)
		})
		if r == 0 {
			continue
		}
		augIcon(190, y+34, 44, t, r)
		if slot >= 0 {
			if a.button("Remove", 970, y+14, 140, 40, true) {
				a.slots[slot] = -1
				a.save()
			}
		} else if a.button("Fit", 970, y+14, 140, 40, used < 2) {
			for k, st := range a.slots {
				if st < 0 {
					a.slots[k] = t
					break
				}
			}
			a.save()
		}
	}
}
