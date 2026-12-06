package main

import "fmt"

// outcomeS is outcome() without the chips flying to your balance (pot games fly their own).
func (a *App) outcomeS(net Cash) {
	switch {
	case net >= 500:
		sfx("bigwin")
	case net > 0:
		sfx("win")
	case net < 0:
		sfx("lose")
	}
}

func (a *App) outcome(net Cash) {
	if net > 0 {
		i := 0
		for _, c := range pileCols(net) {
			for k := 0; k < c.n && i < 9; k++ {
				a.fly(c.d, 640+float64(i%3-1)*30, 340, 1120, 44, 24, 16, float64(i)*0.07, nil)
				i++
			}
		}
	}
	switch {
	case net >= 500:
		sfx("bigwin")
	case net > 0:
		sfx("win")
	case net < 0:
		sfx("lose")
	}
}

func netMsg(net Cash) (string, col) {
	switch {
	case net > 0:
		return "You win " + fmtN(net) + "!", cGold
	case net < 0:
		return "You lose " + fmtN(-net), rgb(255, 150, 150)
	}
	return "Push", cWhite
}

type bjHand struct {
	cs  []*vcard
	bet Cash
	res string
}

type BJ struct {
	bet    BetSel
	shoe   *Deck
	dealer []*vcard
	hands  []*bjHand
	cur    int
	phase  int // 0 idle, 1 player, 2 busy
	msg    string
	msgC   col
}

func newBJ(a *App) Scene { return &BJ{bet: BetSel{}, shoe: newDeck(6)} }

func (g *BJ) Idle() bool { return g.phase == 0 }

func bjVal(c Card) int {
	r := rankOf(c)
	if r == 12 {
		return 11
	}
	if r >= 8 {
		return 10
	}
	return r + 2
}

func bjTotal(cs []*vcard) int {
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
	return t
}

func (g *BJ) hx(i int) float64 {
	if len(g.hands) == 2 {
		return 400 + float64(i)*480
	}
	return 640
}

func (g *BJ) Frame(a *App) {
	if a.topBar("Blackjack") {
		a.setScene(a.menu)
		return
	}
	if g.msg == "" {
		txt("BLACKJACK PAYS 3 TO 2", 640, 292, 26, rgba(255, 220, 90, 110), 0)
		txt("Dealer stands on all 17s", 640, 322, 18, rgba(255, 255, 255, 90), 0)
	}
	rowLayout(g.dealer, 640, 170, 62)
	drawAll(a, g.dealer)
	if len(g.dealer) > 0 {
		var up []*vcard
		for _, c := range g.dealer {
			if c.up {
				up = append(up, c)
			}
		}
		otxt(fmt.Sprint(bjTotal(up)), 640-float64(len(g.dealer))*31-70, 170, 34, cWhite, 0)
	}
	solo := g.phase == 0 || (len(g.hands) == 1 && g.hands[0].bet == g.bet.amt)
	g.bet.at(920, 470, 20, "BET")
	g.bet.hide = !solo
	for i, h := range g.hands {
		x := g.hx(i)
		rowLayout(h.cs, x, 440, 50)
		drawAll(a, h.cs)
		if len(h.cs) > 0 {
			otxt(fmt.Sprint(bjTotal(h.cs)), x-float64(len(h.cs))*25-70, 440, 34, cWhite, 0)
		}
		if !solo {
			chipStack(x+float64(len(h.cs))*25+75, 470, 20, h.bet)
			otxt(fmtN(h.bet), x+float64(len(h.cs))*25+75, 505, 20, cWhite, 0)
		}
		if g.phase == 1 && i == g.cur && len(g.hands) > 1 {
			sprite("bjarrow", x-14, 528, 28, 22, func() { poly(cGold, 2, 20, 26, 20, 14, 2) })
		}
		if h.res != "" {
			otxt(h.res, x, 545, 26, cGold, 0)
		}
	}
	banner(g.msg, 305, 40, g.msgC)
	idle := g.phase == 0 && !a.busy()
	g.bet.ui(a, idle)
	if g.phase == 0 {
		if a.button("Deal", 900, 636, 220, 64, idle && g.bet.ok(a)) {
			g.deal(a)
		}
	} else if g.phase == 1 && !a.busy() {
		h := g.hands[g.cur]
		if a.button("Hit", 520, 636, 170, 64, true) {
			g.hit(a, false)
		} else if a.button("Stand", 706, 636, 170, 64, true) {
			g.next(a)
		} else if a.button("Double", 892, 636, 170, 64, len(h.cs) == 2 && a.bal >= h.bet) {
			g.hit(a, true)
		} else if a.button("Split", 1078, 636, 170, 64, len(g.hands) == 1 && len(h.cs) == 2 && bjVal(h.cs[0].c) == bjVal(h.cs[1].c) && a.bal >= h.bet) {
			g.split(a)
		}
	}
}

