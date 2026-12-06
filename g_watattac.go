package main

import (
	"fmt"
	"math"
	"math/rand"
)

// Watattac: 3 players, one shared middle card (2-10), hidden hands.
// Hand + middle should land on exactly 20. Aces subtract 1 or 11. Max 5 cards.
// On your turn: pull, stay, raise the pot, or fold. Ties split; odd chips are voided.

type wtSeat struct {
	name   string
	stack  int64
	cs     []*vcard
	x, y   float64
	me     bool
	stayed bool
	folded bool
	raised bool
	in     int64
	fees   int64 // paid for pulls (goes to the pot, but nobody has to match it)
	say    string
	sayT   float64
	won    int64
	neg    map[*vcard]bool // your cards set to subtract
	big    map[*vcard]bool // your aces counting 11 (otherwise 1)
	manual bool            // set once you touch a toggle this hand
}

type Watattac struct {
	bet     BetSel
	deck    *Deck
	mid     *vcard
	s       [3]*wtSeat
	phase   int // 0 idle, 1 playing, 2 showdown
	turn    int
	first   int
	pot     int64
	potV    int64
	ante    int64
	cur     int64 // highest amount any player has put in
	raises  int
	mult    int64
	msg     string
	msgC    col
	voided  int64
	rebuys  int64
	waiting bool
	fewer   bool
}

const wtMaxRaises = 4

func newWatattac(a *App) Scene {
	g := &Watattac{turn: -1, first: rand.Intn(3), mult: 1}
	g.s[0] = &wtSeat{name: "You", x: 640, y: 548, me: true}
	g.s[1] = &wtSeat{name: "Mabel", stack: botStack("Mabel"), x: 210, y: 300}
	g.s[2] = &wtSeat{name: "Duke", stack: botStack("Duke"), x: 1070, y: 300}
	g.bet.at(900, 500, 18, "ANTE")
	return g
}

func (g *Watattac) Idle() bool { return g.phase == 0 }

func wtVal(c Card) int {
	r := rankOf(c)
	if r >= 8 {
		return 10
	}
	return r + 2
}

// wtSolve finds the total closest to 20 and how each card was counted to get there:
// the middle card always adds, every hand card can add or subtract, aces are 1 or 11.
func wtSolve(cs []Card, mid Card) (int, []int) {
	best := 1 << 20
	vals := make([]int, len(cs))
	bestV := make([]int, len(cs))
	var rec func(k, t int)
	rec = func(k, t int) {
		if k == len(cs) {
			if iabs(t-20) < iabs(best-20) {
				best = t
				copy(bestV, vals)
			}
			return
		}
		opts := []int{wtVal(cs[k]), -wtVal(cs[k])}
		if rankOf(cs[k]) == 12 {
			opts = []int{1, -1, 11, -11}
		}
		for _, v := range opts {
			vals[k] = v
			rec(k+1, t+v)
		}
	}
	rec(0, wtVal(mid))
	return best, bestV
}

func wtTotal(cs []Card, mid Card) int {
	t, _ := wtSolve(cs, mid)
	return t
}

func iabs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// cardVal is what one of your cards currently counts for, following its toggles.
func (s *wtSeat) cardVal(c *vcard) int {
	v := wtVal(c.c)
	if rankOf(c.c) == 12 {
		v = 1
		if s.big[c] {
			v = 11
		}
	}
	if s.neg[c] {
		return -v
	}
	return v
}

// total is auto-picked for bots; yours follows the toggles on your cards.
func (g *Watattac) total(i int) int {
	s := g.s[i]
	if !s.me {
		return wtTotal(cardsOf(s.cs), g.mid.c)
	}
	t := wtVal(g.mid.c)
	for _, c := range s.cs {
		t += s.cardVal(c)
	}
	return t
}

