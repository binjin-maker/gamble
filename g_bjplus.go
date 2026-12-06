package main

import (
	"fmt"
	"math/rand"
)

type bpSeat struct {
	name   string
	stack  Cash
	cs     []*vcard
	bet    Cash
	shown  Cash
	x      float64
	me     bool
	res    string
	resC   col
	say    string
	sayT   float64
	wild   float64
	rebuy  bool
	result Cash
}

type BJPlus struct {
	bet    BetSel
	shoe   *Deck
	dealer []*vcard
	s      [4]*bpSeat
	phase  int // 0 idle, 1 in play
	turn   int
	msg    string
	msgC   col

	// competitive mode: no dealer, one pot, closest to 21 takes it
	mode           int // 0 not picked yet, 1 classic, 2 competitive, 3 royalty
	crown          int // seat wearing the crown (royalty), -1 = nobody
	first, oi      int
	pot, potV      Cash
	voided, rebuys Cash
}

const bpMe = 2

func (g *BJPlus) comp() bool { return g.mode >= 2 }

// royal: competitive rules with hidden hands, court-card tie-breaks, tribute and the crown.
func (g *BJPlus) royal() bool { return g.mode == 3 }

func courts(cs []*vcard) (n int) {
	for _, c := range cs {
		if r := rankOf(c.c); r >= 9 && r <= 11 {
			n++
		}
	}
	return
}

// royal21 is an Ace with a King, and nothing else.
func royal21(cs []*vcard) bool {
	return len(cs) == 2 && (rankOf(cs[0].c) == 12 && rankOf(cs[1].c) == 11 || rankOf(cs[0].c) == 11 && rankOf(cs[1].c) == 12)
}

// next moves play along in whichever mode is running.
func (g *BJPlus) next(a *App) {
	if g.comp() {
		g.cAdvance(a)
	} else {
		g.advance(a)
	}
}

func (g *BJPlus) cDeal(a *App) {
	if len(g.shoe.c) < 80 {
		g.shoe = newDeck(6)
	}
	ante := g.bet.amt
	g.dealer, g.msg, g.phase, g.turn, g.pot, g.potV, g.oi = nil, "", 1, -1, 0, 0, -1
	g.first = (g.first + 1) % 4
	for i, s := range g.s {
		s.cs, s.res, s.say, s.result, s.shown = nil, "", "", 0, 0
		s.bet = ante
		if s.me {
			a.bal -= ante
		} else {
			if d, line := a.botRefill(&s.name, &s.stack, s.x, 466, ante*2, ante*10); line != "" {
				g.rebuys += d
				g.speak(a, i, line)
			}
			s.stack -= ante
		}
		g.pot += ante
		a.fly(pileCols(ante)[0].d, s.x, 490, 640, 150, 20, 16, float64(i)*0.1, func() { g.potV += ante; sfx("chip") }).by(s.name, s.me)
	}
	a.after(0.5, func() {})
	for r := 0; r < 2; r++ {
		for k := 0; k < 4; k++ {
			s := g.s[(g.first+k)%4]
			a.after(0.24, func() { s.cs = append(s.cs, g.seatCard(s)) })
		}
	}
	a.after(0.6, func() { g.cAdvance(a) })
}

func (g *BJPlus) cAdvance(a *App) {
	g.oi++
	for g.oi < 4 && bjTotal(g.s[(g.first+g.oi)%4].cs) == 21 {
		i := (g.first + g.oi) % 4
		if len(g.s[i].cs) == 2 && !g.royal() {
			g.speak(a, i, pick("Blackjack!", "Twenty-one!", "Beat that."))
		}
		g.oi++
	}
	if g.oi >= 4 {
		g.turn = 4
		a.after(0.5, func() { g.cSettle(a) })
		return
	}
	g.turn = (g.first + g.oi) % 4
	if !g.s[g.turn].me {
		g.cBot(a, g.turn)
	}
}

// standing is the best total already locked in by players who have finished.
func (g *BJPlus) standing() int {
	best := 0
	for k := 0; k < g.oi; k++ {
		if t := bjTotal(g.s[(g.first+k)%4].cs); t <= 21 {
			best = max(best, t)
		}
	}
	return best
}

