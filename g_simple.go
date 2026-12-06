package main

import (
	"fmt"
	"math"
	"math/rand"
)

// ---------- Baccarat ----------

type Bac struct {
	bet    BetSel
	side   int // 0 player, 1 tie, 2 banker
	pl, bk []*vcard
	phase  int
	msg    string
	msgC   col
	wag    Cash
}

func newBac(a *App) Scene { return &Bac{bet: BetSel{}} }
func (g *Bac) Idle() bool { return g.phase == 0 }

func bacVal(cs []*vcard) int {
	t := 0
	for _, c := range cs {
		r := rankOf(c.c)
		switch {
		case r == 12:
			t++
		case r < 8:
			t += r + 2
		}
	}
	return t % 10
}

func (g *Bac) Frame(a *App) {
	if a.topBar("Baccarat") {
		a.setScene(a.menu)
		return
	}
	otxt("PLAYER", 380, 105, 30, rgb(120, 180, 255), 0)
	otxt("BANKER", 900, 105, 30, rgb(255, 130, 130), 0)
	rowLayout(g.pl, 380, 220, 70)
	rowLayout(g.bk, 900, 220, 70)
	drawAll(a, g.pl)
	drawAll(a, g.bk)
	if len(g.pl) > 0 {
		otxt(fmt.Sprint(bacVal(g.pl)), 380, 330, 40, cWhite, 0)
	}
	if len(g.bk) > 0 {
		otxt(fmt.Sprint(bacVal(g.bk)), 900, 330, 40, cWhite, 0)
	}
	idle := g.phase == 0 && !a.busy()
	names := []string{"PLAYER", "TIE", "BANKER"}
	pays := []string{"pays 1 to 1", "pays 8 to 1", "pays 0.95 to 1"}
	cols := []col{rgb(30, 90, 190), rgb(30, 140, 60), rgb(180, 30, 30)}
	for i := 0; i < 3; i++ {
		x := 250 + float64(i)*270
		hov := idle && a.hot(x, 400, 240, 150)
		spriteAbs(fmt.Sprint("bac|", i, i == g.side, hov), x-4, 396, 248, 158, func() {
			c := cols[i]
			if i != g.side {
				c.A = 90
			}
			rrect(x, 400, 240, 150, 16, c)
			if i == g.side {
				rrectS(x, 400, 240, 150, 16, 4, cGold)
			} else if hov {
				rrectS(x, 400, 240, 150, 16, 3, cWhite)
			}
			otxtRaw(names[i], x+120, 440, 30, cWhite, 0)
			txt(pays[i], x+120, 474, 18, cWhite, 0)
		})
		if hov && a.click {
			g.side = i
			sfx("chip")
		}
	}
	banner(g.msg, 365, 34, g.msgC)
	g.bet.at(250+float64(g.side)*270+120, 526, 15, "")
	g.bet.ui(a, idle)
	if a.button("Deal", 900, 636, 220, 64, idle && g.bet.ok(a)) {
		g.deal(a)
	}
}

func (g *Bac) deal(a *App) {
	g.wag = g.bet.amt
	a.bal -= g.wag
	g.pl, g.bk, g.msg, g.phase = nil, nil, "", 2
	d := newDeck(6)
	P := func() { g.pl = append(g.pl, newV(d.draw(), 0, 0, true)) }
	B := func() { g.bk = append(g.bk, newV(d.draw(), 0, 0, true)) }
	a.after(0.1, P)
	a.after(0.3, B)
	a.after(0.3, P)
	a.after(0.3, B)
	a.after(0.6, func() {
		p, b := bacVal(g.pl), bacVal(g.bk)
		if p < 8 && b < 8 {
			third := -1
			if p <= 5 {
				P()
				third = bacVal(g.pl[2:])
			}
			draw := false
			switch {
			case third < 0:
				draw = b <= 5
			case b <= 2:
				draw = true
			case b == 3:
				draw = third != 8
			case b == 4:
				draw = third >= 2 && third <= 7
			case b == 5:
				draw = third >= 4 && third <= 7
			case b == 6:
				draw = third == 6 || third == 7
			}
			if draw {
				a.after(0.5, B)
			}
		}
		a.after(0.7, func() {
			p, b := bacVal(g.pl), bacVal(g.bk)
			res := 1
			if p > b {
				res = 0
			} else if b > p {
				res = 2
			}
			var ret Cash
			switch {
			case res == g.side && res == 0:
				ret = mulS(g.wag, 2)
			case res == g.side && res == 1:
				ret = mulS(g.wag, 9)
			case res == g.side && res == 2:
				ret = sumS(g.wag, idiv(g.wag, 20)*19+idiv(imod(g.wag, 20)*19, 20))
			case res == 1:
				ret = g.wag
			}
			a.bal += ret
			m, c := netMsg(ret - g.wag)
			g.msg, g.msgC = []string{"Player wins", "Tie", "Banker wins"}[res]+" - "+m, c
			a.outcome(ret - g.wag)
			g.phase = 0
		})
	})
}