// preset points the toggles of the given cards at whatever lands closest to 20,
// leaving your other cards the way you set them.
func (g *Watattac) preset(cards []*vcard) {
	s := g.s[0]
	bestD := 1 << 20
	var bestN, bestB []bool
	n := len(cards)
	for m := 0; m < 1<<(2*n); m++ {
		for k, c := range cards {
			s.neg[c], s.big[c] = m>>(2*k)&1 == 1, m>>(2*k+1)&1 == 1
		}
		if d := iabs(g.total(0) - 20); d < bestD {
			bestD = d
			bestN, bestB = nil, nil
			for _, c := range cards {
				bestN, bestB = append(bestN, s.neg[c]), append(bestB, s.big[c])
			}
		}
	}
	for k, c := range cards {
		s.neg[c], s.big[c] = bestN[k], bestB[k] && rankOf(c.c) == 12
	}
}

func (g *Watattac) speak(a *App, i int, s string) {
	if !g.s[i].me {
		g.s[i].say, g.s[i].sayT = s, a.now
	}
}

// give deals a card; pulled cards (the 3rd onward) land face up for everyone to see.
func (g *Watattac) give(i int) {
	s := g.s[i]
	var c *vcard
	if s.me && g.mid != nil {
		have := cardsOf(s.cs)
		c = newV(luckyDraw(g.deck, func(x Card) float64 {
			return -float64(iabs(wtTotal(append(append([]Card{}, have...), x), g.mid.c) - 20))
		}), 0, 0, true)
	} else {
		c = newV(g.deck.draw(), 0, 0, s.me || len(s.cs) >= 2)
	}
	if !s.me {
		botCard(c, s.name)
	}
	s.cs = append(s.cs, c)
	if s.me && g.mid != nil {
		// until you touch a toggle the whole hand is kept on its best setting;
		// after that only the new card is preset and your choices are left alone
		if s.manual {
			g.preset([]*vcard{c})
		} else {
			g.preset(s.cs)
		}
	}
}

// put moves chips from a seat into the pot.
func (g *Watattac) put(a *App, i int, amt int64, delay float64) {
	if amt <= 0 {
		return
	}
	s := g.s[i]
	fx, fy := s.x, s.y+30
	if s.me {
		amt = min(amt, a.bal)
		a.bal -= amt
		fx, fy = 900, 500
	} else {
		amt = min(amt, s.stack)
		s.stack -= amt
	}
	s.in += amt
	g.pot += amt
	g.cur = max(g.cur, s.in)
	f := a.fly(pileCols(amt)[0].d, fx, fy, 640, 118, 18, 16, delay, func() { g.potV += amt; sfx("chip") })
	f.by(s.name, s.me)
}

// fee pays for a pull: chips go to the pot without raising what others owe.
func (g *Watattac) fee(a *App, i int, amt int64) {
	s := g.s[i]
	fx, fy := s.x, s.y+30
	if s.me {
		a.bal -= amt
		fx, fy = 900, 500
	} else {
		s.stack -= amt
	}
	s.fees += amt
	g.pot += amt
	a.fly(pileCols(amt)[0].d, fx, fy, 640, 118, 18, 16, 0.1, func() { g.potV += amt; sfx("chip") }).by(s.name, s.me)
}

// canPull: room in the hand, and chips to cover the call plus the pull price (one ante).
func (g *Watattac) canPull(a *App, i int) bool {
	s := g.s[i]
	return !s.stayed && !s.folded && len(s.cs) < 5 && g.chips(a, i) >= g.owe(i)+g.ante
}

