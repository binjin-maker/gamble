package main

import "fmt"

// ---------- Video Poker (Jacks or Better) ----------

var vpNames = []string{"Royal Flush", "Straight Flush", "Four of a Kind", "Full House", "Flush", "Straight", "Three of a Kind", "Two Pair", "Jacks or Better"}
var vpPays = []int64{800, 50, 25, 9, 6, 4, 3, 2, 1}

type VP struct {
	bet   BetSel
	cs    []*vcard
	hold  [5]bool
	phase int // 0 idle, 1 holding
	hit   int
	msg   string
	msgC  col
	wag   int64
	deck  *Deck
}

func newVP(a *App) Scene { return &VP{bet: BetSel{}, hit: -1} }
func (g *VP) Idle() bool { return g.phase == 0 }

func vpRank(cs []*vcard) int {
	h := make([]Card, 5)
	for i, c := range cs {
		h[i] = c.c
	}
	v := eval5(h)
	cat := v >> 20
	switch cat {
	case 8:
		if (v>>16)&15 == 12 {
			return 0
		}
		return 1
	case 7:
		return 2
	case 6:
		return 3
	case 5:
		return 4
	case 4:
		return 5
	case 3:
		return 6
	case 2:
		return 7
	case 1:
		if (v>>16)&15 >= 9 {
			return 8
		}
	}
	return -1
}

func (g *VP) Frame(a *App) {
	if a.topBar("Video Poker") {
		a.setScene(a.menu)
		return
	}
	b := g.bet.amt
	if g.phase != 0 {
		b = g.wag
	}
	spriteAbs(fmt.Sprint("vp|", b, g.hit), 286, 88, 708, 240, func() {
		rrect(290, 92, 700, 232, 12, rgba(0, 0, 40, 170))
		rrectS(290, 92, 700, 232, 12, 3, cGold)
		for i, n := range vpNames {
			y := 108 + float64(i)*23.5
			c := col(cGold)
			if i == g.hit {
				rect(296, y-11, 688, 23, rgb(190, 30, 30))
				c = cWhite
			}
			txt(n, 320, y, 20, c, -1)
			txt("x"+fmt.Sprint(vpPays[i]), 760, y, 20, c, 1)
			txt(fmtN(vpPays[i]*b), 960, y, 20, c, 1)
		}
	})
	for i, c := range g.cs {
		c.tx, c.ty = 640+float64(i-2)*128, 440
		c.lift = 0
		if g.hold[i] {
			c.lift = 16
		}
		c.draw(a)
		if g.hold[i] {
			pill("HELD", c.tx, 545, 18, cGold, cBlack)
		}
		if g.phase == 1 && !a.busy() && a.click && a.hot(c.tx-55, 363, 110, 160) {
			g.hold[i] = !g.hold[i]
			sfx("click")
		}
	}
	if len(g.cs) == 0 {
		otxt("Jacks or Better", 640, 430, 44, rgba(255, 255, 255, 120), 0)
	}
	banner(g.msg, 585, 32, g.msgC)
	idle := g.phase == 0 && !a.busy()
	g.bet.ui(a, idle)
	if g.phase == 0 {
		if a.button("Deal", 900, 636, 220, 64, idle && g.bet.ok(a)) {
			g.wag = g.bet.amt
			a.bal -= g.wag
			g.cs, g.hold, g.hit, g.msg = nil, [5]bool{}, -1, ""
			d := newDeck(1)
			for i := 0; i < 5; i++ {
				a.after(0.12, func() { g.cs = append(g.cs, newV(luckyDraw(d, setScore(cardsOf(g.cs), 5)), 0, 0, true)) })
			}
			a.after(0.2, func() { g.phase = 1; g.deck = d })
			g.phase = 2
		}
	} else if g.phase == 1 {
		if g.msg == "" {
			banner("Click cards to hold", 585, 26, cWhite)
		}
		if a.button("Draw", 900, 636, 220, 64, !a.busy()) {
			g.phase = 2
			for i := range g.cs {
				if !g.hold[i] {
					i := i
					g.cs[i].up = false
					a.after(0.15, func() {
						var rest []Card
						for k, c := range g.cs {
							if k != i && c.up {
								rest = append(rest, c.c)
							}
						}
						g.cs[i] = newV(luckyDraw(g.deck, setScore(rest, len(rest)+1)), 0, 0, true)
					})
				}
			}
			a.after(0.5, func() {
				g.hit = vpRank(g.cs)
				var ret int64
				if g.hit >= 0 {
					ret = mulS(g.wag, vpPays[g.hit])
					g.msg, g.msgC = vpNames[g.hit]+"! You win "+fmtN(ret), cGold
				} else {
					g.msg, g.msgC = "No win", rgb(255, 170, 170)
				}
				a.bal += ret
				a.outcome(ret - g.wag)
				g.hold = [5]bool{}
				g.phase = 0
			})
		}
	}
}

