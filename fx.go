package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

type Effect struct {
	name  string
	price int64
}

var effects = []Effect{
	{"None", 0}, {"White Trail", 0}, {"Gold Sparkles", 750}, {"Ember", 1500},
	{"Rainbow", 2500}, {"Stardust", 4000}, {"Neon Bolt", 6000},
	{"Frost", 8000}, {"Confetti", 10000}, {"Blue Flame", 12000}, {"Comet", 15000},
	{"Galaxy", 25000}, {"Pure Gold Sparkles", 50000}, {"Diamond Dust", 150000},
}

// fxLuck: luck (percent) from the equipped move effect, same order as effects.
var fxLuck = []int{0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 6, 8, 10}

type part struct {
	x, y, vx, vy float64
	life, max    float64
	size, grav   float64
	c            col
	star, add    bool
	spin         float64
}

func rnd(r float64) float64 { return (rand.Float64()*2 - 1) * r }

func hsv(h float64) col {
	h = math.Mod(h, 1) * 6
	f := h - math.Floor(h)
	q, t := uint8(255*(1-f)), uint8(255*f)
	switch int(h) {
	case 0:
		return rgb(255, t, 0)
	case 1:
		return rgb(q, 255, 0)
	case 2:
		return rgb(0, 255, t)
	case 3:
		return rgb(0, q, 255)
	case 4:
		return rgb(t, 0, 255)
	}
	return rgb(255, 0, q)
}

// trail emits the equipped move effect along a movement segment.
func (a *App) trail(x0, y0, x1, y1 float64) { a.trailFx(a.fx, x0, y0, x1, y1) }