func (g *Watattac) deal(a *App) {
	g.ante = g.bet.amt
	g.deck, g.mid, g.msg, g.phase, g.turn, g.pot, g.potV, g.cur, g.raises, g.mult = newDeck(1), nil, "", 1, -1, 0, 0, 0, 0, 1
	g.first = (g.first + 1) % 3
	g.waiting = true
	for i, s := range g.s {
		s.cs, s.stayed, s.folded, s.say, s.won, s.in, s.big, s.neg = nil, false, false, "", 0, 0, map[*vcard]bool{}, map[*vcard]bool{}
		s.fees = 0
		s.raised, s.manual = false, false
		// bots only rebuy between hands, and only when they can't cover the ante
		if !s.me {
			if d, line := a.botRefill(&s.name, &s.stack, s.x, s.y, g.ante, g.ante*8); line != "" {
				g.rebuys += d
				g.speak(a, i, line)
			}
		}
		g.put(a, i, g.ante, float64(i)*0.12)
	}
	a.after(0.5, func() {})
	for r := 0; r < 2; r++ {
		for k := 0; k < 3; k++ {
			i := (g.first + k) % 3
			a.after(0.22, func() { g.give(i) })
		}
	}
	a.after(0.45, func() {
		var c Card
		for c = g.deck.draw(); rankOf(c) > 8; c = g.deck.draw() {
		}
		g.mid = house(newV(c, 640, 290, true))
		g.preset(g.s[0].cs)
	})
	a.after(0.7, func() {
		g.waiting = false
		g.turn = g.first
		g.step(a)
	})
}

func (g *Watattac) live() (n, last int) {
	for i, s := range g.s {
		if !s.folded {
			n++
			last = i
		}
	}
	return
}

// step points g.turn at the next seat that still has something to do, or ends the hand.
func (g *Watattac) step(a *App) {
	if n, last := g.live(); n == 1 {
		g.award(a, []int{last}, -1)
		return
	}
	for k := 0; k < 3; k++ {
		s := g.s[g.turn]
		if !s.folded && !s.stayed && len(s.cs) >= 5 {
			s.stayed = true
		}
		if !s.folded && (!s.stayed || s.in < g.cur) {
			if !s.me {
				g.bot(a, g.turn)
			}
			return
		}
		g.turn = (g.turn + 1) % 3
	}
	g.showdown(a)
}

func (g *Watattac) next(a *App, d float64) {
	g.waiting = true
	a.after(d, func() {
		g.waiting = false
		g.turn = (g.turn + 1) % 3
		g.step(a)
	})
}

func (g *Watattac) owe(i int) int64 { return g.cur - g.s[i].in }

func (g *Watattac) pull(a *App, i int) {
	g.put(a, i, g.owe(i), 0)
	g.fee(a, i, g.ante)
	g.give(i)
	g.next(a, 0.6)
}

func (g *Watattac) stay(a *App, i int) {
	g.put(a, i, g.owe(i), 0)
	g.s[i].stayed = true
	g.next(a, 0.4)
}

func (g *Watattac) fold(a *App, i int) {
	s := g.s[i]
	s.folded = true
	for _, c := range s.cs {
		c.dim = true
	}
	g.next(a, 0.4)
}

func (g *Watattac) raise(a *App, i int, by int64) {
	g.put(a, i, g.owe(i)+by, 0)
	g.raises++
	g.s[i].raised = true
	g.next(a, 0.5)
}

func (g *Watattac) chips(a *App, i int) int64 {
	if g.s[i].me {
		return a.bal
	}
	return g.s[i].stack
}

// maxRaise is table stakes: a raise can never be more than the shortest live stack
// can still cover, so nobody bets chips they don't have and nobody gets priced out.
func (g *Watattac) maxRaise(a *App, i int) int64 {
	if g.raises >= wtMaxRaises {
		return 0
	}
	room := g.ante * 5
	for j, s := range g.s {
		if !s.folded {
			room = min(room, g.chips(a, j)-g.owe(j))
		}
	}
	return max(0, room)
}

