package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// Crazy 8s: match the top card's suit or rank, 8s are wild. First to empty their hand takes the pot.

type c8Seat struct {
	name  string
	stack int64
	cs    []*vcard
	x, y  float64
	me    bool
	say   string
	sayT  float64
	won   int64
}

type Crazy8 struct {
	bet      BetSel
	stock    []Card
	pile     []*vcard
	suit     int
	s        [3]*c8Seat
	phase    int // 0 idle, 1 playing
	turn     int
	first    int
	drew     bool
	passes   int
	choosing *vcard
	waiting  bool
	pot      int64
	potV     int64
	ante     int64
	msg      string
	msgC     col
	voided   int64
	rebuys   int64
}

const (
	c8StockX, c8PileX, c8Y = 565.0, 715.0, 300.0
)

var suitNames = []string{"Clubs", "Diamonds", "Hearts", "Spades"}

func newCrazy8(a *App) Scene {
	g := &Crazy8{turn: -1, first: rand.Intn(3)}
	g.s[0] = &c8Seat{name: "You", x: 640, y: 556, me: true}
	g.s[1] = &c8Seat{name: "Mabel", stack: botStack("Mabel"), x: 200, y: 300}
	g.s[2] = &c8Seat{name: "Duke", stack: botStack("Duke"), x: 1080, y: 300}
	g.bet.at(150, 500, 18, "ANTE")
	return g
}

func (g *Crazy8) Idle() bool { return g.phase == 0 }

func (g *Crazy8) speak(a *App, i int, s string) {
	if !g.s[i].me {
		g.s[i].say, g.s[i].sayT = s, a.now
	}
}

func (g *Crazy8) top() Card { return g.pile[len(g.pile)-1].c }

func (g *Crazy8) playable(c Card) bool {
	return rankOf(c) == 6 || suitOf(c) == g.suit || rankOf(c) == rankOf(g.top())
}

func (g *Crazy8) put(a *App, i int, amt int64, delay float64) {
	s := g.s[i]
	fx, fy := s.x, s.y+30
	if s.me {
		a.bal -= amt
		fx, fy = 150, 500
	} else {
		if s.stack < amt {
			top := botStack(s.name) * (1 + (amt-s.stack)/botStack(s.name))
			s.stack += top
			g.rebuys += top
			g.speak(a, i, pick("Reloading.", "Buying back in.", "More chips."))
		}
		s.stack -= amt
	}
	g.pot += amt
	a.fly(pileCols(amt)[0].d, fx, fy, 640, 112, 18, 16, delay, func() { g.potV += amt; sfx("chip") }).noFx = !s.me
}

// take moves the top stock card into seat i's hand, recycling the discard pile if needed.
func (g *Crazy8) take(i int) bool {
	if len(g.stock) == 0 && len(g.pile) > 1 {
		for _, c := range g.pile[:len(g.pile)-1] {
			g.stock = append(g.stock, c.c)
		}
		g.pile = g.pile[len(g.pile)-1:]
		rand.Shuffle(len(g.stock), func(x, y int) { g.stock[x], g.stock[y] = g.stock[y], g.stock[x] })
	}
	if len(g.stock) == 0 {
		return false
	}
	s := g.s[i]
	if n := len(g.stock); s.me && n >= 2 && len(g.pile) > 0 && rand.Float64() < luckChance &&
		!g.playable(g.stock[n-1]) && g.playable(g.stock[n-2]) {
		g.stock[n-1], g.stock[n-2] = g.stock[n-2], g.stock[n-1]
	}
	c := newV(g.stock[len(g.stock)-1], 0, 0, s.me)
	g.stock = g.stock[:len(g.stock)-1]
	c.x, c.y, c.sc = c8StockX, c8Y, 0.82
	if !s.me {
		botCard(c, s.name)
	}
	s.cs = append(s.cs, c)
	if s.me {
		sort.SliceStable(s.cs, func(x, y int) bool {
			cx, cy := s.cs[x].c, s.cs[y].c
			if suitOf(cx) != suitOf(cy) {
				return suitOf(cx) < suitOf(cy)
			}
			return rankOf(cx) < rankOf(cy)
		})
	}
	return true
}

