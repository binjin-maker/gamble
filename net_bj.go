package main

import "fmt"

// Online Blackjack+: no dealer, everyone antes into one pot, closest to 21 takes it.
// Royalty adds hidden hands, court-card tie-breaks, tribute and the crown.
type nbj struct {
	h          *nHost
	ante, pot  int64
	royal      bool
	ps         []*nPlayer
	cs         [][]int
	bet        []int64
	done, gone []bool
	say, tags  []string
	deck       *Deck
	turn       int
	deadline   float64
	endT       float64
	over_      bool
	reveal     bool
	msg        string
}

func nbjTotal(cs []int) int {
	t, aces := 0, 0
	for _, c := range cs {
		t += bjVal(c)
		if rankOf(c) == 12 {
			aces++
		}
	}
	for t > 21 && aces > 0 {
		t -= 10
		aces--
	}
	return t
}

func nbjCourts(cs []int) (n int) {
	for _, c := range cs {
		if r := rankOf(c); r >= 9 && r <= 11 {
			n++
		}
	}
	return
}

func nbjRoyal21(cs []int) bool {
	return len(cs) == 2 && nbjTotal(cs) == 21 && (rankOf(cs[0]) == 11 || rankOf(cs[1]) == 11)
}

func (g *nbj) minChips() int64 { return g.ante }

func (g *nbj) idx(p *nPlayer) int {
	for i, q := range g.ps {
		if q == p {
			return i
		}
	}
	return -1
}

func (g *nbj) pay(i int, amt int64) int64 {
	amt = min(amt, g.ps[i].chips)
	g.ps[i].chips -= amt
	g.bet[i] += amt
	g.pot += amt
	return amt
}

func (g *nbj) start(h *nHost, ps []*nPlayer, now float64) {
	n := len(ps)
	g.h, g.ps = h, ps
	g.cs, g.bet = make([][]int, n), make([]int64, n)
	g.done, g.gone, g.say, g.tags = make([]bool, n), make([]bool, n), make([]string, n), make([]string, n)
	g.deck = newDeck(6)
	for i := range ps {
		g.pay(i, g.ante)
		g.cs[i] = []int{g.deck.draw(), g.deck.draw()}
	}
	g.turn = (h.dealer + n - 1) % n
	h.dealer++
	g.next(now)
}

// next moves to the following player who still has a decision to make.
func (g *nbj) next(now float64) {
	g.h.dirty = true
	n := len(g.ps)
	for k := 1; k <= n; k++ {
		j := (g.turn + k) % n
		if nbjTotal(g.cs[j]) >= 21 {
			g.done[j] = true
		}
		if !g.done[j] {
			g.turn, g.deadline = j, now+nheTurnTime
			return
		}
	}
	g.settle(now)
}

func (g *nbj) act(p *nPlayer, id string, amt int64, now float64) {
	i := g.idx(p)
	if i < 0 || i != g.turn || g.over_ {
		return
	}
	switch {
	case id == "hit":
		g.cs[i] = append(g.cs[i], g.deck.draw())
		g.say[i] = "Hit"
		g.h.dirty = true
		if nbjTotal(g.cs[i]) < 21 {
			g.deadline = now + nheTurnTime
			return
		}
		if nbjTotal(g.cs[i]) > 21 {
			g.say[i] = "Bust"
		}
	case id == "double" && len(g.cs[i]) == 2 && p.chips >= g.bet[i]:
		g.pay(i, g.bet[i])
		g.cs[i] = append(g.cs[i], g.deck.draw())
		g.say[i] = "Double"
	default:
		g.say[i] = "Stand"
	}
	g.done[i] = true
	g.next(now)
}