// winProb estimates seat i's chance of being closest, reading what's on the table:
// the middle card, everyone's face-up pulls, and who has been raising.
func (g *Watattac) winProb(i int) float64 {
	seen := map[Card]bool{g.mid.c: true}
	for _, c := range g.s[i].cs {
		seen[c.c] = true
	}
	for j, s := range g.s {
		if j != i && len(s.cs) > 2 {
			for _, c := range s.cs[2:] {
				seen[c.c] = true
			}
		}
	}
	var rest []Card
	for c := 0; c < 52; c++ {
		if !seen[c] {
			rest = append(rest, c)
		}
	}
	mine := iabs(wtTotal(cardsOf(g.s[i].cs), g.mid.c) - 20)
	nMine := len(g.s[i].cs)
	const N = 240
	win := 0.0
	for it := 0; it < N; it++ {
		rand.Shuffle(len(rest), func(x, y int) { rest[x], rest[y] = rest[y], rest[x] })
		k, res := 0, 1.0
		for j, s := range g.s {
			if j == i || s.folded || len(s.cs) < 2 {
				continue
			}
			var d int
			for try := 0; ; try++ {
				h := []Card{rest[k], rest[k+1]}
				for _, c := range s.cs[2:] {
					h = append(h, c.c)
				}
				d = iabs(wtTotal(h, g.mid.c) - 20)
				k += 2
				// a raiser probably isn't far off, so mostly keep the close hands for them
				if !s.raised || d <= 2 || try >= 3 || k+2 > len(rest) || rand.Float64() < 0.3 {
					break
				}
			}
			if d < mine || (d == mine && len(s.cs) < nMine) {
				res = 0
				break
			} else if d == mine && len(s.cs) == nMine {
				res = math.Min(res, 0.5)
			}
		}
		win += res
	}
	return win / N
}

func (g *Watattac) bot(a *App, i int) {
	s := g.s[i]
	g.waiting = true
	think := 1.0 + rand.Float64()*1.3
	if g.s[0].folded {
		think = 0.6 + rand.Float64()*0.5
	}
	a.after(think, func() {
		g.waiting = false
		cs := cardsOf(s.cs)
		d := float64(iabs(wtTotal(cs, g.mid.c) - 20))
		exp := d
		canPull := g.canPull(a, i)
		if canPull {
			exp = 0
			for r := 0; r < 13; r++ {
				exp += float64(iabs(wtTotal(append(append([]Card{}, cs...), r), g.mid.c) - 20))
			}
			exp /= 13
		}
		owe := g.owe(i)
		p := g.winProb(i)
		r := rand.Float64()
		if owe > 0 {
			hope := p
			if canPull && exp < d {
				hope += 0.15
			}
			if need := float64(owe) / float64(g.pot+owe); hope < need*0.9+(r-0.5)*0.12 {
				g.speak(a, i, pick("I fold.", "Too rich for me.", "Nope.", "I'm out.", "You've got it. Fold."))
				g.fold(a, i)
				return
			}
		}
		if mr := g.maxRaise(a, i); mr >= g.ante && !s.stayed {
			by := g.ante
			if p > 0.8 {
				by = g.ante * int64(2+rand.Intn(2))
			} else if r < 0.4 {
				by = g.ante * 2
			}
			by = min(mr, by)
			if (p > 0.62 && r < 0.7) || (p > 0.45 && r < 0.2) || r < 0.05 {
				g.speak(a, i, pick("Raise "+fmtN(by)+".", "I'll bump it "+fmtN(by)+".", fmtN(by)+" more.", "Let's make it interesting. "+fmtN(by)+"."))
				g.raise(a, i, by)
				return
			}
		}
		call := ""
		if owe > 0 {
			call = "Call " + fmtN(owe) + ". "
		}
		behind := p < 0.3 && d > 0 && exp < d+0.6
		if s.stayed {
			g.speak(a, i, pick("Call "+fmtN(owe)+".", "I call.", fmtN(owe)+"? Fine."))
			g.stay(a, i)
		} else if canPull && d > 0 && (behind || exp < d-0.4+rand.Float64()*0.8) {
			g.speak(a, i, call+pick("Pull.", "I'll pull one.", "One more.", "Card."))
			g.pull(a, i)
		} else {
			g.speak(a, i, call+pick("I'll stay.", "I'm good.", "Staying.", "That'll do."))
			g.stay(a, i)
		}
	})
}

