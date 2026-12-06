package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

var heBB Cash = 10 // big blind, set by the table

type hePlayer struct {
	name          string
	stack         Cash
	cs            []*vcard
	folded, allin bool
	acted         bool
	bet, total    Cash
	x, y          float64
	act           string
	actT          float64
	score         int
	won           Cash
	say           string
	sayT          float64
}

func pick(opts ...string) string { return opts[rand.Intn(len(opts))] }

func (g *Holdem) speak(a *App, i int, s string) {
	if i == 0 {
		return
	}
	g.p[i].say, g.p[i].sayT = s, a.now
}

// react has one random live bot (not `except`) comment after a short beat.
func (g *Holdem) react(a *App, except int, chance float64, opts ...string) {
	if rand.Float64() > chance {
		return
	}
	var c []int
	for i := 1; i < 4; i++ {
		if i != except && !g.p[i].folded {
			c = append(c, i)
		}
	}
	if len(c) == 0 {
		return
	}
	i, line, t := c[rand.Intn(len(c))], pick(opts...), a.now+0.7
	g.pendSay = append(g.pendSay, pendSay{i, line, t})
}

type pendSay struct {
	i int
	s string
	t float64
}

// bubble draws a speech bubble whose tail tip is at x,y; dir +1 opens right, -1 left.
// An empty string draws animated thinking dots (n of 3 lit).
func bubble(s string, x, y float64, dir int, n int) {
	w := txtW(s, 19) + 30
	if s == "" {
		w = 70
	}
	if dir == 0 {
		sprite(fmt.Sprint("bubd|", s, n), x-w/2-2, y-50, w+4, 54, func() {
			poly(cWhite, w/2-7, 38, w/2+11, 38, w/2+2, 50)
			rrect(2, 2, w, 38, 14, cWhite)
			if s == "" {
				for k := 0; k < 3; k++ {
					c := rgb(190, 190, 190)
					if k < n {
						c = rgb(40, 40, 40)
					}
					circle(2+w/2+float64(k-1)*16, 21, 5, c)
				}
			} else {
				txt(s, 2+w/2, 21, 19, rgb(25, 25, 25), 0)
			}
		})
		return
	}
	if dir == 2 {
		sprite(fmt.Sprint("bubu|", s, n), x-w/2-2, y-2, w+4, 54, func() {
			poly(cWhite, w/2-7, 14, w/2+11, 14, w/2+2, 2)
			rrect(2, 13, w, 38, 14, cWhite)
			if s == "" {
				for k := 0; k < 3; k++ {
					c := rgb(190, 190, 190)
					if k < n {
						c = rgb(40, 40, 40)
					}
					circle(2+w/2+float64(k-1)*16, 32, 5, c)
				}
			} else {
				txt(s, 2+w/2, 32, 19, rgb(25, 25, 25), 0)
			}
		})
		return
	}
	x0 := x + 12
	if dir < 0 {
		x0 = x - 12 - w
	}
	sprite(fmt.Sprint("bub|", s, dir, n), x0-14, y-21, w+28, 44, func() {
		tx := 2.0
		if dir < 0 {
			tx = w + 26
		}
		poly(cWhite, tx, 21, 14+float64(dir)*0+w/2, 12, 14+w/2, 30)
		rrect(14, 2, w, 38, 14, cWhite)
		if s == "" {
			for k := 0; k < 3; k++ {
				c := rgb(190, 190, 190)
				if k < n {
					c = rgb(40, 40, 40)
				}
				circle(14+w/2+float64(k-1)*16, 21, 5, c)
			}
		} else {
			txt(s, 14+w/2, 21, 19, rgb(25, 25, 25), 0)
		}
	})
}

type Holdem struct {
	p        [4]*hePlayer
	deck     *Deck
	board    []*vcard
	dealer   int
	turn     int
	curBet   Cash
	minRaise Cash
	stage    int // -1 idle, 0 preflop .. 3 river, 4 showdown
	pot      Cash
	raiseTo  Cash
	msg      string
	msgC     col
	waiting  bool
	pendSay  []pendSay
	thinkT   float64
}

func newHoldem(a *App) Scene {
	heBB = tbl().blind
	g := &Holdem{stage: -1, dealer: rand.Intn(4)}
	g.p[0] = &hePlayer{name: "You", x: 640, y: 525}
	g.p[1] = &hePlayer{name: "Mabel", stack: botStack("Mabel"), x: 175, y: 215}
	g.p[2] = &hePlayer{name: "Duke", stack: botStack("Duke"), x: 1105, y: 215}
	g.p[3] = &hePlayer{name: "Lucky", stack: botStack("Lucky"), x: 1105, y: 455}
	return g
}