func (g *nbj) settle(now float64) {
	g.h.dirty = true
	g.over_, g.reveal, g.turn, g.endT = true, true, -1, now+6.5
	best := 0
	for i := range g.ps {
		if t := nbjTotal(g.cs[i]); t <= 21 && !g.gone[i] {
			best = max(best, t)
		}
	}
	if best == 0 { // everyone busted: bets go back
		for i, p := range g.ps {
			p.chips += g.bet[i]
			g.tags[i] = "Bust"
		}
		g.msg = "Everyone busted - bets returned"
		return
	}
	score := func(i int) int {
		if !g.royal {
			return 0
		}
		v := nbjCourts(g.cs[i]) * 10
		if nbjRoyal21(g.cs[i]) {
			v += 1000
		}
		if g.ps[i] == g.h.crown {
			v++
		}
		return v
	}
	top := -1
	var win []int
	for i := range g.ps {
		if g.gone[i] || nbjTotal(g.cs[i]) != best {
			continue
		}
		if s := score(i); s > top {
			top, win = s, []int{i}
		} else if s == top {
			win = append(win, i)
		}
	}
	why := ""
	if top >= 1000 { // a Royal 21 takes one more ante from everybody else
		why = "  ·  Royal 21! The table pays tribute"
		for i := range g.ps {
			if !nbjRoyal21(g.cs[i]) {
				g.pay(i, g.ante)
			}
		}
	}
	share := g.pot / int64(len(win)) // odd chips are voided
	names := ""
	for i := range g.ps {
		t := nbjTotal(g.cs[i])
		g.tags[i] = fmt.Sprint(t)
		if t > 21 {
			g.tags[i] = "Bust"
		}
	}
	for k, i := range win {
		g.ps[i].chips += share
		g.tags[i] = "Wins " + fmtN(share)
		if k > 0 {
			names += " & "
		}
		names += g.ps[i].name
	}
	if len(win) == 1 {
		g.msg = fmt.Sprintf("%s takes the pot with %d%s", names, best, why)
		if g.royal {
			g.h.crown = g.ps[win[0]]
		}
	} else {
		g.msg = fmt.Sprintf("%s split the pot on %d", names, best)
	}
}

func (g *nbj) tick(now float64) {
	if !g.over_ && g.turn >= 0 && now > g.deadline {
		g.act(g.ps[g.turn], "stand", 0, now)
	}
}

func (g *nbj) over(now float64) bool { return g.over_ && now >= g.endT }

func (g *nbj) live(p *nPlayer) bool {
	i := g.idx(p)
	return i >= 0 && !g.over_ && !g.gone[i]
}

func (g *nbj) drop(p *nPlayer, now float64) {
	i := g.idx(p)
	if i < 0 || g.over_ || g.gone[i] {
		return
	}
	g.gone[i], g.done[i], g.say[i] = true, true, "Left"
	if g.turn == i {
		g.next(now)
	}
	g.h.dirty = true
}

func (g *nbj) fill(v *nView, seats []*nPlayer, me *nPlayer, now float64) {
	v.Info = "Ante " + fmtN(g.ante)
	v.Pot, v.Msg = g.pot, g.msg
	for si, s := range seats {
		i := g.idx(s)
		ns := &v.Seats[si]
		if i < 0 {
			ns.Out = true
			continue
		}
		t := nbjTotal(g.cs[i])
		// royalty keeps hands face down until the reveal; a bust has to be shown
		show := !g.royal || s == me || g.reveal || t > 21
		ns.Cards = make([]int, len(g.cs[i]))
		for k, c := range g.cs[i] {
			ns.Cards[k] = 52
			if show {
				ns.Cards[k] = c
			}
		}
		ns.Say, ns.Tag, ns.W = g.say[i], g.tags[i], g.royal && s == g.h.crown
		if ns.Tag == "" && show {
			ns.Tag = fmt.Sprint(t)
			if t > 21 {
				ns.Tag = "Bust"
			}
		}
		if i == g.turn {
			v.Turn, v.Left = si, g.deadline-now
		}
	}
	if i := g.idx(me); i >= 0 && i == g.turn && !g.over_ {
		v.Acts = []nAct{{ID: "hit", Label: "Hit"}, {ID: "stand", Label: "Stand"}}
		if len(g.cs[i]) == 2 && me.chips >= g.bet[i] {
			v.Acts = append(v.Acts, nAct{ID: "double", Label: "Double"})
		}
	}
}

func (g *nbj) turnP() *nPlayer {
	if g.over_ || g.turn < 0 || g.turn >= len(g.ps) {
		return nil
	}
	return g.ps[g.turn]
}

func (g *nbj) bot(p *nPlayer) (string, int64) {
	i := g.idx(p)
	t := nbjTotal(g.cs[i])
	switch {
	case len(g.cs[i]) == 2 && (t == 10 || t == 11) && p.chips >= g.bet[i]:
		return "double", 0
	case t < 17:
		return "hit", 0
	}
	return "stand", 0
}