// ---------- Casino War ----------

type War struct {
	bet        BetSel
	pl, dl     []*vcard
	burn       []*vcard
	phase      int
	msg        string
	msgC       col
	wag, raise Cash
	pend       Cash
}

func newWar(a *App) Scene { return &War{bet: BetSel{}} }
func (g *War) Idle() bool { return g.phase == 0 }

func (g *War) Frame(a *App) {
	if a.topBar("Casino War") {
		a.setScene(a.menu)
		return
	}
	otxt("Dealer", 640, 96, 24, rgba(255, 255, 255, 200), 0)
	otxt("You", 640, 580, 24, rgba(255, 255, 255, 200), 0)
	if g.msg == "" {
		txt("HIGH CARD WINS · ACES HIGH · TIES GO TO WAR", 640, 335, 20, rgba(255, 220, 90, 120), 0)
	}
	drawAll(a, g.burn)
	rowLayout(g.dl, 640, 200, 80)
	rowLayout(g.pl, 640, 470, 80)
	drawAll(a, g.dl)
	drawAll(a, g.pl)
	g.bet.at(430, 470, 20, "BET")
	if g.raise > 0 {
		chipPile(430, 400, 20, g.raise)
	}
	banner(g.msg, 335, 36, g.msgC)
	idle := g.phase == 0 && !a.busy()
	g.bet.ui(a, idle)
	if g.phase == 0 {
		if a.button("Deal", 900, 636, 220, 64, idle && g.bet.ok(a)) {
			g.wag, g.raise = g.bet.amt, 0
			a.bal -= g.wag
			g.pl, g.dl, g.burn, g.msg, g.phase, g.pend = nil, nil, nil, "", 2, 0
			d := newDeck(1)
			a.after(0.1, func() { g.pl = append(g.pl, newV(luckyDraw(d, rankScore), 0, 0, true)) })
			a.after(0.35, func() { g.dl = append(g.dl, house(newV(d.draw(), 0, 0, true))) })
			a.after(0.6, func() {
				p, dd := rankOf(g.pl[0].c), rankOf(g.dl[0].c)
				switch {
				case p > dd:
					g.end(a, mulS(g.wag, 2))
				case p < dd:
					g.end(a, 0)
				default:
					g.msg, g.msgC = "It's a tie!", cGold
					g.phase = 1
				}
			})
		}
	} else if g.phase == 1 && !a.busy() {
		if a.button("Surrender", 600, 636, 220, 64, true) {
			g.end(a, idiv(g.wag, 2))
		} else if a.button("Go to War!", 840, 636, 280, 64, true) {
			rz := min(g.wag, a.bal)
			a.bal -= rz
			a.fly(25, 980, 668, 430, 400, 29, 20, 0, func() { g.raise = rz; sfx("chip") })
			g.raise = 0
			g.pend = rz
			g.msg, g.phase = "", 2
			for i := 0; i < 3; i++ {
				i := float64(i)
				a.after(0.15, func() {
					c := newV(52, 300+i*30, 335, false)
					c.sc = 0.7
					g.burn = append(g.burn, c)
					c2 := house(newV(52, 920+i*30, 335, false))
					c2.sc = 0.7
					g.burn = append(g.burn, c2)
				})
			}
			a.after(0.4, func() { g.pl = append(g.pl, newV(luckyRand(rankScore), 0, 0, true)) })
			a.after(0.35, func() { g.dl = append(g.dl, house(newV(rand.Intn(52), 0, 0, true))) })
			a.after(0.6, func() {
				g.raise = g.pend
				if rankOf(g.pl[1].c) >= rankOf(g.dl[1].c) {
					g.end(a, sumS(g.wag, mulS(g.raise, 2)))
				} else {
					g.end(a, 0)
				}
			})
		}
	}
}

func (g *War) end(a *App, ret Cash) {
	a.bal += ret
	net := ret - g.wag - g.raise
	g.msg, g.msgC = netMsg(net)
	if net == idiv(-g.wag, 2) && ret > 0 {
		g.msg = "Surrendered - half your bet back"
	}
	a.outcome(net)
	g.phase = 0
}

// ---------- Hi-Lo ----------