func (g *Watattac) showdown(a *App) {
	g.phase, g.turn = 2, -1
	a.after(0.6, func() {
		for _, s := range g.s {
			if !s.folded {
				for _, c := range s.cs {
					c.up = true
				}
			}
		}
	})
	a.after(1.3, func() {
		best := 1 << 30
		for i, s := range g.s {
			if !s.folded {
				best = min(best, iabs(g.total(i)-20))
			}
		}
		// same distance? the hand that got there with fewer cards wins
		few := 99
		for i, s := range g.s {
			if !s.folded && iabs(g.total(i)-20) == best {
				few = min(few, len(s.cs))
			}
		}
		var ws []int
		tied := 0
		for i, s := range g.s {
			if !s.folded && iabs(g.total(i)-20) == best {
				tied++
				if len(s.cs) == few {
					ws = append(ws, i)
				}
			}
		}
		g.fewer = tied > len(ws)
		g.award(a, ws, best)
	})
}

// award pays the pot. Ties split evenly and any chip that can't be split is voided.
func (g *Watattac) award(a *App, ws []int, best int) {
	sh := g.pot / int64(len(ws))
	g.voided += g.pot - sh*int64(len(ws))
	for _, i := range ws {
		g.s[i].won = sh
		a.potTo(640, 118, g.s[i].x, g.s[i].y+30, sh, g.s[i].me)
		if g.s[i].me {
			a.bal += sh
		} else {
			g.s[i].stack += sh
		}
	}
	how := ""
	switch {
	case best == 0:
		how = " (exactly 20"
	case best > 0:
		how = fmt.Sprintf(" (%d away", best)
	}
	if how != "" {
		if g.fewer {
			how += ", fewest cards"
		}
		how += ")"
	}
	g.fewer = false
	me := g.s[0]
	switch {
	case me.won > 0 && len(ws) == 1 && best < 0:
		g.msg, g.msgC = "Everyone folded - you take the pot! +"+fmtN(me.won-me.in-me.fees), cGold
	case me.won > 0 && len(ws) == 1:
		g.msg, g.msgC = "You win the pot! +"+fmtN(me.won-me.in-me.fees)+how, cGold
	case me.won > 0:
		g.msg, g.msgC = "Tie - pot split, you get "+fmtN(me.won)+how, cWhite
	case len(ws) == 1:
		g.msg, g.msgC = g.s[ws[0]].name+" wins the pot"+how, rgb(255, 170, 170)
	default:
		g.msg, g.msgC = "Mabel and Duke split the pot"+how, rgb(255, 170, 170)
	}
	if me.won != me.in+me.fees {
		a.outcomeS(me.won - me.in - me.fees)
	}
	for i := 1; i < 3; i++ {
		s := g.s[i]
		switch {
		case s.won > 0 && best == 0:
			g.speak(a, i, pick("Twenty on the nose!", "Exactly 20. Read it and weep.", "Watattac!"))
		case s.won > 0:
			g.speak(a, i, pick("Closest wins!", "I'll take that.", "Mine.", "Pay up."))
		case !s.folded && rand.Float64() < 0.7:
			g.speak(a, i, pick("So close.", "Ugh.", "Should've stayed.", "Should've pulled.", "Nice one."))
		}
	}
	g.pot, g.potV, g.phase, g.turn, g.waiting = 0, 0, 0, -1, false
}