func (g *Crazy8) deal(a *App) {
	g.ante = g.bet.amt
	g.pile, g.msg, g.phase, g.turn, g.pot, g.potV, g.passes, g.choosing, g.drew = nil, "", 1, -1, 0, 0, 0, nil, false
	g.stock = newDeck(1).c
	g.first = (g.first + 1) % 3
	g.waiting = true
	for i, s := range g.s {
		s.cs, s.say, s.won = nil, "", 0
		g.put(a, i, g.ante, float64(i)*0.12)
	}
	a.after(0.4, func() {})
	for r := 0; r < 5; r++ {
		for k := 0; k < 3; k++ {
			i := (g.first + k) % 3
			a.after(0.1, func() { g.take(i) })
		}
	}
	a.after(0.4, func() {
		k := len(g.stock) - 1
		for rankOf(g.stock[k]) == 6 {
			k--
		}
		c := g.stock[k]
		g.stock = append(g.stock[:k], g.stock[k+1:]...)
		v := house(newV(c, c8PileX, c8Y, true))
		v.x, v.y, v.sc = c8StockX, c8Y, 0.82
		g.pile = []*vcard{v}
		g.suit = suitOf(c)
	})
	a.after(0.6, func() {
		g.waiting = false
		g.turn = g.first
		g.begin(a)
	})
}

func (g *Crazy8) begin(a *App) {
	g.drew = false
	if !g.s[g.turn].me {
		g.bot(a, g.turn)
	}
}

func (g *Crazy8) next(a *App, d float64) {
	g.waiting = true
	a.after(d, func() {
		g.waiting = false
		if g.passes >= 3 {
			g.blocked(a)
			return
		}
		g.turn = (g.turn + 1) % 3
		g.begin(a)
	})
}

func (g *Crazy8) play(a *App, i int, c *vcard, suit int) {
	s := g.s[i]
	for k, x := range s.cs {
		if x == c {
			s.cs = append(s.cs[:k], s.cs[k+1:]...)
			break
		}
	}
	c.up, c.dim, c.lift, c.sc = true, false, 0, 0.82
	c.tx, c.ty, c.rot = c8PileX+rnd(5), c8Y+rnd(5), rnd(0.16)
	g.pile = append(g.pile, c)
	sfx("card")
	g.suit = suitOf(c.c)
	if rankOf(c.c) == 6 {
		g.suit = suit
		g.speak(a, i, pick("Crazy eight! ", "Eight. ", "Wild! ")+suitNames[suit]+".")
	} else if len(s.cs) == 1 {
		g.speak(a, i, pick("Last card!", "One left!", "Uno. Wait, wrong game."))
	}
	g.passes = 0
	if len(s.cs) == 0 {
		g.finish(a, []int{i}, false)
		return
	}
	g.next(a, 0.55)
}

func (g *Crazy8) pass(a *App, i int) {
	g.passes++
	g.next(a, 0.35)
}

func (g *Crazy8) bestSuit(i int) int {
	var n [4]int
	for _, c := range g.s[i].cs {
		if rankOf(c.c) != 6 {
			n[suitOf(c.c)]++
		}
	}
	b := 0
	for s := 1; s < 4; s++ {
		if n[s] > n[b] {
			b = s
		}
	}
	return b
}

func (g *Crazy8) pickCard(i int) *vcard {
	var best, eight *vcard
	var n [4]int
	for _, c := range g.s[i].cs {
		n[suitOf(c.c)]++
	}
	for _, c := range g.s[i].cs {
		switch {
		case !g.playable(c.c):
		case rankOf(c.c) == 6:
			eight = c
		case best == nil || n[suitOf(c.c)] > n[suitOf(best.c)]:
			best = c
		}
	}
	if best != nil {
		return best
	}
	return eight
}

func (g *Crazy8) bot(a *App, i int) {
	g.waiting = true
	a.after(0.9+rand.Float64()*1.1, func() {
		g.waiting = false
		if c := g.pickCard(i); c != nil {
			g.play(a, i, c, g.bestSuit(i))
			return
		}
		if !g.take(i) {
			g.speak(a, i, pick("Pass.", "Nothing. Pass."))
			g.pass(a, i)
			return
		}
		g.passes = 0
		if rand.Float64() < 0.5 {
			g.speak(a, i, pick("Draw.", "Gotta draw.", "Nothing..."))
		}
		g.waiting = true
		a.after(0.7, func() {
			g.waiting = false
			if c := g.pickCard(i); c != nil {
				g.play(a, i, c, g.bestSuit(i))
			} else {
				g.passes = 0
				g.next(a, 0.3)
			}
		})
	})
}

