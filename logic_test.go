package main

import (
	"math/rand"
	"testing"
)

func c(s string) Card {
	r := map[byte]int{'2': 0, '3': 1, '4': 2, '5': 3, '6': 4, '7': 5, '8': 6, '9': 7, 'T': 8, 'J': 9, 'Q': 10, 'K': 11, 'A': 12}[s[0]]
	su := map[byte]int{'c': 0, 'd': 1, 'h': 2, 's': 3}[s[1]]
	return su*13 + r
}
func h(ss ...string) []Card {
	var o []Card
	for _, s := range ss {
		o = append(o, c(s))
	}
	return o
}

func TestEval(t *testing.T) {
	order := [][]Card{
		h("2c", "3d", "4h", "5s", "7c"), h("Ac", "Kd", "4h", "5s", "7c"), h("2c", "2d", "4h", "5s", "7c"),
		h("Ac", "Ad", "4h", "5s", "7c"), h("2c", "2d", "3h", "3s", "7c"), h("2c", "2d", "2h", "5s", "7c"),
		h("Ac", "2d", "3h", "4s", "5c"), h("2c", "3d", "4h", "5s", "6c"), h("Tc", "Jd", "Qh", "Ks", "Ac"),
		h("2c", "3c", "4c", "5c", "7c"), h("2c", "2d", "2h", "5s", "5c"), h("2c", "2d", "2h", "2s", "7c"),
		h("Ac", "2c", "3c", "4c", "5c"), h("Tc", "Jc", "Qc", "Kc", "Ac"),
	}
	for i := 1; i < len(order); i++ {
		if eval5(order[i]) <= eval5(order[i-1]) {
			t.Fatalf("order %v", i)
		}
	}
	if handName(eval5(order[13])) != "Royal Flush" || handName(bestHand(h("2c", "2d", "2h", "5s", "5c", "9d", "Kd"))) != "Full House" {
		t.Fatal("names")
	}
	if !(eval3(h("Ac", "2c", "3c")) > eval3(h("9c", "9d", "9h")) && eval3(h("9c", "9d", "9h")) > eval3(h("Qc", "Kd", "Ah")) && eval3(h("2c", "3d", "4h")) > eval3(h("2c", "9c", "Kc")) && eval3(h("2c", "9c", "Kc")) > eval3(h("Ac", "Ad", "2h")) && eval3(h("2c", "2d", "Ah")) > eval3(h("Ac", "Kd", "Jh")) && eval3(h("2c", "3d", "4h")) > eval3(h("Ac", "2d", "3h"))) {
		t.Fatal("eval3")
	}
}

func TestHoldem(t *testing.T) {
	a := &App{bal: 500, hook: func(*App) {}, seen: map[string]bool{}, owned: map[int]bool{0: true}, ownedFx: map[int]bool{0: true}}
	g := newHoldem(a).(*Holdem)
	hands := 0
	var before Cash
	for it := 0; it < 3000000 && hands < 1000; it++ {
		a.now += 0.05
		a.runQueue()
		if a.busy() {
			continue
		}
		if g.stage == -1 {
			var tot Cash
			for i, p := range g.p {
				if i == 0 {
					tot += a.bal
				} else {
					tot += p.stack
				}
			}
			if hands > 0 && tot != before {
				t.Fatalf("hand %v chips %v != %v (%s)", hands, tot, before, g.msg)
			}
			if a.bal <= 0 {
				a.bal = 500
			}
			g.p[0].stack = a.bal
			// bots may rebuy, or cash out and be replaced, as the hand starts
			for i, p := range g.p {
				if i > 0 {
					a.botRefill(&p.name, &p.stack, p.x, p.y, heBB*2, 0)
				}
			}
			before = 0
			for _, p := range g.p {
				before += p.stack
			}
			g.start(a)
			a.flies = nil
			hands++
			continue
		}
		if g.stage > 3 || g.waiting {
			continue
		}
		if g.turn == 0 {
			p := g.p[0]
			switch r := rand.Intn(10); {
			case r == 0:
				g.do(a, 0, 0, 0)
			case r < 6:
				g.do(a, 0, 1, 0)
			case r < 9:
				g.do(a, 0, 2, g.minTo()+Cash(rand.Intn(5))*10)
			default:
				g.do(a, 0, 2, p.bet+p.stack)
			}
		} else {
			g.bot(a, g.turn)
		}
	}
	if hands < 1000 {
		t.Fatalf("stalled at hand %v stage %v turn %v", hands, g.stage, g.turn)
	}
}

