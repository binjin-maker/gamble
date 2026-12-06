package main

import (
	"fmt"
	"math/rand"
	"sort"
)

// Five Card Draw: ante, five cards, a betting round, swap up to three cards,
// a second betting round, then best five-card poker hand takes the pot.

type Draw5 struct {
	bet            BetSel
	nb             int
	seats          []*pSeat
	deck           *Deck
	btn, turn      int
	stage          int // 0 first bets, 1 draw, 2 final bets
	phase          int
	pot, potV      int64
	ante, cur      int64
	raises         int
	wait           bool
	msg            string
	msgC           col
	swap           map[*vcard]bool
	voided, rebuys int64
}

func newDraw5(a *App) Scene { return &Draw5{nb: 3, turn: -1, swap: map[*vcard]bool{}} }
func (g *Draw5) Idle() bool { return g.phase == 0 }

func (g *Draw5) land(v int64) { g.potV += v }

func (g *Draw5) deal(a *App) {
	g.ante = g.bet.amt
	g.seats = fitSeats(g.seats, g.nb, 640, 548)
	g.msg, g.phase, g.pot, g.potV, g.swap = "", 1, 0, 0, map[*vcard]bool{}
	for _, s := range g.seats {
		s.reset()
		g.rebuys += s.rebuy(a, g.ante*8, g.ante*20)
		g.pot += s.pay(a, g.ante, 990, 500, g.land)
	}
	g.deck = newDeck(1)
	n := len(g.seats)
	g.btn = (g.btn + 1) % n
	g.wait = true
	a.after(0.3, func() {})
	for r := 0; r < 5; r++ {
		for k := 1; k <= n; k++ {
			s := g.seats[(g.btn+k)%n]
			a.after(0.07, func() { g.give(s) })
		}
	}
	a.after(0.5, func() { g.round(a, 0) })
}

func (g *Draw5) give(s *pSeat) {
	var c *vcard
	if s.me {
		c = newV(luckyDraw(g.deck, setScore(cardsOf(s.cs), 5)), 0, 0, true)
	} else {
		c = newV(g.deck.draw(), 0, 0, false)
	}
	if !s.me {
		botCard(c, s.name)
	}
	s.cs = append(s.cs, c)
	if s.me {
		sort.SliceStable(s.cs, func(x, y int) bool { return rankOf(s.cs[x].c) > rankOf(s.cs[y].c) })
	}
}

func (g *Draw5) round(a *App, stage int) {
	g.stage, g.cur, g.raises = stage, 0, 0
	for _, s := range g.seats {
		s.bet, s.acted = 0, false
		if !s.folded {
			s.tag = ""
		}
	}
	g.turn = (g.btn + 1) % len(g.seats)
	g.ask(a)
}

// ask finds the next seat with something to do in the current stage.
func (g *Draw5) ask(a *App) {
	if live, last := liveSeats(g.seats); live == 1 {
		g.award(a, []int{last}, false)
		return
	}
	n := len(g.seats)
	for k := 0; k < n; k++ {
		i := (g.turn + k) % n
		s := g.seats[i]
		if s.folded || (s.acted && (g.stage == 1 || s.bet >= g.cur)) {
			continue
		}
		g.turn, g.wait = i, false
		if !s.me {
			g.bot(a, i)
		}
		return
	}
	switch g.stage {
	case 0:
		g.round(a, 1)
	case 1:
		g.round(a, 2)
	default:
		g.showdown(a)
	}
}

func (g *Draw5) then(a *App, i int, d float64) {
	g.wait = true
	a.after(d, func() {
		g.turn = (i + 1) % len(g.seats)
		g.ask(a)
	})
}

func (g *Draw5) unit() int64 {
	if g.stage == 2 {
		return g.ante * 2
	}
	return g.ante
}

// raiseAmt is table stakes: never more than every player still in can cover.
func (g *Draw5) raiseAmt(a *App) int64 {
	if g.raises >= 3 {
		return 0
	}
	room := g.unit()
	for _, s := range g.seats {
		if !s.folded {
			room = min(room, s.chips(a)-(g.cur-s.bet))
		}
	}
	return max(0, room)
}