func (g *Holdem) Idle() bool { return g.stage == -1 }

func (g *Holdem) put(a *App, i int, amt Cash) {
	p := g.p[i]
	if amt > p.stack {
		amt = p.stack
	}
	p.stack -= amt
	p.bet += amt
	p.total += amt
	if p.stack == 0 {
		p.allin = true
	}
	if i == 0 {
		a.bal = p.stack
	}
	if amt > 0 {
		sfx("chip")
	}
}

func (g *Holdem) start(a *App) {
	a.q = Queue{}
	g.p[0].stack = a.bal
	for i, p := range g.p {
		p.say = ""
		if i > 0 {
			if _, line := a.botRefill(&p.name, &p.stack, p.x, p.y, heBB*2, 0); line != "" {
				g.speak(a, i, line)
			}
		}
		p.cs, p.folded, p.allin, p.acted, p.bet, p.total, p.act, p.won = nil, false, false, false, 0, 0, "", 0
	}
	g.deck, g.board, g.pot, g.msg, g.stage = newDeck(1), nil, 0, "", 0
	g.dealer = (g.dealer + 1) % 4
	sb, bb := (g.dealer+1)%4, (g.dealer+2)%4
	g.put(a, sb, idiv(heBB, 2))
	g.put(a, bb, heBB)
	g.curBet, g.minRaise = heBB, heBB
	g.waiting = true
	for r := 0; r < 2; r++ {
		for k := 1; k <= 4; k++ {
			i := (g.dealer + k) % 4
			a.after(0.17, func() {
				var c *vcard
				if i == 0 {
					c = newV(luckyDraw(g.deck, setScore(cardsOf(g.p[0].cs), 0)), 0, 0, true)
				} else {
					c = newV(g.deck.draw(), 0, 0, false)
				}
				if i != 0 {
					botCard(c, g.p[i].name)
				}
				g.p[i].cs = append(g.p[i].cs, c)
			})
		}
	}
	g.pendSay = nil
	a.after(0.6, func() {
		g.waiting = false
		g.turn = (bb + 1) % 4
		g.seek(a, g.turn)
	})
}

func (g *Holdem) live() (n int, last int) {
	for i, p := range g.p {
		if !p.folded {
			n++
			last = i
		}
	}
	return
}

// seek finds the next player who must act starting at index from; ends the round if none.
func (g *Holdem) seek(a *App, from int) {
	if n, last := g.live(); n == 1 {
		g.collect()
		g.p[last].won = g.pot
		g.give(a, last, g.pot)
		a.potTo(640, 96, g.p[last].x, g.p[last].y+30, g.pot, last == 0)
		g.msg, g.msgC = g.p[last].name+" wins "+fmtN(g.pot), cWhite
		if last == 0 {
			g.msg, g.msgC = "You win "+fmtN(g.pot)+"!", cGold
			sfx("win")
			g.react(a, 0, 0.6, "Take it.", "You got it.", "Fine, yours.")
		} else {
			g.speak(a, last, pick("I'll take it.", "Thanks!", "Easy money.", "Mine."))
		}
		g.pot = 0
		g.stage = -1
		return
	}
	for k := 0; k < 4; k++ {
		i := (from + k) % 4
		p := g.p[i]
		if !p.folded && !p.allin && (!p.acted || p.bet < g.curBet) {
			g.turn = i
			g.raiseTo = g.minTo()
			return
		}
	}
	g.nextStage(a)
}

func (g *Holdem) minTo() Cash {
	p := g.p[g.turn]
	return min(g.curBet+g.minRaise, p.bet+p.stack)
}

func (g *Holdem) collect() {
	for _, p := range g.p {
		g.pot += p.bet
		p.bet = 0
	}
}

func (g *Holdem) give(a *App, i int, amt Cash) {
	g.p[i].stack = sumS(g.p[i].stack, amt)
	if i == 0 {
		a.bal = g.p[0].stack
	}
}

