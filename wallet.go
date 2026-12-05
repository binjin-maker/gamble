package main

// Two kinds of money share your table balance (a.bal):
//   blue  = starting money. Handed out when you're broke, can't be spent in the shop.
//   green = real buckaroos (a.bal - a.blue). The only thing the shop takes.
// Bets use blue first. When a round you staked with blue wins, half of that profit
// is paid out as green (all of it once you're under 250 blue).

const blueKeepAll = 250

func (a *App) green() int64 { return a.bal - a.blue }

// track watches the balance move during a round and remembers what was staked and returned.
func (a *App) track() {
	d := a.bal - a.lastBal
	a.lastBal = a.bal
	switch {
	case d < 0:
		b := min(a.blue, -d)
		a.blue -= b
		a.rsb += b
		a.rsg += -d - b
	case d > 0:
		a.rret += d
	}
}

// settle closes out a round: decides how much of what came back is blue again.
func (a *App) settle() {
	st, sb, ret := a.rsb+a.rsg, a.rsb, a.rret
	a.rsb, a.rsg, a.rret = 0, 0, 0
	if st > 0 {
		a.blue += blueBack(a.blue+sb, sb, st, ret)
	}
	if a.blue > a.bal {
		a.blue = a.bal
	}
	if a.blue < 0 {
		a.blue = 0
	}
}

// blueBack: of `ret` returned on a stake of `st` (of which `sb` was blue), how much is blue.
// had = blue you held going into the round.
func blueBack(had, sb, st, ret int64) int64 {
	if ret <= st {
		return ret * sb / st // losses and pushes come back in the same mix they went in
	}
	profit := (ret - st) * sb / st // the part of the profit earned by blue chips
	toGreen := profit / 2
	if had < blueKeepAll {
		toGreen = profit
	}
	return sb + profit - toGreen
}

// account runs once a frame.
func (a *App) account() {
	switch a.scene.(type) {
	case *Menu, *Shop:
		// nothing is staked here; shop spending is green only
		a.lastBal = a.bal
		if a.blue > a.bal {
			a.blue = a.bal
		}
		return
	}
	a.track()
	if a.scene.Idle() && (a.rsb+a.rsg > 0 || a.rret > 0) {
		a.settle()
	}
}