func (g *Watattac) Frame(a *App) {
	if a.topBar("Watattac") {
		a.setScene(a.menu)
		return
	}
	if g.potV > 0 {
		chipPile(640, 118, 16, g.potV)
		otxt("Pot "+fmtN(g.potV), 640, 166, 30, cWhite, 0)
	}
	if g.mid != nil {
		g.mid.sc = 1.0
		g.mid.tx, g.mid.ty = 640, 290
		g.mid.draw(a)
		txt("MIDDLE", 640, 380, 16, rgba(255, 255, 255, 150), 0)
	} else {
		sprite("wtslot", 580, 208, 120, 164, func() { rrectS(4, 4, 112, 156, 12, 3, rgba(255, 255, 255, 70)) })
		if len(g.s[0].cs) == 0 {
			otxt("Get to exactly 20", 640, 150, 34, rgba(255, 255, 255, 120), 0)
		}
	}
	myTurn := g.phase == 1 && g.turn == 0 && !g.waiting && !a.busy()
	for i, s := range g.s {
		sc, gap, cy := 0.62, 30.0, s.y-62
		if s.me {
			sc, gap, cy = 0.82, 96, s.y-74
		}
		if !s.me && len(s.cs) > 0 && s.cs[0].up {
			gap = 46
		}
		rowLayout(s.cs, s.x, cy, gap)
		var botVals []int
		if !s.me && !s.folded && g.mid != nil && len(s.cs) >= 2 && s.cs[0].f > 0.9 {
			_, botVals = wtSolve(cardsOf(s.cs), g.mid.c)
		}
		for k, c := range s.cs {
			c.sc = sc
			c.draw(a)
			if !s.me {
				if botVals != nil {
					pill(fmt.Sprintf("%+d", botVals[k]), c.x+4, c.y+34, 14, rgba(0, 0, 0, 220), cGold)
				}
				continue
			}
			if g.phase == 1 && len(s.cs) > 2 {
				lbl := "hidden"
				if k >= 2 {
					lbl = "face up"
				}
				txt(lbl, c.tx, cy-73, 13, rgba(255, 255, 255, 150), 0)
			}
			if g.mid == nil || c.f < 0.9 {
				continue
			}
			live := g.phase == 1 && !s.folded
			tog := func(y float64, l0, l1 string, cur bool) (bool, bool) {
				picked, val := false, cur
				for j, l := range []string{l0, l1} {
					bx := c.x - 37 + float64(j)*37
					on := cur == (j == 1)
					sprite(fmt.Sprint("wttog|", l, on), bx, y, 37, 27, func() {
						bg, fg := rgba(0, 0, 0, 200), col(cWhite)
						if on {
							bg, fg = cGold, cBlack
						}
						rrect(1, 1, 35, 25, 7, bg)
						txt(l, 18.5, 13.5, 17, fg, 0)
					})
					if live && a.click && a.hot(bx, y, 37, 27) {
						picked, val = true, j == 1
					}
				}
				return picked, val
			}
			pill(fmt.Sprintf("%+d", s.cardVal(c)), c.x, c.y-26, 17, rgba(0, 0, 0, 215), cGold)
			if ok, v := tog(c.y+30, "+", "-", s.neg[c]); ok {
				s.neg[c], s.manual = v, true
				sfx("click")
			}
			if rankOf(c.c) == 12 {
				if ok, v := tog(c.y+2, "1", "11", s.big[c]); ok {
					s.big[c], s.manual = v, true
					sfx("click")
				}
			}
		}
		w := 150.0
		if s.me {
			w = 190
		}
		if g.phase == 1 && g.turn == i && !g.waiting && (!s.me || myTurn) {
			sprite(fmt.Sprint("turn|", w), s.x-w/2-9, s.y-9, w+18, 92, func() { rrectS(4, 4, w+10, 84, 8, 4, cGold) })
		}
		stack := s.stack
		if s.me {
			stack = a.bal
		}
		plaque(s.x, s.y, w, fmtN(stack), s.name, s.me)
		seatPile(s.x, s.y, w, stack)
		tag, tagC := "", rgba(0, 0, 0, 190)
		shown := s.me || (len(s.cs) > 0 && s.cs[0].f > 0.9)
		if shown && g.mid != nil && len(s.cs) >= 2 {
			t := g.total(i)
			if s.me {
				tx := s.x - float64(len(s.cs)-1)*48 - 86
				otxt(fmt.Sprint(t), tx, cy, 44, cWhite, 0)
				sub := fmt.Sprintf("%d away", iabs(t-20))
				if t == 20 {
					sub = "exactly 20!"
				}
				txt(sub, tx, cy+36, 16, cGold, 0)
			} else {
				tag = fmt.Sprintf("Total %d", t)
			}
		}
		switch {
		case s.folded:
			tag = "Folded"
		case s.won > 0 && g.phase == 0:
			tagC = rgba(150, 110, 0, 240)
			if s.me || tag == "" {
				tag = "Winner"
			}
		case g.phase == 1 && s.stayed:
			tag = "Stayed"
		}
		if tag != "" {
			tx, ty := s.x, cy+6
			if !s.me && len(s.cs) > 0 && s.cs[0].up {
				ty = s.y + 94
			}
			if s.me {
				tx, ty = s.x+float64(len(s.cs)-1)*48+104, cy
			}
			pill(tag, tx, ty, 18, tagC, cWhite)
		}
		if g.phase != 0 && s.in > 0 && !s.me {
			txt("in for "+fmtN(s.in+s.fees), s.x, s.y+90, 15, rgba(255, 255, 255, 160), 0)
		}
		if !s.me {
			dir, bx := 1, s.x+float64(len(s.cs))*15+34
			if s.x > 640 {
				dir, bx = -1, s.x-float64(len(s.cs))*15-34
			}
			if s.say != "" && a.now-s.sayT < 2.6 {
				bubble(s.say, bx, cy-34, dir, 0)
			} else if g.phase == 1 && g.turn == i && !s.folded {
				bubble("", bx, cy-34, dir, 1+int(a.now*2.5)%3)
			}
		}
	}
	banner(g.msg, 150, 28, g.msgC)
	idle := g.phase == 0 && !a.busy()
	g.bet.hide = g.phase != 0
	g.bet.ui(a, idle)
	if g.phase == 0 {
		if a.button("Deal", 900, 636, 220, 64, idle && g.bet.ok(a)) {
			g.deal(a)
		}
		return
	}
	if !myTurn {
		return
	}
	me, owe := g.s[0], g.owe(0)
	if owe > 0 {
		pill(fmtN(owe)+" to call", 850, 606, 18, rgb(150, 30, 30), cWhite)
	}
	if a.button("Fold", 500, 636, 130, 64, true) {
		g.fold(a, 0)
		return
	}
	if me.stayed {
		if a.button("Call "+fmtN(owe), 650, 636, 240, 64, true) {
			g.stay(a, 0)
		}
		return
	}
	sl, pl := "Stay", "Pull +"+fmtN(g.ante)
	if owe > 0 {
		sl, pl = "Call & Stay", "Call & Pull"
	}
	if a.button(sl, 644, 636, 180, 64, true) {
		g.stay(a, 0)
		return
	}
	if a.button(pl, 838, 636, 180, 64, g.canPull(a, 0)) {
		g.pull(a, 0)
		return
	}
	mr := g.maxRaise(a, 0)
	g.mult = max(1, min(g.mult, mr/max(1, g.ante)))
	by := g.mult * g.ante
	can := mr >= g.ante
	if a.button("-", 1032, 592, 46, 38, can && g.mult > 1) {
		g.mult--
	}
	if a.button("+", 1084, 592, 46, 38, can && (g.mult+1)*g.ante <= mr) {
		g.mult++
	}
	if a.button("Raise +"+fmtN(by), 1032, 636, 220, 64, can) {
		g.raise(a, 0, by)
	}
}

// ---- augment abilities ----

func (g *Watattac) augTurn(a *App) bool {
	return g.phase == 1 && g.turn == 0 && !g.waiting && !a.busy() && !g.s[0].folded
}

func (g *Watattac) augPulse(a *App) (n int64) {
	for _, s := range g.s {
		if amt := min(g.ante, s.stack); !s.me && !s.folded && amt > 0 {
			s.stack -= amt
			g.pot += amt
			n += amt
			a.fly(pileCols(amt)[0].d, s.x, s.y+30, 640, 118, 18, 16, 0, func() { g.potV += amt; sfx("chip") }).by(s.name, false)
		}
	}
	return
}

func (g *Watattac) augFold(a *App, me bool) string {
	if me {
		g.fold(a, 0)
		return "You"
	}
	var live []*wtSeat
	for _, s := range g.s {
		if !s.me && !s.folded {
			live = append(live, s)
		}
	}
	if len(live) == 0 {
		return ""
	}
	s := live[rand.Intn(len(live))]
	s.folded = true
	for _, c := range s.cs {
		c.dim = true
	}
	return s.name
}
