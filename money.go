package main

// The bank tops out at nine quintillion. An int64 wraps round to a negative number a little
// past that, so every payout goes through these helpers, which stop at the cap instead.
const maxCash int64 = 9000000000000000000

// sumS adds amounts of money, stopping at the cap.
func sumS(xs ...int64) int64 {
	var t int64
	for _, x := range xs {
		if x > maxCash-t {
			return maxCash
		}
		t += x
	}
	return t
}

// mulS multiplies a stake by a payout, stopping at the cap.
func mulS(x, m int64) int64 {
	if x <= 0 || m <= 0 {
		return 0
	}
	if x > maxCash/m {
		return maxCash
	}
	return x * m
}

// cashF turns a running pot kept as a float back into money.
func cashF(f float64) int64 {
	if f >= float64(maxCash) {
		return maxCash
	}
	if f < 0 {
		return 0
	}
	return int64(f)
}

// capBal keeps the bank at or under the cap, catching a balance that wrapped on the way.
func (a *App) capBal() {
	if a.bal > maxCash || (a.bal < 0 && a.lastBal > maxCash/64) {
		a.bal = maxCash
		a.say("The bank is full: " + fmtN(maxCash) + " is the most there is")
	}
}