// act: 0 fold, 1 check/call, 2 bet/raise
func (g *Draw5) act(a *App, i, kind int) {
	s := g.seats[i]
	s.acted = true
	need := g.cur - s.bet
	switch kind {
	case 0:
		s.folded = true
		s.tag, s.tagC = "Fold", rgba(0, 0, 0, 190)
		for _, c := range s.cs {
			c.dim = true
		}
		s.speak(a, pick("Fold.", "I fold.", "I'm out.", "Nope."))
	case 1:
		if need > 0 {
			paid := s.pay(a, need, 990, 500, g.land)
			g.pot += paid
			s.speak(a, pick("Call "+fmtN(paid)+".", "I call.", fmtN(paid)+"? Sure."))
		} else {
			s.speak(a, pick("Check.", "I'll check.", "Check it."))
		}
	case 2:
		by := g.raiseAmt(a)
		if by <= 0 {
			g.act(a, i, 1)
			return
		}
		word := "Bet "
		if g.cur > 0 {
			word = "Raise "
		}
		g.pot += s.pay(a, need+by, 990, 500, g.land)
		g.cur = s.bet
		g.raises++
		s.speak(a, pick(word+fmtN(by)+".", "I'll make it "+fmtN(g.cur)+".", fmtN(by)+" more."))
	}
	g.then(a, i, 0.45)
}

func drawStrength(cs []Card, pre bool) float64 {
	v := eval5(cs)
	r0 := float64((v >> 16) & 15)
	s := 0.0
	switch v >> 20 {
	case 0:
		s = 0.05 + 0.02*r0
	case 1:
		s = 0.34 + 0.02*r0
	case 2:
		s = 0.68 + 0.01*r0
	case 3:
		s = 0.8
	case 4:
		s = 0.88
	case 5:
		s = 0.92
	case 6:
		s = 0.96
	default:
		s = 0.99
	}
	if pre && s < 0.42 && flushDraw(cs) >= 0 {
		s = 0.42
	}
	return s
}

// flushDraw returns the index of the odd card when four cards share a suit, else -1.
func flushDraw(cs []Card) int {
	var n [4]int
	for _, c := range cs {
		n[suitOf(c)]++
	}
	for i, c := range cs {
		if n[suitOf(c)] == 1 {
			for _, m := range n {
				if m == 4 {
					return i
				}
			}
		}
	}
	return -1
}

// keepers picks which cards a bot throws away (true = swap it).
func botSwaps(cs []Card) []bool {
	out := make([]bool, len(cs))
	v := eval5(cs)
	var cnt [13]int
	for _, c := range cs {
		cnt[rankOf(c)]++
	}
	switch cat := v >> 20; {
	case cat >= 4:
	case cat >= 1:
		left := 3
		for i, c := range cs {
			if cnt[rankOf(c)] == 1 && left > 0 {
				out[i] = true
				left--
			}
		}
	default:
		if k := flushDraw(cs); k >= 0 {
			out[k] = true
			break
		}
		idx := []int{0, 1, 2, 3, 4}
		sort.Slice(idx, func(x, y int) bool { return rankOf(cs[idx[x]]) < rankOf(cs[idx[y]]) })
		for _, i := range idx[:3] {
			out[i] = true
		}
	}
	return out
}

func (g *Draw5) bot(a *App, i int) {
	s := g.seats[i]
	g.wait = true
	think := 0.8 + rand.Float64()*1.1
	if g.seats[0].folded {
		think = 0.4 + rand.Float64()*0.3
	}
	a.after(think, func() {
		cs := cardsOf(s.cs)
		if g.stage == 1 {
			sw := botSwaps(cs)
			n := 0
			for k, x := range sw {
				if x {
					c := botCard(newV(g.deck.draw(), 0, 0, false), s.name)
					s.cs[k] = c
					n++
				}
			}
			s.acted = true
			s.tag, s.tagC = fmt.Sprintf("Drew %d", n), rgba(0, 0, 0, 190)
			if n == 0 {
				s.tag = "Stood pat"
				s.speak(a, pick("I'll stand pat.", "No cards.", "I'm good."))
			} else {
				s.speak(a, pick(fmt.Sprintf("I'll take %d.", n), fmt.Sprintf("%d cards.", n), fmt.Sprintf("Give me %d.", n)))
			}
			g.then(a, i, 0.6)
			return
		}
		opp := 0
		for j, o := range g.seats {
			if j != i && !o.folded {
				opp++
			}
		}
		st := drawStrength(cs, g.stage == 0) - 0.03*float64(opp-1)
		need := g.cur - s.bet
		r := rand.Float64()
		can := g.raiseAmt(a) > 0
		switch {
		case need <= 0 && can && (st > 0.6 || r < 0.07):
			g.act(a, i, 2)
		case need <= 0:
			g.act(a, i, 1)
		case can && st > 0.78 && r < 0.7:
			g.act(a, i, 2)
		case st > 0.3+0.6*float64(need)/float64(g.pot+need):
			g.act(a, i, 1)
		case can && r < 0.04:
			g.act(a, i, 2)
		default:
			g.act(a, i, 0)
		}
	})
}