func (g *BJPlus) cBot(a *App, i int) {
	s := g.s[i]
	a.after(1.0+rand.Float64()*1.3, func() {
		t, soft := bjSoft(s.cs)
		tgt := g.standing()
		// everyone's cards are face up: a strong hand still waiting to act is a total to beat too,
		// since its owner can simply stand on it
		for k := g.oi + 1; k < 4 && !g.royal(); k++ {
			if lt := bjTotal(g.s[(g.first+k)%4].cs); lt >= 17 && lt <= 21 {
				tgt = max(tgt, lt)
			}
		}
		floor := 0
		if g.oi < 3 {
			floor = 17 // others still to come: don't sit on a weak total
		}
		if g.royal() { // nobody can see anybody: just play the hand
			tgt, floor = 0, 17
		}
		hit := t < tgt || t < floor || (soft && t == 17 && floor > 0)
		if rand.Float64() < s.wild*0.5 && t >= 13 && t <= 17 && t >= tgt {
			hit = !hit
		}
		if hit && len(s.cs) == 2 && (t == 10 || t == 11) && s.stack >= s.bet && rand.Float64() < 0.6 {
			s.stack -= s.bet
			g.pot += s.bet
			g.potV += s.bet
			s.bet *= 2
			sfx("chip")
			g.speak(a, i, pick("Double down!", "Doubling.", "Double it."))
			a.after(0.6, func() { s.cs = append(s.cs, g.seatCard(s)) })
			a.after(0.7, func() {
				if bjTotal(s.cs) > 21 {
					g.speak(a, i, pick("Ugh, bust.", "No way."))
				}
				g.cAdvance(a)
			})
			return
		}
		if !hit {
			if g.royal() {
				g.speak(a, i, pick("I'll stay.", "Stand.", "I'm good.", "This will do.", "Fit for a king."))
			} else if tgt > 0 && t == tgt {
				g.speak(a, i, pick("I'll take the tie.", fmt.Sprintf("Staying on %d.", t)))
			} else {
				g.speak(a, i, pick("I'll stay.", "Stand.", "I'm good.", fmt.Sprintf("Staying on %d.", t)))
			}
			a.after(0.7, func() { g.cAdvance(a) })
			return
		}
		if tgt > 0 && t < tgt {
			g.speak(a, i, pick(fmt.Sprintf("Need to beat %d. Hit.", tgt), "Hit me.", "Gotta hit."))
		} else {
			g.speak(a, i, pick("Hit me.", "Hit.", "Card.", "One more."))
		}
		a.after(0.6, func() { s.cs = append(s.cs, g.seatCard(s)) })
		a.after(0.6, func() {
			switch t := bjTotal(s.cs); {
			case t > 21:
				for _, c := range s.cs { // a bust has to be shown
					c.up = true
				}
				g.speak(a, i, pick("Bust.", "Ugh, bust.", "Too many.", "Come on!"))
				a.after(0.6, func() { g.cAdvance(a) })
			case t == 21:
				if !g.royal() {
					g.speak(a, i, pick("Twenty-one!", "Perfect."))
				}
				a.after(0.6, func() { g.cAdvance(a) })
			default:
				g.cBot(a, i)
			}
		})
	})
}

