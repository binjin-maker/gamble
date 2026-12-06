package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

type Card = int

func rankOf(c Card) int { return c % 13 }
func suitOf(c Card) int { return c / 13 }

type Deck struct{ c []Card }

func newDeck(decks int) *Deck {
	d := &Deck{}
	for n := 0; n < decks; n++ {
		for i := 0; i < 52; i++ {
			d.c = append(d.c, i)
		}
	}
	rand.Shuffle(len(d.c), func(i, j int) { d.c[i], d.c[j] = d.c[j], d.c[i] })
	return d
}

func (d *Deck) draw() Card {
	c := d.c[len(d.c)-1]
	d.c = d.c[:len(d.c)-1]
	return c
}

var handNames = []string{"High Card", "Pair", "Two Pair", "Three of a Kind", "Straight", "Flush", "Full House", "Four of a Kind", "Straight Flush"}

func eval5(c []Card) int {
	var cnt [13]int
	flush := true
	for i, x := range c {
		cnt[rankOf(x)]++
		if i > 0 && suitOf(x) != suitOf(c[0]) {
			flush = false
		}
	}
	type rc struct{ r, n int }
	var g []rc
	for r := 12; r >= 0; r-- {
		if cnt[r] > 0 {
			g = append(g, rc{r, cnt[r]})
		}
	}
	sort.SliceStable(g, func(i, j int) bool { return g[i].n > g[j].n })
	straight, hi := false, 0
	if len(g) == 5 {
		if g[0].r-g[4].r == 4 {
			straight, hi = true, g[0].r
		} else if g[0].r == 12 && g[1].r == 3 {
			straight, hi = true, 3
		}
	}
	cat := 0
	switch {
	case straight && flush:
		cat = 8
	case g[0].n == 4:
		cat = 7
	case g[0].n == 3 && g[1].n == 2:
		cat = 6
	case flush:
		cat = 5
	case straight:
		cat = 4
	case g[0].n == 3:
		cat = 3
	case g[0].n == 2 && g[1].n == 2:
		cat = 2
	case g[0].n == 2:
		cat = 1
	}
	v := cat << 20
	if straight {
		return v | hi<<16
	}
	sh := 16
	for _, x := range g {
		v |= x.r << sh
		sh -= 4
	}
	return v
}

func bestHand(c []Card) int {
	n := len(c)
	if n == 5 {
		return eval5(c)
	}
	best := 0
	h := make([]Card, 5)
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			for d := b + 1; d < n; d++ {
				for e := d + 1; e < n; e++ {
					for f := e + 1; f < n; f++ {
						h[0], h[1], h[2], h[3], h[4] = c[a], c[b], c[d], c[e], c[f]
						if v := eval5(h); v > best {
							best = v
						}
					}
				}
			}
		}
	}
	return best
}

func handName(v int) string {
	cat := v >> 20
	if cat == 8 && (v>>16)&15 == 12 {
		return "Royal Flush"
	}
	return handNames[cat]
}

// three card poker: 5 SF, 4 trips, 3 straight, 2 flush, 1 pair, 0 high
func eval3(c []Card) int {
	r := []int{rankOf(c[0]), rankOf(c[1]), rankOf(c[2])}
	sort.Sort(sort.Reverse(sort.IntSlice(r)))
	flush := suitOf(c[0]) == suitOf(c[1]) && suitOf(c[1]) == suitOf(c[2])
	straight := r[0]-r[1] == 1 && r[1]-r[2] == 1
	if r[0] == 12 && r[1] == 1 && r[2] == 0 {
		straight = true
		r = []int{1, 0, -1}
	}
	cat := 0
	switch {
	case straight && flush:
		cat = 5
	case r[0] == r[2]:
		cat = 4
	case straight:
		cat = 3
	case flush:
		cat = 2
	case r[0] == r[1] || r[1] == r[2]:
		cat = 1
		if r[1] == r[2] {
			r = []int{r[1], r[2], r[0]}
		}
	}
	return cat<<16 | (r[0]+1)<<8 | (r[1]+1)<<4 | (r[2] + 1)
}

var hand3Names = []string{"High Card", "Pair", "Flush", "Straight", "Three of a Kind", "Straight Flush"}

// ---- animated card ----

type vcard struct {
	c      Card
	x, y   float64
	tx, ty float64
	up     bool
	f      float64
	rot    float64
	sc     float64
	dim    bool
	lift   float64
	skin   int
	house  bool
	fx     int // a bot's own move effect
}

const deckX, deckY = 640.0, -140.0

func newV(c Card, tx, ty float64, up bool) *vcard {
	sfx("card")
	return &vcard{c: c, x: deckX, y: deckY, tx: tx, ty: ty, up: up, sc: 1, skin: curSkin}
}

// house deals a card in the classic deck (dealer and bots don't wear your skin).
func house(v *vcard) *vcard {
	v.skin = skinIdx(tbl().house)
	v.house = true
	return v
}