// ---------- Three Card Poker ----------

type TCP struct {
	bet    BetSel
	pp     bool
	pl, dl []*vcard
	phase  int
	msg    string
	msgC   col
	ante   int64
	ppBet  int64
	lines  []string
	played bool

	// table mode (nb > 0): you against a row of bots for the pot
	nb             int
	seats          []*pSeat
	turn, btn      int
	pot, potV      int64
	twait          bool
	voided, rebuys int64
	ppNet          int64
}

func newTCP(a *App) Scene { return &TCP{bet: BetSel{}, nb: 3, turn: -1} }
func (g *TCP) Idle() bool { return g.phase == 0 }

func cardsOf(v []*vcard) []Card {
	o := make([]Card, len(v))
	for i, c := range v {
		o[i] = c.c
	}
	return o
}

func (g *TCP) Frame(a *App) {
	if a.topBar("Three Card Poker") {
		a.setScene(a.menu)
		return
	}
	if g.nb > 0 {
		g.tableFrame(a)
		return
	}
	g.bet.hide = false
	rowLayout(g.dl, 640, 180, 124)
	rowLayout(g.pl, 640, 450, 124)
	drawAll(a, g.dl)
	drawAll(a, g.pl)
	otxt("Dealer", 640, 82, 24, rgba(255, 255, 255, 200), 0)
	if g.msg == "" {
		txt("DEALER PLAYS WITH QUEEN HIGH OR BETTER", 640, 300, 20, rgba(255, 220, 90, 120), 0)
	}
	// pay tables
	spriteAbs("tcppanel", 30, 110, 300, 250, func() {
		rrect(30, 110, 300, 250, 10, rgba(0, 0, 0, 90))
		txt("PAIR PLUS", 180, 132, 20, cGold, 0)
		for i, s := range []string{"Straight Flush  40:1", "Three of a Kind  30:1", "Straight  6:1", "Flush  4:1", "Pair  1:1"} {
			txt(s, 180, 162+float64(i)*24, 18, cWhite, 0)
		}
		txt("ANTE BONUS", 180, 292, 20, cGold, 0)
		txt("Str. Flush 5:1 · Trips 4:1 · Straight 1:1", 180, 322, 15, cWhite, 0)
	})
	if len(g.pl) == 3 && g.pl[2].f > 0.9 {
		otxt(hand3Names[eval3(cardsOf(g.pl))>>16], 640, 555, 26, cWhite, 0)
	}
	if len(g.dl) == 3 && g.dl[2].f > 0.9 {
		otxt(hand3Names[eval3(cardsOf(g.dl))>>16], 880, 180, 26, cWhite, -1)
	}
	g.bet.at(385, 425, 18, "ANTE")
	if g.phase != 0 && g.ppBet > 0 {
		chipPile(385, 525, 18, g.ppBet)
		txt("PAIR PLUS", 385, 562, 15, rgba(255, 255, 255, 150), 0)
	}
	if g.played {
		chipPile(385, 325, 18, g.ante)
	}
	banner(g.msg, 318, 36, g.msgC)
	for i, l := range g.lines {
		txt(l, 1110, 380+float64(i)*26, 19, cWhite, 0)
	}
	idle := g.phase == 0 && !a.busy()
	g.bet.ui(a, idle)
	if g.phase == 0 {
		if nb := a.botStepper(500, 588, g.nb, 0, 6, idle); nb != g.nb {
			g.nb, g.pl, g.dl, g.msg, g.lines, g.played = nb, nil, nil, "", nil, false
		}
		lbl := "Pair Plus: Off"
		if g.pp {
			lbl = "Pair Plus: On"
		}
		if a.button(lbl, 500, 636, 230, 64, idle) {
			g.pp = !g.pp
		}
		need := g.bet.amt * 2
		if g.pp {
			need += g.bet.amt
		}
		if a.button("Deal", 900, 636, 220, 64, idle && g.bet.ok(a) && need <= a.bal) {
			g.ante, g.ppBet = g.bet.amt, 0
			if g.pp {
				g.ppBet = g.ante
			}
			a.bal -= g.ante + g.ppBet
			g.pl, g.dl, g.msg, g.lines, g.phase, g.played = nil, nil, "", nil, 2, false
			d := newDeck(1)
			for i := 0; i < 3; i++ {
				a.after(0.2, func() { g.pl = append(g.pl, newV(luckyDraw(d, setScore(cardsOf(g.pl), 3)), 0, 0, true)) })
				a.after(0.2, func() { g.dl = append(g.dl, house(newV(d.draw(), 0, 0, false))) })
			}
			a.after(0.3, func() { g.phase = 1 })
		}
		if idle && g.bet.amt > 0 && need > a.bal {
			txt("Need "+fmtN(need)+" to cover ante + play", 1010, 615, 17, rgb(255, 200, 200), 0)
		}
	} else if g.phase == 1 && !a.busy() {
		if a.button("Fold", 620, 636, 200, 64, true) {
			g.finish(a, false)
		} else if a.button("Play "+fmtN(g.ante), 840, 636, 280, 64, true) {
			a.bal -= g.ante
			a.fly(25, 980, 668, 385, 325, 29, 18, 0, func() { g.played = true; sfx("chip") })
			g.finish(a, true)
		}
	}
}

