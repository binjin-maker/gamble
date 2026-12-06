package main

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Scratch Tickets: buy a ticket, scratch off nine panels with the mouse, match three amounts to win.

var scratchTiers = []struct {
	mult int64
	p    float64
}{{1000, 0.00005}, {100, 0.0009}, {25, 0.0045}, {10, 0.014}, {5, 0.035}, {2, 0.08}, {1, 0.16}}

const (
	scX, scY   = 507.0, 196.0 // top-left of the 3x3 grid
	scW, scH   = 130.0, 96.0
	scGap      = 12.0
	scGridW    = 3*scW + 2*scGap
	scGridH    = 3*scH + 2*scGap
	scBrush    = 19.0
	scSampleNX = 7
	scSampleNY = 5
)

type Scratch struct {
	bet     BetSel
	phase   int // 0 idle, 1 scratching
	price   int64
	cells   [9]int64 // multiplier in each panel
	win     int64    // multiplier won (0 = no win)
	hit     [9][scSampleNX * scSampleNY]bool
	open    [9]bool
	pts     [][2]float64
	coat    *ebiten.Image
	coatS   float64
	done    int // strokes already burned into coat
	px, py  float64
	wasDown bool
	msg     string
	msgC    col
	sndT    float64
	hasTix  bool
}

func newScratch(a *App) Scene { return &Scratch{} }
func (g *Scratch) Idle() bool { return g.phase == 0 }

func scCell(i int) (float64, float64) {
	return scX + float64(i%3)*(scW+scGap), scY + float64(i/3)*(scH+scGap)
}

// scratchRoll decides the ticket: which prize (if any), then a layout that shows exactly that.
func scratchRoll() (cells [9]int64, win int64) {
	r := rand.Float64()
	for _, t := range scratchTiers {
		if r < t.p {
			win = t.mult
			break
		}
		r -= t.p
	}
	mults := []int64{1, 2, 5, 10, 25, 100, 1000}
	count := map[int64]int{}
	order := rand.Perm(9)
	k := 0
	if win > 0 {
		for ; k < 3; k++ {
			cells[order[k]] = win
		}
		count[win] = 3
	}
	for ; k < 9; k++ {
		for {
			// tease with big numbers a little more often than a flat pick would
			m := mults[rand.Intn(len(mults))]
			if rand.Intn(3) == 0 {
				m = mults[3+rand.Intn(4)]
			}
			if count[m] < 2 {
				count[m]++
				cells[order[k]] = m
				break
			}
		}
	}
	return
}

func (g *Scratch) buy(a *App) {
	g.price = g.bet.amt
	a.bal -= g.price
	g.cells, g.win = scratchRoll()
	for k := luckTries(); k > 0 && g.win == 0; k-- {
		g.cells, g.win = scratchRoll()
	}
	g.hit, g.open, g.pts, g.done, g.msg, g.phase, g.hasTix = [9][scSampleNX * scSampleNY]bool{}, [9]bool{}, nil, 0, "", 1, true
	if g.coat != nil {
		g.coat.Deallocate()
		g.coat = nil
	}
	sfx("chip")
}

// withCoat runs fn drawing into the scratch-off layer using normal table coordinates.
func (g *Scratch) withCoat(fn func()) {
	ps, pox, poy := scr, OX, OY
	scr, OX, OY = g.coat, -scX*S+2, -scY*S+2
	fn()
	scr, OX, OY = ps, pox, poy
}

func (g *Scratch) erase(p [2]float64) {
	path := &vector.Path{}
	path.MoveTo(X(p[0]+scBrush), Y(p[1]))
	path.Arc(X(p[0]), Y(p[1]), L(scBrush), 0, 2*math.Pi, vector.Clockwise)
	path.Close()
	op := pathOp(cWhite)
	op.Blend = ebiten.BlendDestinationOut
	vector.FillPath(scr, path, nil, op)
}

