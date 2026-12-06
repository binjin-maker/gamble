package main

import (
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

type Effect struct {
	name  string
	price Cash
}

var effects = []Effect{
	{"None", 0}, {"White Trail", 0}, {"Gold Sparkles", 750}, {"Ember", 1500},
	{"Rainbow", 2500}, {"Stardust", 4000}, {"Neon Bolt", 6000},
	{"Frost", 8000}, {"Confetti", 10000}, {"Blue Flame", 12000}, {"Comet", 15000},
	{"Galaxy", 25000}, {"Pure Gold Sparkles", 50000}, {"Diamond Dust", 150000},
	{"Ruby Sparks", 500000}, {"Lava", 2000000}, {"Lightning", 5000000}, {"Aurora", 15000000},
	{"Supernova", 50000000}, {"Event Horizon", 250000000}, {"Golden Rain", 1000000000},
	{"Plasma", 5000000000}, {"Blizzard", 25000000000}, {"Dragon Fire", 100000000000}, {"Starfall", 500000000000},
	{"Void Rift", 2000000000000}, {"Rainbow Storm", 10000000000000}, {"Big Bang", 100000000000000},
	{"Tsunami", 5e14}, {"Meteor Shower", 2e15}, {"Cherry Blossom", 1e16}, {"Toxic", 5e16}, {"Thunderstorm", 2.5e17},
	{"Black Hole", 1e18}, {"Phoenix", 5e18}, {"Glitch", 2.5e19}, {"Solar Flare", 1e20}, {"Ghostfire", 5e20},
	{"Crystal Shatter", 2e21}, {"Wormhole", 1e22}, {"Hypernova", 1e23}, {"Multiverse", 1e24},
}

// fxLuck: luck (percent) from the equipped move effect, same order as effects.
var fxLuck = []int{0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 6, 8, 10, 12, 14, 16, 18, 20, 22, 25, 26, 27, 28, 29, 30, 32, 35,
	36, 38, 40, 42, 44, 46, 48, 50, 52, 54, 56, 58, 60, 65}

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
	case 12, 13, 14, 15, 17, 18, 20, 21, 22, 23, 24, 26, 27:
		n = int(d/5) + 1
	}
	if fx >= 28 {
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
		case 14: // Ruby Sparks: red stones and pink glints
			p.x, p.y, p.vx, p.vy = x+rnd(20), y+rnd(20), rnd(80), rnd(80)-20
			p.max, p.size, p.star, p.add = 0.7+rand.Float64()*0.7, 10+rand.Float64()*14, true, true
			p.c = []col{rgb(255, 30, 70), rgb(255, 90, 120), rgb(255, 200, 215), rgb(200, 0, 40)}[rand.Intn(4)]
		case 15: // Lava: molten drops that fall and cool
			p.x, p.y, p.vx, p.vy = x+rnd(12), y+rnd(12), rnd(50), -30-rand.Float64()*60
			p.max, p.size, p.grav, p.add = 0.8+rand.Float64()*0.7, 8+rand.Float64()*12, 380, true
			p.c = []col{rgb(255, 60, 0), rgb(255, 130, 10), rgb(255, 220, 90), rgb(190, 20, 0)}[rand.Intn(4)]
		case 16: // Lightning: hard white-blue flashes that jump sideways
			p.x, p.y, p.vx, p.vy = x+rnd(46), y+rnd(46), rnd(260), rnd(260)
			p.max, p.size, p.star, p.add = 0.12+rand.Float64()*0.2, 12+rand.Float64()*22, true, true
			p.c = []col{cWhite, rgb(150, 200, 255), rgb(90, 140, 255)}[rand.Intn(3)]
		case 17: // Aurora: wide soft curtains of green and violet
			p.x, p.y, p.vx, p.vy = x+rnd(30), y+rnd(30), rnd(16), -20-rand.Float64()*40
			p.max, p.size, p.add = 1.1+rand.Float64()*0.9, 22+rand.Float64()*26, true
			p.c = []col{rgb(40, 230, 140), rgb(40, 200, 220), rgb(150, 90, 255), rgb(90, 255, 190)}[rand.Intn(4)]
			p.c.A = 90
		case 18: // Supernova: a white-hot core throwing a ring of sparks
			ang, sp := rand.Float64()*2*math.Pi, 120+rand.Float64()*160
			p.vx, p.vy = math.Cos(ang)*sp, math.Sin(ang)*sp
			p.max, p.size, p.star, p.add = 0.5+rand.Float64()*0.6, 8+rand.Float64()*14, true, true
			p.c = []col{cWhite, rgb(255, 240, 170), rgb(255, 150, 60), rgb(140, 190, 255)}[rand.Intn(4)]
			if rand.Float64() < 0.25 {
				p.vx, p.vy, p.star, p.size, p.max = 0, 0, false, 30, 0.25
			}
		case 19: // Event Horizon: darkness with a violet rim, falling inward
			ang, r := rand.Float64()*2*math.Pi, 30+rand.Float64()*30
			p.x, p.y = x+math.Cos(ang)*r, y+math.Sin(ang)*r
			p.vx, p.vy = -math.Cos(ang)*r*1.6-math.Sin(ang)*60, -math.Sin(ang)*r*1.6+math.Cos(ang)*60
			p.max, p.size = 0.55+rand.Float64()*0.3, 7+rand.Float64()*9
			if rand.Float64() < 0.55 {
				p.c = rgb(4, 2, 10)
			} else {
				p.star, p.add, p.c = true, true, []col{rgb(190, 130, 255), rgb(255, 170, 70), cWhite}[rand.Intn(3)]
			}
		case 20: // Golden Rain: coins and glitter pouring down
			p.x, p.y, p.vx, p.vy = x+rnd(40), y+rnd(20), rnd(40), 40+rand.Float64()*120
			p.max, p.grav, p.add = 0.9+rand.Float64()*0.8, 300, true
			if rand.Float64() < 0.5 {
				p.size, p.star = 12+rand.Float64()*16, true
			} else {
				p.size = 8 + rand.Float64()*8
			}
			p.c = []col{rgb(255, 214, 60), rgb(255, 244, 170), rgb(255, 180, 20), rgb(120, 255, 150)}[rand.Intn(4)]
		case 21: // Plasma: fat glowing blobs, magenta into cyan
			p.x, p.y, p.vx, p.vy = x+rnd(16), y+rnd(16), rnd(40), rnd(40)
			p.max, p.size, p.add = 0.5+rand.Float64()*0.5, 16+rand.Float64()*20, true
			p.c = []col{rgb(255, 60, 220), rgb(120, 90, 255), rgb(60, 230, 255), cWhite}[rand.Intn(4)]
		case 22: // Blizzard: a sideways gale of snow
			p.x, p.y, p.vx, p.vy = x+rnd(50), y+rnd(50), -220-rand.Float64()*160, 40+rand.Float64()*60
			p.max, p.size, p.add = 0.5+rand.Float64()*0.5, 4+rand.Float64()*9, true
			p.star = rand.Float64() < 0.4
			p.c = []col{cWhite, rgb(200, 235, 255), rgb(150, 210, 255)}[rand.Intn(3)]
		case 23: // Dragon Fire: a roaring jet, white-hot to red
			p.x, p.y, p.vx, p.vy = x+rnd(10), y+rnd(10), rnd(120), -90-rand.Float64()*150
			p.max, p.size, p.add = 0.4+rand.Float64()*0.5, 14+rand.Float64()*18, true
			p.c = []col{rgb(255, 250, 200), rgb(255, 190, 40), rgb(255, 90, 0), rgb(200, 20, 0), rgb(60, 220, 90)}[rand.Intn(5)]
		case 24: // Starfall: big stars streaking down at an angle
			p.x, p.y, p.vx, p.vy = x+rnd(40), y+rnd(40)-20, 120+rand.Float64()*80, 260+rand.Float64()*140
			p.max, p.size, p.star, p.add = 0.5+rand.Float64()*0.4, 14+rand.Float64()*18, true, true
			p.c = []col{cWhite, rgb(255, 240, 170), rgb(170, 210, 255)}[rand.Intn(3)]
		case 25: // Void Rift: a tear of black with violet lightning at its edge
			p.x, p.y, p.vx, p.vy = x+rnd(14), y+rnd(34), rnd(20), rnd(20)
			p.max, p.size = 0.6+rand.Float64()*0.5, 14+rand.Float64()*16
			p.c = rgb(2, 0, 8)
			if rand.Float64() < 0.45 {
				p.x, p.vx, p.vy = p.x+rnd(30), rnd(200), rnd(200)
				p.max, p.size, p.star, p.add, p.c = 0.2+rand.Float64()*0.2, 10+rand.Float64()*14, true, true, rgb(200, 120, 255)
			}
		case 26: // Rainbow Storm: every colour at once, everywhere
			ang, sp := rand.Float64()*2*math.Pi, 60+rand.Float64()*200
			p.vx, p.vy = math.Cos(ang)*sp, math.Sin(ang)*sp
			p.max, p.size, p.add = 0.6+rand.Float64()*0.7, 10+rand.Float64()*18, true
			p.star = rand.Float64() < 0.6
			p.c = hsv(rand.Float64())
		case 27: // Big Bang: shockwaves of white light and newborn stars
			ang, sp := rand.Float64()*2*math.Pi, 200+rand.Float64()*260
			p.vx, p.vy = math.Cos(ang)*sp, math.Sin(ang)*sp
			p.max, p.size, p.star, p.add = 0.5+rand.Float64()*0.7, 12+rand.Float64()*22, true, true
			p.c = []col{cWhite, cWhite, rgb(255, 230, 150), rgb(150, 200, 255), rgb(255, 150, 220)}[rand.Intn(5)]
			if rand.Float64() < 0.2 {
				p.vx, p.vy, p.star, p.size, p.max = 0, 0, false, 44, 0.3
			}
		case 28: // Tsunami: a wall of spray that crashes back down
			p.x, p.y, p.vx, p.vy = x+rnd(30), y+rnd(12), rnd(140), -160-rand.Float64()*160
			p.max, p.size, p.grav, p.add = 0.7+rand.Float64()*0.5, 8+rand.Float64()*14, 620, true
			p.c = []col{rgb(40, 150, 255), rgb(90, 210, 255), rgb(200, 245, 255), cWhite}[rand.Intn(4)]
		case 29: // Meteor Shower: burning rocks with long tails
			p.x, p.y, p.vx, p.vy = x+rnd(50), y+rnd(50)-30, -200-rand.Float64()*120, 300+rand.Float64()*160
			p.max, p.size, p.add = 0.45+rand.Float64()*0.35, 10+rand.Float64()*20, true
			p.c = []col{rgb(255, 120, 20), rgb(255, 200, 80), rgb(255, 60, 20), cWhite}[rand.Intn(4)]
		case 30: // Cherry Blossom: petals drifting on a breeze
			p.x, p.y, p.vx, p.vy = x+rnd(46), y+rnd(46), 30+rand.Float64()*70, 20+rand.Float64()*50
			p.max, p.size, p.star = 1.1+rand.Float64()*0.9, 9+rand.Float64()*12, rand.Float64() < 0.5
			p.c = []col{rgb(255, 170, 205), rgb(255, 205, 225), rgb(255, 130, 180), cWhite}[rand.Intn(4)]
		case 31: // Toxic: bubbling green ooze
			p.x, p.y, p.vx, p.vy = x+rnd(22), y+rnd(22), rnd(26), -30-rand.Float64()*90
			p.max, p.size, p.add = 0.7+rand.Float64()*0.6, 8+rand.Float64()*22, true
			p.c = []col{rgb(110, 255, 30), rgb(190, 255, 40), rgb(40, 200, 60), rgb(170, 60, 255)}[rand.Intn(4)]
		case 32: // Thunderstorm: dark cloud, rain and sudden flashes
			p.x, p.y, p.vx, p.vy = x+rnd(40), y+rnd(20), rnd(20), 260+rand.Float64()*200
			p.max, p.size, p.c = 0.4+rand.Float64()*0.3, 4+rand.Float64()*5, rgb(130, 170, 255)
			switch k := rand.Float64(); {
			case k < 0.3:
				p.vx, p.vy, p.size, p.max, p.c = rnd(30), rnd(20), 26+rand.Float64()*20, 0.8, rgba(40, 44, 60, 150)
			case k < 0.42:
				p.vx, p.vy, p.size, p.max, p.star, p.add, p.c = rnd(300), rnd(300), 20+rand.Float64()*26, 0.16, true, true, rgb(255, 250, 170)
			}
		case 33: // Black Hole: everything spirals in past a burning ring
			ang, r := rand.Float64()*2*math.Pi, 40+rand.Float64()*50
			p.x, p.y = x+math.Cos(ang)*r, y+math.Sin(ang)*r
			p.vx, p.vy = -math.Cos(ang)*r*1.9-math.Sin(ang)*150, -math.Sin(ang)*r*1.9+math.Cos(ang)*150
			p.max, p.size, p.add = 0.5+rand.Float64()*0.25, 6+rand.Float64()*12, true
			p.c = []col{rgb(255, 150, 30), rgb(255, 220, 130), rgb(255, 80, 20), cWhite}[rand.Intn(4)]
			if rand.Float64() < 0.3 {
				p.x, p.y, p.vx, p.vy, p.add, p.size, p.c = x+rnd(8), y+rnd(8), 0, 0, false, 30, rgb(0, 0, 0)
			}
		case 34: // Phoenix: wings of flame spreading out and up
			side := float64(rand.Intn(2)*2 - 1)
			p.x, p.y, p.vx, p.vy = x+rnd(8), y+rnd(8), side*(60+rand.Float64()*260), -60-rand.Float64()*200
			p.max, p.size, p.grav, p.add = 0.5+rand.Float64()*0.5, 12+rand.Float64()*20, -160, true
			p.star = rand.Float64() < 0.3
			p.c = []col{rgb(255, 230, 120), rgb(255, 150, 20), rgb(255, 70, 0), rgb(255, 250, 220)}[rand.Intn(4)]
		case 35: // Glitch: the picture tearing into colour channels
			p.x, p.y = x+math.Round(rnd(70)/14)*14, y+math.Round(rnd(40)/10)*10
			p.vx, p.max, p.size, p.add = rnd(1)*500, 0.1+rand.Float64()*0.2, 8+rand.Float64()*16, true
			p.c = []col{rgb(255, 0, 80), rgb(0, 255, 240), rgb(60, 80, 255), cWhite, rgb(80, 255, 60)}[rand.Intn(5)]
		case 36: // Solar Flare: arcs of fire looping off the surface
			ang, sp := rand.Float64()*math.Pi, 200+rand.Float64()*220
			p.vx, p.vy = math.Cos(ang)*sp, -math.Sin(ang)*sp
			p.max, p.size, p.grav, p.add = 0.6+rand.Float64()*0.5, 12+rand.Float64()*22, 700, true
			p.c = []col{rgb(255, 250, 200), rgb(255, 210, 60), rgb(255, 130, 0), rgb(255, 60, 0)}[rand.Intn(4)]
		case 37: // Ghostfire: pale wisps that wander upward
			p.x, p.y, p.vx, p.vy = x+rnd(26), y+rnd(26), rnd(70), -50-rand.Float64()*80
			p.max, p.size, p.add = 1+rand.Float64()*0.9, 18+rand.Float64()*26, true
			p.c = []col{rgb(120, 255, 220), rgb(90, 200, 255), rgb(200, 255, 245), rgb(150, 130, 255)}[rand.Intn(4)]
			p.c.A = 110
		case 38: // Crystal Shatter: splinters flying out and dropping
			ang, sp := rand.Float64()*2*math.Pi, 140+rand.Float64()*260
			p.vx, p.vy = math.Cos(ang)*sp, math.Sin(ang)*sp-80
			p.max, p.size, p.grav, p.star, p.add = 0.6+rand.Float64()*0.6, 12+rand.Float64()*22, 760, true, true
			p.c = []col{cWhite, rgb(150, 240, 255), rgb(255, 170, 240), rgb(190, 170, 255)}[rand.Intn(4)]
		case 39: // Wormhole: a rainbow tunnel twisting inward
			ang, r := rand.Float64()*2*math.Pi, 30+rand.Float64()*70
			p.x, p.y = x+math.Cos(ang)*r, y+math.Sin(ang)*r
			p.vx, p.vy = -math.Cos(ang)*r*1.4-math.Sin(ang)*260, -math.Sin(ang)*r*1.4+math.Cos(ang)*260
			p.max, p.size, p.add = 0.55+rand.Float64()*0.3, 10+rand.Float64()*16, true
			p.star = rand.Float64() < 0.4
			p.c = hsv(ang/(2*math.Pi) + a.now*0.4)
		case 40: // Hypernova: a blinding core and two colossal rings
			ang, sp := rand.Float64()*2*math.Pi, []float64{180, 420}[rand.Intn(2)]+rand.Float64()*40
			p.vx, p.vy = math.Cos(ang)*sp, math.Sin(ang)*sp
			p.max, p.size, p.star, p.add = 0.6+rand.Float64()*0.5, 14+rand.Float64()*24, true, true
			p.c = []col{cWhite, rgb(150, 220, 255), rgb(255, 160, 240), rgb(255, 240, 160)}[rand.Intn(4)]
			if rand.Float64() < 0.25 {
				p.vx, p.vy, p.star, p.size, p.max = 0, 0, false, 64, 0.3
			}
		case 41: // Multiverse: every other effect at once, in every colour
			ang, sp := rand.Float64()*2*math.Pi, rand.Float64()*380
			p.x, p.y = x+rnd(40), y+rnd(40)
			p.vx, p.vy = math.Cos(ang)*sp, math.Sin(ang)*sp
			p.max, p.size, p.add = 0.5+rand.Float64()*0.9, 8+rand.Float64()*34, true
			p.grav = []float64{-200, 0, 0, 400}[rand.Intn(4)]
			p.star = rand.Float64() < 0.55
			p.c = hsv(rand.Float64())
			switch k := rand.Float64(); {
			case k < 0.12:
				p.c = cWhite
			case k < 0.2:
				p.add, p.star, p.c = false, false, rgb(0, 0, 6)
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