func (g *Holdem) nextStage(a *App) {
	g.collect()
	g.curBet, g.minRaise = 0, heBB
	can := 0
	for _, p := range g.p {
		p.acted = false
		if !p.folded && !p.allin {
			can++
		}
	}
	if g.stage == 3 {
		g.showdown(a)
		return
	}
	g.stage++
	g.waiting = true
	n := 1
	if g.stage == 1 {
		n = 3
	}
	a.after(0.45, func() {})
	for i := 0; i < n; i++ {
		a.after(0.34, func() { g.board = append(g.board, house(newV(g.deck.draw(), 0, 0, true))) })
	}
	if can > 1 {
		a.after(0.01, func() { g.react(a, -1, 0.3, "Hmm.", "Interesting.", "Okay...", "Huh.") })
	}
	if can <= 1 {
		for _, p := range g.p {
			if !p.folded {
				for _, c := range p.cs {
					c.up = true
				}
			}
		}
		a.after(1.2, func() { g.nextStage(a) })
		return
	}
	a.after(0.7, func() {
		g.waiting = false
		g.seek(a, (g.dealer+1)%4)
	})
}

func (g *Holdem) hand(i int) []Card {
	h := cardsOf(g.p[i].cs)
	return append(h, cardsOf(g.board)...)
}

func (g *Holdem) showdown(a *App) {
	g.stage = 4
	var lv []Cash
	for i, p := range g.p {
		if !p.folded {
			for _, c := range p.cs {
				c.up = true
			}
			p.score = bestHand(g.hand(i))
			lv = append(lv, p.total)
		}
	}
	sort.Slice(lv, func(i, j int) bool { return lv[i] < lv[j] })
	left := g.pot
	var prev Cash
	best := -1
	for _, l := range lv {
		if l == prev {
			continue
		}
		var amt Cash
		top := -1
		for _, p := range g.p {
			amt += min(p.total, l) - min(p.total, prev)
			if !p.folded && p.total >= l && p.score > top {
				top = p.score
			}
		}
		var ws []int
		for i, p := range g.p {
			if !p.folded && p.total >= l && p.score == top {
				ws = append(ws, i)
			}
		}
		for k, i := range ws {
			sh := idiv(amt, Cash(len(ws)))
			if k == 0 {
				sh += imod(amt, Cash(len(ws)))
			}
			g.p[i].won += sh
			left -= sh
		}
		best = ws[0]
		prev = l
	}
	if left > 0 && best >= 0 {
		g.p[best].won += left
	}
	a.after(1.5, func() {
		topI := 0
		for i, p := range g.p {
			if p.won > 0 {
				g.give(a, i, p.won)
				a.potTo(640, 96, p.x, p.y+30, p.won, i == 0)
			}
			if p.won > g.p[topI].won {
				topI = i
			}
		}
		w := g.p[topI]
		hn := handName(w.score)
		if topI == 0 {
			net := w.won - w.total
			if net > 0 {
				g.msg, g.msgC = "You win "+fmtN(w.won)+" with "+hn+"!", cGold
				a.outcomeS(net)
				g.react(a, 0, 1, "Nice hand.", "Lucky.", "Ugh.", "Well played.", "You had it?!")
			} else {
				g.msg, g.msgC = "You get "+fmtN(w.won)+" back with "+hn, cWhite
			}
		} else {
			g.msg, g.msgC = w.name+" wins "+fmtN(w.won)+" with "+hn, cWhite
			g.speak(a, topI, pick("Ship it!", "Read you like a book.", "That's mine.", "Thank you, thank you.", "Pay the lady.", "Gotcha."))
			g.react(a, topI, 0.6, "Nice hand.", "Ugh.", "Next time.", "Of course.")
			if !g.p[0].folded {
				sfx("lose")
			}
		}
		g.pot = 0
		g.stage = -1
	})
}