// blocked ends a stuck hand: fewest cards wins, ties split, odd chips are voided.
func (g *Crazy8) blocked(a *App) {
	low := 1 << 30
	for _, s := range g.s {
		low = min(low, len(s.cs))
	}
	var ws []int
	for i, s := range g.s {
		if len(s.cs) == low {
			ws = append(ws, i)
		}
	}
	g.finish(a, ws, true)
}

func (g *Crazy8) finish(a *App, ws []int, stuck bool) {
	sh := g.pot / int64(len(ws))
	g.voided += g.pot - sh*int64(len(ws))
	for _, i := range ws {
		g.s[i].won = sh
		a.potTo(640, 112, g.s[i].x, g.s[i].y+30, sh, g.s[i].me)
		if g.s[i].me {
			a.bal += sh
		} else {
			g.s[i].stack += sh
		}
	}
	for _, s := range g.s {
		for _, c := range s.cs {
			c.up = true
		}
	}
	me := g.s[0]
	pre := ""
	if stuck {
		pre = "Nobody can move - fewest cards wins. "
	}
	switch {
	case me.won > 0 && len(ws) == 1:
		g.msg, g.msgC = pre+"You win the pot! +"+fmtN(me.won-g.ante), cGold
	case me.won > 0:
		g.msg, g.msgC = pre+"Tie - you get "+fmtN(me.won), cWhite
	case len(ws) == 1:
		g.msg, g.msgC = pre+g.s[ws[0]].name+" wins the pot", rgb(255, 170, 170)
	default:
		g.msg, g.msgC = pre+"Mabel and Duke split the pot", rgb(255, 170, 170)
	}
	a.outcomeS(me.won - g.ante)
	for i := 1; i < 3; i++ {
		if g.s[i].won > 0 {
			g.speak(a, i, pick("I'm out!", "That's game.", "Read 'em and weep.", "Empty hand, full pockets."))
		} else if rand.Float64() < 0.6 {
			g.speak(a, i, pick("So close.", "Ugh.", "I had a plan.", "Next time."))
		}
	}
	g.pot, g.potV, g.phase, g.turn, g.waiting, g.choosing = 0, 0, 0, -1, false, nil
}