func TestRTP(t *testing.T) {
	// slots
	g := newSlots(nil).(*Slots)
	a := &App{bal: 0, hook: func(*App) {}}
	var wag, ret Cash
	for i := 0; i < 300000; i++ {
		g.wag = 1
		for r := 0; r < 3; r++ {
			g.to[r] = float64(rand.Intn(len(g.strip[r])))
		}
		b := a.bal
		g.resolve(a)
		ret += a.bal - b
		wag++
	}
	rtp := float64(ret) / float64(wag)
	if rtp < 0.9 || rtp > 1.0 {
		t.Fatalf("slots rtp %f", rtp)
	}
	t.Logf("slots rtp %.3f", rtp)
}

func TestWatattac(t *testing.T) {
	cs := func(ss ...string) []Card { return h(ss...) }
	cases := []struct {
		hand []Card
		mid  string
		want int // distance from 20
	}{
		{cs("Kc", "5d"), "5h", 0},
		{cs("9c", "9d", "Ac"), "3h", 0},
		{cs("2c", "3d"), "4h", 11},
		{cs("Kc", "Qd"), "Th", 10},
		{cs("7c", "4d", "Qh"), "2h", 3},
		{cs("Kc", "Qd", "Ac"), "9h", 0},
		{cs("Ac", "Ad"), "8h", 0},
		{cs("5c", "5d", "5h", "5s"), "Th", 0},
	}
	for i, c := range cases {
		if got := iabs(wtTotal(c.hand, h(c.mid)[0]) - 20); got != c.want {
			t.Fatalf("case %v: got %v want %v", i, got, c.want)
		}
	}
	a := &App{bal: 500, hook: func(*App) {}, seen: map[string]bool{}, owned: map[int]bool{0: true}, ownedFx: map[int]bool{0: true}}
	g := newWatattac(a).(*Watattac)
	folds, raises, splits := 0, 0, 0
	for hand := 0; hand < 3000; hand++ {
		g.bet.amt = []Cash{1, 5, 10, 25, 500, 2000}[rand.Intn(6)]
		if a.bal < g.bet.amt {
			a.bal = g.bet.amt * Cash(1+rand.Intn(12))
		}
		g.voided, g.rebuys = 0, 0
		before := a.bal + g.s[1].stack + g.s[2].stack
		g.deal(a)
		dealRebuys := g.rebuys
		for it := 0; g.phase != 0; it++ {
			if g.rebuys != dealRebuys {
				t.Fatalf("hand %v: a bot rebought mid-hand", hand)
			}
			for j := 1; j < 3; j++ {
				if !g.s[j].folded && g.owe(j) > g.s[j].stack {
					t.Fatalf("hand %v: %s owes %v with %v", hand, g.s[j].name, g.owe(j), g.s[j].stack)
				}
			}
			if it > 20000 {
				t.Fatalf("hand %v stalled phase %v turn %v", hand, g.phase, g.turn)
			}
			a.now += 0.05
			a.runQueue()
			a.flies = nil
			if a.bal < 0 || g.s[1].stack < 0 || g.s[2].stack < 0 {
				t.Fatalf("negative chips hand %v", hand)
			}
			if g.phase == 1 && g.turn == 0 && !g.waiting && !a.busy() {
				me := g.s[0]
				for _, c := range me.cs {
					if rand.Intn(4) == 0 {
						me.neg[c] = !me.neg[c]
					}
					if rankOf(c.c) == 12 && rand.Intn(3) == 0 {
						me.big[c] = !me.big[c]
					}
				}
				if g.owe(0) > a.bal {
					t.Fatalf("hand %v: owe %v > bal %v", hand, g.owe(0), a.bal)
				}
				switch r := rand.Intn(10); {
				case r == 0:
					g.fold(a, 0)
					folds++
				case me.stayed:
					g.stay(a, 0)
				case r < 3 && g.maxRaise(a, 0) >= g.ante:
					g.raise(a, 0, g.ante)
					raises++
				case r < 6 && g.canPull(a, 0):
					g.pull(a, 0)
				default:
					g.stay(a, 0)
				}
			}
		}
		n := 0
		for i, s := range g.s {
			if len(s.cs) > 5 {
				t.Fatalf("seat %v has %v cards", i, len(s.cs))
			}
			if s.won > 0 {
				n++
			}
		}
		if n > 1 {
			splits++
		}
		after := a.bal + g.s[1].stack + g.s[2].stack
		if after != before+g.rebuys-g.voided {
			t.Fatalf("hand %v: chips %v -> %v (rebuys %v voided %v)", hand, before, after, g.rebuys, g.voided)
		}
	}
	t.Logf("folds %v raises %v splits %v", folds, raises, splits)
}