func (g *Holdem) do(a *App, i int, kind int, to Cash) {
	p := g.p[i]
	p.acted = true
	p.actT = a.now
	switch kind {
	case 0:
		p.folded = true
		p.act = "Fold"
		g.speak(a, i, pick("I fold.", "Nope.", "Not this one.", "I'm out.", "Too rich for me."))
		if i == 0 {
			g.react(a, 0, 0.25, "Smart.", "Good fold.", "Scared?")
		}
		for _, c := range p.cs {
			c.dim = true
		}
	case 1:
		need := g.curBet - p.bet
		if need <= 0 {
			p.act = "Check"
			g.speak(a, i, pick("Check.", "I'll check.", "Check it.", "Tap tap."))
		} else {
			was := p.bet
			g.put(a, i, need)
			n := fmtN(p.bet - was)
			p.act = "Call " + n
			if p.allin {
				g.speak(a, i, pick("I call. All in!", "All in for "+n+"."))
			} else {
				g.speak(a, i, pick("Call "+n+".", "I'll call "+n+".", n+"? Sure.", "I call."))
			}
		}
	case 2:
		to = max(to, min(g.curBet+g.minRaise, p.bet+p.stack))
		to = min(to, p.bet+p.stack)
		if to <= g.curBet {
			g.do(a, i, 1, 0)
			return
		}
		if g.curBet == 0 {
			p.act = "Bet " + fmtN(to)
		} else {
			p.act = "Raise to " + fmtN(to)
		}
		big := to-g.curBet >= max(g.pot, 60)
		n := fmtN(to)
		if g.curBet == 0 {
			g.speak(a, i, pick("Bet "+n+".", "I'll bet "+n+".", n+"."))
		} else {
			g.speak(a, i, pick("Raise to "+n+".", "Make it "+n+".", n+" to play.", "I raise. "+n+"."))
		}
		g.put(a, i, to-p.bet)
		if p.allin {
			g.speak(a, i, pick("All in! "+n+".", "I'm all in.", "Shoving. "+n+"."))
			g.react(a, i, 0.7, "Whoa.", "Really?", "Here we go.", "Yikes.")
		} else if big {
			g.react(a, i, 0.4, "Big bet.", "Whoa.", "Somebody's got it.", "Hmm.")
		}
		if to-g.curBet >= g.minRaise {
			g.minRaise = to - g.curBet
		}
		g.curBet = to
		for j, o := range g.p {
			if j != i {
				o.acted = false
			}
		}
	}
	if p.allin && kind != 0 {
		p.act = "All in!"
	}
	g.seek(a, (i+1)%4)
}

func (g *Holdem) equity(i int) float64 {
	me := cardsOf(g.p[i].cs)
	board := cardsOf(g.board)
	used := map[Card]bool{}
	for _, c := range me {
		used[c] = true
	}
	for _, c := range board {
		used[c] = true
	}
	var rest []Card
	for c := 0; c < 52; c++ {
		if !used[c] {
			rest = append(rest, c)
		}
	}
	opp := 0
	for j, p := range g.p {
		if j != i && !p.folded {
			opp++
		}
	}
	const N = 160
	win := 0.0
	for it := 0; it < N; it++ {
		rand.Shuffle(len(rest), func(x, y int) { rest[x], rest[y] = rest[y], rest[x] })
		k := 0
		full := append([]Card{}, board...)
		for len(full) < 5 {
			full = append(full, rest[k])
			k++
		}
		mine := bestHand(append(append([]Card{}, me...), full...))
		res := 1.0
		for o := 0; o < opp; o++ {
			ov := bestHand(append([]Card{rest[k], rest[k+1]}, full...))
			k += 2
			if ov > mine {
				res = 0
				break
			} else if ov == mine {
				res = 0.5
			}
		}
		win += res
	}
	return win / N
}

func (g *Holdem) bot(a *App, i int) {
	p := g.p[i]
	opp := 0
	for j, o := range g.p {
		if j != i && !o.folded {
			opp++
		}
	}
	eq := g.equity(i)
	hu := math.Pow(eq, 1/float64(opp))
	potNow := g.pot
	for _, o := range g.p {
		potNow += o.bet
	}
	need := min(g.curBet-p.bet, p.stack)
	r := rand.Float64()
	size := func(f float64) Cash {
		v := idiv(Cash(float64(potNow+need)*f), 5)*5 + g.curBet
		if g.stage == 0 {
			v = max(v, heBB*3+Cash(rand.Intn(3))*heBB)
		}
		return max(v, g.curBet+g.minRaise)
	}
	shove := p.bet + p.stack
	if need <= 0 {
		switch {
		case hu > 0.9 && r < 0.12:
			g.do(a, i, 2, shove)
		case hu > 0.62 || (hu > 0.5 && r < 0.5):
			g.do(a, i, 2, size(0.6+r*0.5))
		case r < 0.1:
			g.do(a, i, 2, size(0.7))
		default:
			g.do(a, i, 1, 0)
		}
		return
	}
	odds := float64(need) / float64(potNow+need)
	big := float64(need) > float64(p.stack)*0.4
	unraised := g.stage == 0 && g.curBet <= heBB
	switch {
	case hu > 0.9 && r < 0.3:
		g.do(a, i, 2, shove)
	case hu > 0.75 && r < 0.7:
		g.do(a, i, 2, size(0.8+r*0.6))
	case unraised && hu > 0.56 && r < 0.75:
		g.do(a, i, 2, size(0.5))
	case big && hu < 0.6:
		g.do(a, i, 0, 0)
	case eq > odds*1.05 || (g.stage == 0 && need <= heBB*3 && hu > 0.47):
		g.do(a, i, 1, 0)
	case r < 0.05:
		g.do(a, i, 2, size(0.9))
	default:
		g.do(a, i, 0, 0)
	}
}

