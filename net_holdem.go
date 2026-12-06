package main

import (
	"fmt"
	"math/rand"
)

// Online Texas Hold'em, run by the host. No side pots: nobody can put in more than the
// shortest stack at the table had when the hand began.
type nhe struct {
	h                      *nHost
	bb, pot, cur, minRaise Cash
	cap                    Cash
	ps                     []*nPlayer
	hole                   [][]int
	draw                   bool     // Five Card Draw: five cards each, no board, one draw
	drawing                bool     // the draw round is on
	toss                   [][]bool // cards each player has marked to throw away
	drew                   []bool
	in, bet                []Cash
	fold, acted            []bool
	say, tags              []string
	deck                   *Deck
	board                  []int
	stage                  int // 0-3 betting rounds, 4 = hand over
	dealer, turn           int
	deadline, nextT, endT  float64
	msg                    string
	reveal                 bool
}

const nheTurnTime = 30

func (g *nhe) minChips() Cash { return g.bb }

func (g *nhe) idx(p *nPlayer) int {
	for i, q := range g.ps {
		if q == p {
			return i
		}
	}
	return -1
}

func (g *nhe) put(i int, amt Cash) Cash {
	amt = min(amt, g.cap-g.in[i], g.ps[i].chips)
	if amt <= 0 {
		return 0
	}
	g.ps[i].chips -= amt
	g.in[i] += amt
	g.bet[i] += amt
	g.pot += amt
	return amt
}

func (g *nhe) liveN() (n int) {
	for _, f := range g.fold {
		if !f {
			n++
		}
	}
	return
}

func (g *nhe) start(h *nHost, ps []*nPlayer, now float64) {
	n := len(ps)
	g.h, g.ps = h, ps
	g.hole, g.in, g.bet = make([][]int, n), make([]Cash, n), make([]Cash, n)
	g.toss, g.drew = make([][]bool, n), make([]bool, n)
	g.fold, g.acted, g.say, g.tags = make([]bool, n), make([]bool, n), make([]string, n), make([]string, n)
	g.dealer = h.dealer % n
	h.dealer++
	g.cap = ps[0].chips
	for _, p := range ps {
		g.cap = min(g.cap, p.chips)
	}
	g.deck = newDeck(1)
	for i := range ps {
		k := 2
		if g.draw {
			k = 5
		}
		for ; k > 0; k-- {
			g.hole[i] = append(g.hole[i], g.deck.draw())
		}
		g.toss[i] = make([]bool, len(g.hole[i]))
	}
	sb, bbI := (g.dealer+1)%n, (g.dealer+2)%n
	if n == 2 {
		sb, bbI = g.dealer, (g.dealer+1)%n
	}
	g.put(sb, idiv(g.bb, 2))
	g.put(bbI, g.bb)
	g.say[sb], g.say[bbI] = "Small blind", "Big blind"
	g.cur, g.minRaise = max(g.bet[sb], g.bet[bbI]), g.bb
	g.turn = bbI
	g.advance(now)
}

// advance hands the action to the next player who still owes a decision.
func (g *nhe) advance(now float64) {
	g.h.dirty = true
	if g.liveN() == 1 {
		g.finish(now)
		return
	}
	n := len(g.ps)
	for k := 1; k <= n; k++ {
		j := (g.turn + k) % n
		if !g.fold[j] && g.in[j] < g.cap && (!g.acted[j] || g.bet[j] < g.cur) {
			g.turn, g.deadline = j, now+nheTurnTime
			return
		}
	}
	g.turn, g.nextT = -1, now+0.9
}

func (g *nhe) street(now float64) {
	g.h.dirty = true
	g.stage++
	for i := range g.bet {
		g.bet[i], g.acted[i], g.say[i] = 0, false, ""
	}
	g.cur, g.minRaise = 0, g.bb
	if g.draw { // no board: the first bets are followed by the draw
		g.drawing, g.turn = true, g.dealer
		g.nextDraw(now)
		return
	}
	k := 1
	if g.stage == 1 {
		k = 3
	}
	for ; k > 0; k-- {
		g.board = append(g.board, g.deck.draw())
	}
	can := 0
	for i := range g.ps {
		if !g.fold[i] && g.in[i] < g.cap {
			can++
		}
	}
	if can < 2 { // everyone's all in: just run the board out
		g.turn, g.nextT = -1, now+1.2
		return
	}
	g.turn = g.dealer
	g.advance(now)
}