func TestCrazy8(t *testing.T) {
	a := &App{bal: 500, hook: func(*App) {}, seen: map[string]bool{}, owned: map[int]bool{0: true}, ownedFx: map[int]bool{0: true}}
	g := newCrazy8(a).(*Crazy8)
	wins, stuck := 0, 0
	for hand := 0; hand < 1500; hand++ {
		g.bet.amt = []Cash{1, 5, 10, 25}[rand.Intn(4)]
		if a.bal < g.bet.amt {
			a.bal = 500
		}
		g.voided, g.rebuys = 0, 0
		before := a.bal + g.s[1].stack + g.s[2].stack
		g.deal(a)
		for it := 0; g.phase != 0; it++ {
			if it > 200000 {
				t.Fatalf("hand %v stalled turn %v stock %v pile %v", hand, g.turn, len(g.stock), len(g.pile))
			}
			a.now += 0.05
			a.runQueue()
			a.flies = nil
			if g.phase == 1 && g.pile != nil {
				tot := len(g.stock) + len(g.pile)
				for _, s := range g.s {
					tot += len(s.cs)
				}
				if tot != 52 {
					t.Fatalf("hand %v: %v cards in play", hand, tot)
				}
			}
			if g.phase == 1 && g.turn == 0 && !g.waiting && !a.busy() {
				if c := g.pickCard(0); c != nil && rand.Intn(8) != 0 {
					g.play(a, 0, c, rand.Intn(4))
				} else if !g.drew {
					if g.take(0) {
						g.drew = true
						g.passes = 0
					} else {
						g.pass(a, 0)
					}
				} else {
					g.passes = 0
					g.next(a, 0.2)
				}
			}
		}
		if g.s[0].won > 0 {
			wins++
		}
		if len(g.s[0].cs) > 0 && len(g.s[1].cs) > 0 && len(g.s[2].cs) > 0 {
			stuck++
		}
		after := a.bal + g.s[1].stack + g.s[2].stack
		if after != before+g.rebuys-g.voided {
			t.Fatalf("hand %v: chips %v -> %v (rebuys %v voided %v)", hand, before, after, g.rebuys, g.voided)
		}
	}
	t.Logf("you won %v of 1500, blocked hands %v", wins, stuck)
}

func newTestApp() *App {
	return &App{bal: 500, hook: func(*App) {}, seen: map[string]bool{}, owned: map[int]bool{0: true}, ownedFx: map[int]bool{0: true}}
}

func seatChips(a *App, ss []*pSeat) Cash {
	t := a.bal
	for _, s := range ss[1:] {
		t += s.stack
	}
	return t
}