// cSettle: closest to 21 without busting takes the pot; ties split, odd chips voided.
func (g *BJPlus) cSettle(a *App) {
	best := 0
	for _, s := range g.s {
		if t := bjTotal(s.cs); t <= 21 {
			best = max(best, t)
		}
	}
	var ws []int
	for i, s := range g.s {
		if bjTotal(s.cs) == best {
			ws = append(ws, i)
		}
	}
	me := g.s[bpMe]
	why := ""
	if g.royal() {
		for _, s := range g.s {
			for _, c := range s.cs { // the reveal
				c.up = true
			}
		}
		if best > 0 {
			ws, why = g.royalWinners(a, ws)
		}
	}
	if best == 0 { // everyone busted: bets go back
		for _, s := range g.s {
			s.res, s.resC, s.result = "Bust", rgb(200, 60, 60), 0
			a.potTo(640, 140, s.x, 490, s.bet, s.me)
			if s.me {
				a.bal += s.bet
			} else {
				s.stack += s.bet
			}
		}
		g.msg, g.msgC = "Everyone busted - bets returned", cWhite
	} else {
		sh := idiv(g.pot, Cash(len(ws)))
		g.voided += g.pot - sh*Cash(len(ws))
		for i, s := range g.s {
			s.result = -s.bet
			s.res, s.resC = "Lose", rgb(200, 60, 60)
			if bjTotal(s.cs) > 21 {
				s.res = "Bust"
			}
			for _, w := range ws {
				if w == i {
					s.result += sh
					s.res, s.resC = "Wins "+fmtN(sh), rgb(190, 140, 0)
					a.potTo(640, 140, s.x, 490, sh, s.me)
					if s.me {
						a.bal += sh
					} else {
						s.stack += sh
						g.speak(a, i, pick("Closest wins!", "Pay me.", "That's mine.", "Yes!"))
					}
				}
			}
		}
		switch {
		case me.result > 0 && len(ws) == 1:
			g.msg, g.msgC = fmt.Sprintf("You take the pot with %d! +%s", best, fmtN(me.result)), cGold
		case me.result+me.bet > 0:
			g.msg, g.msgC = fmt.Sprintf("Tied on %d - pot split %d ways", best, len(ws)), cWhite
		case len(ws) == 1:
			g.msg, g.msgC = fmt.Sprintf("%s takes the pot with %d", g.s[ws[0]].name, best), rgb(255, 170, 170)
		default:
			g.msg, g.msgC = fmt.Sprintf("Pot split %d ways on %d", len(ws), best), rgb(255, 170, 170)
		}
		if why != "" {
			g.msg += "  ·  " + why
		}
		if g.royal() && len(ws) == 1 {
			g.crown = ws[0]
		}
		a.outcomeS(me.result)
	}
	g.pot, g.potV, g.phase, g.turn = 0, 0, 0, -1
}

// royalWinners narrows a tie on total the royal way: an Ace-King beats everything, then
// the hand with more court cards, then whoever wears the crown. An Ace-King also takes
// tribute: every other player pays one more ante into the pot.
func (g *BJPlus) royalWinners(a *App, ws []int) ([]int, string) {
	score := func(i int) int {
		s, v := g.s[i], 0
		if royal21(s.cs) {
			v += 1000
		}
		v += courts(s.cs) * 10
		if i == g.crown {
			v++
		}
		return v
	}
	top := 0
	for _, i := range ws {
		top = max(top, score(i))
	}
	var out []int
	for _, i := range ws {
		if score(i) == top {
			out = append(out, i)
		}
	}
	why := ""
	switch {
	case top >= 1000:
		why = "Royal 21! The table pays tribute"
		ante := g.bet.amt
		for i, s := range g.s {
			if royal21(s.cs) {
				continue
			}
			pay := min(ante, s.stack)
			if s.me {
				pay = min(ante, a.bal)
				a.bal -= pay
			} else {
				s.stack -= pay
			}
			if pay > 0 {
				s.bet += pay
				g.pot += pay
				a.fly(pileCols(pay)[0].d, s.x, 490, 640, 150, 20, 16, float64(i)*0.08, func() { sfx("chip") }).by(s.name, s.me)
			}
		}
	case len(out) < len(ws) && top >= 10 && top%10 == 0:
		why = "court cards break the tie"
	case len(out) < len(ws) && top%10 == 1:
		why = "the crown breaks the tie"
	}
	return out, why
}

func newBJPlus(a *App) Scene {
	g := &BJPlus{bet: BetSel{}, shoe: newDeck(6), turn: -1, crown: -1}
	g.s[0] = &bpSeat{name: "Mabel", stack: botStack("Mabel"), x: 160, wild: 0.03}
	g.s[1] = &bpSeat{name: "Duke", stack: botStack("Duke"), x: 480, wild: 0.08}
	g.s[2] = &bpSeat{name: "You", x: 800, me: true}
	g.s[3] = &bpSeat{name: "Lucky", stack: botStack("Lucky"), x: 1120, wild: 0.2}
	g.bet.at(800, 312, 15, "")
	return g
}

func (g *BJPlus) Idle() bool { return g.phase == 0 }