func (g *Draw5) showdown(a *App) {
	g.wait, g.turn = true, -1
	for _, s := range g.seats {
		if !s.folded {
			for _, c := range s.cs {
				c.up = true
			}
		}
	}
	a.after(1.2, func() {
		best := -1
		for _, s := range g.seats {
			if !s.folded {
				best = max(best, eval5(cardsOf(s.cs)))
			}
		}
		var ws []int
		for i, s := range g.seats {
			if s.folded {
				continue
			}
			v := eval5(cardsOf(s.cs))
			s.tag, s.tagC = handName(v), rgba(0, 0, 0, 190)
			if v == best {
				ws = append(ws, i)
			}
		}
		g.award(a, ws, true)
	})
}

func (g *Draw5) award(a *App, ws []int, shown bool) {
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
			s.speak(a, pick("Mine.", "I'll take that.", "Read 'em and weep.", "Thank you."))
		}
	}
	me := g.seats[0]
	hn := ""
	if shown {
		hn = " with " + handName(eval5(cardsOf(g.seats[ws[0]].cs)))
	}
	switch {
	case me.won > 0 && len(ws) == 1 && !shown:
		g.msg, g.msgC = "Everyone folded - you take the pot! +"+fmtN(me.won-me.in), cGold
	case me.won > 0 && len(ws) == 1:
		g.msg, g.msgC = "You win the pot"+hn+"! +"+fmtN(me.won-me.in), cGold
	case me.won > 0:
		g.msg, g.msgC = "Tie - you get "+fmtN(me.won), cWhite
	case len(ws) == 1:
		g.msg, g.msgC = g.seats[ws[0]].name+" wins the pot"+hn, rgb(255, 170, 170)
	default:
		g.msg, g.msgC = "Split pot"+hn, rgb(255, 170, 170)
	}
	if me.won != me.in {
		a.outcomeS(me.won - me.in)
	}
	g.pot, g.potV, g.phase, g.turn, g.wait = 0, 0, 0, -1, false
}

// swapMine replaces the cards you marked.
func (g *Draw5) swapMine(a *App) {
	me := g.seats[0]
	n := 0
	var keep []Card
	for _, c := range me.cs {
		if !g.swap[c] {
			keep = append(keep, c.c)
		}
	}
	for k, c := range me.cs {
		if g.swap[c] {
			nc := newV(luckyDraw(g.deck, setScore(keep, 5)), 0, 0, true)
			keep = append(keep, nc.c)
			me.cs[k] = nc
			n++
		}
	}
	g.swap = map[*vcard]bool{}
	sort.SliceStable(me.cs, func(x, y int) bool { return rankOf(me.cs[x].c) > rankOf(me.cs[y].c) })
	me.acted = true
	me.tag = fmt.Sprintf("Drew %d", n)
	g.then(a, 0, 0.6)
}