func TestTCPTable(t *testing.T) {
	a := newTestApp()
	g := newTCP(a).(*TCP)
	wins := 0
	for hand := 0; hand < 3000; hand++ {
		g.nb = 1 + rand.Intn(6)
		g.seats = fitSeats(g.seats, g.nb, 0, 0)
		g.bet.amt = []Cash{1, 5, 25, 500}[rand.Intn(4)]
		g.pp = rand.Intn(2) == 0
		if a.bal < g.bet.amt*3 {
			a.bal = g.bet.amt * 10
		}
		g.voided, g.rebuys = 0, 0
		before := seatChips(a, g.seats)
		g.tDeal(a)
		for it := 0; g.phase != 0; it++ {
			if it > 20000 {
				t.Fatalf("hand %v stalled turn %v", hand, g.turn)
			}
			a.now += 0.05
			a.runQueue()
			a.flies = nil
			for _, s := range g.seats[1:] {
				if s.stack < 0 {
					t.Fatalf("hand %v: %s negative", hand, s.name)
				}
			}
			if g.phase == 1 && g.turn == 0 && !g.twait && !a.busy() {
				g.tAct(a, 0, rand.Intn(3) != 0)
			}
		}
		if g.seats[0].won > 0 {
			wins++
		}
		ppNet := g.ppNet // side bet against the house, outside the table's chips
		after := seatChips(a, g.seats)
		if after != before+g.rebuys-g.voided+ppNet {
			t.Fatalf("hand %v (%v bots): chips %v -> %v (rebuys %v voided %v pp %v)", hand, g.nb, before, after, g.rebuys, g.voided, ppNet)
		}
	}
	t.Logf("you won %v of 3000", wins)
}

func TestDraw5(t *testing.T) {
	a := newTestApp()
	g := newDraw5(a).(*Draw5)
	wins, shows := 0, 0
	for hand := 0; hand < 3000; hand++ {
		g.nb = 1 + rand.Intn(5)
		g.seats = fitSeats(g.seats, g.nb, 0, 0)
		g.bet.amt = []Cash{1, 5, 25, 500}[rand.Intn(4)]
		if a.bal < g.bet.amt*8 {
			a.bal = g.bet.amt * Cash(8+rand.Intn(20))
		}
		g.voided, g.rebuys = 0, 0
		before := seatChips(a, g.seats)
		g.deal(a)
		for it := 0; g.phase != 0; it++ {
			if it > 40000 {
				t.Fatalf("hand %v stalled stage %v turn %v", hand, g.stage, g.turn)
			}
			a.now += 0.05
			a.runQueue()
			a.flies = nil
			if a.bal < 0 {
				t.Fatalf("hand %v: you went negative", hand)
			}
			for _, s := range g.seats[1:] {
				if s.stack < 0 {
					t.Fatalf("hand %v: %s negative", hand, s.name)
				}
			}
			if g.phase == 1 && g.turn == 0 && !g.wait && !a.busy() {
				me := g.seats[0]
				if len(me.cs) != 5 {
					t.Fatalf("hand %v: you hold %v cards", hand, len(me.cs))
				}
				if g.stage == 1 {
					for _, c := range me.cs[:rand.Intn(4)] {
						g.swap[c] = true
					}
					g.swapMine(a)
				} else {
					g.act(a, 0, []int{0, 1, 1, 1, 2, 2}[rand.Intn(6)])
				}
			}
		}
		live := 0
		for _, s := range g.seats {
			if len(s.cs) != 5 {
				t.Fatalf("hand %v: %s holds %v cards", hand, s.name, len(s.cs))
			}
			if !s.folded {
				live++
			}
		}
		if live > 1 {
			shows++
		}
		if g.seats[0].won > 0 {
			wins++
		}
		if after := seatChips(a, g.seats); after != before+g.rebuys-g.voided {
			t.Fatalf("hand %v (%v bots): chips %v -> %v (rebuys %v voided %v)", hand, g.nb, before, after, g.rebuys, g.voided)
		}
	}
	t.Logf("you won %v of 3000, showdowns %v", wins, shows)
}

