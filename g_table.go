package main

import (
	"fmt"
	"image"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

type ChipSel struct {
	d     int64
	slots []traySlot
}

func (c *ChipSel) pos() (float64, float64) {
	for _, t := range c.slots {
		if t.d == c.d {
			return t.x, t.y - 6
		}
	}
	return 62, 656
}

func (c *ChipSel) ui(a *App, total int64) {
	otxt("On table: "+fmtN(total), 34, 598, 30, cWhite, -1)
	c.slots = tray(sumS(a.bal, total))
	have := false
	for _, t := range c.slots {
		have = have || t.d == c.d
	}
	if c.d > a.bal || !have {
		c.d = c.slots[0].d
		for _, t := range c.slots {
			if t.d <= a.bal {
				c.d = t.d
			}
		}
	}
	for _, t := range c.slots {
		x, y, d := t.x, t.y, t.d
		if d > a.bal {
			chipGrey(x, y, t.r, d)
			continue
		}
		hov := math.Hypot(a.mx-x, a.my-y) < t.r+1
		if d == c.d {
			y -= 6
			sprite(fmt.Sprint("selring", t.r), x-32, y-32, 64, 64, func() { circle(32, 32, t.r+4, cGold) })
		}
		chip(x, y, t.r, d, true)
		if hov && a.click {
			c.d = d
			sfx("chip")
		}
	}
}

// ---------- Roulette ----------

var wheelOrder = []int{0, 32, 15, 19, 4, 21, 2, 25, 17, 34, 6, 27, 13, 36, 11, 30, 8, 23, 10, 5, 24, 16, 33, 1, 20, 14, 31, 9, 22, 18, 29, 7, 28, 12, 35, 3, 26}
var redNums = map[int]bool{1: true, 3: true, 5: true, 7: true, 9: true, 12: true, 14: true, 16: true, 18: true, 19: true, 21: true, 23: true, 25: true, 27: true, 30: true, 32: true, 34: true, 36: true}

func numCol(n int) col {
	switch {
	case n == 0:
		return rgb(20, 140, 50)
	case redNums[n]:
		return rgb(190, 20, 20)
	}
	return rgb(22, 22, 22)
}

type Roulette struct {
	sel      ChipSel
	bets     map[int]int64
	last     map[int]int64
	spinning bool
	t0       float64
	res      int
	wAng     float64
	hist     []int
	msg      string
	msgC     col
	shown    int
	tickI    int
	vis      map[int]int64
}

func newRoulette(a *App) Scene {
	return &Roulette{sel: ChipSel{d: 5}, bets: map[int]int64{}, vis: map[int]int64{}, shown: -1}
}
func (g *Roulette) Idle() bool { return !g.spinning && g.total() == 0 }

func (g *Roulette) total() (t int64) {
	for _, v := range g.bets {
		t += v
	}
	return
}

const rlX, rlY, rlW, rlH = 540.0, 130.0, 52.0, 62.0

func rlCell(id int) (x, y, w, h float64) {
	switch {
	case id == 0:
		return rlX - 50, rlY, 50, rlH * 3
	case id <= 36:
		return rlX + float64((id-1)/3)*rlW, rlY + float64(2-(id-1)%3)*rlH, rlW, rlH
	case id <= 39:
		return rlX + 12*rlW, rlY + float64(id-37)*rlH, 60, rlH
	case id <= 42:
		return rlX + float64(id-40)*4*rlW, rlY + 3*rlH, 4 * rlW, 50
	}
	return rlX + float64(id-43)*2*rlW, rlY + 3*rlH + 50, 2 * rlW, 50
}

func rlWins(id, n int) bool {
	switch {
	case id <= 36:
		return n == id
	case n == 0:
		return false
	case id == 37:
		return n%3 == 0
	case id == 38:
		return n%3 == 2
	case id == 39:
		return n%3 == 1
	case id <= 42:
		return (n-1)/12 == id-40
	case id == 43:
		return n <= 18
	case id == 44:
		return n%2 == 0
	case id == 45:
		return redNums[n]
	case id == 46:
		return !redNums[n]
	case id == 47:
		return n%2 == 1
	}
	return n >= 19
}

func rlMult(id int) int64 {
	switch {
	case id <= 36:
		return 36
	case id <= 42:
		return 3
	}
	return 2
}

var rlLabels = []string{"2 to 1", "2 to 1", "2 to 1", "1st 12", "2nd 12", "3rd 12", "1-18", "EVEN", "RED", "BLACK", "ODD", "19-36"}

func (g *Roulette) Frame(a *App) {
	if a.topBar("Roulette") {
		a.setScene(a.menu)
		return
	}
	const T = 5.5
	e := 1.0
	if g.spinning {
		e = (a.now - g.t0) / T
	}
	g.wAng += a.dt * (0.35 + 1.6*math.Pow(1-math.Min(e, 1), 2))
	g.wheel(a, 250, 330, 195, e)
	if g.spinning && e >= 1 {
		g.resolve(a)
	}

	open := !g.spinning
	spriteAbs("rlgrid", 484, 124, 740, 300, func() {
		for id := 0; id <= 48; id++ {
			x, y, w, h := rlCell(id)
			c := rgb(10, 95, 35)
			if id <= 36 {
				c = numCol(id)
			} else if id == 45 {
				c = rgb(190, 20, 20)
			} else if id == 46 {
				c = rgb(22, 22, 22)
			}
			rect(x, y, w, h, c)
			rrectS(x, y, w, h, 0, 2, rgb(230, 230, 230))
			if id <= 36 {
				otxtRaw(fmt.Sprint(id), x+w/2, y+h/2, 24, cWhite, 0)
			} else {
				sz := 20.0
				if id <= 39 {
					sz = 16
				}
				otxtRaw(rlLabels[id-37], x+w/2, y+h/2, sz, cWhite, 0)
			}
		}
	})
	for id := 0; id <= 48; id++ {
		x, y, w, h := rlCell(id)
		hov := open && a.hot(x, y, w, h)
		if hov {
			rect(x, y, w, h, rgba(255, 255, 255, 50))
		}
		if g.shown >= 0 && !g.spinning && rlWins(id, g.shown) && int(a.now*3)%2 == 0 {
			rect(x, y, w, h, rgba(255, 230, 80, 90))
		}
		if g.vis[id] > g.bets[id] {
			g.vis[id] = g.bets[id]
		}
		if v := g.vis[id]; v > 0 {
			if id >= 1 && id <= 36 {
				chipStack(x+w/2, y+h/2-2, 13, v)
				pill(fmtN(v), x+w/2, y+h-10, 13, rgba(0, 0, 0, 200), cWhite)
			} else {
				chipStack(x+w-16, y+h/2+2, 12, v)
				pill(fmtN(v), x+w-16, y+h-9, 12, rgba(0, 0, 0, 200), cWhite)
			}
		}
		if hov && a.click {
			if a.bal >= g.sel.d {
				d := g.sel.d
				a.bal -= d
				g.bets[id] += d
				g.msg = ""
				sx, sy := g.sel.pos()
				a.fly(d, sx, sy, x+w/2, y+h/2, 29, 13, 0, func() { g.vis[id] += d; sfx("chip") })
			} else {
				a.say("Not enough buckaroos for that chip")
			}
		}
	}
	for i := 0; i < len(g.hist) && i < 12; i++ {
		n := g.hist[len(g.hist)-1-i]
		x := 520 + float64(i)*56
		r := 20.0
		if i == 0 {
			r = 24
		}
		sprite(fmt.Sprint("rlh|", n, r), x-r-2, 470-r-2, 2*r+4, 2*r+4, func() {
			circle(r+2, r+2, r, numCol(n))
			ring(r+2, r+2, r, 2, cWhite)
			otxtRaw(fmt.Sprint(n), r+2, r+2, r*0.85, cWhite, 0)
		})
	}
	banner(g.msg, 545, 34, g.msgC)
	g.sel.ui(a, g.total())
	if a.button("Clear", 372, 578, 92, 40, open && g.total() > 0) {
		a.bal += g.total()
		g.bets = map[int]int64{}
	}
	var lt int64
	for _, v := range g.last {
		lt += v
	}
	if a.button("Rebet", 640, 636, 200, 64, open && g.total() == 0 && lt > 0 && lt <= a.bal) {
		a.bal -= lt
		n := 0.0
		sx, sy := g.sel.pos()
		for k, v := range g.last {
			g.bets[k] = v
			x, y, w, h := rlCell(k)
			a.fly(pileCols(v)[0].d, sx, sy, x+w/2, y+h/2, 29, 13, n*0.05, func() { g.vis[k] = v; sfx("chip") })
			n++
		}
	}
	if a.button("Spin", 900, 636, 220, 64, open && g.total() > 0) {
		g.spinning, g.t0, g.res, g.msg, g.shown = true, a.now, rand.Intn(37), "", -1
		for k := luckTries(); k > 0 && g.net(g.res) < 0; k-- {
			if n := rand.Intn(37); g.net(n) > g.net(g.res) {
				g.res = n
			}
		}
	}
}

// net is what the table would win or lose you if the ball landed on n.
func (g *Roulette) net(n int) (v int64) {
	for id, b := range g.bets {
		v -= b
		if rlWins(id, n) {
			v += b * rlMult(id)
		}
	}
	return
}

func (g *Roulette) resolve(a *App) {
	g.spinning = false
	n := g.res
	g.shown = n
	g.hist = append(g.hist, n)
	var ret, wag int64
	for id, v := range g.bets {
		wag += v
		if rlWins(id, n) {
			ret = sumS(ret, mulS(v, rlMult(id)))
		}
	}
	a.bal += ret
	g.last, g.bets = g.bets, map[int]int64{}
	cn := "Black"
	if n == 0 {
		cn = "Green"
	} else if redNums[n] {
		cn = "Red"
	}
	m, c := netMsg(ret - wag)
	g.msg, g.msgC = fmt.Sprintf("%d %s - %s", n, cn, m), c
	a.outcome(ret - wag)
}

func wheelRaw(cx, cy, R float64) {
	circle(cx, cy, R, rgb(92, 52, 20))
	ring(cx, cy, R-3, 4, rgb(200, 160, 60))
	circle(cx, cy, R*0.88, rgb(58, 32, 12))
	seg := 2 * math.Pi / 37
	for i, n := range wheelOrder {
		am := float64(i) * seg
		wedge(cx, cy, R*0.4, R*0.77, am-seg/2, am+seg/2, numCol(n))
	}
	for i, n := range wheelOrder {
		am := float64(i) * seg
		line(cx+R*0.4*math.Cos(am-seg/2), cy+R*0.4*math.Sin(am-seg/2), cx+R*0.77*math.Cos(am-seg/2), cy+R*0.77*math.Sin(am-seg/2), 1.5, rgb(210, 180, 90))
		txtRot(fmt.Sprint(n), cx+R*0.68*math.Cos(am), cy+R*0.68*math.Sin(am), R*0.085, cWhite, am+math.Pi/2)
	}
	ring(cx, cy, R*0.77, 2.5, rgb(210, 180, 90))
	ring(cx, cy, R*0.58, 1.5, rgb(210, 180, 90))
	circle(cx, cy, R*0.4, rgb(120, 70, 28))
	ring(cx, cy, R*0.4, 3, rgb(210, 180, 90))
	for i := 0; i < 4; i++ {
		an := float64(i) * math.Pi / 2
		line(cx, cy, cx+R*0.36*math.Cos(an), cy+R*0.36*math.Sin(an), 5, rgb(210, 180, 90))
	}
	circle(cx, cy, R*0.1, rgb(230, 200, 100))
}

func (g *Roulette) wheel(a *App, cx, cy, R, e float64) {
	sprite("wheelsh", cx-R-8, cy-R-4, 2*R+16, 2*R+20, func() { circle(R+8, R+10, R+4, rgba(0, 0, 0, 90)) })
	spriteRot("wheel", cx, cy, 2*R+8, 2*R+8, g.wAng, func() { wheelRaw(R+4, R+4, R) })
	seg := 2 * math.Pi / 37
	if g.shown >= 0 && !g.spinning {
		sprite(fmt.Sprint("rlres|", g.shown), cx-50, cy-50, 100, 100, func() {
			circle(50, 50, R*0.22, numCol(g.shown))
			ring(50, 50, R*0.22, 3, cWhite)
			otxtRaw(fmt.Sprint(g.shown), 50, 50, R*0.2, cWhite, 0)
		})
	}
	if !g.spinning && g.shown < 0 {
		return
	}
	idx := 0
	for i, n := range wheelOrder {
		if n == g.res {
			idx = i
		}
	}
	ee := math.Min(e, 1)
	rel := -34 * math.Pow(1-ee, 2.4)
	ba := g.wAng + float64(idx)*seg + rel
	br := R * 0.825
	if ee > 0.72 {
		k := math.Min(1, (ee-0.72)/0.2)
		br = R * (0.825 - 0.335*k + 0.03*math.Sin(k*math.Pi*3)*(1-k))
	}
	if g.spinning {
		if ti := int(rel / seg); ti != g.tickI && ee > 0.45 {
			g.tickI = ti
			sfx("tick")
		}
	}
	bx, by := cx+br*math.Cos(ba), cy+br*math.Sin(ba)
	sprite("ball", bx-10, by-10, 22, 24, func() {
		circle(11.5, 12.5, 7.5, rgba(0, 0, 0, 110))
		circle(10, 10, 7.5, rgb(245, 245, 245))
		circle(8, 8, 2.5, cWhite)
	})
}

// ---------- Craps ----------

type Craps struct {
	sel     ChipSel
	bets    [5]int64 // pass, dont, field, any7, anycraps
	point   int
	d       [2]int
	rolling bool
	t0      float64
	msg     string
	msgC    col
	rot     [2]float64
	vis     [5]int64
}

func newCraps(a *App) Scene { return &Craps{sel: ChipSel{d: 5}, d: [2]int{3, 4}} }
func (g *Craps) Idle() bool {
	return !g.rolling && g.total() == 0
}
func (g *Craps) total() (t int64) {
	for _, v := range g.bets {
		t += v
	}
	return
}

var crZones = [5][4]float64{{250, 478, 780, 62}, {250, 408, 780, 60}, {250, 300, 500, 98}, {762, 300, 128, 98}, {902, 300, 128, 98}}

func (g *Craps) Frame(a *App) {
	if a.topBar("Craps") {
		a.setScene(a.menu)
		return
	}
	spriteAbs(fmt.Sprint("craps|", g.point), 224, 90, 832, 476, func() {
		rrect(230, 96, 820, 464, 24, rgba(0, 40, 12, 120))
		rrectS(230, 96, 820, 464, 24, 3, rgb(230, 200, 90))
		pts := []int{4, 5, 6, 8, 9, 10}
		for i, p := range pts {
			x := 370 + float64(i)*100
			rrectS(x, 112, 92, 70, 6, 2, cWhite)
			otxtRaw(fmt.Sprint(p), x+46, 147, 36, cGold, 0)
			if g.point == p {
				circle(x+72, 128, 17, cWhite)
				ring(x+72, 128, 17, 2, cBlack)
				txt("ON", x+72, 128, 15, cBlack, 0)
			}
		}
		if g.point == 0 {
			circle(310, 147, 26, rgb(20, 20, 20))
			ring(310, 147, 26, 2, cWhite)
			txt("OFF", 310, 147, 18, cWhite, 0)
		} else {
			txt("POINT", 310, 147, 20, cWhite, 0)
		}
		names := []string{"PASS LINE", "DON'T PASS  ·  BAR 12", "FIELD", "ANY 7", "ANY CRAPS"}
		subs := []string{"", "", "3 · 4 · 9 · 10 · 11 pay 1:1     2 pays 2:1     12 pays 3:1", "4 to 1", "7 to 1"}
		for i, z := range crZones {
			rrectS(z[0], z[1], z[2], z[3], 8, 2.5, cWhite)
			sz := 30.0
			if i >= 3 {
				sz = 21
			}
			ty := z[1] + z[3]/2
			if subs[i] != "" {
				ty -= 14
				txt(subs[i], z[0]+z[2]/2, z[1]+z[3]/2+22, 16, cWhite, 0)
			}
			otxtRaw(names[i], z[0]+z[2]/2, ty, sz, cGold, 0)
		}
	})
	open := !g.rolling
	for i, z := range crZones {
		can := open && (i >= 2 || g.point == 0)
		hov := can && a.hot(z[0], z[1], z[2], z[3])
		if hov {
			rect(z[0]+3, z[1]+3, z[2]-6, z[3]-6, rgba(255, 255, 255, 40))
		}
		cx := z[0] + z[2] - 46
		if i >= 3 {
			cx = z[0] + z[2] - 24
		}
		if g.vis[i] > g.bets[i] {
			g.vis[i] = g.bets[i]
		}
		if g.vis[i] > 0 {
			chipStack(cx, z[1]+z[3]/2, 14, g.vis[i])
			pill(fmtN(g.vis[i]), cx, z[1]+z[3]-11, 13, rgba(0, 0, 0, 200), cWhite)
		}
		if hov && a.click {
			if a.bal >= g.sel.d {
				d := g.sel.d
				a.bal -= d
				g.bets[i] += d
				sx, sy := g.sel.pos()
				a.fly(d, sx, sy, cx, z[1]+z[3]/2, 29, 14, 0, func() { g.vis[i] += d; sfx("chip") })
			} else {
				a.say("Not enough buckaroos for that chip")
			}
		}
	}
	// dice
	for i := 0; i < 2; i++ {
		x, y, n, rot := 590+float64(i)*100, 240.0, g.d[i], g.rot[i]
		if g.rolling {
			t := a.now - g.t0
			n = 1 + int(a.now*17+float64(i)*3.3)%6
			rot = t*9*(1.2-float64(i)*0.5) + float64(i)
			y -= math.Abs(math.Sin(t*9+float64(i))) * 34 * (1 - t/0.9)
			x += (t - 0.9) * 60 * (float64(i)*2 - 1)
		}
		die(x, y, 66, n, rot)
	}
	if g.rolling && a.now-g.t0 > 0.9 {
		g.resolve(a)
	}
	banner(g.msg, 590, 30, g.msgC)
	g.sel.ui(a, g.total())
	var ret int64
	if g.point == 0 {
		ret = g.total()
	} else {
		ret = g.bets[2] + g.bets[3] + g.bets[4]
	}
	if a.button("Clear", 372, 578, 92, 40, open && ret > 0) {
		a.bal += ret
		if g.point == 0 {
			g.bets[0], g.bets[1] = 0, 0
		}
		g.bets[2], g.bets[3], g.bets[4] = 0, 0, 0
	}
	if a.button("Roll", 900, 636, 220, 64, open && g.total() > 0) {
		g.rolling, g.t0, g.msg = true, a.now, ""
		g.d = [2]int{1 + rand.Intn(6), 1 + rand.Intn(6)}
		for k := luckTries(); k > 0 && g.net(g.d[0]+g.d[1]) < 0; k-- {
			if d := [2]int{1 + rand.Intn(6), 1 + rand.Intn(6)}; g.net(d[0]+d[1]) > g.net(g.d[0]+g.d[1]) {
				g.d = d
			}
		}
		g.rot = [2]float64{rand.Float64()*0.5 - 0.25, rand.Float64()*0.5 - 0.25}
		sfx("dice")
	}
}

// net is what a roll totalling s would win or lose you with the bets as they stand.
func (g *Craps) net(s int) (n int64) {
	w := func(i int, mult int64) {
		if mult > 0 {
			n += g.bets[i] * (mult - 1)
		} else {
			n -= g.bets[i]
		}
	}
	switch s {
	case 3, 4, 9, 10, 11:
		w(2, 2)
	case 2:
		w(2, 3)
	case 12:
		w(2, 4)
	default:
		w(2, 0)
	}
	if s == 7 {
		w(3, 5)
	} else {
		w(3, 0)
	}
	if s == 2 || s == 3 || s == 12 {
		w(4, 8)
	} else {
		w(4, 0)
	}
	switch {
	case g.point == 0 && (s == 7 || s == 11), g.point != 0 && s == g.point:
		w(0, 2)
		w(1, 0)
	case g.point == 0 && (s == 2 || s == 3), g.point != 0 && s == 7:
		w(0, 0)
		w(1, 2)
	case g.point == 0 && s == 12:
		w(0, 0)
	}
	return
}

func (g *Craps) resolve(a *App) {
	g.rolling = false
	s := g.d[0] + g.d[1]
	var ret, lost int64
	pay := func(i int, mult int64) {
		if mult > 0 {
			ret = sumS(ret, mulS(g.bets[i], mult))
			lost -= mulS(g.bets[i], mult-1)
		} else {
			lost += g.bets[i]
		}
		g.bets[i] = 0
	}
	switch s {
	case 3, 4, 9, 10, 11:
		pay(2, 2)
	case 2:
		pay(2, 3)
	case 12:
		pay(2, 4)
	default:
		pay(2, 0)
	}
	if s == 7 {
		pay(3, 5)
	} else {
		pay(3, 0)
	}
	if s == 2 || s == 3 || s == 12 {
		pay(4, 8)
	} else {
		pay(4, 0)
	}
	desc := fmt.Sprintf("Rolled %d", s)
	if g.point == 0 {
		switch s {
		case 7, 11:
			pay(0, 2)
			pay(1, 0)
			desc += " - natural!"
		case 2, 3:
			pay(0, 0)
			pay(1, 2)
			desc += " - craps"
		case 12:
			pay(0, 0)
			pay(1, 1)
			desc += " - craps"
		default:
			g.point = s
			desc += fmt.Sprintf(" - point is %d", s)
		}
	} else if s == g.point {
		pay(0, 2)
		pay(1, 0)
		g.point = 0
		desc += " - point made!"
	} else if s == 7 {
		pay(0, 0)
		pay(1, 2)
		g.point = 0
		desc += " - seven out"
	}
	a.bal += ret
	net := -lost
	g.msgC = cWhite
	if net > 0 {
		desc += "  ·  +" + fmtN(net)
		g.msgC = cGold
	} else if net < 0 {
		desc += "  ·  -" + fmtN(-net)
		g.msgC = rgb(255, 170, 170)
	}
	g.msg = desc
	a.outcome(net)
}

// ---------- Keno ----------

var kenoPay = map[int]map[int]int64{
	1: {1: 3}, 2: {2: 12}, 3: {2: 2, 3: 45}, 4: {2: 1, 3: 5, 4: 150}, 5: {3: 3, 4: 20, 5: 600},
	6: {3: 1, 4: 8, 5: 90, 6: 1600}, 7: {3: 1, 4: 2, 5: 22, 6: 400, 7: 7000},
	8: {4: 2, 5: 12, 6: 100, 7: 1500, 8: 25000}, 9: {4: 1, 5: 6, 6: 45, 7: 320, 8: 5000, 9: 50000},
	10: {0: 2, 5: 3, 6: 25, 7: 140, 8: 1000, 9: 5000, 10: 100000},
}

type Keno struct {
	bet   BetSel
	pick  [81]bool
	drawn [81]bool
	nd    int
	phase int
	msg   string
	msgC  col
	wag   int64
}

func newKeno(a *App) Scene {
	g := &Keno{bet: BetSel{}}
	g.bet.at(330, 600, 13, "")
	return g
}
func (g *Keno) Idle() bool { return g.phase == 0 }

func (g *Keno) count() (picks, hits int) {
	for i := 1; i <= 80; i++ {
		if g.pick[i] {
			picks++
			if g.drawn[i] {
				hits++
			}
		}
	}
	return
}

func (g *Keno) Frame(a *App) {
	if a.topBar("Keno") {
		a.setScene(a.menu)
		return
	}
	idle := g.phase == 0 && !a.busy()
	picks, hits := g.count()
	for i := 1; i <= 80; i++ {
		x, y := 50+float64((i-1)%10)*64, 96+float64((i-1)/10)*58
		st := 0
		switch {
		case g.pick[i] && g.drawn[i]:
			st = 3
		case g.drawn[i]:
			st = 2
		case g.pick[i]:
			st = 1
		}
		hov := idle && a.hot(x, y, 60, 54)
		sprite(fmt.Sprint("kn|", i, st, hov), x-2, y-2, 64, 58, func() {
			c, tc := []col{rgba(0, 0, 0, 80), rgb(30, 130, 60), rgb(40, 80, 170), cGold}[st], col(cWhite)
			if st == 3 {
				tc = cBlack
			}
			rrect(2, 2, 60, 54, 8, c)
			if g.pick[i] {
				rrectS(2, 2, 60, 54, 8, 3, cGold)
			} else if hov {
				rrectS(2, 2, 60, 54, 8, 2, cWhite)
			}
			txt(fmt.Sprint(i), 32, 29, 24, tc, 0)
		})
		if hov && a.click {
			if g.nd > 0 {
				g.drawn, g.nd, g.msg = [81]bool{}, 0, ""
			}
			if g.pick[i] {
				g.pick[i] = false
			} else if picks < 10 {
				g.pick[i] = true
			} else {
				a.say("10 picks max")
			}
			sfx("click")
		}
	}
	sprite("knpanel", 720, 96, 520, 462, func() { rrect(0, 0, 520, 462, 12, rgba(0, 0, 0, 90)) })
	if picks == 0 {
		otxt("Pick 1 to 10 numbers", 980, 290, 30, cWhite, 0)
		txt("20 balls are drawn. More hits, more buckaroos.", 980, 335, 18, cWhite, 0)
	} else {
		otxt(fmt.Sprintf("%d SPOT PAYS", picks), 980, 126, 28, cGold, 0)
		txt("HITS", 820, 164, 18, cGrey, 0)
		txt("PAYS", 1130, 164, 18, cGrey, 0)
		row := 0
		b := g.bet.amt
		if g.phase != 0 {
			b = g.wag
		}
		for h := 0; h <= picks; h++ {
			p, ok := kenoPay[picks][h]
			if !ok {
				continue
			}
			y := 198 + float64(row)*38
			c := col(cWhite)
			if g.nd == 20 && h == hits {
				rect(740, y-17, 480, 34, rgb(190, 30, 30))
				c = cGold
			}
			txt(fmt.Sprint(h), 820, y, 24, c, 0)
			txt(fmtN(p*b), 1130, y, 24, c, 0)
			row++
		}
		if g.nd > 0 {
			otxt(fmt.Sprintf("Drawn %d / 20    Hits: %d", g.nd, hits), 980, 520, 24, cWhite, 0)
		}
	}
	banner(g.msg, 590, 30, g.msgC)
	g.bet.ui(a, idle)
	if a.button("Quick Pick", 490, 636, 190, 64, idle) {
		g.pick, g.drawn, g.nd, g.msg = [81]bool{}, [81]bool{}, 0, ""
		for _, n := range rand.Perm(80)[:10] {
			g.pick[n+1] = true
		}
	}
	if a.button("Wipe", 694, 636, 150, 64, idle && picks > 0) {
		g.pick, g.drawn, g.nd, g.msg = [81]bool{}, [81]bool{}, 0, ""
	}
	if a.button("Play", 900, 636, 220, 64, idle && picks > 0 && g.bet.ok(a)) {
		g.wag = g.bet.amt
		a.bal -= g.wag
		g.drawn, g.nd, g.msg, g.phase = [81]bool{}, 0, "", 1
		draw := rand.Perm(80)[:20]
		hitsOf := func(d []int) (h int) {
			for _, n := range d {
				if g.pick[n+1] {
					h++
				}
			}
			return
		}
		for k := luckTries(); k > 0 && kenoPay[picks][hitsOf(draw)] == 0; k-- {
			if d := rand.Perm(80)[:20]; kenoPay[picks][hitsOf(d)] > 0 {
				draw = d
			}
		}
		for _, n := range draw {
			a.after(0.11, func() {
				g.drawn[n+1] = true
				g.nd++
				if g.pick[n+1] {
					sfx("chip")
				} else {
					sfx("tick")
				}
			})
		}
		a.after(0.4, func() {
			p, h := g.count()
			ret := mulS(g.wag, kenoPay[p][h])
			a.bal += ret
			if ret == g.wag {
				g.msg, g.msgC = fmt.Sprintf("%d hits - bet back", h), cWhite
			} else if ret > 0 {
				g.msg, g.msgC = fmt.Sprintf("%d hits - you win %s!", h, fmtN(ret-g.wag)), cGold
			} else {
				g.msg, g.msgC = fmt.Sprintf("%d hits - no win", h), rgb(255, 170, 170)
			}
			a.outcome(ret - g.wag)
			g.phase = 0
		})
	}
}

// ---------- Slots ----------

var slotW = []int{4, 6, 5, 4, 3, 2, 1}
var slotPay = []int64{10, 6, 10, 20, 40, 100, 300}

type Slots struct {
	bet      BetSel
	strip    [3][]int
	pos      [3]float64
	from, to [3]float64
	t0       float64
	spinning bool
	msg      string
	msgC     col
	wag      int64
	won      bool
	tick     [3]int
}

func newSlots(a *App) Scene {
	g := &Slots{bet: BetSel{}}
	for r := 0; r < 3; r++ {
		for s, w := range slotW {
			for i := 0; i < w; i++ {
				g.strip[r] = append(g.strip[r], s)
			}
		}
		rn := rand.New(rand.NewSource(int64(r) + 11))
		rn.Shuffle(len(g.strip[r]), func(i, j int) { g.strip[r][i], g.strip[r][j] = g.strip[r][j], g.strip[r][i] })
		g.pos[r] = float64(rand.Intn(25))
	}
	return g
}
func (g *Slots) Idle() bool { return !g.spinning }

func drawSym(s int, cx, cy, z float64) {
	sprite(fmt.Sprint("sym|", s, z), cx-z/2, cy-z/2, z, z, func() { symRaw(s, z/2, z/2, z) })
}

func symRaw(s int, cx, cy, z float64) {
	switch s {
	case 0: // cherry
		line(cx-z*0.2, cy+z*0.12, cx+z*0.12, cy-z*0.38, z*0.05, rgb(40, 130, 40))
		line(cx+z*0.22, cy+z*0.16, cx+z*0.12, cy-z*0.38, z*0.05, rgb(40, 130, 40))
		poly(rgb(50, 160, 50), cx+z*0.12, cy-z*0.38, cx+z*0.36, cy-z*0.42, cx+z*0.26, cy-z*0.26)
		circle(cx-z*0.2, cy+z*0.2, z*0.2, rgb(200, 15, 30))
		circle(cx+z*0.22, cy+z*0.24, z*0.2, rgb(220, 20, 40))
		circle(cx-z*0.26, cy+z*0.13, z*0.05, rgba(255, 255, 255, 200))
		circle(cx+z*0.16, cy+z*0.17, z*0.05, rgba(255, 255, 255, 200))
	case 1: // orange
		circle(cx, cy+z*0.04, z*0.33, rgb(245, 140, 10))
		circle(cx-z*0.1, cy-z*0.08, z*0.08, rgba(255, 255, 255, 110))
		poly(rgb(50, 160, 50), cx, cy-z*0.27, cx+z*0.22, cy-z*0.42, cx+z*0.16, cy-z*0.22)
	case 2: // bell
		g := rgb(245, 195, 30)
		circle(cx, cy+z*0.3, z*0.09, rgb(150, 100, 10))
		circle(cx, cy-z*0.34, z*0.07, g)
		circle(cx, cy-z*0.08, z*0.24, g)
		poly(g, cx-z*0.24, cy-z*0.08, cx+z*0.24, cy-z*0.08, cx+z*0.38, cy+z*0.24, cx-z*0.38, cy+z*0.24)
		rrect(cx-z*0.4, cy+z*0.18, z*0.8, z*0.09, z*0.04, rgb(215, 160, 15))
	case 3: // bar
		rrect(cx-z*0.42, cy-z*0.19, z*0.84, z*0.38, z*0.06, rgb(20, 20, 20))
		rrectS(cx-z*0.42, cy-z*0.19, z*0.84, z*0.38, z*0.06, z*0.04, cGold)
		txt("BAR", cx, cy, z*0.3, cWhite, 0)
	case 4:
		star(cx, cy+z*0.02, z*0.42, rgb(200, 140, 0))
		star(cx, cy+z*0.02, z*0.34, rgb(255, 215, 40))
	case 5:
		otxtRaw("7", cx, cy, z*0.85, rgb(225, 25, 25), 0)
	case 6: // diamond
		poly(rgb(60, 190, 240), cx-z*0.4, cy-z*0.1, cx-z*0.22, cy-z*0.32, cx+z*0.22, cy-z*0.32, cx+z*0.4, cy-z*0.1, cx, cy+z*0.4)
		poly(rgb(150, 225, 255), cx-z*0.22, cy-z*0.32, cx+z*0.22, cy-z*0.32, cx+z*0.12, cy-z*0.1, cx-z*0.12, cy-z*0.1)
		poly(rgb(110, 210, 250), cx-z*0.12, cy-z*0.1, cx+z*0.12, cy-z*0.1, cx, cy+z*0.4)
		line(cx-z*0.4, cy-z*0.1, cx+z*0.4, cy-z*0.1, z*0.02, rgb(30, 120, 190))
	}
}

func (g *Slots) Frame(a *App) {
	if a.topBar("Slots") {
		a.setScene(a.menu)
		return
	}
	spriteAbs("slotcab", 322, 100, 930, 460, func() {
		rrect(322, 100, 596, 456, 26, rgb(120, 10, 10))
		rrect(330, 108, 580, 440, 20, rgb(190, 25, 25))
		rrectS(330, 108, 580, 440, 20, 4, cGold)
		otxtRaw("LUCKY BUCKAROO", 620, 140, 30, cGold, 0)
		for r := 0; r < 3; r++ {
			rrect(348+float64(r)*182, 176, 180, 348, 10, rgb(90, 60, 10))
		}
		rrect(950, 100, 300, 456, 12, rgba(0, 0, 0, 100))
		otxtRaw("PAYS", 1100, 126, 24, cGold, 0)
		for i := 6; i >= 0; i-- {
			y := 168 + float64(6-i)*42
			for k := 0; k < 3; k++ {
				symRaw(i, 990+float64(k)*40, y, 38)
			}
			txt("x"+fmt.Sprint(slotPay[i]), 1220, y, 24, cWhite, 1)
		}
		symRaw(0, 990, 462, 38)
		symRaw(0, 1030, 462, 38)
		txt("x3", 1220, 462, 24, cWhite, 1)
		symRaw(0, 990, 504, 38)
		txt("x1", 1220, 504, 24, cWhite, 1)
		txt("center line only", 1100, 538, 15, cGrey, 0)
	})
	const cy, rowH = 350.0, 112.0
	for r := 0; r < 3; r++ {
		x := 352 + float64(r)*182
		if g.spinning {
			d := 1.3 + 0.55*float64(r)
			t := (a.now - g.t0) / d
			g.pos[r] = g.from[r] + (g.to[r]-g.from[r])*ease(t)
			if ti := int(g.pos[r]); ti != g.tick[r] && t < 1 {
				g.tick[r] = ti
				if r == 0 || t > 0.6 {
					sfx("tick")
				}
			}
		}
		rect(x, 180, 172, 340, rgb(250, 250, 245))
		clip := scr.SubImage(image.Rect(int(X(x)), int(Y(180)), int(X(x+172)), int(Y(520)))).(*ebiten.Image)
		ps := scr
		scr = clip
		base := int(math.Floor(g.pos[r]))
		n := len(g.strip[r])
		for j := -2; j <= 3; j++ {
			k := base + j
			y := cy + (g.pos[r]-float64(k))*rowH
			drawSym(g.strip[r][((k%n)+n)%n], x+86, y, 100)
		}
		scr = ps
		rect(x, 180, 172, 46, rgba(0, 0, 0, 50))
		rect(x, 474, 172, 46, rgba(0, 0, 0, 50))
	}
	lc := rgba(255, 215, 0, 200)
	if g.won && int(a.now*4)%2 == 0 {
		lc = cWhite
	}
	rect(340, cy-1.5, 560, 3, lc)
	sprite("slotarrows", 330, cy-16, 580, 32, func() {
		poly(cGold, 2, 2, 22, 16, 2, 30)
		poly(cGold, 578, 2, 558, 16, 578, 30)
	})
	if g.spinning && a.now-g.t0 > 1.3+0.55*2+0.05 {
		g.resolve(a)
	}
	banner(g.msg, 590, 32, g.msgC)
	g.bet.ui(a, !g.spinning)
	if a.button("Spin", 900, 636, 220, 64, !g.spinning && g.bet.ok(a)) {
		g.wag = g.bet.amt
		a.bal -= g.wag
		g.spinning, g.t0, g.msg, g.won = true, a.now, "", false
		for r := 0; r < 3; r++ {
			n := float64(len(g.strip[r]))
			g.from[r] = math.Mod(g.pos[r], n)
			g.pos[r] = g.from[r]
			g.to[r] = n*float64(2+r) + float64(rand.Intn(int(n)))
		}
		for k := luckTries(); k > 0 && g.mult(g.to) == 0; k-- {
			alt := g.to
			for r := 0; r < 3; r++ {
				n := float64(len(g.strip[r]))
				alt[r] = n*float64(2+r) + float64(rand.Intn(int(n)))
			}
			if g.mult(alt) > 0 {
				g.to = alt
			}
		}
	}
}

// mult is the payout multiple for reels stopping at `to`.
func (g *Slots) mult(to [3]float64) int64 {
	var s [3]int
	ch := 0
	for r := 0; r < 3; r++ {
		s[r] = g.strip[r][int(to[r])%len(g.strip[r])]
		if s[r] == 0 {
			ch++
		}
	}
	switch {
	case s[0] == s[1] && s[1] == s[2]:
		return slotPay[s[0]]
	case ch == 2:
		return 3
	case ch == 1:
		return 1
	}
	return 0
}

func (g *Slots) resolve(a *App) {
	g.spinning = false
	var s [3]int
	ch := 0
	for r := 0; r < 3; r++ {
		g.pos[r] = g.to[r]
		n := len(g.strip[r])
		s[r] = g.strip[r][int(g.to[r])%n]
		if s[r] == 0 {
			ch++
		}
	}
	var m int64
	switch {
	case s[0] == s[1] && s[1] == s[2]:
		m = slotPay[s[0]]
	case ch == 2:
		m = 3
	case ch == 1:
		m = 1
	}
	ret := mulS(g.wag, m)
	a.bal += ret
	g.won = ret > g.wag
	switch {
	case m >= 100:
		g.msg, g.msgC = "JACKPOT! You win "+fmtN(ret)+"!", cGold
	case ret > g.wag:
		g.msg, g.msgC = "You win "+fmtN(ret)+"!", cGold
	case ret == g.wag:
		g.msg, g.msgC = "Cherry - bet back", cWhite
	default:
		g.msg, g.msgC = "", cWhite
	}
	if ret != g.wag {
		a.outcome(ret - g.wag)
	}
}