func (g *Draw5) Frame(a *App) {
	if a.topBar("Five Card Draw") {
		a.setScene(a.menu)
		return
	}
	if len(g.seats) != g.nb+1 {
		g.seats = fitSeats(g.seats, g.nb, 640, 548)
	}
	me := g.seats[0]
	myTurn := g.phase == 1 && g.turn == 0 && !g.wait && !a.busy()
	drawBotRow(a, g.seats, g.turn, g.phase == 1, func(s *pSeat) string {
		if g.phase == 1 && s.in > 0 {
			return "in for " + fmtN(s.in)
		}
		return ""
	})
	drawPot(g.potV)
	if g.phase == 1 && g.turn >= 0 {
		txt([]string{"FIRST BETS", "THE DRAW", "FINAL BETS"}[g.stage], 760, 394, 16, rgba(255, 220, 90, 170), -1)
	} else if len(me.cs) == 0 {
		otxt("Best five-card hand takes the pot", 640, 340, 30, rgba(255, 255, 255, 120), 0)
	}
	picking := myTurn && g.stage == 1
	nsw := 0
	for _, c := range me.cs {
		if g.swap[c] {
			nsw++
		}
	}
	rowLayout(me.cs, 640, 484, 100)
	for _, c := range me.cs {
		c.sc, c.lift, c.dim = 0.82, 0, me.folded
		if g.swap[c] {
			c.lift, c.dim = -22, true
		}
		c.draw(a)
		if g.swap[c] {
			pill("SWAP", c.tx, 484+34, 15, rgb(150, 30, 30), cWhite)
		}
		if picking && a.click && a.hot(c.tx-46, 410, 92, 150) {
			if g.swap[c] {
				delete(g.swap, c)
			} else if nsw < 3 {
				g.swap[c] = true
			} else {
				a.say("You can swap up to 3 cards")
			}
			sfx("click")
		}
	}
	if len(me.cs) == 5 && me.cs[4].f > 0.9 && !me.folded {
		c := col(cWhite)
		if me.won > 0 {
			c = cGold
		}
		otxt(handName(eval5(cardsOf(me.cs))), 640, 580, 24, c, 0)
	}
	if me.folded {
		pill("Folded", 640, 484, 20, rgba(0, 0, 0, 200), cWhite)
	}
	banner(g.msg, 372, 28, g.msgC)
	g.bet.at(990, 500, 18, "ANTE")
	g.bet.hide = g.phase != 0
	idle := g.phase == 0 && !a.busy()
	g.bet.ui(a, idle)
	if g.phase == 0 {
		if nb := a.botStepper(560, 648, g.nb, 1, 5, idle); nb != g.nb {
			g.nb, g.msg = nb, ""
			g.seats = fitSeats(g.seats, nb, 640, 548)
		}
		need := g.bet.amt * 8
		if a.button("Deal", 900, 636, 220, 64, idle && g.bet.ok(a) && need <= a.bal) {
			g.deal(a)
		}
		if idle && g.bet.amt > 0 && need > a.bal {
			txt("Need "+fmtN(need)+" (8x ante) to sit down", 1010, 615, 17, rgb(255, 200, 200), 0)
		}
		return
	}
	if !myTurn {
		return
	}
	if g.stage == 1 {
		pill("Click up to 3 cards to swap", 640, 612, 17, rgba(0, 0, 0, 190), cGold)
		lbl := "Stand Pat"
		if nsw > 0 {
			lbl = fmt.Sprintf("Draw %d", nsw)
		}
		if a.button(lbl, 900, 636, 220, 64, true) {
			g.swapMine(a)
		}
		return
	}
	need := g.cur - me.bet
	if a.button("Fold", 500, 636, 150, 64, true) {
		g.act(a, 0, 0)
		return
	}
	cl := "Check"
	if need > 0 {
		cl = "Call " + fmtN(need)
	}
	if a.button(cl, 664, 636, 220, 64, true) {
		g.act(a, 0, 1)
		return
	}
	by := g.raiseAmt(a)
	rl := "Bet "
	if g.cur > 0 {
		rl = "Raise "
	}
	if a.button(rl+fmtN(max(by, g.unit())), 898, 636, 240, 64, by > 0) {
		g.act(a, 0, 2)
	}
}

// ---- augment abilities ----

func (g *Draw5) augTurn(a *App) bool {
	return g.phase == 1 && g.turn == 0 && !g.wait && !a.busy() && g.stage != 1 && !g.seats[0].folded
}

func (g *Draw5) augPulse(a *App) (n int64) {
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

func (g *Draw5) augFold(a *App, me bool) string {
	if me {
		g.act(a, 0, 0)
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