func TestBJPlusComp(t *testing.T) {
	a := newTestApp()
	g := newBJPlus(a).(*BJPlus)
	g.mode = 2
	wins, refunds := 0, 0
	for hand := 0; hand < 3000; hand++ {
		g.bet.amt = []Cash{1, 5, 25, 500}[rand.Intn(4)]
		if a.bal < g.bet.amt*2 {
			a.bal = g.bet.amt * 10
		}
		g.voided, g.rebuys = 0, 0
		tot := func() Cash { return a.bal + g.s[0].stack + g.s[1].stack + g.s[3].stack }
		before := tot()
		g.cDeal(a)
		for it := 0; g.phase != 0; it++ {
			if it > 20000 {
				t.Fatalf("hand %v stalled turn %v oi %v", hand, g.turn, g.oi)
			}
			a.now += 0.05
			a.runQueue()
			a.flies = nil
			if g.turn == bpMe && !a.busy() {
				s := g.s[bpMe]
				switch r := rand.Intn(5); {
				case r == 0 && len(s.cs) == 2 && a.bal >= s.bet:
					a.bal -= s.bet
					g.pot += s.bet
					s.bet *= 2
					s.cs = append(s.cs, g.card(true))
					a.after(0.7, func() { g.next(a) })
				case bjTotal(s.cs) < 15+rand.Intn(4):
					s.cs = append(s.cs, g.card(true))
					if bjTotal(s.cs) >= 21 {
						a.after(0.6, func() { g.next(a) })
					}
				default:
					g.next(a)
				}
			}
		}
		for i, s := range g.s {
			if !s.me && s.stack < 0 {
				t.Fatalf("hand %v: seat %v negative", hand, i)
			}
		}
		if g.s[bpMe].result > 0 {
			wins++
		}
		if g.msg == "Everyone busted - bets returned" {
			refunds++
		}
		if after := tot(); after != before+g.rebuys-g.voided {
			t.Fatalf("hand %v: chips %v -> %v (rebuys %v voided %v)", hand, before, after, g.rebuys, g.voided)
		}
	}
	t.Logf("you won %v of 3000, all-bust refunds %v", wins, refunds)
}

func TestScratch(t *testing.T) {
	var wag, ret float64
	wins := 0
	for i := 0; i < 2000000; i++ {
		cells, win := scratchRoll()
		count := map[Cash]int{}
		for _, c := range cells {
			if c == 0 {
				t.Fatal("empty panel")
			}
			count[c]++
		}
		three := Cash(0)
		for m, n := range count {
			if n > 3 {
				t.Fatalf("%v appears %v times", m, n)
			}
			if n == 3 {
				if three != 0 {
					t.Fatal("two prizes on one ticket")
				}
				three = m
			}
		}
		if three != win {
			t.Fatalf("ticket shows %v but pays %v", three, win)
		}
		wag++
		ret += float64(win)
		if win > 0 {
			wins++
		}
	}
	rtp := ret / wag
	t.Logf("scratch rtp %.3f, winning tickets %.1f%%", rtp, float64(wins)/wag*100)
	if rtp < 0.8 || rtp > 0.98 {
		t.Fatalf("rtp %f", rtp)
	}
}

func TestLuck(t *testing.T) {
	for i := 1; i < len(graceLevels); i++ {
		if graceLevels[i].price <= graceLevels[i].refill {
			t.Fatalf("grace level %v costs %v but hands out %v", i, graceLevels[i].price, graceLevels[i].refill)
		}
	}
	bust := func(luck float64) float64 {
		luckChance = luck
		defer func() { luckChance = 0 }()
		n, busts := 200000, 0
		for i := 0; i < n; i++ {
			d := newDeck(1)
			hand := []*vcard{{c: c("Tc")}, {c: c("6d")}}
			x := luckyDraw(d, bjScore(hand))
			if len(d.c) != 51 {
				t.Fatalf("deck has %v cards after a lucky draw", len(d.c))
			}
			if bjTotal(append(hand, &vcard{c: x})) > 21 {
				busts++
			}
		}
		return float64(busts) / float64(n)
	}
	b0, b15 := bust(0), bust(0.15)
	t.Logf("hitting 16: bust %.1f%% with no luck, %.1f%% at +15%%", b0*100, b15*100)
	if b15 >= b0 {
		t.Fatal("luck did not help")
	}
}