func (g *nhe) finish(now float64) {
	g.h.dirty = true
	g.stage, g.turn = 4, -1
	if g.liveN() == 1 {
		for i, f := range g.fold {
			if !f {
				g.ps[i].chips += g.pot
				g.msg = fmt.Sprintf("%s wins %s", g.ps[i].name, fmtN(g.pot))
				g.tags[i] = "+" + fmtN(g.pot)
			}
		}
		g.endT = now + 3.5
		return
	}
	for len(g.board) < 5 && !g.draw {
		g.board = append(g.board, g.deck.draw())
	}
	best, score := 0, make([]int, len(g.ps))
	for i := range g.ps {
		if !g.fold[i] {
			score[i] = bestHand(append(append([]Card{}, g.hole[i]...), g.board...))
			best = max(best, score[i])
		}
	}
	var win []int
	for i := range g.ps {
		if !g.fold[i] && score[i] == best {
			win = append(win, i)
		}
	}
	// ties split evenly; chips that don't divide are voided
	share := idiv(g.pot, Cash(len(win)))
	names := ""
	for k, i := range win {
		g.ps[i].chips += share
		if k > 0 {
			names += " & "
		}
		names += g.ps[i].name
	}
	for i := range g.ps {
		if !g.fold[i] {
			g.tags[i] = handName(score[i])
		}
	}
	for _, i := range win {
		g.tags[i] += "  +" + fmtN(share)
	}
	if len(win) == 1 {
		g.msg = fmt.Sprintf("%s wins %s with %s", names, fmtN(share), handName(best))
	} else {
		g.msg = fmt.Sprintf("Split pot - %s get %s each", names, fmtN(share))
	}
	g.reveal, g.endT = true, now+6.5
}

func (g *nhe) raiseRange(i int) (minTo, maxTo Cash) {
	maxTo = g.bet[i] + min(g.cap-g.in[i], g.ps[i].chips)
	return min(g.cur+g.minRaise, maxTo), maxTo
}

func (g *nhe) act(p *nPlayer, id string, amt Cash, now float64) {
	i := g.idx(p)
	if i < 0 || i != g.turn || g.stage > 3 {
		return
	}
	if g.drawing {
		g.h.dirty = true
		if id == "card" { // mark or unmark a card to throw away (three at most)
			n := 0
			for _, d := range g.toss[i] {
				if d {
					n++
				}
			}
			if k := int(amt); k >= 0 && k < len(g.toss[i]) && (g.toss[i][k] || n < 3) {
				g.toss[i][k] = !g.toss[i][k]
			}
			return
		}
		n := 0
		for k, d := range g.toss[i] {
			if d {
				g.hole[i][k] = g.deck.draw()
				n++
			}
		}
		g.say[i] = "Stands pat"
		if n > 0 {
			g.say[i] = fmt.Sprintf("Draws %d", n)
		}
		g.drew[i] = true
		g.nextDraw(now)
		return
	}
	need := g.cur - g.bet[i]
	minTo, maxTo := g.raiseRange(i)
	switch {
	case id == "fold":
		g.fold[i], g.say[i] = true, "Fold"
	case id == "raise" && maxTo > g.cur:
		amt = max(minTo, min(maxTo, amt))
		word := "Raise to "
		if g.cur == 0 {
			word = "Bet "
		}
		if amt == maxTo {
			word = "All in "
		}
		g.minRaise = max(g.minRaise, amt-g.cur)
		g.put(i, amt-g.bet[i])
		g.cur = amt
		for j := range g.acted {
			g.acted[j] = false
		}
		g.say[i] = word + fmtN(amt)
	case need > 0:
		g.say[i] = "Call " + fmtN(g.put(i, need))
	default:
		g.say[i] = "Check"
	}
	g.acted[i] = true
	g.advance(now)
}

func (g *nhe) tick(now float64) {
	if g.stage > 3 {
		return
	}
	if g.turn == -1 {
		if now >= g.nextT {
			if g.stage == 3 {
				g.finish(now)
			} else {
				g.street(now)
			}
		}
		return
	}
	if now > g.deadline { // ran out of time: check if free, otherwise fold (or stand pat)
		id := "call"
		if g.bet[g.turn] < g.cur {
			id = "fold"
		}
		g.act(g.ps[g.turn], id, 0, now)
	}
}

func (g *nhe) over(now float64) bool { return g.stage == 4 && now >= g.endT }

func (g *nhe) live(p *nPlayer) bool {
	i := g.idx(p)
	return i >= 0 && !g.fold[i] && g.stage < 4
}

func (g *nhe) drop(p *nPlayer, now float64) {
	i := g.idx(p)
	if i < 0 || g.fold[i] || g.stage > 3 {
		return
	}
	g.fold[i], g.say[i] = true, "Left"
	if g.liveN() == 1 {
		g.finish(now)
	} else if g.turn == i {
		g.advance(now)
	}
	g.h.dirty = true
}