func (a *App) trailFx(fx int, x0, y0, x1, y1 float64) {
	d := math.Hypot(x1-x0, y1-y0)
	if fx == 0 || d < 2.5 || len(a.parts) > 2000 {
		return
	}
	n := int(d/9) + 1
	switch fx {
	case 1, 4, 10:
		n = int(d/4) + 1
	case 12, 13:
		n = int(d/5) + 1
	}
	for i := 0; i < n; i++ {
		t := (float64(i) + rand.Float64()) / float64(n)
		x, y := x0+(x1-x0)*t, y0+(y1-y0)*t
		p := part{x: x, y: y, spin: rand.Float64() * 6}
		switch fx {
		case 1:
			p.max, p.size, p.c = 0.4, 9, rgba(255, 255, 255, 190)
		case 2:
			if rand.Float64() > 0.6 {
				continue
			}
			p.x, p.y, p.vx, p.vy = x+rnd(10), y+rnd(10), rnd(45), rnd(45)-15
			p.max, p.size, p.grav, p.star, p.add = 0.5+rand.Float64()*0.4, 7+rand.Float64()*7, 70, true, true
			p.c = []col{rgb(255, 215, 60), rgb(255, 240, 150), rgb(255, 180, 30)}[rand.Intn(3)]
		case 3:
			p.x, p.y, p.vx, p.vy = x+rnd(7), y+rnd(7), rnd(25), -40-rand.Float64()*70
			p.max, p.size, p.add = 0.35+rand.Float64()*0.3, 8+rand.Float64()*7, true
			p.c = rgb(255, uint8(60+rand.Intn(170)), 10)
		case 4:
			p.max, p.size, p.c = 0.55, 10, hsv(a.now*0.9+t*0.05)
		case 5:
			if rand.Float64() > 0.55 {
				continue
			}
			p.x, p.y, p.vx, p.vy = x+rnd(16), y+rnd(16), rnd(18), rnd(18)
			p.max, p.size, p.star, p.add = 0.7+rand.Float64()*0.7, 4+rand.Float64()*8, true, true
			p.c = []col{rgb(255, 255, 255), rgb(150, 220, 255), rgb(200, 180, 255)}[rand.Intn(3)]
		case 6:
			p.x, p.y, p.vx, p.vy = x+rnd(5), y+rnd(5), rnd(70), rnd(70)
			p.max, p.size, p.add = 0.25+rand.Float64()*0.25, 8, true
			p.c = []col{rgb(60, 235, 255), rgb(255, 60, 210)}[rand.Intn(2)]
		case 7: // Frost: flakes that drift down
			if rand.Float64() > 0.6 {
				continue
			}
			p.x, p.y, p.vx, p.vy = x+rnd(12), y+rnd(12), rnd(22), 10+rand.Float64()*30
			p.max, p.size, p.grav, p.star = 0.8+rand.Float64()*0.6, 6+rand.Float64()*8, 30, true
			p.c = []col{rgb(255, 255, 255), rgb(190, 235, 255), rgb(140, 210, 250)}[rand.Intn(3)]
		case 8: // Confetti: a burst that falls
			p.x, p.y, p.vx, p.vy = x+rnd(6), y+rnd(6), rnd(110), -60-rand.Float64()*120
			p.max, p.size, p.grav = 0.7+rand.Float64()*0.5, 5+rand.Float64()*4, 420
			p.c = hsv(rand.Float64())
		case 9: // Blue Flame
			p.x, p.y, p.vx, p.vy = x+rnd(7), y+rnd(7), rnd(22), -50-rand.Float64()*80
			p.max, p.size, p.add = 0.35+rand.Float64()*0.35, 9+rand.Float64()*8, true
			p.c = rgb(uint8(20+rand.Intn(80)), uint8(120+rand.Intn(130)), 255)
		case 10: // Comet: a hot white core with a cold tail
			p.max, p.size, p.add, p.c = 0.5, 15, true, rgb(120, 190, 255)
			if rand.Float64() < 0.4 {
				p.vx, p.vy = rnd(60), rnd(60)
				p.max, p.size, p.star, p.c = 0.5+rand.Float64()*0.4, 5+rand.Float64()*6, true, cWhite
			}
		case 11: // Galaxy
			p.x, p.y, p.vx, p.vy = x+rnd(18), y+rnd(18), rnd(30), rnd(30)
			p.max, p.size, p.add = 0.8+rand.Float64()*0.8, 5+rand.Float64()*12, true
			p.star = rand.Float64() < 0.35
			p.c = []col{rgb(150, 70, 255), rgb(255, 80, 200), rgb(70, 130, 255), rgb(255, 255, 255)}[rand.Intn(4)]
		case 12: // Pure Gold Sparkles: big, bright, everywhere
			p.x, p.y, p.vx, p.vy = x+rnd(22), y+rnd(22), rnd(70), rnd(70)-25
			p.max, p.grav, p.add = 0.8+rand.Float64()*0.7, 60, true
			if rand.Float64() < 0.6 {
				p.size, p.star = 14+rand.Float64()*16, true
			} else {
				p.size = 6 + rand.Float64()*7
			}
			p.c = []col{rgb(255, 215, 60), rgb(255, 244, 170), rgb(255, 190, 30), rgb(255, 255, 230)}[rand.Intn(4)]
		case 13: // Diamond Dust: prismatic glints
			p.x, p.y, p.vx, p.vy = x+rnd(24), y+rnd(24), rnd(50), rnd(50)
			p.max, p.size, p.star, p.add = 0.9+rand.Float64()*0.8, 10+rand.Float64()*16, true, true
			p.c = cWhite
			if rand.Float64() < 0.5 {
				h := hsv(rand.Float64())
				p.c = rgb(128+h.R/2, 128+h.G/2, 128+h.B/2)
			}
		}
		p.life = p.max
		a.parts = append(a.parts, p)
	}
}

func (a *App) drawParts() {
	if len(a.parts) == 0 {
		return
	}
	dot := spriteImg("pdot", 32, 32, func() {
		circle(16, 16, 15, rgba(255, 255, 255, 70))
		circle(16, 16, 9, cWhite)
	})
	st := spriteImg("pstar", 32, 32, func() {
		poly(cWhite, 16, 0, 19, 13, 32, 16, 19, 19, 16, 32, 13, 19, 0, 16, 13, 13)
	})
	keep := a.parts[:0]
	for _, p := range a.parts {
		p.life -= a.dt
		if p.life <= 0 {
			continue
		}
		p.vy += p.grav * a.dt
		p.x += p.vx * a.dt
		p.y += p.vy * a.dt
		k := p.life / p.max
		im := dot
		f := p.size / 16 * (0.35 + 0.65*k)
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-sprPad-16*S, -sprPad-16*S)
		if p.star {
			im = st
			f = p.size / 16 * (0.6 + 0.4*math.Sin(a.now*14+p.spin)) * math.Min(1, k*2)
			op.GeoM.Rotate(p.spin + a.now)
		}
		op.GeoM.Scale(f, f)
		op.GeoM.Translate(float64(X(p.x)), float64(Y(p.y)))
		c := p.c
		c.A = uint8(float64(c.A) * k)
		op.ColorScale.ScaleWithColor(c)
		if p.add {
			op.Blend = ebiten.BlendLighter
		}
		scr.DrawImage(im, op)
		keep = append(keep, p)
	}
	a.parts = keep
}