func TestWallet(t *testing.T) {
	cases := []struct{ sb, st, ret, want Cash }{
		{100, 100, 200, 100}, // win: blue stake back, profit is green
		{100, 100, 0, 0},
		{100, 100, 100, 100}, // push
		{50, 100, 300, 50},
		{100, 100, 50, 50}, // half back
		{0, 100, 400, 0},
	}
	for i, c := range cases {
		if got := blueBack(c.sb, c.st, c.ret); got != c.want {
			t.Fatalf("case %v: got %v want %v", i, got, c.want)
		}
	}
	// a full round through the frame accounting
	a := newTestApp()
	a.blue, a.lastBal = 500, 500
	a.scene = newSlots(a)
	g := a.scene.(*Slots)
	g.spinning = true
	a.bal -= 100
	a.account()
	if a.blue != 400 || a.green() != 0 {
		t.Fatalf("after bet: blue %v green %v", a.blue, a.green())
	}
	a.bal += 300
	g.spinning = false
	a.account()
	if a.blue != 500 || a.green() != 200 || a.bal != 700 {
		t.Fatalf("after win: blue %v green %v bal %v", a.blue, a.green(), a.bal)
	}
}

func TestChanceLuck(t *testing.T) {
	// craps: the look-ahead must agree with what resolve actually pays
	for i := 0; i < 20000; i++ {
		g := newCraps(nil).(*Craps)
		a := &App{hook: func(*App) {}}
		for k := range g.bets {
			g.bets[k] = Cash(rand.Intn(4)) * 5
		}
		if rand.Intn(2) == 0 {
			g.point = []int{4, 5, 6, 8, 9, 10}[rand.Intn(6)]
			g.bets[1] = 0
		}
		g.d = [2]int{1 + rand.Intn(6), 1 + rand.Intn(6)}
		var staked Cash
		for _, b := range g.bets {
			staked += b
		}
		want := g.net(g.d[0] + g.d[1])
		g.resolve(a)
		var left Cash
		for _, b := range g.bets {
			left += b
		}
		if got := a.bal + left - staked; got != want {
			t.Fatalf("craps net: look-ahead %v, resolve %v (roll %v point %v)", want, got, g.d, g.point)
		}
	}
	// slots: payout with and without a re-roll
	g := newSlots(nil).(*Slots)
	for _, lc := range []float64{0, 0.6} {
		var ret Cash
		const n = 200000
		for i := 0; i < n; i++ {
			roll := func() (to [3]float64) {
				for r := range to {
					to[r] = float64(rand.Intn(len(g.strip[r])))
				}
				return
			}
			to := roll()
			if g.mult(to) == 0 && rand.Float64() < lc {
				if alt := roll(); g.mult(alt) > 0 {
					to = alt
				}
			}
			ret += g.mult(to)
		}
		t.Logf("slots pays back %.0f%% at %.0f%% luck", float64(ret)/n*100, lc*100)
	}
}

func TestRoyalty(t *testing.T) {
	mk := func(ids ...int) []*vcard {
		var cs []*vcard
		for _, id := range ids {
			cs = append(cs, &vcard{c: id})
		}
		return cs
	}
	a := newTestApp()
	g := newBJPlus(a).(*BJPlus)
	g.mode = 3
	g.bet.amt = 10
	// K+Q (20, two courts) beats 10+10 (20, none); A+K beats A+Q
	g.s[0].cs, g.s[1].cs, g.s[2].cs, g.s[3].cs = mk(11, 10), mk(8, 21), mk(8, 34), mk(0, 1)
	if ws, _ := g.royalWinners(a, []int{0, 1, 2}); len(ws) != 1 || ws[0] != 0 {
		t.Fatalf("courts tie-break: %v", ws)
	}
	g.crown = 2
	if ws, _ := g.royalWinners(a, []int{1, 2}); len(ws) != 1 || ws[0] != 2 {
		t.Fatalf("crown tie-break: %v", ws)
	}
	g.s[0].cs, g.s[1].cs = mk(12, 11), mk(25, 10)
	bal, pot := a.bal, g.pot
	ws, why := g.royalWinners(a, []int{0, 1})
	if len(ws) != 1 || ws[0] != 0 || why == "" || a.bal != bal-10 || g.pot != pot+30 {
		t.Fatalf("royal 21: %v %q bal %v pot %v", ws, why, a.bal-bal, g.pot-pot)
	}
}

