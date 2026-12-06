package main

import (
	"fmt"
	"math/rand"
)

// Three Card Poker at a table of bots: everyone antes, looks at three cards,
// then Plays (matching the ante) or Folds. Best three-card hand among the players takes the pot.

func (g *TCP) tDeal(a *App) {
	g.ante, g.ppBet = g.bet.amt, 0
	if g.pp {
		g.ppBet = g.ante
		a.bal -= g.ppBet
	}
	g.seats = fitSeats(g.seats, g.nb, 640, 548)
	g.msg, g.lines, g.phase, g.pot, g.potV, g.played = "", nil, 1, 0, 0, false
	for _, s := range g.seats {
		s.reset()
		g.rebuys += s.rebuy(a, g.ante*2, g.ante*10)
		g.pot += s.pay(a, g.ante, 385, 470, func(v int64) { g.potV += v })
	}
	d := newDeck(1)
	n := len(g.seats)
	g.btn = (g.btn + 1) % n
	g.twait = true
	a.after(0.3, func() {})
	for r := 0; r < 3; r++ {
		for k := 1; k <= n; k++ {
			s := g.seats[(g.btn+k)%n]
			a.after(0.09, func() {
				var c *vcard
				if s.me {
					c = newV(luckyDraw(d, setScore(cardsOf(s.cs), 3)), 0, 0, true)
				} else {
					c = newV(d.draw(), 0, 0, false)
				}
				if !s.me {
					botCard(c, s.name)
				}
				s.cs = append(s.cs, c)
			})
		}
	}
	a.after(0.5, func() {
		g.turn = (g.btn + 1) % n
		g.tAsk(a)
	})
}

// tAsk finds the next seat that still has to choose Play or Fold.
func (g *TCP) tAsk(a *App) {
	n := len(g.seats)
	for k := 0; k < n; k++ {
		i := (g.turn + k) % n
		s := g.seats[i]
		if s.folded || s.acted {
			continue
		}
		if live, last := liveSeats(g.seats); live == 1 {
			g.tAward(a, []int{last}, false)
			return
		}
		g.turn = i
		g.twait = false
		if !s.me {
			g.tBot(a, i)
		}
		return
	}
	g.tShow(a)
}

func (g *TCP) tAct(a *App, i int, play bool) {
	s := g.seats[i]
	s.acted = true
	g.twait = true
	if play {
		g.pot += s.pay(a, g.ante, 385, 470, func(v int64) { g.potV += v })
		s.tag, s.tagC = "Play", rgba(0, 0, 0, 190)
	} else {
		s.folded = true
		s.tag, s.tagC = "Fold", rgba(0, 0, 0, 190)
		for _, c := range s.cs {
			c.dim = true
		}
	}
	a.after(0.4, func() {
		g.turn = (i + 1) % len(g.seats)
		g.tAsk(a)
	})
}

func (g *TCP) tBot(a *App, i int) {
	s := g.seats[i]
	g.twait = true
	think := 0.8 + rand.Float64()*1.0
	if g.seats[0].folded {
		think = 0.4 + rand.Float64()*0.3
	}
	a.after(think, func() {
		v := eval3(cardsOf(s.cs))
		cat, top := v>>16, (v>>8&15)-1
		opp, in := 0, 0
		for j, o := range g.seats {
			if j != i && !o.folded {
				opp++
				if o.acted {
					in++
				}
			}
		}
		need := 10 // queen high
		if opp >= 3 || in >= 1 {
			need = 11
		}
		if opp >= 5 || in >= 2 {
			need = 12
		}
		play := cat >= 1 || top >= need || rand.Float64() < 0.08
		if play {
			s.speak(a, pick("I'll play.", "Play.", "I'm in.", "Let's see it."))
		} else {
			s.speak(a, pick("Fold.", "I fold.", "Nope.", "Not this one."))
		}
		g.tAct(a, i, play)
	})
}

func (g *TCP) tShow(a *App) {
	g.twait = true
	g.turn = -1
	for _, s := range g.seats {
		if !s.folded {
			for _, c := range s.cs {
				c.up = true
			}
		}
	}
	a.after(1.0, func() {
		best := -1
		for _, s := range g.seats {
			if !s.folded {
				best = max(best, eval3(cardsOf(s.cs)))
			}
		}
		var ws []int
		for i, s := range g.seats {
			if s.folded {
				continue
			}
			v := eval3(cardsOf(s.cs))
			s.tag, s.tagC = hand3Names[v>>16], rgba(0, 0, 0, 190)
			if v == best {
				ws = append(ws, i)
			}
		}
		g.tAward(a, ws, true)
	})
}