func (v *vcard) draw(a *App) {
	k := math.Min(1, a.dt*14)
	ox, oy := v.x, v.y
	v.x += (v.tx - v.x) * k
	v.y += (v.ty - v.y) * k
	if v.ty != 0 && math.Hypot(v.x-ox, v.y-oy) > 4 {
		if !v.house {
			a.trail(ox, oy-v.lift, v.x, v.y-v.lift)
		} else if v.fx > 0 {
			a.trailFx(v.fx, ox, oy-v.lift, v.x, v.y-v.lift)
		}
	}
	if v.up && v.f < 1 {
		v.f = math.Min(1, v.f+a.dt*6)
	} else if !v.up && v.f > 0 {
		v.f = math.Max(0, v.f-a.dt*6)
	}
	id, xs := 52, 1-2*v.f
	if v.f >= 0.5 {
		id, xs = v.c, 2*v.f-1
	}
	if xs < 0.02 {
		xs = 0.02
	}
	t := 1.0
	if v.dim {
		t = 0.5
	}
	drawCardS(v.skin, id, v.x, v.y-v.lift, v.sc, v.rot, xs, t)
	if !v.house && xs > 0.6 { // your augments ride on your cards
		a.cardAugs(v.x, v.y-v.lift, v.sc)
	}
}

func drawAll(a *App, cs []*vcard) {
	for _, c := range cs {
		c.draw(a)
	}
}

// rowLayout centers n cards at cx with given spacing
func rowLayout(cs []*vcard, cx, y, gap float64) {
	n := float64(len(cs))
	for i, c := range cs {
		c.tx = cx + (float64(i)-(n-1)/2)*gap
		c.ty = y
	}
}

// ---- bet selector ----

type BetSel struct {
	amt    int64
	sx, sy float64
	r      float64
	label  string
	hide   bool
	shown  int64
	flying int
	init   bool
	want   int64
}

func (b *BetSel) at(x, y, r float64, label string) { b.sx, b.sy, b.r, b.label = x, y, r, label }

func (b *BetSel) ui(a *App, on bool) {
	if !b.init {
		b.init = true
		if b.r == 0 {
			b.at(190, 520, 20, "BET")
		}
		b.shown = b.amt
		b.want = b.amt
	}
	if b.amt > a.bal && on {
		b.amt = a.bal
	}
	// after a bust-and-refill, put the usual bet back instead of leaving it at 0
	if on && b.amt == 0 && b.want > 0 && a.bal > 0 {
		b.amt = min(b.want, a.bal)
	}
	if b.shown > b.amt || b.flying == 0 {
		b.shown = b.amt
	}
	if !b.hide {
		if b.label != "" {
			r := b.r + 8
			sprite(fmt.Sprint("spot|", r), b.sx-r-3, b.sy-r-3, 2*r+6, 2*r+6, func() { ring(r+3, r+3, r, 2.5, rgba(255, 255, 255, 60)) })
			txt(b.label, b.sx, b.sy+r+13, 15, rgba(255, 255, 255, 150), 0)
		}
		chipPile(b.sx, b.sy, b.r, b.shown)
	}
	otxt("Bet: "+fmtN(b.amt), 34, 598, 30, cWhite, -1)
	if on && b.amt == 0 {
		txt("click chips to bet", 150, 600, 17, rgba(255, 255, 255, 170), -1)
	} else if on && !b.ok(a) && b.amt <= a.bal {
		txt("table minimum "+fmtN(tbl().minBet), 34+txtW("Bet: "+fmtN(b.amt), 30)+14, 600, 17, rgb(255, 200, 90), -1)
	}
	slots := tray(sumS(a.bal, b.amt))
	for _, t := range slots {
		x, y, d := t.x, t.y, t.d
		afford := a.bal-b.amt >= d
		if !on {
			afford = a.bal >= d
		}
		ok := on && afford
		hov := ok && math.Hypot(a.mx-x, a.my-y) < t.r+1
		if hov {
			y -= 4
		}
		if !afford {
			chipGrey(x, y, t.r, d)
		} else {
			chip(x, y, t.r, d, true)
			if !on {
				sprite(fmt.Sprint("chipdim", t.r), x-30, y-30, 60, 60, func() { circle(30, 30, t.r+1, rgba(0, 40, 10, 150)) })
			}
		}
		if hov && a.click {
			b.amt += d
			b.want = b.amt
			b.flying++
			tx, ty := pileTop(b.sx, b.sy, b.r, b.amt, d)
			a.fly(d, x, y, tx, ty, t.r, b.r, 0, func() {
				b.flying--
				b.shown = min(b.shown+d, b.amt)
				sfx("chip")
			})
		}
	}
	if a.button("Clear", 372, 578, 92, 40, on && b.amt > 0) {
		for i, c := range pileCols(b.shown) {
			tx, ty := 62.0, 664.0
			for _, t := range slots {
				if t.d == c.d {
					tx, ty = t.x, t.y
				}
			}
			a.fly(c.d, b.sx, b.sy, tx, ty, b.r, trayR, float64(i)*0.05, nil)
		}
		b.amt, b.shown, b.flying, b.want = 0, 0, 0, 0
	}
}

// ok: there is a bet, you can cover it, and it meets the table minimum (or is all you have).
func (b *BetSel) ok(a *App) bool {
	return b.amt > 0 && b.amt <= a.bal && b.amt >= min(tbl().minBet, a.bal)
}