func TestHostKeepsSeat(t *testing.T) {
	h := &nHost{mk: func() hostGame { return &nhe{bb: 10} }}
	h.info.Max = 2
	h.game = h.mk()
	host := &nPlayer{name: "host", local: true, chips: 1000}
	b, c := &nPlayer{name: "b", chips: 1000}, &nPlayer{name: "c", chips: 1000}
	h.add(host, 0)
	h.add(b, 1)
	h.add(c, 2)
	for i := 0; i < 6; i++ {
		h.rotate(float64(10 + i))
		if h.seats[0] != host && h.seats[1] != host {
			t.Fatalf("host lost their seat on rotation %v", i)
		}
	}
	if len(h.queue) != 1 || len(h.seats) != 2 {
		t.Fatalf("seats %v queue %v", len(h.seats), len(h.queue))
	}
}

// every online game, played by bots only, has to keep dealing hands without getting stuck
func TestNetGames(t *testing.T) {
	for _, def := range netGames {
		h := &nHost{bots: 4, run: true}
		h.info.Max = 5
		h.config(def, 2)
		h.game = h.mk()
		host := &nPlayer{name: "host", local: true, bot: true, chips: 1 << 40}
		h.add(host, 0)
		now, pot0 := 0.0, Cash(0)
		for step := 0; step < 60000 && h.hands < 300; step++ {
			now += 0.25
			h.step(now)
			if !h.playing {
				pot0 = 0
				for _, p := range h.seats {
					pot0 += p.chips
				}
				continue
			}
			if p := h.game.turnP(); p != nil {
				id, amt := h.game.bot(p)
				h.game.act(p, id, amt, now)
			}
			for _, p := range h.seats {
				if p.chips < 0 {
					t.Fatalf("%s: %s has %v chips", def.name, p.name, p.chips)
				}
			}
			h.view(host, now)
		}
		if h.hands < 300 {
			t.Fatalf("%s: stuck after %v hands", def.name, h.hands)
		}
		_ = pot0
	}
}

func TestAugments(t *testing.T) {
	a := newTestApp()
	a.scene = &Menu{}
	a.slots = [2]int{1, 2}
	a.aug[1], a.aug[2] = 3, 2 // Epic Gold (every third win +25%), Rare Pulse (+2 a win)
	for i := 0; i < 6; i++ {
		a.augWin(1000)
	}
	if a.bal != 500+2*250 || a.pulse != 12 {
		t.Fatalf("gold/pulse: bal %v pulse %v", a.bal, a.pulse)
	}
	a.slots = [2]int{0, 3}
	a.aug[0], a.aug[3] = 5, 5
	if a.augLuck() != 25 {
		t.Fatalf("luck %v", a.augLuck())
	}
	n := map[int]int{}
	for i := 0; i < 100000; i++ {
		n[rollAug(crates[0].odds).r]++
	}
	if n[1] < 48000 || n[5] < 1000 || n[5] > 2100 || n[0] != 0 {
		t.Fatalf("rarity odds off: %v", n)
	}
	for i := 0; i < 20000; i++ { // the top crate never gives Common or Rare
		if r := rollAug(crates[3].odds).r; r < 3 {
			t.Fatalf("royal crate gave rarity %v", r)
		}
	}
	for _, c := range crates {
		sum := 0.0
		for _, o := range c.odds {
			sum += o
		}
		if sum < 0.999 || sum > 1.001 {
			t.Fatalf("%s odds add up to %v", c.name, sum)
		}
	}
}