func (g *Crazy8) Frame(a *App) {
	if a.topBar("Crazy 8s") {
		a.setScene(a.menu)
		return
	}
	if g.potV > 0 {
		chipPile(640, 112, 16, g.potV)
		otxt("Pot "+fmtN(g.potV), 640, 158, 28, cWhite, 0)
	}
	myTurn := g.phase == 1 && g.turn == 0 && !g.waiting && !a.busy()

	// stock and discard
	if g.phase == 1 || len(g.pile) > 0 {
		if len(g.stock) > 0 {
			for k := min(2, len(g.stock)/8); k >= 0; k-- {
				drawCardS(0, 52, c8StockX-float64(k)*3, c8Y-float64(k)*3, 0.82, 0, 1, 1)
			}
		} else {
			sprite("c8empty", c8StockX-50, c8Y-68, 100, 136, func() { rrectS(4, 4, 92, 128, 10, 3, rgba(255, 255, 255, 70)) })
		}
		txt(fmt.Sprint(len(g.stock), " left"), c8StockX, c8Y+82, 15, rgba(255, 255, 255, 160), 0)
		for k := max(0, len(g.pile)-4); k < len(g.pile); k++ {
			g.pile[k].draw(a)
		}
		if len(g.pile) > 0 {
			sprite(fmt.Sprint("c8suit|", g.suit), 800, c8Y-36, 72, 72, func() {
				circle(36, 36, 34, cWhite)
				ring(36, 36, 33, 3, cGold)
				drawSuit(g.suit, 36, 37, 40)
			})
			txt("suit", 836, c8Y+50, 15, rgba(255, 255, 255, 160), 0)
		}
	} else {
		otxt("Match the suit or the rank. 8s are wild.", 640, 300, 30, rgba(255, 255, 255, 120), 0)
	}

	// bots
	for i := 1; i < 3; i++ {
		s := g.s[i]
		n := len(s.cs)
		gap := math.Min(20, 190/math.Max(1, float64(n-1)))
		cy := s.y - 56
		for k, c := range s.cs {
			c.tx, c.ty, c.sc = s.x+(float64(k)-float64(n-1)/2)*gap, cy, 0.55
			c.draw(a)
		}
		if g.phase == 1 && g.turn == i && !g.waiting {
			sprite(fmt.Sprint("turn|", 150.0), s.x-84, s.y-9, 168, 92, func() { rrectS(4, 4, 160, 84, 8, 4, cGold) })
		}
		plaque(s.x, s.y, 150, fmtN(s.stack), s.name, false)
		seatPile(s.x, s.y, 150, s.stack)
		if n > 0 {
			pill(fmt.Sprint(n, " cards"), s.x, s.y+92, 16, rgba(0, 0, 0, 170), cWhite)
		} else if s.won > 0 {
			pill("Winner", s.x, cy, 18, rgba(150, 110, 0, 240), cWhite)
		}
		dir, bx := 1, s.x+float64(n-1)*gap/2+40
		if s.x > 640 {
			dir, bx = -1, s.x-float64(n-1)*gap/2-40
		}
		if s.say != "" && a.now-s.sayT < 2.6 {
			bubble(s.say, bx, cy-30, dir, 0)
		} else if g.phase == 1 && g.turn == i {
			bubble("", bx, cy-30, dir, 1+int(a.now*2.5)%3)
		}
	}

	// your hand
	me := g.s[0]
	n := len(me.cs)
	gap := math.Min(64, 700/math.Max(1, float64(n-1)))
	hy := me.y - 78
	hover := -1
	canPlay := false
	for k, c := range me.cs {
		c.tx, c.ty, c.sc = me.x+(float64(k)-float64(n-1)/2)*gap, hy, 0.82
		ok := myTurn && g.choosing == nil && g.playable(c.c)
		canPlay = canPlay || ok
		if ok && a.hot(c.tx-45, hy-80, 90, 150) {
			hover = k
		}
	}
	for k, c := range me.cs {
		c.dim = myTurn && g.choosing == nil && !g.playable(c.c)
		c.lift = 0
		if k == hover {
			c.lift = 18
		}
		c.draw(a)
	}
	if myTurn {
		sprite(fmt.Sprint("turn|", 190.0), me.x-104, me.y-9, 208, 92, func() { rrectS(4, 4, 200, 84, 8, 4, cGold) })
	}
	plaque(me.x, me.y, 190, fmtN(a.bal), me.name, true)
	seatPile(me.x, me.y, 190, a.bal)
	if me.won > 0 && g.phase == 0 {
		pill("Winner", me.x, hy, 18, rgba(150, 110, 0, 240), cWhite)
	}
	banner(g.msg, 420, 26, g.msgC)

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
	if g.choosing != nil {
		pill("Pick a suit for your 8", 640, 404, 20, rgba(0, 0, 0, 200), cGold)
		for s := 0; s < 4; s++ {
			x := 480 + float64(s)*84
			hov := a.hot(x, 425, 72, 72)
			sprite(fmt.Sprint("c8pick|", s, hov), x-3, 422, 78, 78, func() {
				rrect(3, 3, 72, 72, 12, cWhite)
				if hov {
					rrectS(3, 3, 72, 72, 12, 4, cGold)
				}
				drawSuit(s, 39, 40, 44)
			})
			if hov && a.click {
				c := g.choosing
				g.choosing = nil
				g.play(a, 0, c, s)
				return
			}
		}
		return
	}
	if hover >= 0 && a.click {
		c := me.cs[hover]
		if rankOf(c.c) == 6 && len(me.cs) > 1 {
			g.choosing = c
			sfx("click")
		} else {
			g.play(a, 0, c, suitOf(c.c))
		}
		return
	}
	if !canPlay && !g.drew {
		pill("No card fits - draw one", 1010, 612, 17, rgb(150, 30, 30), cWhite)
	}
	if a.button("Pass", 700, 636, 180, 64, g.drew) {
		g.passes = 0
		g.next(a, 0.2)
		return
	}
	if a.button("Draw", 900, 636, 220, 64, !g.drew) {
		if g.take(0) {
			g.drew = true
			g.passes = 0
		} else {
			a.say("No cards left to draw - you pass")
			g.pass(a, 0)
		}
	}
}