type HiLo struct {
	bet   BetSel
	cs    []*vcard
	pot   float64
	phase int
	msg   string
	msgC  col
	wag   Cash
	wins  int
}

func newHiLo(a *App) Scene { return &HiLo{bet: BetSel{}} }
func (g *HiLo) Idle() bool { return g.phase == 0 }

func (g *HiLo) Frame(a *App) {
	if a.topBar("Hi-Lo") {
		a.setScene(a.menu)
		return
	}
	n := len(g.cs)
	for i, c := range g.cs {
		back := n - 1 - i
		if back == 0 {
			c.tx, c.ty, c.sc, c.dim = 640, 330, 1.35, false
		} else {
			c.tx, c.ty, c.sc, c.dim = 640-150-float64(back)*62, 350, 0.7, true
		}
		if back < 8 {
			c.draw(a)
		}
	}
	if n == 0 {
		otxt("Higher or lower?", 640, 300, 48, rgba(255, 255, 255, 120), 0)
		txt("Guess right to grow the pot. Cash out any time. Aces are high.", 640, 360, 20, rgba(255, 255, 255, 150), 0)
	}
	if g.phase == 1 {
		otxt("Pot: "+fmtN(cashF(g.pot)), 640, 130, 44, cGold, 0)
		txt(fmt.Sprintf("Streak: %d", g.wins), 640, 172, 20, cWhite, 0)
	}
	banner(g.msg, 500, 34, g.msgC)
	idle := g.phase == 0 && !a.busy()
	g.bet.ui(a, idle)
	if g.phase == 0 {
		if a.button("Start", 900, 636, 220, 64, idle && g.bet.ok(a)) {
			g.wag = g.bet.amt
			a.bal -= g.wag
			g.pot, g.wins, g.msg, g.phase = float64(g.wag), 0, "", 1
			g.cs = []*vcard{newV(rand.Intn(52), 0, 0, true)}
		}
	} else if g.phase == 1 {
		r := rankOf(g.cs[n-1].c)
		ok := !a.busy()
		mul := func(k int) float64 {
			if k == 0 {
				return 0
			}
			return math.Max(1, 0.97*12/float64(k))
		}
		hi, lo := mul(12-r), mul(r)
		lbl := func(n string, m float64) string {
			if m == 0 {
				return n
			}
			return fmt.Sprintf("%s  x%.2f", n, m)
		}
		if a.button(lbl("Lower", lo), 500, 636, 230, 64, ok && lo > 0) {
			g.guess(a, false, lo)
		} else if a.button(lbl("Higher", hi), 745, 636, 230, 64, ok && hi > 0) {
			g.guess(a, true, hi)
		} else if a.button("Cash Out "+fmtN(cashF(g.pot)), 990, 636, 260, 64, ok && g.wins > 0) {
			ret := cashF(g.pot)
			a.bal += ret
			g.msg, g.msgC = "Cashed out "+fmtN(ret)+"!", cGold
			a.outcome(ret - g.wag)
			g.phase = 0
		}
	}
}

func (g *HiLo) guess(a *App, higher bool, m float64) {
	prev := rankOf(g.cs[len(g.cs)-1].c)
	c := luckyRand(func(x Card) float64 {
		if r := rankOf(x); r != prev && (r > prev) == higher {
			return 1
		}
		return 0
	})
	g.cs = append(g.cs, newV(c, 0, 0, true))
	g.msg = ""
	a.after(0.45, func() {
		r := rankOf(c)
		switch {
		case r == prev:
			g.msg, g.msgC = "Same rank - push, go again", cWhite
		case (r > prev) == higher:
			g.pot = math.Min(float64(maxCash), math.Max(g.pot*m, g.pot+1))
			g.wins++
			sfx("win")
		default:
			g.msg, g.msgC = "Wrong! You lose "+fmtN(g.wag), rgb(255, 150, 150)
			a.outcome(-1)
			g.phase = 0
		}
	})
}

// ---------- Red Dog ----------

type RedDog struct {
	bet    BetSel
	cs     []*vcard // left, right, middle
	phase  int
	msg    string
	msgC   col
	wag    Cash
	info   string
	deck   *Deck
	raised Cash
}

func newRedDog(a *App) Scene { return &RedDog{bet: BetSel{}} }
func (g *RedDog) Idle() bool { return g.phase == 0 }

func rdPay(spread int) Cash {
	switch spread {
	case 1:
		return 5
	case 2:
		return 4
	case 3:
		return 2
	}
	return 1
}

