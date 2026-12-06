package main

import "math"

// Cash is every amount of money in the game. It is a float so a bankroll can grow far past
// what a whole-number type holds; amounts stay whole numbers until they get astronomically big.
type Cash float64

// maxCash only guards against the number type itself running out. Nobody gets here.
const maxCash Cash = 1e300

// idiv and imod are whole-number division and remainder, as money needs them.
func idiv(a, b Cash) Cash { return Cash(math.Trunc(float64(a / b))) }
func imod(a, b Cash) Cash { return Cash(math.Mod(float64(a), float64(b))) }

// whole drops any fraction of a chip.
func whole(f float64) Cash { return Cash(math.Trunc(f)) }

func sumS(xs ...Cash) Cash {
	var t Cash
	for _, x := range xs {
		t += x
	}
	return min(t, maxCash)
}

func mulS(x, m Cash) Cash {
	if x <= 0 || m <= 0 {
		return 0
	}
	return min(x*m, maxCash)
}

// cashF turns a running pot kept as a plain float into money.
func cashF(f float64) Cash { return max(0, min(whole(f), maxCash)) }

// capBal keeps the balance a real number.
func (a *App) capBal() {
	if f := float64(a.bal); math.IsNaN(f) || a.bal > maxCash {
		a.bal = maxCash
	}
}