func (g *Holdem) Frame(a *App) {
	if a.topBar("Texas Hold'em") {
		a.setScene(a.menu)
		return
	}
	if g.stage == -1 {
		g.p[0].stack = a.bal
	}
	keep := g.pendSay[:0]
	for _, ps := range g.pendSay {
		if a.now >= ps.t {
			g.speak(a, ps.i, ps.s)
		} else {
			keep = append(keep, ps)
		}
	}
	g.pendSay = keep
	// pot
	potNow := g.pot
	for _, p := range g.p {
		potNow += p.bet
	}
	if potNow > 0 || g.stage >= 0 {
		chipStack(640, 96, 20, potNow)
		otxt(fmtN(potNow), 640, 152, 52, cWhite, 0)
	}
	rowLayout(g.board, 640, 290, 118)
	drawAll(a, g.board)
	if g.stage == -1 && len(g.board) == 0 && g.msg == "" {
		otxt("Blinds "+fmtN(idiv(heBB, 2))+" / "+fmtN(heBB), 640, 300, 30, rgba(255, 255, 255, 120), 0)
	}
	// seats
	for i, p := range g.p {
		me := i == 0
		sc, gap, rt := 0.72, 34.0, 0.16
		if me {
			sc, gap, rt = 1.0, 58, 0.14
		}
		for k, c := range p.cs {
			s := float64(k)*2 - 1
			c.tx, c.ty, c.sc, c.rot = p.x+s*gap/2, p.y-70*sc-10+math.Abs(s)*0, sc, s*rt
			if me {
				c.ty = p.y - 58
			}
			c.draw(a)
		}
		py := p.y
		if me {
			py = p.y + 14
		}
		w := 150.0
		if me {
			w = 190
		}
		if g.stage >= 0 && g.stage < 4 && g.turn == i && !g.waiting {
			sprite(fmt.Sprint("turn|", w), p.x-w/2-9, py-9, w+18, 92, func() { rrectS(4, 4, w+10, 84, 8, 4, cGold) })
		}
		plaque(p.x, py, w, fmtN(p.stack), p.name, me)
		seatPile(p.x, py, w, p.stack)
		if g.dealer == i && (g.stage >= 0 || len(g.board) > 0) {
			dx := p.x + w/2 + 6
			sprite("dbtn", dx-18, py+38, 36, 36, func() {
				circle(18, 18, 17, rgb(205, 20, 20))
				circle(18, 18, 12, cWhite)
				txt("D", 18, 18, 18, cBlack, 0)
			})
		}
		// bet chips toward the middle
		bx, by := p.x+(640-p.x)*0.28, p.y+(330-p.y)*0.28-40
		if me {
			bx, by = 830, 520
		} else if i == 3 {
			by = p.y + 8
		}
		if p.bet > 0 {
			chipStack(bx, by, 15, p.bet)
			otxt(fmtN(p.bet), bx, by+28, 18, cWhite, 0)
		}
		if p.act != "" && g.stage >= 0 && g.stage < 4 {
			if me && (a.now-p.actT < 2.2 || p.folded || p.allin) {
				pill(p.act, p.x, py-172, 20, rgba(0, 0, 0, 170), cGold)
			} else if !me && (p.folded || p.allin) {
				lbl := "Folded"
				if p.allin && !p.folded {
					lbl = "ALL IN"
				}
				pill(lbl, p.x, p.y-26, 17, rgba(0, 0, 0, 190), cGold)
			}
		}
		if !me {
			dir, bx := 1, p.x+72
			if p.x > 640 {
				dir, bx = -1, p.x-72
			}
			if p.say != "" && a.now-p.sayT < 2.8 {
				bubble(p.say, bx, p.y-62, dir, 0)
			} else if g.stage >= 0 && g.stage < 4 && g.turn == i && !g.waiting {
				bubble("", bx, p.y-62, dir, 1+int(a.now*2.5)%3)
			}
		}
		if g.stage == 4 || (g.stage == -1 && p.won > 0) {
			if !p.folded && len(p.cs) == 2 && p.cs[0].up && len(g.board) == 5 {
				ay := p.y - 26
				if me {
					ay = py - 172
				}
				hn := handName(p.score)
				c := rgba(0, 0, 0, 170)
				if p.won > 0 {
					c = rgba(150, 110, 0, 230)
				}
				pill(hn, p.x, ay, 20, c, cWhite)
			}
		}
	}
	banner(g.msg, 106, 28, g.msgC)

	if g.stage == -1 {
		if a.button("Deal", 530, 640, 220, 60, !a.busy() && a.bal > 0) {
			g.start(a)
		}
		return
	}
	if g.stage > 3 || g.waiting {
		return
	}
	if g.turn != 0 {
		if !a.busy() {
			i := g.turn
			d := 1.3 + rand.Float64()*1.4
			if need := g.curBet - g.p[i].bet; need > 0 && need*3 > g.pot {
				d += 0.5 + rand.Float64()*1.2
			}
			if g.p[0].folded {
				d = 0.7 + rand.Float64()*0.6
			}
			a.after(d, func() {
				if g.stage >= 0 && g.stage <= 3 && g.turn == i && !g.waiting {
					g.bot(a, i)
				}
			})
		}
		return
	}
	if a.busy() {
		return
	}
	p := g.p[0]
	need := min(g.curBet-p.bet, p.stack)
	maxTo := p.bet + p.stack
	minTo := g.minTo()
	g.raiseTo = max(minTo, min(g.raiseTo, maxTo))
	if a.button("Fold", 90, 640, 180, 60, true) {
		g.do(a, 0, 0, 0)
		return
	}
	cl := "Check"
	if need > 0 {
		cl = "Call " + fmtN(need)
	}
	if a.button(cl, 285, 640, 200, 60, true) {
		g.do(a, 0, 1, 0)
		return
	}
	canRaise := maxTo > g.curBet
	if !canRaise {
		return
	}
	rl := "Raise to "
	if g.curBet == 0 {
		rl = "Bet "
	}
	if g.raiseTo == maxTo {
		rl = "All in "
	}
	potNow += need
	if a.button("-", 930, 592, 46, 40, g.raiseTo > minTo) {
		g.raiseTo = max(minTo, g.raiseTo-heBB)
	}
	if a.button("+", 982, 592, 46, 40, g.raiseTo < maxTo) {
		g.raiseTo = min(maxTo, g.raiseTo+heBB)
	}
	if a.button("1/2 Pot", 1034, 592, 80, 40, true) {
		g.raiseTo = max(minTo, min(maxTo, g.curBet+idiv(potNow, 2)))
	}
	if a.button("Pot", 1120, 592, 60, 40, true) {
		g.raiseTo = max(minTo, min(maxTo, g.curBet+potNow))
	}
	if a.button("Max", 1186, 592, 64, 40, true) {
		g.raiseTo = maxTo
	}
	if a.button(rl+fmtN(g.raiseTo), 930, 640, 320, 60, true) {
		g.do(a, 0, 2, g.raiseTo)
	}
}