func (g *Scratch) syncCoat() {
	if g.coat == nil || g.coatS != S {
		if g.coat != nil {
			g.coat.Deallocate()
		}
		g.coat = ebiten.NewImage(int(math.Ceil(scGridW*S))+4, int(math.Ceil(scGridH*S))+4)
		g.coatS, g.done = S, 0
		g.withCoat(func() {
			for i := 0; i < 9; i++ {
				x, y := scCell(i)
				rrect(x, y, scW, scH, 12, rgb(168, 174, 186))
				rrect(x+3, y+3, scW-6, scH-6, 10, rgb(196, 202, 212))
				for k := -2; k < 7; k++ {
					line(x+float64(k)*24, y+scH-4, x+float64(k)*24+50, y+4, 5, rgba(255, 255, 255, 60))
				}
				rrectS(x+3, y+3, scW-6, scH-6, 10, 2, rgba(120, 126, 140, 200))
				star(x+scW/2, y+scH/2-8, 16, rgba(120, 126, 140, 220))
				txt("SCRATCH", x+scW/2, y+scH-20, 15, rgb(110, 116, 130), 0)
			}
		})
	}
	if g.done < len(g.pts) {
		g.withCoat(func() {
			for _, p := range g.pts[g.done:] {
				g.erase(p)
			}
		})
		g.done = len(g.pts)
	}
}

func (g *Scratch) scratchAt(a *App, x, y float64) {
	g.pts = append(g.pts, [2]float64{x, y})
	for i := 0; i < 9; i++ {
		cx, cy := scCell(i)
		if x < cx-scBrush || x > cx+scW+scBrush || y < cy-scBrush || y > cy+scH+scBrush {
			continue
		}
		n := 0
		for k := range g.hit[i] {
			sx := cx + (float64(k%scSampleNX)+0.5)*scW/scSampleNX
			sy := cy + (float64(k/scSampleNX)+0.5)*scH/scSampleNY
			if !g.hit[i][k] && math.Hypot(sx-x, sy-y) <= scBrush+2 {
				g.hit[i][k] = true
				if len(a.parts) < 400 && rand.Intn(3) == 0 {
					a.parts = append(a.parts, part{x: sx, y: sy, vx: rnd(60), vy: -20 - rand.Float64()*60, grav: 320,
						life: 0.5, max: 0.5, size: 4 + rand.Float64()*3, c: rgb(200, 206, 216)})
				}
			}
			if g.hit[i][k] {
				n++
			}
		}
		if !g.open[i] && n*100 >= len(g.hit[i])*58 {
			g.open[i] = true
			sfx("tick")
		}
	}
}

func (g *Scratch) allOpen() bool {
	for _, o := range g.open {
		if !o {
			return false
		}
	}
	return true
}

func (g *Scratch) finish(a *App) {
	g.open = [9]bool{true, true, true, true, true, true, true, true, true}
	for i := 0; i < 9; i++ {
		cx, cy := scCell(i)
		for yy := cy + 8; yy < cy+scH; yy += 20 {
			for xx := cx + 8; xx < cx+scW; xx += 20 {
				g.pts = append(g.pts, [2]float64{xx, yy})
			}
		}
	}
	ret := mulS(g.price, g.win)
	a.bal += ret
	switch {
	case g.win >= 100:
		g.msg, g.msgC = "JACKPOT! Three "+fmtN(ret)+"s - you win "+fmtN(ret)+"!", cGold
	case ret > g.price:
		g.msg, g.msgC = "Three "+fmtN(ret)+"s - you win "+fmtN(ret)+"!", cGold
	case ret == g.price:
		g.msg, g.msgC = "Three "+fmtN(ret)+"s - your money back", cWhite
	default:
		g.msg, g.msgC = "No match - no win", rgb(255, 170, 170)
	}
	a.outcome(ret - g.price)
	g.phase = 0
}