func (g *BJ) card(up bool) *vcard { return newV(g.shoe.draw(), 640, 300, up) }

// mine deals to your hand, where Luck applies.
func (g *BJ) mine(h *bjHand) *vcard {
	return newV(luckyDraw(g.shoe, bjScore(h.cs)), 640, 300, true)
}

func (g *BJ) deal(a *App) {
	if len(g.shoe.c) < 60 {
		g.shoe = newDeck(6)
	}
	h := &bjHand{bet: g.bet.amt}
	a.bal -= h.bet
	g.dealer, g.hands, g.cur, g.msg, g.phase = nil, []*bjHand{h}, 0, "", 2
	a.after(0.05, func() { h.cs = append(h.cs, g.mine(h)) })
	a.after(0.28, func() { g.dealer = append(g.dealer, house(g.card(true))) })
	a.after(0.28, func() { h.cs = append(h.cs, g.mine(h)) })
	a.after(0.28, func() { g.dealer = append(g.dealer, house(g.card(false))) })
	a.after(0.45, func() {
		if bjTotal(h.cs) == 21 || bjTotal(g.dealer) == 21 {
			g.settle(a)
		} else {
			g.phase = 1
		}
	})
}

func (g *BJ) hit(a *App, double bool) {
	h := g.hands[g.cur]
	if double {
		a.bal -= h.bet
		h.bet *= 2
		sfx("chip")
	}
	h.cs = append(h.cs, g.mine(h))
	if double || bjTotal(h.cs) >= 21 {
		a.after(0.5, func() { g.next(a) })
	}
}

func (g *BJ) split(a *App) {
	h := g.hands[0]
	h2 := &bjHand{cs: []*vcard{h.cs[1]}, bet: h.bet}
	h.cs = h.cs[:1]
	a.bal -= h.bet
	g.hands = append(g.hands, h2)
	sfx("chip")
	a.after(0.3, func() { h.cs = append(h.cs, g.mine(h)) })
	a.after(0.3, func() { h2.cs = append(h2.cs, g.mine(h2)) })
	a.after(0.3, func() {
		if bjTotal(h.cs) == 21 {
			g.next(a)
		}
	})
}

func (g *BJ) next(a *App) {
	g.cur++
	for g.cur < len(g.hands) && bjTotal(g.hands[g.cur].cs) == 21 {
		g.cur++
	}
	if g.cur < len(g.hands) {
		return
	}
	g.cur = len(g.hands) - 1
	g.phase = 2
	live := false
	for _, h := range g.hands {
		if bjTotal(h.cs) <= 21 {
			live = true
		}
	}
	g.dealer[1].up = true
	var st func()
	st = func() {
		if live && bjTotal(g.dealer) < 17 {
			g.dealer = append(g.dealer, house(g.card(true)))
			a.after(0.55, st)
		} else {
			g.settle(a)
		}
	}
	a.after(0.6, st)
}

func (g *BJ) settle(a *App) {
	for _, c := range g.dealer {
		c.up = true
	}
	dt := bjTotal(g.dealer)
	dBJ := len(g.dealer) == 2 && dt == 21
	var ret, wag Cash
	for _, h := range g.hands {
		pt := bjTotal(h.cs)
		pBJ := len(h.cs) == 2 && pt == 21 && len(g.hands) == 1
		wag += h.bet
		switch {
		case pt > 21:
			h.res = "Bust"
		case pBJ && !dBJ:
			ret = sumS(ret, h.bet, h.bet, idiv(h.bet, 2))
			h.res = "Blackjack!"
		case dBJ && !pBJ:
			h.res = "Lose"
		case dt > 21 || pt > dt:
			ret = sumS(ret, h.bet, h.bet)
			h.res = "Win"
		case pt == dt:
			ret = sumS(ret, h.bet)
			h.res = "Push"
		default:
			h.res = "Lose"
		}
	}
	if len(g.hands) == 1 {
		g.hands[0].res = ""
	}
	a.bal += ret
	g.msg, g.msgC = netMsg(ret - wag)
	if dt > 21 && ret > wag {
		g.msg = "Dealer busts! " + g.msg
	}
	g.phase = 0
	a.outcome(ret - wag)
}
