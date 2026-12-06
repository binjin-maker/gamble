package main

import "math/rand"

// Upgrades: Luck nudges the cards you are dealt; Gracefulness raises your bankruptcy refill.

var luckLevels = []struct {
	pct   int
	price Cash
}{{0, 0}, {3, 750}, {6, 1500}, {9, 2500}, {12, 5000}, {15, 10000}}

// each refill costs more to unlock than it hands out
var graceLevels = []struct {
	refill, price Cash
}{{500, 0}, {1000, 1500}, {2000, 3000}, {3500, 5000}, {5000, 7500}, {7500, 10000}}

var luckChance float64

// noLuck is the menu setting that switches all luck off, for a fair game.
var noLuck bool

func (a *App) refill() Cash { return graceLevels[a.grace].refill }

// luckyDraw deals the next card. With your Luck chance it peeks at one more and gives you
// whichever is better for you right now; the other goes back into the deck.
// luckTries is how many hidden re-draws you get this time. Each one comes up with your luck
// as its chance, one after another: up to one below 50% luck, two from 50%, three from 75%.
func luckTries() int {
	most := 1
	if luckChance >= 0.75 {
		most = 3
	} else if luckChance >= 0.5 {
		most = 2
	}
	n := 0
	for n < most && rand.Float64() < luckChance {
		n++
	}
	return n
}

func luckyDraw(d *Deck, score func(Card) float64) Card {
	c := d.draw()
	for k := luckTries(); k > 0 && len(d.c) > 0; k-- {
		c2 := d.draw()
		if score(c2) > score(c) {
			c, c2 = c2, c
		}
		// the card you didn't get goes back into the deck somewhere
		i := rand.Intn(len(d.c) + 1)
		d.c = append(d.c, 0)
		copy(d.c[i+1:], d.c[i:])
		d.c[i] = c2
	}
	return c
}

// luckyRand is luckyDraw for the games that deal from an endless deck.
func luckyRand(score func(Card) float64) Card {
	c := rand.Intn(52)
	for k := luckTries(); k > 0; k-- {
		if c2 := rand.Intn(52); score(c2) > score(c) {
			c = c2
		}
	}
	return c
}

func bjScore(cs []*vcard) func(Card) float64 {
	return func(c Card) float64 {
		t := bjTotal(append(append([]*vcard{}, cs...), &vcard{c: c}))
		if t > 21 {
			return -1
		}
		return float64(t)
	}
}

// setScore rates a card for poker-style hands: the finished hand if this card completes it,
// otherwise how well it pairs up, suits up and how high it is.
func setScore(have []Card, size int) func(Card) float64 {
	return func(c Card) float64 {
		h := append(append([]Card{}, have...), c)
		if len(h) == size && size == 5 {
			return float64(eval5(h))
		}
		if len(h) == size && size == 3 {
			return float64(eval3(h))
		}
		s := float64(rankOf(c))
		for _, o := range have {
			if rankOf(o) == rankOf(c) {
				s += 40
			}
			if suitOf(o) == suitOf(c) {
				s += 4
			}
		}
		return s
	}
}

func rankScore(c Card) float64 { return float64(rankOf(c)) }
