package main

import "fmt"

// Online Three Card Poker, player against player: ante, look at your three cards, then
// Play (one more ante) or Fold. Best hand among those who played takes the pot.
type ntc struct {
	h          *nHost
	ante, pot  int64
	ps         []*nPlayer
	cs         [][]int
	bet        []int64
	done, fold []bool
	say, tags  []string
	turn       int
	deadline   float64
	endT       float64
	over_      bool
	msg        string
}

func (g *ntc) minChips() int64 { return g.ante * 2 }

func (g *ntc) idx(p *nPlayer) int {
	for i, q := range g.ps {
		if q == p {
			return i
		}
	}
	return -1
}

func (g *ntc) pay(i int, amt int64) {
	amt = min(amt, g.ps[i].chips)
	g.ps[i].chips -= amt
	g.bet[i] += amt
	g.pot += amt
}

func (g *ntc) start(h *nHost, ps []*nPlayer, now float64) {
	n := len(ps)
	g.h, g.ps = h, ps
	g.cs, g.bet = make([][]int, n), make([]int64, n)
	g.done, g.fold, g.say, g.tags = make([]bool, n), make([]bool, n), make([]string, n), make([]string, n)
	d := newDeck(1)
	for i := range ps {
		g.pay(i, g.ante)
		g.cs[i] = []int{d.draw(), d.draw(), d.draw()}
	}
	g.turn = (h.dealer + n - 1) % n
	h.dealer++
	g.next(now)
}

func (g *ntc) next(now float64) {
	g.h.dirty = true
	n := len(g.ps)
	for k := 1; k <= n; k++ {
		if j := (g.turn + k) % n; !g.done[j] {
			g.turn, g.deadline = j, now+nheTurnTime
			return
		}
	}
	g.settle(now)
}

func (g *ntc) act(p *nPlayer, id string, amt int64, now float64) {
	i := g.idx(p)
	if i < 0 || i != g.turn || g.over_ {
		return
	}
	if id == "play" {
		g.pay(i, g.ante)
		g.say[i] = "Play"
	} else {
		g.fold[i], g.say[i] = true, "Fold"
	}
	g.done[i] = true
	g.next(now)
}

func (g *ntc) settle(now float64) {
	g.h.dirty = true
	g.over_, g.turn, g.endT = true, -1, now+6.5
	best := -1
	var win []int
	for i := range g.ps {
		if g.fold[i] {
			continue
		}
		v := eval3(g.cs[i])
		g.tags[i] = hand3Names[v>>16]
		if v > best {
			best, win = v, []int{i}
		} else if v == best {
			win = append(win, i)
		}
	}
	if len(win) == 0 { // everyone folded: antes go back
		for i, p := range g.ps {
			p.chips += g.bet[i]
		}
		g.msg = "Everyone folded - antes returned"
		return
	}
	share := g.pot / int64(len(win)) // odd chips are voided
	names := ""
	for k, i := range win {
		g.ps[i].chips += share
		g.tags[i] += "  +" + fmtN(share)
		if k > 0 {
			names += " & "
		}
		names += g.ps[i].name
	}
	if len(win) == 1 {
		g.msg = fmt.Sprintf("%s wins %s with %s", names, fmtN(share), hand3Names[best>>16])
	} else {
		g.msg = fmt.Sprintf("%s split the pot", names)
	}
}

func (g *ntc) tick(now float64) {
	if !g.over_ && g.turn >= 0 && g.turn < len(g.ps) && now > g.deadline {
		g.act(g.ps[g.turn], "fold", 0, now)
	}
}

func (g *ntc) over(now float64) bool { return g.over_ && now >= g.endT }

func (g *ntc) live(p *nPlayer) bool {
	i := g.idx(p)
	return i >= 0 && !g.over_ && !g.fold[i]
}

func (g *ntc) drop(p *nPlayer, now float64) {
	i := g.idx(p)
	if i < 0 || g.over_ || g.done[i] {
		return
	}
	g.fold[i], g.done[i], g.say[i] = true, true, "Left"
	if g.turn == i {
		g.next(now)
	}
	g.h.dirty = true
}

func (g *ntc) turnP() *nPlayer {
	if g.over_ || g.turn < 0 || g.turn >= len(g.ps) {
		return nil
	}
	return g.ps[g.turn]
}

// bot plays Queen-high or better, the usual rule of thumb.
func (g *ntc) bot(p *nPlayer) (string, int64) {
	v := eval3(g.cs[g.idx(p)])
	if v>>16 > 0 || (v>>8)&15 >= 10 {
		return "play", 0
	}
	return "fold", 0
}

func (g *ntc) fill(v *nView, seats []*nPlayer, me *nPlayer, now float64) {
	v.Info = "Ante " + fmtN(g.ante)
	v.Pot, v.Msg = g.pot, g.msg
	for si, s := range seats {
		i := g.idx(s)
		ns := &v.Seats[si]
		if i < 0 {
			ns.Out = true
			continue
		}
		ns.Say, ns.Tag, ns.Fold = g.say[i], g.tags[i], g.fold[i]
		if !g.fold[i] {
			ns.Cards = []int{52, 52, 52}
			if s == me || g.over_ {
				ns.Cards = g.cs[i]
			}
		}
		if i == g.turn {
			v.Turn, v.Left = si, g.deadline-now
		}
	}
	if i := g.idx(me); i >= 0 {
		if !g.fold[i] {
			v.Hand = hand3Names[eval3(g.cs[i])>>16]
		}
		if i == g.turn && !g.over_ {
			v.Acts = []nAct{{ID: "fold", Label: "Fold"}, {ID: "play", Label: "Play " + fmtN(g.ante)}}
		}
	}
}