func bjSoft(cs []*vcard) (int, bool) {
	t, aces := 0, 0
	for _, c := range cs {
		t += bjVal(c.c)
		if rankOf(c.c) == 12 {
			aces++
		}
	}
	for t > 21 && aces > 0 {
		t -= 10
		aces--
	}
	return t, aces > 0
}

func (g *BJPlus) speak(a *App, i int, s string) {
	if !g.s[i].me {
		g.s[i].say, g.s[i].sayT = s, a.now
	}
}

func (g *BJPlus) card(up bool) *vcard {
	c := newV(g.shoe.draw(), 640, 300, up)
	c.sc = 0.72
	return c
}

func (g *BJPlus) seatCard(s *bpSeat) *vcard {
	if s.me {
		c := newV(luckyDraw(g.shoe, bjScore(s.cs)), 640, 300, true)
		c.sc = 0.72
		return c
	}
	return botCard(g.card(!g.royal()), s.name) // royalty: hands stay hidden
}

func (g *BJPlus) deal(a *App) {
	if len(g.shoe.c) < 80 {
		g.shoe = newDeck(6)
	}
	g.dealer, g.msg, g.phase, g.turn = nil, "", 1, -1
	for i, s := range g.s {
		s.cs, s.res, s.say, s.result = nil, "", "", 0
		if s.me {
			s.bet = g.bet.amt
			a.bal -= s.bet
			continue
		}
		if _, line := a.botRefill(&s.name, &s.stack, s.x, 466, 10, s.bet*10); line != "" {
			g.speak(a, i, line)
		}
		opts := []Cash{25, 25, 50, 50, 75, 100, 100, 150}
		if s.wild > 0.1 {
			opts = []Cash{50, 75, 100, 150, 200, 250}
		}
		// bets scale with the room: x10 in the Club, x200 in the VIP Room
		s.bet = min(s.stack, opts[rand.Intn(len(opts))]*(idiv(tbl().stack, 500)))
		s.stack -= s.bet
		s.shown = 0
		for k, c := range pileCols(s.bet) {
			a.fly(c.d, s.x, 490, s.x, 312, 20, 15, float64(i)*0.12+float64(k)*0.07, func() { s.shown = s.bet; sfx("chip") }).by(s.name, false)
		}
	}
	a.after(0.5, func() {})
	for r := 0; r < 2; r++ {
		for _, s := range g.s {
			a.after(0.24, func() { s.cs = append(s.cs, g.seatCard(s)) })
		}
		a.after(0.24, func() {
			c := house(g.card(r == 0))
			c.sc = 0.85
			g.dealer = append(g.dealer, c)
		})
	}
	a.after(0.7, func() {
		if bjTotal(g.dealer) == 21 {
			g.settle(a)
			return
		}
		g.advance(a)
	})
}

func (g *BJPlus) advance(a *App) {
	g.turn++
	for g.turn < 4 && bjTotal(g.s[g.turn].cs) == 21 {
		if len(g.s[g.turn].cs) == 2 {
			g.speak(a, g.turn, pick("Blackjack!", "Blackjack, baby!", "Twenty-one!"))
		}
		g.turn++
	}
	if g.turn >= 4 {
		g.dealerPlay(a)
		return
	}
	if !g.s[g.turn].me {
		g.botStep(a, g.turn)
	}
}

