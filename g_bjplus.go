package main

import (
	"fmt"
	"math/rand"
)

type bpSeat struct {
	name   string
	stack  int64
	cs     []*vcard
	bet    int64
	shown  int64
	x      float64
	me     bool
	res    string
	resC   col
	say    string
	sayT   float64
	wild   float64
	rebuy  bool
	result int64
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
}

const bpMe = 2

func newBJPlus(a *App) Scene {
	g := &BJPlus{bet: BetSel{amt: 10}, shoe: newDeck(6), turn: -1}
	g.s[0] = &bpSeat{name: "Mabel", stack: 500, x: 160, wild: 0.03}
	g.s[1] = &bpSeat{name: "Duke", stack: 500, x: 480, wild: 0.08}
	g.s[2] = &bpSeat{name: "You", x: 800, me: true}
	g.s[3] = &bpSeat{name: "Lucky", stack: 500, x: 1120, wild: 0.2}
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
	c := g.card(true)
	if !s.me {
		house(c)
	}
	return c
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
		if s.stack < 10 {
			s.stack = 500
			g.speak(a, i, pick("Reloading.", "Back in.", "One more stack."))
		}
		opts := []int64{25, 25, 50, 50, 75, 100, 100, 150}
		if s.wild > 0.1 {
			opts = []int64{50, 75, 100, 150, 200, 250}
		}
		s.bet = min(s.stack, opts[rand.Intn(len(opts))])
		s.stack -= s.bet
		s.shown = 0
		for k, c := range pileCols(s.bet) {
			a.fly(c.d, s.x, 490, s.x, 312, 20, 15, float64(i)*0.12+float64(k)*0.07, func() { s.shown = s.bet; sfx("chip") }).noFx = true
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
		var ret int64
		switch {
		case pt > 21:
			s.res, s.resC = "Bust", rgb(200, 60, 60)
		case pBJ && !dBJ:
			ret = s.bet + s.bet*3/2
			s.res, s.resC = "Blackjack! +"+fmtN(ret-s.bet), rgb(190, 140, 0)
		case dBJ && !pBJ:
			s.res, s.resC = "Lose", rgb(200, 60, 60)
		case dt > 21 || pt > dt:
			ret = 2 * s.bet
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
	if g.msg == "" {
		txt("BLACKJACK PAYS 3 TO 2  ·  DEALER STANDS ON 17", 640, 250, 18, rgba(255, 220, 90, 110), 0)
	}
	rowLayout(g.dealer, 640, 150, 54)
	drawAll(a, g.dealer)
	if len(g.dealer) > 0 {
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
			otxt(fmt.Sprint(bjTotal(s.cs)), s.x-float64(len(s.cs)-1)*15-66, 400, 26, cWhite, 0)
		}
		if g.phase == 1 && g.turn == i && !(s.me && a.busy()) {
			sprite(fmt.Sprint("turn|", 150.0), s.x-84, 453, 168, 92, func() { rrectS(4, 4, 160, 84, 8, 4, cGold) })
		}
		stack := s.stack
		if s.me {
			stack = a.bal
			if g.phase == 1 && s.bet > g.bet.amt {
				chipPile(s.x+44, 312, 15, s.bet-g.bet.amt)
			}
		} else {
			chipPile(s.x, 312, 15, s.shown)
			if s.shown > 0 {
				txt(fmtN(s.shown), s.x+float64(len(pileCols(s.shown)))*17+16, 314, 16, cWhite, -1)
			}
		}
		plaque(s.x, 462, 150, fmtN(stack), s.name, s.me)
		if s.res != "" {
			pill(s.res, s.x, 400, 19, s.resC, cWhite)
		}
		if !s.me && s.say != "" && a.now-s.sayT < 2.6 {
			bubble(s.say, s.x, 290, 0, 0)
		} else if !s.me && g.phase == 1 && g.turn == i && len(s.cs) >= 2 {
			bubble("", s.x, 290, 0, 1+int(a.now*2.5)%3)
		}
	}
	if g.bet.amt > 0 {
		txt(fmtN(g.bet.amt), 800, 338, 15, cWhite, 0)
	}
	banner(g.msg, 250, 30, g.msgC)
	idle := g.phase == 0 && !a.busy()
	g.bet.ui(a, idle)
	if g.phase == 0 {
		if a.button("Deal", 900, 636, 220, 64, idle && g.bet.ok(a)) {
			g.deal(a)
		}
	} else if g.turn == bpMe && !a.busy() {
		s := g.s[bpMe]
		hit := func() {
			s.cs = append(s.cs, g.card(true))
			if bjTotal(s.cs) >= 21 {
				a.after(0.6, func() { g.advance(a) })
			}
		}
		if a.button("Hit", 520, 636, 170, 64, true) {
			hit()
		} else if a.button("Stand", 706, 636, 170, 64, true) {
			g.advance(a)
		} else if a.button("Double", 892, 636, 170, 64, len(s.cs) == 2 && a.bal >= s.bet) {
			a.bal -= s.bet
			a.fly(pileCols(s.bet)[0].d, 977, 668, s.x+44, 312, 29, 15, 0, nil)
			s.bet *= 2
			s.cs = append(s.cs, g.card(true))
			a.after(0.7, func() { g.advance(a) })
		}
	}
}