func (g *Scratch) Frame(a *App) {
	if a.topBar("Scratch Tickets") {
		a.setScene(a.menu)
		return
	}
	// the ticket
	spriteAbs("scticket", 466, 88, 496, 524, func() {
		rrect(470, 96, 488, 512, 22, rgba(0, 0, 0, 90))
		rrect(470, 90, 488, 512, 22, rgb(200, 30, 60))
		rrect(478, 98, 472, 496, 16, rgb(250, 214, 70))
		for i := 0; i < 16; i++ {
			star(498+float64(i%8)*62, 112+float64(i/8)*468, 7, rgba(255, 255, 255, 150))
		}
		otxtRaw("LUCKY SCRATCH", 714, 138, 40, rgb(225, 30, 50), 0)
		txt("Match 3 amounts to win that amount", 714, 174, 18, rgb(90, 50, 0), 0)
		for i := 0; i < 9; i++ {
			x, y := scCell(i)
			rrect(x-2, y-2, scW+4, scH+4, 13, rgb(170, 110, 10))
			rrect(x, y, scW, scH, 12, cWhite)
		}
		txt("Scratch with the mouse: hold the button and rub the silver panels", 714, 546, 15, rgb(90, 50, 0), 0)
		txt("No stakes. Just buckaroos.", 714, 570, 15, rgb(140, 90, 10), 0)
	})
	if g.hasTix {
		for i := 0; i < 9; i++ {
			x, y := scCell(i)
			v := g.cells[i] * g.price
			won := g.phase == 0 && g.win > 0 && g.cells[i] == g.win
			if won {
				c := rgb(255, 215, 60)
				if int(a.now*4)%2 == 0 {
					c = rgb(255, 240, 150)
				}
				rect(x+4, y+4, scW-8, scH-8, c)
			}
			s := fmtN(v)
			sz := 34.0
			if len(s) > 6 {
				sz = 26
			}
			if len(s) > 9 {
				sz = 20
			}
			txt(s, x+scW/2, y+scH/2, sz, rgb(40, 30, 10), 0)
		}
		g.syncCoat()
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(math.Round(float64(X(scX)))-2, math.Round(float64(Y(scY)))-2)
		scr.DrawImage(g.coat, op)
	} else {
		otxt("Buy a ticket to play", 714, 350, 30, rgb(120, 70, 0), 0)
	}

	// scratching
	if g.phase == 1 {
		over := a.hot(scX-30, scY-30, scGridW+60, scGridH+60)
		if a.down && over {
			x0, y0 := a.mx, a.my
			if g.wasDown {
				x0, y0 = g.px, g.py
			}
			d := math.Hypot(a.mx-x0, a.my-y0)
			n := int(d/7) + 1
			for k := 1; k <= n; k++ {
				t := float64(k) / float64(n)
				g.scratchAt(a, x0+(a.mx-x0)*t, y0+(a.my-y0)*t)
			}
			if d > 2 && a.now-g.sndT > 0.09 {
				g.sndT = a.now
				sfx("card")
			}
		}
		g.wasDown, g.px, g.py = a.down && over, a.mx, a.my
		if over {
			sprite("sccoin", a.mx-16, a.my-16, 32, 32, func() {
				circle(16, 17, 14, rgba(0, 0, 0, 80))
				circle(16, 16, 14, rgb(220, 170, 30))
				circle(16, 16, 10, rgb(250, 215, 80))
				star(16, 16, 6, rgb(200, 150, 20))
			})
		}
		if g.allOpen() {
			g.finish(a)
		}
	}

	// prize table
	p := g.bet.amt
	if g.hasTix {
		p = g.price
	}
	spriteAbs(fmt.Sprint("scprizes|", p), 990, 110, 260, 420, func() {
		rrect(990, 110, 260, 420, 12, rgba(0, 0, 0, 100))
		otxtRaw("PRIZES", 1120, 138, 26, cGold, 0)
		txt("three of a kind pays", 1120, 166, 15, cGrey, 0)
		for i, t := range scratchTiers {
			y := 204 + float64(i)*44
			txt(fmt.Sprintf("x%d", t.mult), 1012, y, 24, cWhite, -1)
			txt(fmtN(t.mult*p), 1230, y, 24, cGold, 1)
		}
	})
	if g.msg != "" {
		w := txtW(g.msg, 26) + 50
		pill(g.msg, 714, 646, 26, rgba(0, 0, 0, 200), g.msgC)
		_ = w
	}
	idle := g.phase == 0 && !a.busy()
	g.bet.at(190, 500, 20, "PRICE")
	g.bet.ui(a, idle)
	if g.phase == 0 {
		if a.button("Buy Ticket", 990, 560, 260, 64, idle && g.bet.ok(a)) {
			g.buy(a)
		}
	} else if a.button("Reveal All", 990, 560, 260, 64, true) {
		g.finish(a)
	}
}