func (g *BJPlus) botStep(a *App, i int) {
	s := g.s[i]
	a.after(1.0+rand.Float64()*1.3, func() {
		t, soft := bjSoft(s.cs)
		d := bjVal(g.dealer[0].c)
		act := 0 // 0 stand, 1 hit, 2 double
		switch {
		case soft && t <= 17:
			act = 1
		case soft && t == 18 && d >= 9:
			act = 1
		case soft:
			act = 0
		case t <= 11:
			act = 1
		case t == 12 && (d < 4 || d > 6):
			act = 1
		case t >= 13 && t <= 16 && d >= 7:
			act = 1
		}
		if len(s.cs) == 2 && !soft && s.stack >= s.bet && ((t == 11 && d != 11) || (t == 10 && d <= 9) || (t == 9 && d >= 3 && d <= 6)) {
			act = 2
		}
		if rand.Float64() < s.wild && t >= 12 && t <= 17 && act != 2 {
			act = 1 - act
		}
		switch act {
		case 0:
			g.speak(a, i, pick("I'll stay.", "Stand.", "I'm good.", fmt.Sprintf("Staying on %d.", t)))
			a.after(0.7, func() { g.advance(a) })
		case 2:
			s.stack -= s.bet
			s.bet *= 2
			s.shown = s.bet
			sfx("chip")
			g.speak(a, i, pick("Double down!", "Doubling.", "Double it."))
			a.after(0.6, func() { s.cs = append(s.cs, g.seatCard(s)) })
			a.after(0.7, func() {
				if bjTotal(s.cs) > 21 {
					g.speak(a, i, pick("Ugh, bust.", "No way.", "Of course."))
				}
				g.advance(a)
			})
		default:
			g.speak(a, i, pick("Hit me.", "Hit.", "Card.", "One more."))
			a.after(0.6, func() { s.cs = append(s.cs, g.seatCard(s)) })
			a.after(0.6, func() {
				switch t := bjTotal(s.cs); {
				case t > 21:
					g.speak(a, i, pick("Bust.", "Ugh, bust.", "Too many.", "Come on!"))
					a.after(0.6, func() { g.advance(a) })
				case t == 21:
					g.speak(a, i, pick("Twenty-one!", "Perfect."))
					a.after(0.6, func() { g.advance(a) })
				default:
					g.botStep(a, i)
				}
			})
		}
	})
}

func (g *BJPlus) dealerPlay(a *App) {
	g.turn = 4
	live := false
	for _, s := range g.s {
		if bjTotal(s.cs) <= 21 {
			live = true
		}
	}
	a.after(0.5, func() { g.dealer[1].up = true })
	var st func()
	st = func() {
		if live && bjTotal(g.dealer) < 17 {
			c := house(g.card(true))
			c.sc = 0.85
			g.dealer = append(g.dealer, c)
			a.after(0.8, st)
		} else {
			g.settle(a)
		}
	}
	a.after(0.9, st)
}

func (g *BJPlus) settle(a *App) {
	for _, c := range g.dealer {
		c.up = true
	}
	dt := bjTotal(g.dealer)
	dBJ := len(g.dealer) == 2 && dt == 21
	var winners, losers []int
	for i, s := range g.s {
		pt := bjTotal(s.cs)
		pBJ := len(s.cs) == 2 && pt == 21
		var ret Cash
		switch {
		case pt > 21:
			s.res, s.resC = "Bust", rgb(200, 60, 60)
		case pBJ && !dBJ:
			ret = sumS(s.bet, s.bet, idiv(s.bet, 2))
			s.res, s.resC = "Blackjack! +"+fmtN(ret-s.bet), rgb(190, 140, 0)
		case dBJ && !pBJ:
			s.res, s.resC = "Lose", rgb(200, 60, 60)
		case dt > 21 || pt > dt:
			ret = sumS(s.bet, s.bet)
			s.res, s.resC = "Win +"+fmtN(s.bet), rgb(190, 140, 0)
		case pt == dt:
			ret = s.bet
			s.res, s.resC = "Push", rgb(90, 90, 90)
		default:
			s.res, s.resC = "Lose", rgb(200, 60, 60)
		}
		s.result = ret - s.bet
		if s.me {
			a.bal += ret
			g.msg, g.msgC = netMsg(s.result)
			a.outcome(s.result)
		} else {
			s.stack += ret
			s.shown = 0
			if s.result > 0 {
				winners = append(winners, i)
			} else if s.result < 0 {
				losers = append(losers, i)
			}
		}
	}
	if dt > 21 && len(winners) > 0 {
		g.speak(a, winners[rand.Intn(len(winners))], pick("Dealer busts!", "Yes! Bust!", "Thank you, dealer."))
	} else if len(winners) > 0 {
		g.speak(a, winners[rand.Intn(len(winners))], pick("Yes!", "Pay me.", "Nice.", "That's what I'm talking about."))
	}
	if len(losers) > 0 {
		l := losers[rand.Intn(len(losers))]
		if dBJ {
			g.speak(a, l, pick("Dealer blackjack?!", "Brutal.", "Rigged."))
		} else {
			g.speak(a, l, pick("Ugh.", "Come on.", "Seriously?", "Next hand."))
		}
	}
	g.phase, g.turn = 0, -1
}