func TestLuckTries(t *testing.T) {
	old := luckChance
	defer func() { luckChance = old }()
	hit := func() float64 { // King showing, guessing Higher: only an Ace wins
		n := 0
		for i := 0; i < 200000; i++ {
			if rankOf(luckyRand(func(c Card) float64 {
				if rankOf(c) == 12 {
					return 1
				}
				return 0
			})) == 12 {
				n++
			}
		}
		return float64(n) / 200000
	}
	luckChance = 0.4
	for i := 0; i < 5000; i++ {
		if luckTries() > 1 {
			t.Fatal("two re-draws below 50% luck")
		}
	}
	luckChance = 0.99
	h := hit()
	t.Logf("King then Higher at 99%% luck hits %.1f%% of the time", h*100)
	if h < 0.25 || h > 0.29 { // four tries at 4-in-52
		t.Fatalf("expected about 27%%, got %.3f", h)
	}
	luckChance = 0.6
	for i := 0; i < 5000; i++ {
		if luckTries() > 2 {
			t.Fatal("three re-draws below 75% luck")
		}
	}
}

func TestBigMoney(t *testing.T) {
	// far past where a 64-bit whole number wraps round
	if mulS(9e18, 35) != 3.15e20 || sumS(9e18, 9e18) != 1.8e19 || mulS(5, 0) != 0 {
		t.Fatal("big sums went wrong")
	}
	if idiv(7, 2) != 3 || imod(7, 2) != 1 || idiv(1e30, 4) != 2.5e29 || cashF(1234.9) != 1234 {
		t.Fatal("whole-number maths")
	}
	if blueBack(7500, 8e18, 4e18) != 3750 {
		t.Fatal("blueBack")
	}
	old := shortNums
	defer func() { shortNums = old }()
	shortNums = false
	for n, want := range map[Cash]string{1234567: "1,234,567", 999: "999", 9.2e18: "9.2Qi", 2e21: "2Sx", 1.55e28: "15.5Oc", 3e40: "3.00e40", -5000: "-5,000"} {
		if got := fmtN(n); got != want {
			t.Fatalf("fmtN(%v) = %s, want %s", float64(n), got, want)
		}
	}
	shortNums = true
	if fmtN(1234567) != "1.2M" || fmtN(1e15) != "1Q" {
		t.Fatal("short numbers")
	}
	if c := pileCols(3e30); len(c) == 0 || c[0].d != 1e15 || c[0].n != 1000 {
		t.Fatal("pile of a huge amount", c)
	}
	if len(skinLuck) != len(skins) || len(fxLuck) != len(effects) {
		t.Fatal("luck tables out of step", len(skins), len(effects))
	}
	for _, k := range skins[21:] {
		if _, ok := fancies[k.name]; !ok {
			t.Fatal("no artwork for", k.name)
		}
	}
}

func TestParseCash(t *testing.T) {
	for s, want := range map[string]Cash{"2500": 2500, "1,000,000": 1e6, "5e20": 5e20, "2.5Qi": 2.5e18, "3sx": 3e21, "40k": 40000, "7Q": 7e15, "1.9": 1} {
		if got, ok := parseCash(s); !ok || got != want {
			t.Fatalf("parseCash(%q) = %v %v", s, float64(got), ok)
		}
	}
	for _, s := range []string{"", "abc", "0", "-5", "1e999", "qi"} {
		if _, ok := parseCash(s); ok {
			t.Fatalf("parseCash(%q) should fail", s)
		}
	}
}

func TestBotsStayAtHugeStakes(t *testing.T) {
	a := &App{}
	name, stack := "Cash", Cash(0)
	for i := 0; i < 20; i++ {
		stack = 0
		a.botRefill(&name, &stack, 0, 0, 1e21, 1e22)
		if name != "Cash" || stack != 1e22 {
			t.Fatal("bot swapped out or short:", name, float64(stack))
		}
	}
}
