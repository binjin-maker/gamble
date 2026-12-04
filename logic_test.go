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
			t.Fatalf("order %d", i)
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
	var before int64
	for it := 0; it < 3000000 && hands < 3000; it++ {
		a.now += 0.05
		a.runQueue()
		if a.busy() {
			continue
		}
		if g.stage == -1 {
			var tot int64
			for i, p := range g.p {
				if i == 0 {
					tot += a.bal
				} else {
					tot += p.stack
				}
			}
			if hands > 0 && tot != before {
				t.Fatalf("hand %d chips %d != %d (%s)", hands, tot, before, g.msg)
			}
			if a.bal <= 0 {
				a.bal = 500
			}
			g.p[0].stack = a.bal
			before = 0
			for i, p := range g.p {
				if i > 0 && p.stack < heBB*2 {
					p.stack = 500
				}
				before += p.stack
			}
			g.start(a)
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
				g.do(a, 0, 2, g.minTo()+int64(rand.Intn(5))*10)
			default:
				g.do(a, 0, 2, p.bet+p.stack)
			}
		} else {
			g.bot(a, g.turn)
		}
	}
	if hands < 3000 {
		t.Fatalf("stalled at hand %d stage %d turn %d", hands, g.stage, g.turn)
	}
}

func TestRTP(t *testing.T) {
	// slots
	g := newSlots(nil).(*Slots)
	a := &App{bal: 0, hook: func(*App) {}}
	var wag, ret int64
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
