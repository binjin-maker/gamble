package main

import (
	"fmt"
	"math"
)

// Shared seats for the "you vs a row of bots" pot games.

var botNames = []string{"Mabel", "Duke", "Lucky", "Pearl", "Hank", "Dolly"}

type pSeat struct {
	name   string
	stack  int64
	cs     []*vcard
	x, y   float64
	me     bool
	folded bool
	acted  bool
	in     int64 // put in this hand
	bet    int64 // put in this betting round
	say    string
	sayT   float64
	won    int64
	tag    string
	tagC   col
}

// fitSeats keeps existing bots (and their stacks) and adds or drops seats to match nb.
func fitSeats(old []*pSeat, nb int, meX, meY float64) []*pSeat {
	out := []*pSeat{{name: "You", me: true, x: meX, y: meY}}
	for i := 0; i < nb; i++ {
		s := &pSeat{name: botNames[i], stack: botStack(botNames[i])}
		if i+1 < len(old) {
			s.stack = old[i+1].stack
		}
		if nb == 1 {
			s.x = 640
		} else {
			s.x = 150 + float64(i)*980/float64(nb-1)
		}
		s.y = 186
		out = append(out, s)
	}
	return out
}

func (s *pSeat) chips(a *App) int64 {
	if s.me {
		return a.bal
	}
	return s.stack
}

func (s *pSeat) speak(a *App, t string) {
	if !s.me {
		s.say, s.sayT = t, a.now
	}
}

func (s *pSeat) reset() {
	s.cs, s.folded, s.acted, s.in, s.bet, s.say, s.won, s.tag = nil, false, false, 0, 0, "", 0, ""
}

// pay moves up to amt from the seat toward the pot and returns what actually went in.
func (s *pSeat) pay(a *App, amt int64, fromX, fromY float64, land func(int64)) int64 {
	amt = min(amt, s.chips(a))
	if amt <= 0 {
		return 0
	}
	fx, fy := s.x, s.y+30
	if s.me {
		a.bal -= amt
		fx, fy = fromX, fromY
	} else {
		s.stack -= amt
	}
	s.in += amt
	s.bet += amt
	a.fly(pileCols(amt)[0].d, fx, fy, 640, 352, 18, 16, 0, func() { land(amt); sfx("chip") }).noFx = !s.me
	return amt
}

// rebuy tops a bot up between hands when it can't cover `need`.
func (s *pSeat) rebuy(a *App, need, target int64) int64 {
	if s.me || s.stack >= need {
		return 0
	}
	buy := max(botStack(s.name), target) - s.stack
	s.stack += buy
	s.speak(a, pick("Reloading. ", "Buying back in. ", "More chips. ")+fmtN(s.stack)+".")
	return buy
}

func liveSeats(ss []*pSeat) (n, last int) {
	for i, s := range ss {
		if !s.folded {
			n++
			last = i
		}
	}
	return
}

// drawBotRow renders every bot seat: cards, plaque, tag, speech or thinking dots.
func drawBotRow(a *App, ss []*pSeat, turn int, thinking bool, note func(*pSeat) string) {
	for i := 1; i < len(ss); i++ {
		s := ss[i]
		n := float64(len(s.cs))
		gap := 20.0
		if n > 0 && s.cs[0].up {
			gap = 26
		}
		for k, c := range s.cs {
			c.tx, c.ty, c.sc = s.x+(float64(k)-(n-1)/2)*gap, s.y-46, 0.5
			c.draw(a)
		}
		if turn == i {
			sprite(fmt.Sprint("turn|", 130.0), s.x-74, s.y-9, 148, 92, func() { rrectS(4, 4, 140, 84, 8, 4, cGold) })
		}
		plaque(s.x, s.y, 130, fmtN(s.stack), s.name, false)
		seatPileR(s.x, s.y, 130, s.stack, 8)
		if s.tag != "" {
			pill(s.tag, s.x, s.y-40, 15, s.tagC, cWhite)
		}
		if t := note(s); t != "" {
			txt(t, s.x, s.y+88, 14, rgba(255, 255, 255, 170), 0)
		}
		if s.say != "" && a.now-s.sayT < 2.4 {
			bubble(clip(s.say, 190), s.x, s.y+98, 2, 0)
		} else if turn == i && thinking {
			bubble("", s.x, s.y+98, 2, 1+int(a.now*2.5)%3)
		}
	}
}

// clip shortens a line so a bubble never spills into the next seat.
func clip(s string, w float64) string {
	for txtW(s, 19) > w && len(s) > 4 {
		s = s[:len(s)-2]
	}
	return s
}

func drawPot(pot int64) {
	if pot > 0 {
		chipPile(640, 352, 16, pot)
		otxt("Pot "+fmtN(pot), 640, 394, 26, cWhite, 0)
	}
}

// botStepper draws "- Bots: N +" and returns the new count.
func (a *App) botStepper(x, y float64, n, lo, hi int, on bool) int {
	if a.button("-", x, y, 40, 40, on && n > lo) {
		n--
	}
	pill(fmt.Sprintf("Bots: %d", n), x+105, y+20, 20, rgba(0, 0, 0, 170), cWhite)
	if a.button("+", x+170, y, 40, 40, on && n < hi) {
		n++
	}
	return n
}

var _ = math.Abs