func (g *TCP) finish(a *App, play bool) {
	g.phase = 2
	for _, c := range g.dl {
		c.up = true
	}
	a.after(0.7, func() {
		wag := g.ante + g.ppBet
		var ret int64
		pv, dv := eval3(cardsOf(g.pl)), eval3(cardsOf(g.dl))
		pc := pv >> 16
		if !play {
			g.msg, g.msgC = "Folded", rgb(255, 170, 170)
		} else {
			wag += g.ante
			if g.ppBet > 0 {
				if m := []int64{0, 1, 4, 6, 30, 40}[pc]; m > 0 {
					ret = sumS(ret, mulS(g.ppBet, m+1))
					g.lines = append(g.lines, "Pair Plus +"+fmtN(mulS(g.ppBet, m)))
				} else {
					g.lines = append(g.lines, "Pair Plus loses")
				}
			}
			if m := []int64{0, 0, 0, 1, 4, 5}[pc]; m > 0 {
				ret = sumS(ret, mulS(g.ante, m))
				g.lines = append(g.lines, "Ante Bonus +"+fmtN(mulS(g.ante, m)))
			}
			qual := dv >= (0<<16 | 11<<8)
			switch {
			case !qual:
				ret = sumS(ret, mulS(g.ante, 3))
				g.lines = append(g.lines, "Dealer doesn't qualify", "Ante pays, Play pushes")
			case pv > dv:
				ret = sumS(ret, mulS(g.ante, 4))
				g.lines = append(g.lines, "Ante + Play pay 1:1")
			case pv == dv:
				ret = sumS(ret, mulS(g.ante, 2))
				g.lines = append(g.lines, "Tie - bets push")
			default:
				g.lines = append(g.lines, "Dealer wins")
			}
			g.msg, g.msgC = netMsg(ret - wag)
		}
		a.bal += ret
		a.outcome(ret - wag)
		g.phase = 0
	})
}

var _ = fmt.Sprint