// ---- augment abilities ----

func (g *Holdem) augTurn(a *App) bool {
	return g.stage >= 0 && g.stage < 4 && g.turn == 0 && !g.waiting && !a.busy() && !g.p[0].folded
}

func (g *Holdem) augPulse(a *App) (n Cash) {
	for i, p := range g.p {
		if amt := min(heBB, p.stack); i > 0 && !p.folded && amt > 0 {
			p.stack -= amt
			g.pot += amt
			n += amt
			a.fly(pileCols(amt)[0].d, p.x, p.y+30, 640, 96, 16, 18, float64(i)*0.08, func() { sfx("chip") }).by(p.name, false)
		}
	}
	return
}

func (g *Holdem) augFold(a *App, me bool) string {
	if me {
		g.do(a, 0, 0, 0)
		return "You"
	}
	var live []int
	for i, p := range g.p {
		if i > 0 && !p.folded {
			live = append(live, i)
		}
	}
	if len(live) == 0 {
		return ""
	}
	i := live[rand.Intn(len(live))]
	p := g.p[i]
	p.folded, p.act = true, "Fold"
	for _, c := range p.cs {
		c.dim = true
	}
	g.speak(a, i, pick("What?!", "That coin is rigged.", "Fine. I fold."))
	return p.name
}
