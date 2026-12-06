package main

// Two kinds of money share your table balance (a.bal):
//   blue  = starting money. Handed out when you're broke, can't be spent in the shop.
//   green = real buckaroos (a.bal - a.blue). The only thing the shop takes.
// Bets use blue first. Blue only ever comes back as itself: all profit is paid in green.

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
		a.rret = sumS(a.rret, d)
	}
}

// settle closes out a round: decides how much of what came back is blue again.
func (a *App) settle() {
	st, sb, ret := a.rsb+a.rsg, a.rsb, a.rret
	a.rsb, a.rsg, a.rret = 0, 0, 0
	if st > 0 {
		a.blue += blueBack(sb, st, ret)
	}
	if st > 0 && ret > st {
		a.augWin(ret - st)
	}
	if a.blue > a.bal {
		a.blue = a.bal
	}
	if a.blue < 0 {
		a.blue = 0
	}
}

// blueBack: of `ret` returned on a stake of `st` (of which `sb` was blue), how much is blue.
// Blue never grows: at best the blue stake comes back, every bit of profit is green.
func blueBack(sb, st, ret int64) int64 {
	if ret >= st {
		return sb
	}
	return int64(float64(ret) / float64(st) * float64(sb))
}

// account runs once a frame.
func (a *App) account() {
	a.capBal()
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