func (g *BJPlus) Frame(a *App) {
	if a.topBar("Blackjack+") {
		a.setScene(a.menu)
		return
	}
	if g.mode == 0 {
		g.pickMode(a)
		return
	}
	if g.comp() {
		if g.msg == "" && g.phase == 0 && g.royal() {
			txt("HANDS STAY HIDDEN  ·  COURT CARDS BREAK TIES  ·  ACE + KING TAKES TRIBUTE", 640, 250, 18, rgba(255, 220, 90, 110), 0)
		} else if g.msg == "" && g.phase == 0 {
			txt("CLOSEST TO 21 TAKES THE POT  ·  TIES SPLIT IT", 640, 250, 18, rgba(255, 220, 90, 110), 0)
		}
		if g.potV > 0 {
			chipPile(640, 140, 16, g.potV)
			otxt("Pot "+fmtN(g.potV), 640, 186, 28, cWhite, 0)
		} else if g.phase == 0 && g.msg == "" {
			if g.royal() {
				otxt("Royalty", 640, 150, 34, cGold, 0)
			} else {
				otxt("One pot. No dealer.", 640, 150, 26, rgba(255, 255, 255, 120), 0)
			}
		}
	} else if g.msg == "" {
		txt("BLACKJACK PAYS 3 TO 2  ·  DEALER STANDS ON 17", 640, 250, 18, rgba(255, 220, 90, 110), 0)
	}
	rowLayout(g.dealer, 640, 150, 54)
	drawAll(a, g.dealer)
	if g.comp() {
	} else if len(g.dealer) > 0 {
		var up []*vcard
		for _, c := range g.dealer {
			if c.up {
				up = append(up, c)
			}
		}
		otxt(fmt.Sprint(bjTotal(up)), 640-float64(len(g.dealer))*27-62, 150, 30, cWhite, 0)
	} else {
		otxt("Dealer", 640, 150, 26, rgba(255, 255, 255, 120), 0)
	}
	for i, s := range g.s {
		rowLayout(s.cs, s.x, 400, 30)
		drawAll(a, s.cs)
		if len(s.cs) > 0 {
			tot := fmt.Sprint(bjTotal(s.cs))
			if !s.cs[0].up {
				tot = "?"
			}
			otxt(tot, s.x-float64(len(s.cs)-1)*15-66, 400, 26, cWhite, 0)
		}
		if g.royal() && g.crown == i {
			sprite("crown", s.x-22, 432, 44, 30, func() {
				poly(rgb(150, 100, 0), 2, 28, 2, 8, 12, 18, 22, 2, 32, 18, 42, 8, 42, 28)
				poly(cGold, 4, 26, 4, 12, 13, 21, 22, 6, 31, 21, 40, 12, 40, 26)
				for _, x := range []float64{4, 22, 40} {
					circle(x, 8-map[float64]float64{22: 4}[x], 3, rgb(255, 90, 90))
				}
			})
		}
		if g.phase == 1 && g.turn == i && !(s.me && a.busy()) {
			sprite(fmt.Sprint("turn|", 150.0), s.x-84, 453, 168, 92, func() { rrectS(4, 4, 160, 84, 8, 4, cGold) })
		}
		stack := s.stack
		if s.me {
			stack = a.bal
			if g.phase == 1 && s.bet > g.bet.amt && !g.comp() {
				chipPile(s.x+44, 312, 15, s.bet-g.bet.amt)
			}
		} else {
			chipPile(s.x, 312, 15, s.shown)
			if s.shown > 0 {
				txt(fmtN(s.shown), s.x+float64(len(pileCols(s.shown)))*17+16, 314, 16, cWhite, -1)
			}
		}
		plaque(s.x, 462, 150, fmtN(stack), s.name, s.me)
		seatPile(s.x, 462, 150, stack)
		if s.res != "" {
			pill(s.res, s.x, 400, 19, s.resC, cWhite)
		}
		if !s.me && s.say != "" && a.now-s.sayT < 2.6 {
			bubble(s.say, s.x, 290, 0, 0)
		} else if !s.me && g.phase == 1 && g.turn == i && len(s.cs) >= 2 {
			bubble("", s.x, 290, 0, 1+int(a.now*2.5)%3)
		}
	}
	g.bet.hide = g.comp() && g.phase != 0
	if g.bet.amt > 0 && !g.bet.hide {
		txt(fmtN(g.bet.amt), 800, 338, 15, cWhite, 0)
	}
	banner(g.msg, 250, 30, g.msgC)
	idle := g.phase == 0 && !a.busy()
	g.bet.ui(a, idle)
	if g.phase == 0 {
		ml := "Mode: " + []string{"", "Classic", "Competitive", "Royalty"}[g.mode]
		if a.button(ml, 500, 636, 300, 64, idle) {
			g.mode = 0
		}
		if a.button("Deal", 900, 636, 220, 64, idle && g.bet.ok(a)) {
			if g.comp() {
				g.cDeal(a)
			} else {
				g.deal(a)
			}
		}
	} else if g.turn == bpMe && !a.busy() {
		s := g.s[bpMe]
		if a.button("Hit", 520, 636, 170, 64, true) {
			s.cs = append(s.cs, g.seatCard(s))
			if bjTotal(s.cs) >= 21 {
				a.after(0.6, func() { g.next(a) })
			}
		} else if a.button("Stand", 706, 636, 170, 64, true) {
			g.next(a)
		} else if a.button("Double", 892, 636, 170, 64, len(s.cs) == 2 && a.bal >= s.bet) {
			a.bal -= s.bet
			if g.comp() {
				g.pot += s.bet
				add := s.bet
				a.fly(pileCols(add)[0].d, 977, 668, 640, 150, 29, 16, 0, func() { g.potV += add; sfx("chip") })
			} else {
				a.fly(pileCols(s.bet)[0].d, 977, 668, s.x+44, 312, 29, 15, 0, nil)
			}
			s.bet *= 2
			s.cs = append(s.cs, g.seatCard(s))
			a.after(0.7, func() { g.next(a) })
		}
	}
}