// tAward pays the pot (ties split, odd chips voided) and settles your Pair Plus.
func (g *TCP) tAward(a *App, ws []int, shown bool) {
	sh := g.pot / int64(len(ws))
	g.voided += g.pot - sh*int64(len(ws))
	for _, i := range ws {
		s := g.seats[i]
		s.won, s.tagC = sh, rgba(150, 110, 0, 240)
		if s.me {
			a.potTo(640, 352, 1120, 44, sh, true)
		} else {
			a.potTo(640, 352, s.x, s.y+30, sh, false)
		}
		if !shown {
			s.tag = "Winner"
		}
		if s.me {
			a.bal += sh
		} else {
			s.stack += sh
			s.speak(a, pick("Mine.", "I'll take that.", "Pay up.", "Thank you."))
		}
	}
	me := g.seats[0]
	net := me.won - me.in
	g.ppNet = -g.ppBet
	if g.ppBet > 0 {
		net -= g.ppBet
		pc := eval3(cardsOf(me.cs)) >> 16
		if m := []int64{0, 1, 4, 6, 30, 40}[pc]; m > 0 && !me.folded {
			a.bal += mulS(g.ppBet, m+1)
			net += mulS(g.ppBet, m+1)
			g.ppNet = mulS(g.ppBet, m)
			g.lines = append(g.lines, "Pair Plus +"+fmtN(mulS(g.ppBet, m)))
		} else {
			g.lines = append(g.lines, "Pair Plus loses")
		}
	}
	switch {
	case me.won > 0 && len(ws) == 1 && !shown:
		g.msg, g.msgC = "Everyone folded - you take the pot!", cGold
	case me.won > 0 && len(ws) == 1:
		g.msg, g.msgC = "You win the pot! +"+fmtN(me.won-me.in), cGold
	case me.won > 0:
		g.msg, g.msgC = "Tie - you get "+fmtN(me.won), cWhite
	case len(ws) == 1:
		g.msg, g.msgC = g.seats[ws[0]].name+" wins the pot", rgb(255, 170, 170)
	default:
		g.msg, g.msgC = "Split pot", rgb(255, 170, 170)
	}
	if net != 0 {
		a.outcomeS(net)
	}
	g.pot, g.potV, g.phase, g.turn, g.twait = 0, 0, 0, -1, false
}

func (g *TCP) tableFrame(a *App) {
	if len(g.seats) != g.nb+1 {
		g.seats = fitSeats(g.seats, g.nb, 640, 548)
	}
	me := g.seats[0]
	myTurn := g.phase == 1 && g.turn == 0 && !g.twait && !a.busy()
	drawBotRow(a, g.seats, g.turn, g.phase == 1, func(s *pSeat) string {
		if g.phase == 1 && s.in > 0 {
			return "in for " + fmtN(s.in)
		}
		return ""
	})
	drawPot(g.potV)
	rowLayout(me.cs, 640, 490, 112)
	for _, c := range me.cs {
		c.sc = 0.9
		c.draw(a)
	}
	if len(me.cs) == 3 && me.cs[2].f > 0.9 {
		c := col(cWhite)
		if me.won > 0 {
			c = cGold
		}
		otxt(hand3Names[eval3(cardsOf(me.cs))>>16], 640, 582, 24, c, 0)
	}
	if me.tag == "Fold" {
		pill("Folded", 640, 490, 20, rgba(0, 0, 0, 200), cWhite)
	}
	spriteAbs("tcptpanel", 990, 400, 260, 170, func() {
		rrect(990, 400, 260, 170, 10, rgba(0, 0, 0, 90))
		txt("PAIR PLUS", 1120, 420, 18, cGold, 0)
		for i, s := range []string{"Straight Flush  40:1", "Three of a Kind  30:1", "Straight  6:1", "Flush  4:1", "Pair  1:1"} {
			txt(s, 1120, 446+float64(i)*22, 16, cWhite, 0)
		}
	})
	g.bet.at(385, 470, 18, "ANTE")
	g.bet.hide = g.phase != 0
	if g.phase != 0 && g.ppBet > 0 {
		chipPile(290, 470, 18, g.ppBet)
		txt("PAIR PLUS", 290, 507, 15, rgba(255, 255, 255, 150), 0)
	}
	banner(g.msg, 372, 28, g.msgC)
	for i, l := range g.lines {
		txt(l, 290, 540+float64(i)*22, 17, cWhite, 0)
	}
	idle := g.phase == 0 && !a.busy()
	g.bet.ui(a, idle)
	if g.phase == 0 {
		if nb := a.botStepper(500, 588, g.nb, 0, 6, idle); nb != g.nb {
			g.nb, g.msg, g.lines = nb, "", nil
			g.seats = fitSeats(g.seats, nb, 640, 548)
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
			g.tDeal(a)
		}
		if idle && g.bet.amt > 0 && need > a.bal {
			txt("Need "+fmtN(need)+" to cover ante + play", 1010, 615, 17, rgb(255, 200, 200), 0)
		}
		return
	}
	if myTurn {
		if a.button("Fold", 620, 636, 200, 64, true) {
			g.tAct(a, 0, false)
		} else if a.button("Play "+fmtN(g.ante), 840, 636, 280, 64, true) {
			g.tAct(a, 0, true)
		}
	}
}

var _ = fmt.Sprint

// ---- augment abilities ----

func (g *TCP) augTurn(a *App) bool {
	return len(g.seats) > 0 && g.phase == 1 && g.turn == 0 && !g.twait && !a.busy() && !g.seats[0].folded
}

func (g *TCP) augPulse(a *App) (n int64) {
	for _, s := range g.seats {
		if amt := min(g.ante, s.stack); !s.me && !s.folded && amt > 0 {
			s.stack -= amt
			g.pot += amt
			n += amt
			a.fly(pileCols(amt)[0].d, s.x, s.y+30, 640, 352, 18, 16, 0, func() { g.potV += amt; sfx("chip") }).by(s.name, false)
		}
	}
	return
}

func (g *TCP) augFold(a *App, me bool) string {
	if me {
		g.tAct(a, 0, false)
		return "You"
	}
	var live []*pSeat
	for _, s := range g.seats {
		if !s.me && !s.folded {
			live = append(live, s)
		}
	}
	if len(live) == 0 {
		return ""
	}
	s := live[rand.Intn(len(live))]
	s.folded = true
	s.tag, s.tagC = "Fold", rgba(0, 0, 0, 190)
	for _, c := range s.cs {
		c.dim = true
	}
	s.speak(a, pick("What?!", "That coin is rigged.", "Fine. I fold."))
	return s.name
}