func (g *nhe) fill(v *nView, seats []*nPlayer, me *nPlayer, now float64) {
	v.Info = fmt.Sprintf("Blinds %s / %s", fmtN(idiv(g.bb, 2)), fmtN(g.bb))
	v.Pot, v.Board, v.Msg = g.pot, g.board, g.msg
	for si, s := range seats {
		i := g.idx(s)
		ns := &v.Seats[si]
		if i < 0 {
			ns.Out = true
			continue
		}
		ns.Bet, ns.Fold, ns.Say, ns.Tag, ns.D = g.bet[i], g.fold[i], g.say[i], g.tags[i], i == g.dealer
		if !g.fold[i] {
			ns.Cards = make([]int, len(g.hole[i]))
			for k := range ns.Cards {
				ns.Cards[k] = 52
				if s == me || g.reveal {
					ns.Cards[k] = g.hole[i][k]
				}
			}
		}
		if i == g.turn {
			v.Turn, v.Left = si, g.deadline-now
		}
	}
	i := g.idx(me)
	if i < 0 {
		return
	}
	if !g.fold[i] && (len(g.board) >= 3 || g.draw) {
		v.Hand = handName(bestHand(append(append([]Card{}, g.hole[i]...), g.board...)))
	}
	if i == g.turn && g.drawing {
		n := 0
		for k, d := range g.toss[i] {
			if d {
				n++
				v.Drop = append(v.Drop, k)
			}
		}
		lbl := "Stand pat"
		if n > 0 {
			lbl = fmt.Sprintf("Draw %d", n)
		}
		v.Pick, v.Acts = true, []nAct{{ID: "draw", Label: lbl}}
		return
	}
	if i == g.turn && g.stage < 4 {
		if need := g.cur - g.bet[i]; need > 0 {
			v.Acts = append(v.Acts, nAct{ID: "fold", Label: "Fold"}, nAct{ID: "call", Label: "Call " + fmtN(min(need, g.cap-g.in[i]))})
		} else {
			v.Acts = append(v.Acts, nAct{ID: "call", Label: "Check"})
		}
		if minTo, maxTo := g.raiseRange(i); maxTo > g.cur {
			lbl := "Raise to"
			if g.cur == 0 {
				lbl = "Bet"
			}
			v.Acts = append(v.Acts, nAct{ID: "raise", Label: lbl, Min: minTo, Max: maxTo, Step: g.bb})
		}
	}
}

func (g *nhe) turnP() *nPlayer {
	if g.stage > 3 || g.turn < 0 || g.turn >= len(g.ps) {
		return nil
	}
	return g.ps[g.turn]
}

// bot is a simple table-filler: it plays its hand strength against the price of staying in.
func (g *nhe) bot(p *nPlayer) (string, Cash) {
	i := g.idx(p)
	if g.drawing { // keep anything paired; with nothing, keep the two highest
		cnt := map[int]int{}
		for _, c := range g.hole[i] {
			cnt[rankOf(c)]++
		}
		made, hi1, hi2 := false, -1, -1
		for r, n := range cnt {
			if n > 1 {
				made = true
			}
			if r > hi1 {
				hi1, hi2 = r, hi1
			} else if r > hi2 {
				hi2 = r
			}
		}
		if bestHand(g.hole[i])>>20 < 4 { // a straight or better stands pat
			n := 0
			for k, c := range g.hole[i] {
				r := rankOf(c)
				g.toss[i][k] = n < 3 && ((made && cnt[r] == 1) || (!made && r != hi1 && r != hi2))
				if g.toss[i][k] {
					n++
				}
			}
		}
		return "draw", 0
	}
	a, b := rankOf(g.hole[i][0]), rankOf(g.hole[i][1])
	hi, lo := max(a, b), min(a, b)
	s := 0.15 + float64(hi)/40 + float64(lo)/80 // 2 = rank 0, ace = rank 12
	switch {
	case a == b:
		s = 0.55 + float64(a)/30
	case suitOf(g.hole[i][0]) == suitOf(g.hole[i][1]) || hi-lo == 1:
		s += 0.08
	}
	if len(g.board) >= 3 || g.draw {
		cat := bestHand(append(append([]Card{}, g.hole[i]...), g.board...)) >> 20
		s = []float64{0.18 + float64(hi)/60, 0.5, 0.72, 0.85, 0.9, 0.93, 0.97, 1, 1}[cat]
	}
	s += rand.Float64()*0.2 - 0.1
	need := g.cur - g.bet[i]
	minTo, maxTo := g.raiseRange(i)
	raise := func(frac float64) (string, Cash) {
		return "raise", max(minTo, min(maxTo, g.cur+idiv(Cash(float64(g.pot)*frac), g.bb)*g.bb))
	}
	switch {
	case maxTo > g.cur && s > 0.82:
		return raise(0.75)
	case need == 0 && maxTo > g.cur && s > 0.6 && rand.Float64() < 0.5:
		return raise(0.5)
	case need == 0:
		return "call", 0
	case s > float64(need)/float64(g.pot+need)+0.22:
		return "call", 0
	}
	return "fold", 0
}

// nextDraw passes the draw around the table, then opens the last round of betting.
func (g *nhe) nextDraw(now float64) {
	n := len(g.ps)
	for k := 1; k <= n; k++ {
		j := (g.turn + k) % n
		if !g.fold[j] && !g.drew[j] {
			g.turn, g.deadline = j, now+nheTurnTime
			return
		}
	}
	g.drawing, g.stage = false, 3
	for i := range g.say {
		g.acted[i] = false
	}
	can := 0
	for i := range g.ps {
		if !g.fold[i] && g.in[i] < g.cap {
			can++
		}
	}
	if can < 2 {
		g.turn, g.nextT = -1, now+1.2
		return
	}
	g.turn = g.dealer
	g.advance(now)
}