// pickMode is the "how do you want to play" prompt shown when you sit down.
func (g *BJPlus) pickMode(a *App) {
	otxt("How do you want to play?", 640, 130, 40, cGold, 0)
	opts := []struct {
		name  string
		lines []string
	}{
		{"Classic", []string{"Everyone plays their own", "hand against the dealer.", "Separate bets.", "Blackjack pays 3 to 2."}},
		{"Competitive", []string{"No dealer. One pot.", "Closest to 21 without", "busting takes it all.", "Ties split the pot."}},
		{"Royalty", []string{"One pot, and every hand stays", "face down until the reveal.", "Court cards break ties.", "Ace + King takes tribute.", "The winner wears the crown."}},
	}
	for i, o := range opts {
		const w = 350.0
		x := 95 + float64(i)*370
		hov := a.hot(x, 200, w, 300)
		sprite(fmt.Sprint("bjmode|", i, hov), x-4, 196, w+8, 312, func() {
			rrect(4, 10, w, 300, 18, rgba(0, 0, 0, 80))
			c := rgb(12, 74, 30)
			if i == 2 {
				c = rgb(70, 20, 90)
			}
			if hov {
				c = rgb(20, 100, 42)
				if i == 2 {
					c = rgb(98, 34, 124)
				}
			}
			rrect(4, 4, w, 300, 18, c)
			if hov {
				rrectS(4, 4, w, 300, 18, 4, cGold)
			} else {
				rrectS(4, 4, w, 300, 18, 2, rgba(255, 215, 80, 110))
			}
			nc := col(cWhite)
			if i == 2 {
				nc = cGold
			}
			otxtRaw(o.name, 4+w/2, 62, 38, nc, 0)
			for k, l := range o.lines {
				txt(l, 4+w/2, 124+float64(k)*31, 19, cWhite, 0)
			}
		})
		if hov && a.click {
			g.mode = i + 1
			g.dealer, g.msg = nil, ""
			for _, s := range g.s {
				s.cs, s.res, s.say, s.shown = nil, "", "", 0
			}
			sfx("click")
		}
	}
}