func (g *RedDog) Frame(a *App) {
	if a.topBar("Red Dog") {
		a.setScene(a.menu)
		return
	}
	spriteAbs("rdpanel", 455, 96, 370, 132, func() {
		rrect(455, 96, 370, 132, 10, rgba(0, 0, 0, 90))
		txt("SPREAD PAYS", 640, 114, 19, cGold, 0)
		for i, s := range []string{"1 card  5:1", "2 cards  4:1", "3 cards  2:1", "4+ cards  1:1", "Pair then trips  11:1"} {
			x, y := 550.0, 140+float64(i)*24
			if i >= 3 {
				x, y = 730, 140+float64(i-3)*24
			}
			if i == 4 {
				x, y = 640, 212
			}
			txt(s, x, y, 17, cWhite, 0)
		}
	})
	pos := [][2]float64{{480, 380}, {800, 380}, {640, 380}}
	for i, c := range g.cs {
		c.tx, c.ty, c.sc = pos[i][0], pos[i][1], 1.2
		c.draw(a)
	}
	if len(g.cs) < 3 {
		sprite("rdslot", 570, 284, 140, 192, func() { rrectS(4, 4, 132, 184, 12, 3, rgba(255, 255, 255, 70)) })
	}
	g.bet.at(640, 530, 18, "")
	if g.raised > 0 {
		chipPile(740, 530, 18, g.raised)
	}
	if g.info != "" {
		otxt(g.info, 640, 262, 26, cWhite, 0)
	}
	banner(g.msg, 590, 34, g.msgC)
	idle := g.phase == 0 && !a.busy()
	g.bet.ui(a, idle)
	if g.phase == 0 {
		if a.button("Deal", 900, 636, 220, 64, idle && g.bet.ok(a)) {
			g.wag = g.bet.amt
			a.bal -= g.wag
			g.cs, g.msg, g.info, g.phase, g.raised = nil, "", "", 2, 0
			d := newDeck(1)
			a.after(0.1, func() { g.cs = append(g.cs, newV(d.draw(), 0, 0, true)) })
			a.after(0.3, func() { g.cs = append(g.cs, newV(d.draw(), 0, 0, true)) })
			a.after(0.5, func() {
				r0, r1 := rankOf(g.cs[0].c), rankOf(g.cs[1].c)
				sp := r0 - r1
				if sp < 0 {
					sp = -sp
				}
				switch sp {
				case 1:
					g.info = "Consecutive cards"
					g.end(a, g.wag)
				case 0:
					g.info = "Pair! Third card decides..."
					g.third(a, d, 0)
				default:
					g.info = fmt.Sprintf("Spread of %d - pays %.0f to 1", sp-1, rdPay(sp-1))
					g.phase = 1
					g.deck = d
				}
			})
		}
	} else if g.phase == 1 && !a.busy() {
		sp := rankOf(g.cs[0].c) - rankOf(g.cs[1].c)
		if sp < 0 {
			sp = -sp
		}
		if a.button("Call", 620, 636, 200, 64, true) {
			g.third(a, g.deck, sp-1)
		} else if a.button("Raise +"+fmtN(g.bet.amt), 840, 636, 280, 64, a.bal >= g.bet.amt) {
			a.bal -= g.bet.amt
			g.wag += g.bet.amt
			rz := g.bet.amt
			a.fly(25, 980, 668, 740, 530, 29, 18, 0, func() { g.raised = rz; sfx("chip") })
			g.third(a, g.deck, sp-1)
		}
	}
}

func (g *RedDog) third(a *App, d *Deck, spread int) {
	g.phase = 2
	a.after(0.4, func() {
		r0, r1 := rankOf(g.cs[0].c), rankOf(g.cs[1].c)
		lo, hi := min(r0, r1), max(r0, r1)
		g.cs = append(g.cs, newV(luckyDraw(d, func(x Card) float64 {
			r := rankOf(x)
			if (spread == 0 && r == r0) || (r > lo && r < hi) {
				return 1
			}
			return 0
		}), 0, 0, true))
	})
	a.after(0.6, func() {
		r0, r1, r := rankOf(g.cs[0].c), rankOf(g.cs[1].c), rankOf(g.cs[2].c)
		lo, hi := min(r0, r1), max(r0, r1)
		switch {
		case spread == 0 && r == r0:
			g.end(a, mulS(g.wag, 12))
		case spread == 0:
			g.end(a, g.wag)
		case r > lo && r < hi:
			g.end(a, mulS(g.wag, 1+rdPay(spread)))
		default:
			g.end(a, 0)
		}
	})
}

func (g *RedDog) end(a *App, ret Cash) {
	a.bal += ret
	g.msg, g.msgC = netMsg(ret - g.wag)
	a.outcome(ret - g.wag)
	g.phase = 0
}
