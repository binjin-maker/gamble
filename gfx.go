package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed assets/BreeSerif.ttf
var fontData []byte

var (
	scr        *ebiten.Image
	S          = 1.0
	OX, OY     float64
	fontSrc    *text.GoTextFaceSource
	whitePx    *ebiten.Image
	cardCache  = map[int]*ebiten.Image{}
	cardCacheS float64
)

const (
	W, H   = 1280.0, 720.0
	CW, CH = 110.0, 154.0
)

type col = color.NRGBA

var (
	cWhite = col{255, 255, 255, 255}
	cBlack = col{0, 0, 0, 255}
	cGold  = col{255, 210, 40, 255}
	cRed   = col{205, 15, 15, 255}
	cDark  = col{24, 24, 24, 255}
	cGrey  = col{190, 190, 190, 255}
)

func rgb(r, g, b uint8) col     { return col{r, g, b, 255} }
func rgba(r, g, b, a uint8) col { return col{r, g, b, a} }

func initGfx() {
	var err error
	fontSrc, err = text.NewGoTextFaceSource(bytes.NewReader(fontData))
	if err != nil {
		panic(err)
	}
	whitePx = ebiten.NewImage(3, 3)
	whitePx.Fill(color.White)
}

func X(x float64) float32 { return float32(OX + x*S) }
func Y(y float64) float32 { return float32(OY + y*S) }
func L(v float64) float32 { return float32(v * S) }

func pathOp(c color.Color) *vector.DrawPathOptions {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	return op
}

func fillP(p *vector.Path, c color.Color) { vector.FillPath(scr, p, nil, pathOp(c)) }
func strokeP(p *vector.Path, lw float64, c color.Color) {
	vector.StrokePath(scr, p, &vector.StrokeOptions{Width: L(lw), LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound}, pathOp(c))
}

func rect(x, y, w, h float64, c color.Color) {
	vector.FillRect(scr, X(x), Y(y), L(w), L(h), c, false)
}

func rrPath(x, y, w, h, r float64) *vector.Path {
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	p := &vector.Path{}
	p.MoveTo(X(x+r), Y(y))
	p.LineTo(X(x+w-r), Y(y))
	p.ArcTo(X(x+w), Y(y), X(x+w), Y(y+r), L(r))
	p.LineTo(X(x+w), Y(y+h-r))
	p.ArcTo(X(x+w), Y(y+h), X(x+w-r), Y(y+h), L(r))
	p.LineTo(X(x+r), Y(y+h))
	p.ArcTo(X(x), Y(y+h), X(x), Y(y+h-r), L(r))
	p.LineTo(X(x), Y(y+r))
	p.ArcTo(X(x), Y(y), X(x+r), Y(y), L(r))
	p.Close()
	return p
}

func rrect(x, y, w, h, r float64, c color.Color) { fillP(rrPath(x, y, w, h, r), c) }
func rrectS(x, y, w, h, r, lw float64, c color.Color) {
	strokeP(rrPath(x, y, w, h, r), lw, c)
}
func circle(x, y, r float64, c color.Color) { vector.FillCircle(scr, X(x), Y(y), L(r), c, true) }
func ring(x, y, r, lw float64, c color.Color) {
	vector.StrokeCircle(scr, X(x), Y(y), L(r), L(lw), c, true)
}
func line(x0, y0, x1, y1, lw float64, c color.Color) {
	vector.StrokeLine(scr, X(x0), Y(y0), X(x1), Y(y1), L(lw), c, true)
}
func poly(c color.Color, pts ...float64) {
	p := &vector.Path{}
	for i := 0; i+1 < len(pts); i += 2 {
		if i == 0 {
			p.MoveTo(X(pts[i]), Y(pts[i+1]))
		} else {
			p.LineTo(X(pts[i]), Y(pts[i+1]))
		}
	}
	p.Close()
	fillP(p, c)
}

func wedge(cx, cy, r0, r1, a0, a1 float64, c color.Color) {
	p := &vector.Path{}
	p.MoveTo(X(cx+r1*math.Cos(a0)), Y(cy+r1*math.Sin(a0)))
	p.Arc(X(cx), Y(cy), L(r1), float32(a0), float32(a1), vector.Clockwise)
	p.LineTo(X(cx+r0*math.Cos(a1)), Y(cy+r0*math.Sin(a1)))
	p.Arc(X(cx), Y(cy), L(r0), float32(a1), float32(a0), vector.CounterClockwise)
	p.Close()
	fillP(p, c)
}

func star(cx, cy, r float64, c color.Color) {
	pts := []float64{}
	for i := 0; i < 10; i++ {
		rr := r
		if i%2 == 1 {
			rr = r * 0.45
		}
		a := -math.Pi/2 + float64(i)*math.Pi/5
		pts = append(pts, cx+rr*math.Cos(a), cy+rr*math.Sin(a))
	}
	poly(c, pts...)
}

// ---- text ----

func face(size float64) *text.GoTextFace { return &text.GoTextFace{Source: fontSrc, Size: size * S} }

func txtW(s string, size float64) float64 {
	w, _ := text.Measure(s, &text.GoTextFace{Source: fontSrc, Size: size}, 0)
	return w
}

func align(a int) text.Align {
	switch {
	case a < 0:
		return text.AlignStart
	case a > 0:
		return text.AlignEnd
	}
	return text.AlignCenter
}

func txtAt(s string, px, py, size float64, c color.Color, ax int, rot float64) {
	op := &text.DrawOptions{}
	op.PrimaryAlign = align(ax)
	op.SecondaryAlign = text.AlignCenter
	if rot != 0 {
		op.GeoM.Rotate(rot)
	}
	op.GeoM.Translate(px, py)
	op.ColorScale.ScaleWithColor(c)
	text.Draw(scr, s, face(size), op)
}

func txt(s string, x, y, size float64, c color.Color, ax int) {
	txtAt(s, float64(X(x)), float64(Y(y)), size, c, ax, 0)
}

func txtRot(s string, x, y, size float64, c color.Color, rot float64) {
	txtAt(s, float64(X(x)), float64(Y(y)), size, c, 0, rot)
}

// white-on-black outlined text, like the table lettering
func otxt(s string, x, y, size float64, c color.Color, ax int) {
	tw := txtW(s, size)
	m := size*0.25 + 3
	h := size*1.5 + 2*m
	x0 := x - m
	if ax == 0 {
		x0 = x - tw/2 - m
	} else if ax > 0 {
		x0 = x - tw - m
	}
	sprite(fmt.Sprint("ot|", s, size, c, ax), x0, y-h/2, tw+2*m, h, func() { otxtRaw(s, x-x0, h/2, size, c, ax) })
}

func otxtRaw(s string, x, y, size float64, c color.Color, ax int) {
	o := math.Max(1.2, size*0.07) * S
	px, py := float64(X(x)), float64(Y(y))
	n := 8
	if size > 40 {
		n = 16
	}
	txtAt(s, px, py+o*1.6, size, rgba(0, 0, 0, 150), ax, 0)
	for i := 0; i < n; i++ {
		a := float64(i) * 2 * math.Pi / float64(n)
		txtAt(s, px+o*math.Cos(a), py+o*math.Sin(a), size, cBlack, ax, 0)
	}
	txtAt(s, px, py, size, c, ax, 0)
}

// shortNums is the setting that writes big numbers as 12.5M, 3B, 1.2T, 40Q.
var shortNums bool

var numUnits = []struct {
	v float64
	s string
}{{1e33, "Dc"}, {1e30, "No"}, {1e27, "Oc"}, {1e24, "Sp"}, {1e21, "Sx"}, {1e18, "Qi"}, {1e15, "Q"}, {1e12, "T"}, {1e9, "B"}, {1e6, "M"}}

// shortN is the 12.5M form of a number of a million or more.
func shortN(f float64) string {
	if f >= 1e36 {
		return strings.Replace(strconv.FormatFloat(f, 'e', 2, 64), "e+", "e", 1)
	}
	for _, u := range numUnits {
		if f >= u.v {
			return strings.TrimSuffix(strconv.FormatFloat(math.Floor(f/u.v*10+1e-6)/10, 'f', 1, 64), ".0") + u.s
		}
	}
	return strconv.FormatFloat(f, 'f', 0, 64)
}

// fmtT is fmtN for tight spots: from a trillion up it is always the short form.
func fmtT(n Cash) string {
	if n >= 1e12 {
		return shortN(math.Trunc(float64(n)))
	}
	return fmtN(n)
}

// fmtN writes an amount of money. From a quintillion up it is always shortened: the full
// figure would not fit anywhere.
func fmtN(n Cash) string {
	f := math.Trunc(float64(n))
	sign := ""
	if f < 0 {
		sign, f = "-", -f
	}
	if f >= 1e18 || (shortNums && f >= 1e6) {
		return sign + shortN(f)
	}
	s := strconv.FormatFloat(f, 'f', 0, 64)
	out := ""
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out += ","
		}
		out += string(ch)
	}
	return sign + out
}

// ---- suits ----

func suitPath(suit int, cx, cy, size float64) *vector.Path {
	return suitPathEx(suit, cx, cy, size, true)
}

func suitPathEx(suit int, cx, cy, size float64, withStem bool) *vector.Path {
	p := &vector.Path{}
	px := func(x float64) float32 { return X(cx + x*size) }
	py := func(y float64) float32 { return Y(cy + y*size) }
	heart := func(m float64, fy func(float64) float32) {
		px := func(x float64) float32 { return px(x * m) }
		p.MoveTo(px(0), fy(0.5))
		p.CubicTo(px(-0.15), fy(0.35), px(-0.55), fy(0.1), px(-0.55), fy(-0.2))
		p.CubicTo(px(-0.55), fy(-0.42), px(-0.4), fy(-0.5), px(-0.28), fy(-0.5))
		p.CubicTo(px(-0.14), fy(-0.5), px(0), fy(-0.42), px(0), fy(-0.24))
		p.CubicTo(px(0), fy(-0.42), px(0.14), fy(-0.5), px(0.28), fy(-0.5))
		p.CubicTo(px(0.4), fy(-0.5), px(0.55), fy(-0.42), px(0.55), fy(-0.2))
		p.CubicTo(px(0.55), fy(0.1), px(0.15), fy(0.35), px(0), fy(0.5))
		p.Close()
	}
	stem := func() {
		if !withStem {
			return
		}
		p.MoveTo(px(-0.035), py(0.05))
		p.LineTo(px(0.035), py(0.05))
		p.LineTo(px(0.06), py(0.4))
		p.LineTo(px(0.2), py(0.5))
		p.LineTo(px(-0.2), py(0.5))
		p.LineTo(px(-0.06), py(0.4))
		p.Close()
	}
	disc := func(x, y, r float64) {
		p.MoveTo(px(x+r), py(y))
		p.Arc(px(x), py(y), L(r*size), 0, 2*math.Pi, vector.Clockwise)
		p.Close()
	}
	switch suit {
	case 0: // clubs
		disc(0, -0.25, 0.235)
		disc(-0.27, 0.1, 0.235)
		disc(0.27, 0.1, 0.235)
		disc(0, 0, 0.14)
		stem()
	case 1: // diamonds
		p.MoveTo(px(0), py(-0.52))
		p.LineTo(px(0.4), py(0))
		p.LineTo(px(0), py(0.52))
		p.LineTo(px(-0.4), py(0))
		p.Close()
	case 2:
		heart(1, py)
	case 3: // spades
		heart(-1, func(y float64) float32 { return py(-y*0.78 - 0.11) })
		p.MoveTo(px(0), py(0.02))
		p.LineTo(px(0.085), py(0.2))
		p.LineTo(px(-0.085), py(0.2))
		p.Close()
		stem()
	}
	return p
}

func suitCol(s int) col {
	if s == 1 || s == 2 {
		return cRed
	}
	return rgb(15, 15, 15)
}

func drawSuit(suit int, cx, cy, size float64) { fillP(suitPath(suit, cx, cy, size), suitCol(suit)) }

// ---- cards ----

var rankStr = []string{"2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A"}

type Skin struct {
	name       string
	price      Cash
	face, band col
	red, blk   col
	b1, b2     col
	bord       col
}

var skins = []Skin{
	{"Classic", 0, rgb(255, 255, 255), rgb(234, 234, 234), rgb(205, 15, 15), rgb(15, 15, 15), rgb(24, 86, 200), rgb(16, 66, 170), rgb(255, 255, 255)},
	{"Crimson", 750, rgb(255, 250, 240), rgb(245, 230, 212), rgb(190, 15, 25), rgb(40, 15, 15), rgb(170, 20, 30), rgb(125, 10, 20), rgb(255, 240, 225)},
	{"Emerald", 1000, rgb(244, 255, 246), rgb(218, 240, 222), rgb(200, 30, 30), rgb(8, 70, 35), rgb(15, 125, 62), rgb(8, 92, 44), rgb(235, 255, 240)},
	{"Royal", 1500, rgb(250, 245, 255), rgb(230, 220, 245), rgb(200, 25, 80), rgb(55, 22, 100), rgb(98, 42, 165), rgb(66, 24, 122), rgb(240, 230, 255)},
	{"Midnight", 2500, rgb(30, 32, 40), rgb(20, 21, 27), rgb(255, 85, 95), rgb(236, 236, 242), rgb(24, 26, 34), rgb(12, 13, 18), rgb(215, 180, 80)},
	{"Gold Rush", 4000, rgb(255, 248, 220), rgb(246, 228, 170), rgb(190, 30, 20), rgb(92, 62, 0), rgb(218, 168, 22), rgb(172, 122, 6), rgb(255, 238, 160)},
	{"Neon", 6000, rgb(18, 11, 34), rgb(32, 15, 58), rgb(255, 70, 205), rgb(70, 232, 255), rgb(44, 12, 86), rgb(22, 6, 48), rgb(255, 70, 205)},
	{"Ice", 10000, rgb(236, 248, 255), rgb(204, 232, 250), rgb(230, 60, 95), rgb(22, 72, 132), rgb(122, 202, 240), rgb(72, 162, 216), rgb(255, 255, 255)},
	{"Pure Gold", 100000, rgb(246, 202, 72), rgb(226, 172, 40), rgb(150, 28, 20), rgb(74, 46, 0), rgb(232, 182, 44), rgb(190, 136, 14), rgb(255, 242, 176)},
	{"Diamond", 500000, rgb(232, 246, 255), rgb(206, 232, 252), rgb(196, 16, 70), rgb(14, 40, 104), rgb(150, 215, 250), rgb(90, 170, 235), rgb(255, 255, 255)},
	{"Ruby", 2000000, rgb(112, 8, 30), rgb(84, 4, 20), rgb(255, 176, 196), rgb(255, 216, 96), rgb(150, 14, 42), rgb(92, 6, 24), rgb(255, 214, 90)},
	{"Obsidian", 10000000, rgb(15, 15, 20), rgb(28, 28, 38), rgb(196, 80, 255), rgb(226, 232, 244), rgb(24, 24, 32), rgb(6, 6, 10), rgb(176, 182, 200)},
	{"Cosmic", 100000000, rgb(16, 10, 48), rgb(30, 14, 70), rgb(255, 120, 205), rgb(120, 232, 255), rgb(20, 12, 60), rgb(8, 4, 26), rgb(255, 255, 255)},
	{"Singularity", 1000000000, rgb(2, 2, 6), rgb(10, 8, 20), rgb(255, 170, 60), rgb(245, 245, 255), rgb(2, 2, 6), rgb(0, 0, 0), rgb(255, 255, 255)},
	{name: "Sapphire", price: 5000000000}, {name: "Inferno", price: 25000000000}, {name: "Circuit", price: 100000000000},
	{name: "Aurora", price: 500000000000}, {name: "Phantom", price: 2000000000000}, {name: "Solar", price: 10000000000000},
	{name: "Infinity", price: 100000000000000},
	// page two
	{name: "Tidal", price: 5e14}, {name: "Honeycomb", price: 2e15}, {name: "Tempest", price: 1e16}, {name: "Emerald Cut", price: 5e16},
	{name: "Amethyst", price: 2.5e17}, {name: "Harlequin", price: 1e18}, {name: "Nebula", price: 5e18},
	{name: "Frostfire", price: 2.5e19}, {name: "Dragonscale", price: 1e20}, {name: "Mainframe", price: 5e20}, {name: "Ripple", price: 2e21},
	{name: "Spiral Galaxy", price: 1e22}, {name: "Shardstorm", price: 5e22}, {name: "Sunset", price: 2.5e23},
	{name: "Wraith", price: 1e24}, {name: "Eclipse", price: 5e24}, {name: "Hellfire", price: 2.5e25}, {name: "Prism", price: 1e26},
	{name: "Black Opal", price: 5e26}, {name: "Celestial", price: 2e27}, {name: "Omega", price: 1e28},
}

var curSkin int

// skinLuck: the fancier the deck you play, the luckier you get (percent, same order as skins).
var skinLuck = []int{0, 1, 2, 3, 5, 7, 9, 12, 16, 20, 22, 25, 30, 35, 38, 41, 44, 47, 50, 55, 60,
	62, 64, 66, 68, 70, 72, 74, 76, 78, 80, 82, 84, 86, 88, 90, 91, 92, 93, 94, 95, 96}

func flake(cx, cy, r, lw float64, c col) {
	for i := 0; i < 6; i++ {
		a := float64(i) * math.Pi / 3
		dx, dy := math.Cos(a), math.Sin(a)
		line(cx, cy, cx+dx*r, cy+dy*r, lw, c)
		for _, s := range []float64{-1, 1} {
			b := a + s*math.Pi/3.2
			mx, my := cx+dx*r*0.58, cy+dy*r*0.58
			line(mx, my, mx+math.Cos(b)*r*0.3, my+math.Sin(b)*r*0.3, lw*0.8, c)
		}
	}
	circle(cx, cy, lw*1.1, c)
}

// shards lays translucent crystal facets over the card area.
func shards(light, dark col) {
	poly(light, 1, 1, 70, 1, 1, 88)
	poly(dark, 109, 30, 109, 120, 52, 153, 40, 153)
	poly(light, 109, 1, 109, 52, 60, 1)
	poly(light, 1, 110, 46, 153, 1, 153)
	poly(dark, 30, 1, 109, 86, 109, 60, 52, 1)
	line(1, 88, 70, 1, 1, rgba(255, 255, 255, 150))
	line(40, 153, 109, 30, 1, rgba(255, 255, 255, 130))
	line(30, 1, 109, 86, 1, rgba(255, 255, 255, 110))
}

func renderIce(id int, k Skin) {
	rrect(0, 0, CW, CH, 11, rgb(40, 110, 170))
	if id == 52 {
		rrect(1, 1, CW-2, CH-2, 10, cWhite)
		rrect(5, 5, CW-10, CH-10, 7, rgb(46, 132, 204))
		shards(rgba(170, 225, 255, 70), rgba(10, 60, 130, 70))
		rrectS(5, 5, CW-10, CH-10, 7, 2, rgb(190, 235, 255))
		rrectS(11, 11, CW-22, CH-22, 4, 1.2, rgba(255, 255, 255, 150))
		flake(55, 77, 34, 4, rgba(10, 60, 130, 120))
		flake(55, 76, 34, 3, cWhite)
		for _, p := range [][2]float64{{24, 28}, {86, 28}, {24, 126}, {86, 126}} {
			flake(p[0], p[1], 9, 1.4, rgba(255, 255, 255, 210))
		}
		cardMask()
		return
	}
	rrect(1, 1, CW-2, CH-2, 10, rgb(232, 246, 255))
	shards(rgba(255, 255, 255, 170), rgba(120, 190, 240, 60))
	rrectS(2.5, 2.5, CW-5, CH-5, 9, 3, rgb(120, 200, 240))
	rrectS(6, 6, CW-12, CH-12, 6, 1, rgba(255, 255, 255, 230))
	flake(90, 134, 11, 1.5, rgba(60, 150, 215, 150))
	flake(22, 92, 7, 1.2, rgba(60, 150, 215, 110))
	r, s := id%13, id/13
	c, hi := rgb(18, 70, 140), rgba(150, 215, 255, 150)
	if s == 1 || s == 2 {
		c, hi = rgb(214, 40, 110), rgba(255, 190, 220, 160)
	}
	rs := rankStr[r]
	if r == 8 {
		txt(rs, 8, 26, 32, c, -1)
	} else {
		txt(rs, 11, 26, 36, c, -1)
	}
	fillP(suitPath(s, 23, 58, 21), c)
	fillP(suitPath(s, 82, 29, 34), c)
	fillP(suitPath(s, 55, 105, 76), rgb(255, 255, 255))
	fillP(suitPath(s, 55, 104, 70), c)
	fillP(suitPathEx(s, 53, 99, 40, false), hi)
	cardMask()
}

// cardMask trims anything drawn outside the rounded card outline.
func cardMask() {
	op := pathOp(cWhite)
	op.Blend = ebiten.BlendDestinationIn
	vector.FillPath(scr, rrPath(0, 0, CW, CH, 11), nil, op)
}

// goldSheen lays the polished-metal bands across a gold card.
func goldSheen() {
	poly(rgba(255, 248, 200, 150), 1, 1, 46, 1, 1, 62)
	poly(rgba(255, 236, 150, 110), 62, 1, 84, 1, 1, 118, 1, 88)
	poly(rgba(255, 250, 215, 120), 109, 46, 109, 70, 34, 153, 16, 153)
	poly(rgba(150, 96, 0, 60), 109, 96, 109, 153, 66, 153)
	poly(rgba(150, 96, 0, 45), 1, 126, 1, 153, 22, 153)
}

func renderGold(id int, k Skin) {
	hi, lo := rgb(255, 244, 184), rgb(150, 100, 8)
	rrect(0, 0, CW, CH, 11, rgb(120, 78, 0))
	if id == 52 {
		rrect(1, 1, CW-2, CH-2, 10, rgb(236, 186, 48))
		goldSheen()
		for i := -8; i < 12; i++ {
			line(float64(i)*14, 0, float64(i)*14+110, 154, 1, rgba(130, 84, 0, 90))
			line(float64(i)*14+110, 0, float64(i)*14, 154, 1, rgba(130, 84, 0, 90))
		}
		circle(55, 77, 33, rgb(120, 78, 0))
		circle(55, 77, 30, rgb(246, 204, 76))
		ring(55, 77, 25, 2, lo)
		fillP(suitPath(3, 56, 78, 34), hi)
		fillP(suitPath(3, 55, 77, 34), rgb(110, 70, 0))
		rrectS(3, 3, CW-6, CH-6, 9, 3, hi)
		rrectS(8, 8, CW-16, CH-16, 5, 1.5, lo)
		for _, p := range [][2]float64{{16, 16}, {94, 16}, {16, 138}, {94, 138}} {
			star(p[0], p[1], 6, hi)
		}
		cardMask()
		return
	}
	rrect(1, 1, CW-2, CH-2, 10, k.face)
	goldSheen()
	rrectS(3, 3, CW-6, CH-6, 9, 3, hi)
	rrectS(7.5, 7.5, CW-15, CH-15, 5, 1.2, lo)
	star(96, 140, 5, hi)
	star(14, 140, 5, hi)
	r, s := id%13, id/13
	c := k.blk
	if s == 1 || s == 2 {
		c = k.red
	}
	rs := rankStr[r]
	if r == 8 {
		txt(rs, 11, 28, 32, hi, -1)
		txt(rs, 10, 27, 32, c, -1)
	} else {
		txt(rs, 14, 28, 36, hi, -1)
		txt(rs, 13, 27, 36, c, -1)
	}
	// engraved look: a bright edge under each shape, then the dark fill
	fillP(suitPath(s, 25.2, 60.2, 21), hi)
	fillP(suitPath(s, 24, 59, 21), c)
	fillP(suitPath(s, 83.2, 31.2, 34), hi)
	fillP(suitPath(s, 82, 30, 34), c)
	fillP(suitPath(s, 56.5, 106.5, 76), hi)
	fillP(suitPath(s, 55, 105, 76), c)
	sh := rgba(255, 226, 120, 130)
	if s == 1 || s == 2 {
		sh = rgba(255, 150, 120, 120)
	}
	fillP(suitPathEx(s, 52, 99, 38, false), sh)
	cardMask()
}

func renderCard(id int, k Skin) {
	if k.name == "Ice" {
		renderIce(id, k)
		return
	}
	if k.name == "Pure Gold" {
		renderGold(id, k)
		return
	}
	if k.name == "Diamond" {
		renderDiamond(id, k)
		return
	}
	if f, ok := fancies[k.name]; ok {
		renderFancy(id, f)
		return
	}
	switch k.name {
	case "Cosmic":
		renderCosmic(id, k)
		return
	case "Ruby":
		renderRuby(id, k)
		return
	case "Obsidian":
		renderObsidian(id, k)
		return
	case "Singularity":
		renderSingularity(id, k)
		return
	}
	rrect(0, 0, CW, CH, 11, rgba(60, 60, 60, 200))
	if id == 52 {
		rrect(1, 1, CW-2, CH-2, 10, k.bord)
		rrect(6, 6, CW-12, CH-12, 7, k.b1)
		p := &vector.Path{}
		p.MoveTo(X(6), Y(92))
		p.QuadTo(X(55), Y(120), X(104), Y(84))
		p.LineTo(X(104), Y(141))
		p.ArcTo(X(104), Y(148), X(97), Y(148), L(7))
		p.LineTo(X(13), Y(148))
		p.ArcTo(X(6), Y(148), X(6), Y(141), L(7))
		p.Close()
		fillP(p, k.b2)
		e := k.bord
		e.A = 80
		rrectS(12, 12, CW-24, CH-24, 5, 1.5, e)
		if k.price > 0 {
			e.A = 150
			fillP(suitPath(3, 55, 74, 50), e)
		}
		return
	}
	rrect(1, 1, CW-2, CH-2, 10, k.face)
	p := &vector.Path{}
	p.MoveTo(X(1), Y(96))
	p.QuadTo(X(55), Y(78), X(109), Y(96))
	p.LineTo(X(109), Y(143))
	p.ArcTo(X(109), Y(153), X(99), Y(153), L(10))
	p.LineTo(X(11), Y(153))
	p.ArcTo(X(1), Y(153), X(1), Y(143), L(10))
	p.Close()
	fillP(p, k.band)
	if k.price >= 2500 {
		rrectS(2, 2, CW-4, CH-4, 9, 2, k.bord)
	}
	r, s := id%13, id/13
	c := k.blk
	if s == 1 || s == 2 {
		c = k.red
	}
	rs := rankStr[r]
	if r == 8 {
		txt(rs, 6, 24, 32, c, -1)
	} else {
		txt(rs, 9, 24, 36, c, -1)
	}
	fillP(suitPath(s, 21, 56, 21), c)
	fillP(suitPath(s, 82, 27, 34), c)
	fillP(suitPath(s, 55, 104, 76), c)
}

// gemFacets cuts the whole card like a brilliant: wedges fanning out from the middle.
func gemFacets(a uint8) {
	edge := [][2]float64{{0, 0}, {36, 0}, {74, 0}, {110, 0}, {110, 40}, {110, 77}, {110, 114}, {110, 154}, {74, 154}, {36, 154}, {0, 154}, {0, 114}, {0, 77}, {0, 40}}
	tint := []col{rgba(255, 255, 255, a), rgba(150, 205, 255, a), rgba(225, 210, 255, a), rgba(120, 190, 250, a), rgba(255, 220, 240, a), rgba(190, 240, 255, a), rgba(100, 160, 240, a)}
	for i := range edge {
		p, q := edge[i], edge[(i+1)%len(edge)]
		poly(tint[(i*3)%len(tint)], 55, 77, p[0], p[1], q[0], q[1])
		line(55, 77, p[0], p[1], 0.8, rgba(255, 255, 255, a))
	}
}

// gem draws a cut diamond seen from the side.
func gem(cx, cy, w float64, body, lite, dark, ln col) {
	h := w * 0.3
	poly(body, cx-w/2, cy-h*0.2, cx-w*0.3, cy-h, cx+w*0.3, cy-h, cx+w/2, cy-h*0.2, cx, cy+w*0.62)
	poly(lite, cx-w*0.3, cy-h, cx+w*0.3, cy-h, cx+w*0.16, cy-h*0.2, cx-w*0.16, cy-h*0.2)
	poly(dark, cx+w*0.16, cy-h*0.2, cx+w/2, cy-h*0.2, cx, cy+w*0.62)
	poly(lite, cx-w*0.16, cy-h*0.2, cx+w*0.16, cy-h*0.2, cx, cy+w*0.62)
	line(cx-w/2, cy-h*0.2, cx+w/2, cy-h*0.2, 1.2, ln)
	for _, d := range []float64{-0.3, -0.16, 0.16, 0.3} {
		line(cx+w*d, cy-h, cx+w*d*0.55/0.3*0.3, cy-h*0.2, 1, ln)
	}
	line(cx-w*0.16, cy-h*0.2, cx, cy+w*0.62, 1, ln)
	line(cx+w*0.16, cy-h*0.2, cx, cy+w*0.62, 1, ln)
}

// holo paints slanted bands of soft spectrum colour, like light split by a stone.
func holo(a uint8) {
	cs := []col{rgba(255, 150, 210, a), rgba(205, 170, 255, a), rgba(130, 215, 255, a), rgba(140, 255, 210, a), rgba(255, 244, 150, a), rgba(255, 190, 140, a)}
	for i := -2; i < 14; i++ {
		x := float64(i) * 18
		poly(cs[(i+2)%len(cs)], x, 0, x+18, 0, x+18-80, 154, x-80, 154)
	}
}

func renderDiamond(id int, k Skin) {
	rrect(0, 0, CW, CH, 11, rgb(120, 90, 220))
	// emerald-cut corners: a bright bevel at each one
	corners := func(c, ln col) {
		for _, p := range [][4]float64{{0, 0, 1, 1}, {CW, 0, -1, 1}, {0, CH, 1, -1}, {CW, CH, -1, -1}} {
			poly(c, p[0], p[1], p[0]+24*p[2], p[1], p[0], p[1]+24*p[3])
			line(p[0]+24*p[2], p[1], p[0], p[1]+24*p[3], 1.4, ln)
			line(p[0]+12*p[2], p[1], p[0], p[1]+12*p[3], 0.8, ln)
		}
	}
	if id == 52 {
		rrect(1, 1, CW-2, CH-2, 10, rgb(26, 16, 84))
		holo(70)
		gemFacets(34)
		corners(rgba(255, 255, 255, 120), cWhite)
		rrectS(3, 3, CW-6, CH-6, 9, 3, cWhite)
		rrectS(8, 8, CW-16, CH-16, 5, 1.2, rgba(210, 190, 255, 230))
		gem(55, 64, 70, rgb(235, 245, 255), cWhite, rgb(170, 200, 255), rgb(60, 60, 170))
		poly(rgba(255, 150, 210, 110), 55-11, 64-4, 55, 64-21, 55, 64+43)
		poly(rgba(140, 255, 210, 110), 55+11, 64-4, 55+35, 64-4, 55, 64+43)
		for _, p := range [][2]float64{{20, 24}, {90, 24}, {20, 130}, {90, 130}, {55, 128}} {
			star(p[0], p[1], 7, cWhite)
		}
		cardMask()
		return
	}
	rrect(1, 1, CW-2, CH-2, 10, rgb(252, 253, 255))
	holo(120)
	gemFacets(60)
	// a clear "table" in the middle keeps the pips readable
	poly(rgba(255, 255, 255, 150), 24, 18, 86, 18, 102, 42, 102, 114, 86, 138, 24, 138, 8, 114, 8, 42)
	for _, p := range [][4]float64{{24, 18, 86, 18}, {86, 18, 102, 42}, {102, 114, 86, 138}, {86, 138, 24, 138}, {24, 138, 8, 114}, {8, 42, 24, 18}, {102, 42, 102, 114}, {8, 42, 8, 114}} {
		line(p[0], p[1], p[2], p[3], 1, rgba(255, 255, 255, 230))
	}
	corners(rgba(255, 255, 255, 215), rgba(150, 120, 240, 255))
	rrectS(2.5, 2.5, CW-5, CH-5, 9, 3.2, cWhite)
	rrectS(6.5, 6.5, CW-13, CH-13, 6, 1.2, rgba(160, 120, 255, 220))
	r, s := id%13, id/13
	c, hi := col(rgb(26, 18, 92)), rgba(170, 190, 255, 200)
	if s == 1 || s == 2 {
		c, hi = rgb(216, 8, 88), rgba(255, 190, 220, 210)
	}
	rs := rankStr[r]
	if r == 8 {
		txt(rs, 9.5, 27.5, 32, cWhite, -1)
		txt(rs, 8, 26, 32, c, -1)
	} else {
		txt(rs, 12.5, 27.5, 36, cWhite, -1)
		txt(rs, 11, 26, 36, c, -1)
	}
	fillP(suitPath(s, 23, 58, 21), c)
	fillP(suitPath(s, 82, 29, 34), c)
	// the big pip is cut like a stone: white setting, coloured body, pale facets
	fillP(suitPath(s, 55, 105, 80), cWhite)
	fillP(suitPath(s, 55, 104, 70), c)
	fillP(suitPathEx(s, 52, 97, 44, false), hi)
	fillP(suitPathEx(s, 50, 92, 20, false), rgba(255, 255, 255, 190))
	for _, p := range [][2]float64{{92, 138}, {16, 140}, {96, 60}} {
		star(p[0], p[1], 5, cWhite)
	}
	cardMask()
}

// renderCosmic: every card is a window onto deep space.
func renderCosmic(id int, k Skin) {
	rrect(0, 0, CW, CH, 11, rgb(120, 140, 255))
	rrect(1, 1, CW-2, CH-2, 10, rgb(8, 5, 28))
	// nebula clouds
	for _, c := range [][6]float64{{28, 36, 50, 190, 40, 210}, {86, 112, 56, 40, 130, 255}, {58, 78, 40, 110, 50, 230}, {96, 30, 30, 255, 90, 160}, {16, 130, 34, 30, 200, 220}} {
		for q := 0; q < 4; q++ {
			circle(c[0], c[1], c[2]*(1-float64(q)*0.2), rgba(uint8(c[3]), uint8(c[4]), uint8(c[5]), 26))
		}
	}
	// a fixed scatter of stars, different on every card
	seed := uint32(id*7919 + 13)
	for i := 0; i < 34; i++ {
		seed = seed*1664525 + 1013904223
		x, y := float64(seed>>8%106)+2, float64(seed>>17%150)+2
		if i%7 == 0 {
			star(x, y, 4, cWhite)
		} else {
			circle(x, y, 0.7+float64(seed>>28)/12, rgba(255, 255, 255, 220))
		}
	}
	rrectS(2.5, 2.5, CW-5, CH-5, 9, 2.6, cWhite)
	rrectS(6.5, 6.5, CW-13, CH-13, 6, 1, rgba(120, 232, 255, 200))
	if id == 52 {
		// a ringed planet on the back
		circle(55, 76, 26, rgb(255, 150, 90))
		circle(48, 68, 19, rgba(255, 210, 150, 120))
		for _, w := range []float64{0, 1} {
			var pts []float64
			for q := 0; q <= 40; q++ {
				t := float64(q) / 40 * 2 * math.Pi
				pts = append(pts, 55+math.Cos(t)*(44-w*5), 76+math.Sin(t)*(10-w*2)+math.Cos(t)*6)
			}
			for q := 0; q+3 < len(pts); q += 2 {
				if pts[q+1] > 74 || pts[q] < 30 || pts[q] > 80 { // the ring passes behind the planet at the top
					line(pts[q], pts[q+1], pts[q+2], pts[q+3], 2-w, rgba(255, 240, 200, 230))
				}
			}
		}
		cardMask()
		return
	}
	r, s := id%13, id/13
	c := k.blk
	if s == 1 || s == 2 {
		c = k.red
	}
	rs := rankStr[r]
	if r == 8 {
		txt(rs, 8, 26, 32, c, -1)
	} else {
		txt(rs, 11, 26, 36, c, -1)
	}
	fillP(suitPath(s, 23, 58, 21), c)
	fillP(suitPath(s, 82, 29, 34), c)
	// the big pip glows
	fillP(suitPath(s, 55, 105, 82), rgba(c.R, c.G, c.B, 70))
	fillP(suitPath(s, 55, 104, 70), c)
	fillP(suitPathEx(s, 52, 97, 42, false), rgba(255, 255, 255, 120))
	cardMask()
}

// skinGlow is the colour a gem deck glows at a given phase (false: this deck doesn't glow).
func skinGlow(name string, ph float64) (col, bool) {
	switch name {
	case "Diamond", "Cosmic":
		return hsv(ph), true
	case "Ruby":
		return rgb(255, 40, 80), true
	case "Obsidian":
		return rgb(255, 104, 24), true
	case "Singularity":
		return hsv(0.74 + 0.09*math.Sin(ph*7)), true
	case "Infinity", "Prism", "Omega":
		return hsv(ph * 2), true
	}
	if f, ok := fancies[name]; ok {
		return f.glow, true
	}
	return col{}, false
}

// ell strokes part of an ellipse.
func ell(cx, cy, rx, ry, a0, a1, w float64, c col) {
	const n = 28
	for i := 0; i < n; i++ {
		t0, t1 := a0+(a1-a0)*float64(i)/n, a0+(a1-a0)*float64(i+1)/n
		line(cx+math.Cos(t0)*rx, cy+math.Sin(t0)*ry, cx+math.Cos(t1)*rx, cy+math.Sin(t1)*ry, w, c)
	}
}

// pips draws the rank and suit marks shared by the gem decks; the big pip gets a dark setting.
func gemPips(id int, c, under, hi col) {
	r, s := id%13, id/13
	rs := rankStr[r]
	if r == 8 {
		txt(rs, 9.5, 27.5, 32, under, -1)
		txt(rs, 8, 26, 32, c, -1)
	} else {
		txt(rs, 12.5, 27.5, 36, under, -1)
		txt(rs, 11, 26, 36, c, -1)
	}
	fillP(suitPath(s, 23, 58, 21), c)
	fillP(suitPath(s, 82, 29, 34), c)
	fillP(suitPath(s, 55, 105, 81), under)
	fillP(suitPath(s, 55, 104, 70), c)
	fillP(suitPathEx(s, 52, 97, 42, false), hi)
}

// fancy describes one of the top-shelf decks: a palette and a pattern to paint it with.
type fancy struct {
	pat             int // 0 facets, 1 flames, 2 circuit, 3 aurora, 4 smoke, 5 sunburst, 6 chrome, 7 waves, 8 hexes, 9 lightning, 10 diamonds, 11 nebula, 12 scales, 13 rings, 14 spiral, 15 shards
	base, edge, in  col
	tints           []col
	blk, red        col // pip colours for the black and red suits
	under, hi, glow col
	table           uint8 // how dark the panel behind the pips is
}

var fancies = map[string]fancy{
	"Sapphire": {0, rgb(10, 40, 150), rgb(226, 232, 244), rgba(170, 210, 255, 220),
		[]col{rgb(20, 70, 210), rgb(8, 30, 120), rgb(60, 130, 255), rgb(6, 20, 90), rgb(30, 90, 230), rgb(120, 180, 255)},
		rgb(240, 246, 255), rgb(150, 230, 255), rgb(2, 8, 50), rgba(255, 255, 255, 150), rgb(60, 120, 255), 170},
	"Inferno": {1, rgb(24, 4, 2), rgb(255, 150, 30), rgba(255, 220, 120, 220),
		[]col{rgb(120, 10, 0), rgb(200, 30, 0), rgb(255, 100, 0), rgb(255, 180, 30), rgb(255, 240, 150)},
		rgb(255, 244, 190), rgb(255, 140, 40), rgb(20, 0, 0), rgba(255, 255, 255, 150), rgb(255, 90, 10), 110},
	"Circuit": {2, rgb(4, 30, 20), rgb(60, 255, 150), rgba(60, 255, 150, 160),
		[]col{rgb(40, 230, 130), rgb(255, 210, 70)},
		rgb(120, 255, 190), rgb(255, 214, 90), rgb(0, 10, 6), rgba(255, 255, 255, 130), rgb(40, 255, 140), 120},
	"Aurora": {3, rgb(4, 10, 34), rgb(170, 255, 220), rgba(120, 200, 255, 200),
		[]col{rgb(40, 240, 150), rgb(60, 200, 255), rgb(170, 100, 255), rgb(120, 255, 200)},
		rgb(240, 255, 250), rgb(120, 255, 190), rgb(0, 4, 20), rgba(255, 255, 255, 140), rgb(60, 255, 170), 90},
	"Phantom": {4, rgb(8, 6, 16), rgb(214, 204, 255), rgba(190, 170, 255, 200),
		[]col{rgb(200, 190, 255), rgb(140, 120, 220), rgb(255, 255, 255), rgb(110, 90, 190)},
		rgb(244, 240, 255), rgb(190, 160, 255), rgb(0, 0, 0), rgba(255, 255, 255, 120), rgb(170, 140, 255), 60},
	"Solar": {5, rgb(255, 200, 40), rgb(255, 255, 255), rgba(255, 250, 200, 230),
		[]col{rgb(255, 170, 0), rgb(255, 226, 90), rgb(255, 120, 0), rgb(255, 244, 170)},
		rgb(60, 14, 0), rgb(170, 20, 0), rgb(255, 250, 220), rgba(255, 220, 120, 150), rgb(255, 200, 60), 0},
	"Infinity": {6, rgb(6, 6, 10), rgb(255, 255, 255), rgba(255, 255, 255, 200),
		nil, rgb(255, 255, 255), rgb(255, 214, 240), rgb(0, 0, 0), rgba(255, 255, 255, 110), rgb(255, 255, 255), 150},
	"Tidal":         fz(7, rgb(2, 20, 60), rgb(150, 240, 255), []col{rgb(0, 90, 170), rgb(0, 150, 200), rgb(40, 200, 220), rgb(160, 240, 250)}, rgb(240, 252, 255), rgb(255, 170, 150), rgb(40, 190, 255), 110),
	"Honeycomb":     fz(8, rgb(60, 30, 0), rgb(255, 214, 90), []col{rgb(255, 180, 20), rgb(230, 140, 0), rgb(255, 210, 80)}, rgb(40, 18, 0), rgb(150, 20, 0), rgb(255, 190, 40), 0),
	"Tempest":       fz(9, rgb(18, 22, 36), rgb(200, 220, 255), []col{rgb(255, 250, 170), rgb(150, 200, 255), rgb(255, 255, 255)}, rgb(236, 242, 255), rgb(255, 230, 110), rgb(170, 210, 255), 80),
	"Emerald Cut":   fz(0, rgb(0, 80, 40), rgb(255, 226, 120), []col{rgb(0, 150, 70), rgb(0, 70, 36), rgb(40, 210, 110), rgb(0, 50, 26), rgb(10, 170, 84), rgb(130, 255, 180)}, rgb(240, 255, 244), rgb(255, 226, 120), rgb(40, 255, 130), 170),
	"Amethyst":      fz(0, rgb(70, 10, 120), rgb(240, 220, 255), []col{rgb(130, 40, 200), rgb(60, 8, 110), rgb(180, 90, 250), rgb(44, 4, 84), rgb(150, 60, 226), rgb(226, 170, 255)}, rgb(250, 240, 255), rgb(255, 160, 220), rgb(190, 90, 255), 170),
	"Harlequin":     fz(10, rgb(12, 8, 10), rgb(255, 214, 90), []col{rgb(190, 16, 30), rgb(16, 14, 16), rgb(240, 236, 226)}, rgb(255, 232, 150), rgb(255, 232, 150), rgb(255, 60, 60), 190),
	"Nebula":        fz(11, rgb(8, 4, 26), rgb(255, 170, 240), []col{rgb(255, 60, 180), rgb(90, 80, 255), rgb(40, 200, 255), rgb(170, 60, 255)}, rgb(255, 255, 255), rgb(255, 170, 230), rgb(230, 90, 255), 70),
	"Frostfire":     fz(1, rgb(2, 8, 30), rgb(170, 240, 255), []col{rgb(10, 40, 140), rgb(20, 100, 220), rgb(60, 180, 255), rgb(150, 235, 255), rgb(240, 255, 255)}, rgb(255, 255, 255), rgb(255, 190, 120), rgb(90, 200, 255), 110),
	"Dragonscale":   fz(12, rgb(4, 40, 20), rgb(255, 214, 90), []col{rgb(10, 110, 60), rgb(20, 160, 90), rgb(220, 180, 50)}, rgb(255, 240, 170), rgb(255, 120, 60), rgb(60, 255, 140), 150),
	"Mainframe":     fz(2, rgb(6, 4, 30), rgb(60, 240, 255), []col{rgb(60, 240, 255), rgb(255, 70, 220)}, rgb(150, 250, 255), rgb(255, 130, 230), rgb(60, 240, 255), 120),
	"Ripple":        fz(13, rgb(20, 30, 50), rgb(230, 240, 255), []col{rgb(200, 220, 255), rgb(120, 170, 240), rgb(255, 255, 255)}, rgb(255, 255, 255), rgb(255, 190, 200), rgb(170, 210, 255), 100),
	"Spiral Galaxy": fz(14, rgb(4, 2, 16), rgb(200, 190, 255), []col{rgb(255, 255, 255), rgb(170, 190, 255), rgb(255, 170, 230)}, rgb(255, 255, 255), rgb(255, 200, 150), rgb(150, 160, 255), 60),
	"Shardstorm":    fz(15, rgb(10, 12, 20), rgb(255, 255, 255), []col{rgb(255, 80, 110), rgb(80, 200, 255), rgb(255, 214, 90), rgb(170, 110, 255), rgb(90, 255, 170)}, rgb(255, 255, 255), rgb(255, 214, 90), rgb(255, 255, 255), 170),
	"Sunset":        fz(3, rgb(40, 8, 50), rgb(255, 214, 150), []col{rgb(255, 90, 60), rgb(255, 160, 40), rgb(255, 80, 150), rgb(255, 220, 110)}, rgb(255, 250, 235), rgb(255, 220, 110), rgb(255, 130, 70), 90),
	"Wraith":        fz(4, rgb(2, 12, 8), rgb(170, 255, 210), []col{rgb(120, 255, 190), rgb(60, 200, 150), rgb(230, 255, 245), rgb(40, 140, 110)}, rgb(236, 255, 246), rgb(150, 255, 200), rgb(90, 255, 180), 60),
	"Eclipse":       fz(5, rgb(4, 4, 8), rgb(255, 236, 170), []col{rgb(14, 10, 6), rgb(40, 26, 6), rgb(255, 190, 60), rgb(90, 60, 10)}, rgb(255, 244, 200), rgb(255, 170, 60), rgb(255, 210, 90), 170),
	"Hellfire":      fz(1, rgb(6, 0, 12), rgb(230, 120, 255), []col{rgb(60, 0, 90), rgb(130, 10, 190), rgb(210, 50, 255), rgb(255, 130, 250), rgb(255, 230, 255)}, rgb(255, 240, 255), rgb(255, 120, 150), rgb(210, 60, 255), 120),
	"Prism":         fz(15, rgb(244, 246, 255), rgb(255, 255, 255), nil, rgb(20, 20, 40), rgb(190, 0, 70), rgb(255, 255, 255), 0),
	"Black Opal":    fz(0, rgb(4, 4, 10), rgb(170, 255, 240), nil, rgb(240, 255, 250), rgb(255, 150, 210), rgb(90, 255, 220), 150),
	"Celestial":     fz(14, rgb(6, 12, 50), rgb(255, 226, 120), []col{rgb(255, 236, 160), rgb(255, 255, 255), rgb(255, 200, 80)}, rgb(255, 244, 200), rgb(255, 200, 120), rgb(255, 220, 110), 70),
	"Omega":         fz(6, rgb(40, 28, 0), rgb(255, 226, 120), nil, rgb(255, 244, 190), rgb(255, 255, 255), rgb(255, 226, 120), 170),
}

// fz fills in a fancy deck from the handful of colours that actually differ between them.
func fz(pat int, base, edge col, tints []col, blk, red, glow col, table uint8) fancy {
	if tints == nil { // every colour of the rainbow
		for i := 0; i < 9; i++ {
			tints = append(tints, hsv(float64(i)/9))
		}
	}
	return fancy{pat, base, edge, rgba(edge.R, edge.G, edge.B, 200), tints, blk, red, rgb(0, 0, 0), rgba(255, 255, 255, 130), glow, table}
}

func renderFancy(id int, f fancy) {
	rrect(0, 0, CW, CH, 11, f.edge)
	rrect(1, 1, CW-2, CH-2, 10, f.base)
	seed := uint32(id*40503 + 7)
	rnd := func(n uint32) float64 { seed = seed*1664525 + 1013904223; return float64(seed >> 8 % n) }
	switch f.pat {
	case 0: // cut-stone facets
		edge := [][2]float64{{0, 0}, {36, 0}, {74, 0}, {110, 0}, {110, 40}, {110, 77}, {110, 114}, {110, 154}, {74, 154}, {36, 154}, {0, 154}, {0, 114}, {0, 77}, {0, 40}}
		for i := range edge {
			p, q := edge[i], edge[(i+1)%len(edge)]
			poly(f.tints[(i*3)%len(f.tints)], 55, 77, p[0], p[1], q[0], q[1])
			line(55, 77, p[0], p[1], 0.8, rgba(255, 255, 255, 80))
		}
		poly(rgba(255, 255, 255, 56), 12, 14, 40, 14, 22, 52, 8, 52)
	case 1: // flames licking up from the bottom, hotter toward the front
		for l, c := range f.tints {
			h := 150 - float64(l)*26
			for x := -10.0; x < 120; x += 22 {
				o, top := rnd(14), h*(0.6+rnd(40)/100)
				poly(c, x+o-15, 154, x+o-6, 154-top*0.55, x+o, 154-top, x+o+7, 154-top*0.5, x+o+15, 154)
			}
		}
	case 2: // glowing copper traces and solder pads
		for i := 0; i < 11; i++ {
			x, y := 8+rnd(96), 8+rnd(140)
			x2, y2 := 8+rnd(96), 8+rnd(140)
			c := f.tints[i%2]
			for _, st := range []struct {
				w float64
				a uint8
			}{{4, 50}, {1.4, 255}} {
				cc := rgba(c.R, c.G, c.B, st.a)
				line(x, y, x2, y, st.w, cc)
				line(x2, y, x2, y2, st.w, cc)
			}
			circle(x, y, 2.6, c)
			circle(x2, y2, 2.6, c)
			circle(x2, y2, 1.1, f.base)
		}
	case 3: // curtains of light over a starry sky
		for i := 0; i < 26; i++ {
			circle(rnd(110), rnd(154), 0.6+rnd(8)/10, rgba(255, 255, 255, 200))
		}
		for l, c := range f.tints {
			ph, y0 := rnd(60)/10, 26+float64(l)*24
			for x := 0.0; x < 110; x += 2 {
				y := y0 + math.Sin(x*0.06+ph)*14
				line(x, y, x, y+44, 2.2, rgba(c.R, c.G, c.B, 46))
				line(x, y, x, y+7, 2.2, rgba(c.R, c.G, c.B, 120))
			}
		}
	case 4: // drifting smoke
		for i := 0; i < 34; i++ {
			c := f.tints[i%len(f.tints)]
			circle(rnd(110), rnd(154), 8+rnd(20), rgba(c.R, c.G, c.B, 20))
		}
		for i := 0; i < 9; i++ {
			ell(rnd(110), rnd(154), 14+rnd(20), 8+rnd(12), rnd(6), rnd(6)+2.4, 1.1, rgba(230, 220, 255, 90))
		}
	case 5: // a sun: rays from the middle
		for i := 0; i < 28; i++ {
			a0 := float64(i) * 2 * math.Pi / 28
			wedge(55, 77, 0, 140, a0, a0+2*math.Pi/28, f.tints[i%2*2])
		}
		for q := 0; q < 6; q++ {
			circle(55, 77, 50-float64(q)*7, rgba(255, 250, 200, 44))
		}
	case 6: // polished chrome that splits the light
		holo(190)
		for i := 0; i < 5; i++ {
			y := 10 + float64(i)*32
			poly(rgba(0, 0, 0, 150), 0, y, 110, y-14, 110, y+6, 0, y+20)
		}
		poly(rgba(255, 255, 255, 60), 10, 0, 34, 0, -10, 154, -34, 154)
	case 7: // rolling waves, lighter toward the crest
		for l, c := range f.tints {
			ph, y0 := rnd(60)/10, 20+float64(l)*34
			for x := 0.0; x < 110; x += 2 {
				y := y0 + math.Sin(x*0.09+ph)*9
				line(x, y, x, 154, 2.2, c)
				line(x, y, x, y+3, 2.2, rgba(255, 255, 255, 150))
			}
		}
	case 8: // honeycomb
		for row := -1; row < 9; row++ {
			for q := -1; q < 5; q++ {
				cx, cy := float64(q)*28+float64(row&1)*14, float64(row)*24
				var pts []float64
				for k := 0; k < 6; k++ {
					an := math.Pi/6 + float64(k)*math.Pi/3
					pts = append(pts, cx+math.Cos(an)*14.5, cy+math.Sin(an)*14.5)
				}
				poly(f.tints[int(rnd(uint32(len(f.tints))))], pts...)
				for k := 0; k < 6; k++ {
					line(pts[k*2], pts[k*2+1], pts[(k*2+2)%12], pts[(k*2+3)%12], 1.6, f.base)
				}
			}
		}
	case 9: // forks of lightning
		for i := 0; i < 16; i++ {
			circle(rnd(110), rnd(154), 14+rnd(20), rgba(120, 140, 190, 16))
		}
		for b := 0; b < 5; b++ {
			x, y, c := 10+rnd(90), 0.0, f.tints[b%len(f.tints)]
			for y < 154 {
				x2, y2 := x+rnd(30)-15, y+10+rnd(16)
				line(x, y, x2, y2, 5, rgba(c.R, c.G, c.B, 46))
				line(x, y, x2, y2, 1.5, c)
				x, y = x2, y2
			}
		}
	case 10: // a jester's diamonds
		for row := -1; row < 8; row++ {
			for q := -1; q < 6; q++ {
				cx, cy := float64(q)*22+float64(row&1)*11, float64(row)*22
				poly(f.tints[(q+row*2+9)%len(f.tints)], cx, cy-22, cx+11, cy, cx, cy+22, cx-11, cy)
			}
		}
	case 11: // clouds of glowing gas
		for i := 0; i < 46; i++ {
			c := f.tints[i%len(f.tints)]
			circle(rnd(110), rnd(154), 10+rnd(26), rgba(c.R, c.G, c.B, 22))
		}
		for i := 0; i < 34; i++ {
			circle(rnd(110), rnd(154), 0.5+rnd(10)/10, rgba(255, 255, 255, 220))
		}
	case 12: // overlapping scales
		for row := 0; row < 11; row++ {
			for q := -1; q < 6; q++ {
				cx, cy := float64(q)*22+float64(row&1)*11, float64(row)*15
				circle(cx, cy, 13, f.base)
				circle(cx, cy, 11.5, f.tints[int(rnd(2))])
				ell(cx, cy, 8, 8, 0.3, 2.8, 1.4, f.tints[2])
			}
		}
	case 13: // ripples spreading from two drops
		for _, o := range [][2]float64{{30, 44}, {84, 120}} {
			for k := 1; k < 12; k++ {
				c := f.tints[k%len(f.tints)]
				ring(o[0], o[1], float64(k)*11, 1.6, rgba(c.R, c.G, c.B, uint8(230-k*16)))
			}
		}
	case 14: // a spiral galaxy
		for i := 0; i < 40; i++ {
			circle(rnd(110), rnd(154), 0.5+rnd(8)/10, rgba(255, 255, 255, 190))
		}
		for arm := 0; arm < 3; arm++ {
			c := f.tints[arm%len(f.tints)]
			for t := 0.0; t < 1; t += 0.012 {
				an, r := float64(arm)*2*math.Pi/3+t*5.4, 4+t*62
				circle(55+math.Cos(an)*r, 77+math.Sin(an)*r*1.15, 5.5-t*3.6, rgba(c.R, c.G, c.B, uint8(150-t*100)))
			}
		}
		circle(55, 77, 12, rgba(255, 255, 255, 60))
		circle(55, 77, 6, cWhite)
	case 15: // a burst of shards
		for i := 0; i < 26; i++ {
			c := f.tints[i%len(f.tints)]
			an, r, w := rnd(628)/100, 20+rnd(80), 0.12+rnd(22)/100
			x1, y1 := 55+math.Cos(an)*r, 77+math.Sin(an)*r*1.3
			x2, y2 := 55+math.Cos(an+w)*r*0.9, 77+math.Sin(an+w)*r*1.2
			poly(rgba(c.R, c.G, c.B, 215), 55, 77, x1, y1, x2, y2)
			line(55, 77, x1, y1, 0.7, rgba(255, 255, 255, 120))
		}
	}
	rrectS(2.5, 2.5, CW-5, CH-5, 9, 2.8, f.edge)
	rrectS(6.5, 6.5, CW-13, CH-13, 6, 1, f.in)
	if id == 52 {
		// the back carries the deck's emblem: an eight-point star, or the endless loop
		if f.pat == 6 {
			for _, w := range []struct {
				w float64
				c col
			}{{9, rgb(0, 0, 0)}, {5, cWhite}} {
				ell(38, 77, 17, 15, 0, 2*math.Pi, w.w, w.c)
				ell(72, 77, 17, 15, 0, 2*math.Pi, w.w, w.c)
			}
		} else {
			circle(55, 77, 30, rgba(0, 0, 0, 120))
			star(55, 77, 30, f.edge)
			star(55, 77, 15, f.glow)
		}
		cardMask()
		return
	}
	if f.table > 0 {
		poly(rgba(0, 0, 0, f.table), 24, 18, 86, 18, 102, 42, 102, 114, 86, 138, 24, 138, 8, 114, 8, 42)
	}
	c := f.blk
	if s := id / 13; s == 1 || s == 2 {
		c = f.red
	}
	gemPips(id, c, f.under, f.hi)
	cardMask()
}

// renderRuby: the card is a cut ruby in a gold setting.
func renderRuby(id int, k Skin) {
	gold := rgb(255, 214, 90)
	rrect(0, 0, CW, CH, 11, gold)
	rrect(1, 1, CW-2, CH-2, 10, rgb(150, 6, 30))
	edge := [][2]float64{{0, 0}, {36, 0}, {74, 0}, {110, 0}, {110, 40}, {110, 77}, {110, 114}, {110, 154}, {74, 154}, {36, 154}, {0, 154}, {0, 114}, {0, 77}, {0, 40}}
	tint := []col{rgb(206, 12, 44), rgb(118, 0, 24), rgb(236, 44, 74), rgb(94, 0, 20), rgb(178, 8, 36), rgb(255, 84, 112), rgb(140, 2, 30)}
	for i := range edge {
		p, q := edge[i], edge[(i+1)%len(edge)]
		poly(tint[(i*3)%len(tint)], 55, 77, p[0], p[1], q[0], q[1])
		line(55, 77, p[0], p[1], 0.8, rgba(255, 170, 190, 110))
	}
	// light caught in the stone
	poly(rgba(255, 255, 255, 60), 12, 14, 40, 14, 22, 52, 8, 52)
	poly(rgba(255, 255, 255, 36), 46, 14, 58, 14, 34, 62, 26, 62)
	poly(rgba(255, 200, 210, 44), 98, 104, 104, 104, 92, 142, 80, 142)
	rrectS(2.5, 2.5, CW-5, CH-5, 9, 3.2, gold)
	rrectS(6.5, 6.5, CW-13, CH-13, 6, 1, rgba(255, 240, 190, 220))
	for _, p := range [][2]float64{{4, 4}, {106, 4}, {4, 150}, {106, 150}} { // gold claws at the corners
		circle(p[0], p[1], 6, gold)
		circle(p[0], p[1], 3, rgb(255, 244, 190))
	}
	if id == 52 {
		gem(55, 64, 72, rgb(255, 70, 100), rgb(255, 180, 195), rgb(150, 0, 34), rgb(255, 226, 230))
		for _, p := range [][2]float64{{22, 26}, {88, 26}, {22, 128}, {88, 128}} {
			star(p[0], p[1], 7, gold)
		}
		cardMask()
		return
	}
	// a darker table so the pips stand out
	poly(rgba(70, 0, 16, 190), 24, 18, 86, 18, 102, 42, 102, 114, 86, 138, 24, 138, 8, 114, 8, 42)
	for _, p := range [][4]float64{{24, 18, 86, 18}, {86, 18, 102, 42}, {102, 114, 86, 138}, {86, 138, 24, 138}, {24, 138, 8, 114}, {8, 42, 24, 18}, {102, 42, 102, 114}, {8, 42, 8, 114}} {
		line(p[0], p[1], p[2], p[3], 1, rgba(255, 150, 175, 220))
	}
	c, hi := col(gold), rgba(255, 250, 200, 170)
	if s := id / 13; s == 1 || s == 2 {
		c, hi = rgb(255, 232, 238), rgba(255, 150, 180, 150)
	}
	gemPips(id, c, rgb(50, 0, 12), hi)
	star(94, 138, 5, gold)
	star(16, 140, 4, gold)
	cardMask()
}

// lavaCrack is a glowing vein through volcanic glass.
func lavaCrack(pts ...float64) {
	for _, st := range []struct {
		w float64
		c col
	}{{6, rgba(255, 70, 0, 70)}, {2.6, rgb(255, 120, 20)}, {1, rgb(255, 236, 150)}} {
		for i := 0; i+3 < len(pts); i += 2 {
			line(pts[i], pts[i+1], pts[i+2], pts[i+3], st.w, st.c)
		}
	}
}

// renderObsidian: black volcanic glass, fractured, with lava still glowing in the cracks.
func renderObsidian(id int, k Skin) {
	rrect(0, 0, CW, CH, 11, rgb(120, 124, 140))
	rrect(1, 1, CW-2, CH-2, 10, rgb(9, 9, 13))
	// the big curved flakes glass breaks into
	poly(rgb(26, 26, 36), 0, 0, 72, 0, 30, 62)
	poly(rgb(15, 15, 21), 72, 0, 110, 0, 110, 52, 60, 42)
	poly(rgb(20, 20, 29), 0, 62, 30, 62, 50, 154, 0, 154)
	poly(rgb(30, 30, 42), 110, 52, 110, 154, 50, 154, 72, 92)
	poly(rgb(12, 12, 17), 30, 62, 60, 42, 72, 92, 50, 154)
	for _, p := range [][4]float64{{72, 0, 30, 62}, {30, 62, 50, 154}, {60, 42, 110, 52}, {72, 92, 110, 52}, {72, 92, 50, 154}, {30, 62, 60, 42}} {
		line(p[0], p[1], p[2], p[3], 0.8, rgba(170, 176, 200, 70))
	}
	// glassy reflections
	poly(rgba(255, 255, 255, 34), 8, 12, 34, 12, 16, 46, 6, 46)
	poly(rgba(255, 255, 255, 20), 40, 12, 50, 12, 24, 58, 18, 58)
	lavaCrack(0, 122, 20, 108, 34, 124, 56, 112, 76, 132, 96, 118, 110, 126)
	lavaCrack(62, 0, 70, 18, 90, 26, 110, 14)
	lavaCrack(34, 124, 30, 142, 40, 154)
	rrectS(2.5, 2.5, CW-5, CH-5, 9, 2.8, rgb(186, 192, 210))
	rrectS(6.5, 6.5, CW-13, CH-13, 6, 1, rgba(255, 120, 40, 190))
	if id == 52 {
		// a knapped blade in the middle
		poly(rgb(196, 202, 220), 55, 26, 74, 70, 62, 124, 55, 132, 48, 124, 36, 70)
		poly(rgb(18, 18, 26), 55, 32, 70, 70, 60, 120, 55, 126, 50, 120, 40, 70)
		poly(rgb(44, 44, 60), 55, 32, 70, 70, 55, 80)
		poly(rgb(30, 30, 42), 55, 80, 60, 120, 55, 126, 50, 120)
		line(55, 32, 55, 126, 0.8, rgba(200, 206, 226, 160))
		lavaCrack(40, 70, 55, 80, 70, 70)
		cardMask()
		return
	}
	c, hi := col(rgb(228, 234, 246)), rgba(255, 255, 255, 110)
	if s := id / 13; s == 1 || s == 2 {
		c, hi = rgb(255, 104, 34), rgba(255, 236, 150, 190)
	}
	gemPips(id, c, rgb(0, 0, 0), hi)
	cardMask()
}

// hole draws a black hole and its glowing disk, tilted toward us.
func hole(cx, cy, k float64) {
	disk := func(a0, a1 float64) {
		ell(cx, cy, 46*k, 13*k, a0, a1, 7*k, rgba(255, 110, 20, 110))
		ell(cx, cy, 44*k, 12*k, a0, a1, 3.4*k, rgb(255, 170, 70))
		ell(cx, cy, 41*k, 10.5*k, a0, a1, 1.3*k, rgb(255, 244, 210))
	}
	disk(math.Pi, 2*math.Pi) // the far side of the disk
	// light bent over the top of the hole
	ell(cx, cy-2*k, 22*k, 21*k, math.Pi, 2*math.Pi, 3*k, rgba(255, 140, 40, 150))
	ell(cx, cy-2*k, 21*k, 20*k, math.Pi, 2*math.Pi, 1.2*k, rgb(255, 232, 190))
	circle(cx, cy, 18*k, rgb(0, 0, 0))
	ring(cx, cy, 18.5*k, 1.4*k, rgb(214, 196, 255))
	disk(0, math.Pi) // the near side crosses in front
}

// renderSingularity: a black hole on every card.
func renderSingularity(id int, k Skin) {
	rrect(0, 0, CW, CH, 11, cWhite)
	rrect(1, 1, CW-2, CH-2, 10, rgb(2, 2, 7))
	cx, cy := 55.0, 80.0
	// starlight smeared into arcs around the hole
	seed := uint32(id*2654435761 + 99)
	for i := 0; i < 30; i++ {
		seed = seed*1664525 + 1013904223
		a := float64(seed>>8%628) / 100
		r := 30 + float64(seed>>20%52)
		ell(cx, cy, r, r*1.25, a, a+0.1+18/r/3, 0.9, rgba(200, 210, 255, uint8(90+seed>>26)))
	}
	rrectS(2.5, 2.5, CW-5, CH-5, 9, 2.4, cWhite)
	rrectS(6.5, 6.5, CW-13, CH-13, 6, 1, rgba(190, 150, 255, 220))
	if id == 52 {
		hole(cx, 74, 1)
		cardMask()
		return
	}
	hole(cx, 100, 0.9)
	c, hi := col(rgb(246, 246, 255)), rgba(200, 180, 255, 150)
	if s := id / 13; s == 1 || s == 2 {
		c, hi = rgb(255, 176, 66), rgba(255, 244, 200, 170)
	}
	gemPips(id, c, rgb(0, 0, 0), hi)
	cardMask()
}

func cardImg(skin, id int) *ebiten.Image {
	if cardCacheS != S {
		for _, im := range cardCache {
			im.Deallocate()
		}
		cardCache = map[int]*ebiten.Image{}
		cardCacheS = S
	}
	key := skin*100 + id
	if im, ok := cardCache[key]; ok {
		return im
	}
	im := ebiten.NewImage(int(math.Ceil(CW*S))+4, int(math.Ceil(CH*S))+4)
	ps, pox, poy := scr, OX, OY
	scr, OX, OY = im, 2, 2
	renderCard(id, skins[skin])
	scr, OX, OY = ps, pox, poy
	cardCache[key] = im
	return im
}

// drawCard draws card id (52 = back) centered at cx,cy.
func drawCard(id int, cx, cy, sc, rot, xs float64, tint float64) {
	drawCardS(curSkin, id, cx, cy, sc, rot, xs, tint)
}

func drawCardS(skin, id int, cx, cy, sc, rot, xs float64, tint float64) {
	im := cardImg(skin, id)
	b := im.Bounds()
	base := func(dx, dy float64) *ebiten.DrawImageOptions {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
		op.GeoM.Scale(sc*xs, sc)
		op.GeoM.Rotate(rot)
		op.GeoM.Translate(float64(X(cx+dx)), float64(Y(cy+dy)))
		return op
	}
	sh := base(2, 4)
	sh.ColorScale.Scale(0, 0, 0, 0.28)
	scr.DrawImage(im, sh)
	// the gem decks all glow, each in its own colour
	_, dia := skinGlow(skins[skin].name, 0)
	hsv := func(ph float64) col {
		c, _ := skinGlow(skins[skin].name, ph)
		return c
	}
	if dia && xs > 0.3 {
		// a halo that drifts through the spectrum around every diamond card
		h := hsv(iceClock*0.22 + cx*0.0008 + cy*0.0005)
		pulse := 0.75 + 0.25*math.Sin(iceClock*2.4+cx*0.01)
		for i, k := range []float64{1.11, 1.055} {
			o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendLighter}
			o.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
			o.GeoM.Scale(sc*xs*k, sc*(1+(k-1)*0.72))
			o.GeoM.Rotate(rot)
			o.GeoM.Translate(float64(X(cx)), float64(Y(cy)))
			al := float32((0.22 + 0.26*float64(i)) * pulse)
			o.ColorScale.Scale(float32(h.R)/255*al, float32(h.G)/255*al, float32(h.B)/255*al, al)
			scr.DrawImage(im, o)
		}
	}
	op := base(0, 0)
	if tint < 1 {
		op.ColorScale.Scale(float32(tint), float32(tint), float32(tint), 1)
	}
	scr.DrawImage(im, op)
	if dia && xs > 0.6 {
		// the whole face shimmers like a hologram
		h := hsv(iceClock*0.3 - cx*0.002 - cy*0.001)
		fl := base(0, 0)
		fl.Blend = ebiten.BlendLighter
		fl.ColorScale.Scale(float32(h.R)/255*0.13, float32(h.G)/255*0.13, float32(h.B)/255*0.13, 0.13)
		scr.DrawImage(im, fl)
	}
	if (skins[skin].name == "Pure Gold" || dia) && xs > 0.6 {
		// a wave of light rolls across every gold card on the table
		if g := math.Sin(iceClock*2.2 - cx*0.012 - cy*0.006); g > 0.55 {
			fl := base(0, 0)
			fl.Blend = ebiten.BlendLighter
			fl.ColorScale.ScaleAlpha(float32((g - 0.55) * 0.9))
			if dia {
				// the flash runs through the spectrum like light through a stone
				h := hsv(iceClock*0.35 + cx*0.0012)
				fl.ColorScale.Scale(0.55+float32(h.R)/570, 0.55+float32(h.G)/570, 0.55+float32(h.B)/570, 1)
			}
			scr.DrawImage(im, fl)
		}
		st := spriteImg("pstar", 32, 32, func() {
			poly(cWhite, 16, 0, 19, 13, 32, 16, 19, 19, 16, 32, 13, 19, 0, 16, 13, 13)
		})
		if skins[skin].name == "Singularity" {
			// points of light circling the card, bigger as they swing round the front
			for q := 0; q < 6; q++ {
				ang := iceClock*1.7 + float64(q)*math.Pi/3
				o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendLighter}
				o.GeoM.Translate(-sprPad-16*S, -sprPad-16*S)
				f := (0.34 + 0.24*math.Sin(ang)) * sc
				o.GeoM.Scale(f, f)
				o.GeoM.Translate(math.Cos(ang)*66*S*sc*xs, (math.Sin(ang)*22+6)*S*sc)
				o.GeoM.Rotate(rot)
				o.GeoM.Translate(float64(X(cx)), float64(Y(cy)))
				o.ColorScale.Scale(1, 0.82, 0.5, 1)
				scr.DrawImage(st, o)
			}
		}
		for i, p := range [][2]float64{{-38, -60}, {36, -40}, {-30, 10}, {40, 30}, {-12, 62}, {30, 66}, {2, -22}} {
			tw := math.Sin(iceClock*3.1 + float64(i)*1.7 + cx*0.013)
			if tw <= 0 {
				continue
			}
			tw = tw * tw
			o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendLighter}
			o.GeoM.Translate(-sprPad-16*S, -sprPad-16*S)
			f := (0.4 + 0.5*tw) * sc
			if dia {
				f *= 1.35
			}
			o.GeoM.Scale(f, f)
			o.GeoM.Rotate(iceClock * 0.9)
			o.GeoM.Translate(p[0]*S*sc*xs, p[1]*S*sc)
			o.GeoM.Rotate(rot)
			o.GeoM.Translate(float64(X(cx)), float64(Y(cy)))
			if dia {
				h := hsv(iceClock*0.5 + float64(i)*0.17)
				o.ColorScale.Scale(0.6+float32(h.R)/640, 0.6+float32(h.G)/640, 0.6+float32(h.B)/640, 1)
			} else {
				o.ColorScale.Scale(1, 0.93, 0.6, 1)
			}
			o.ColorScale.ScaleAlpha(float32(tw))
			scr.DrawImage(st, o)
		}
	}
	if skins[skin].name == "Ice" && xs > 0.6 {
		st := spriteImg("pstar", 32, 32, func() {
			poly(cWhite, 16, 0, 19, 13, 32, 16, 19, 19, 16, 32, 13, 19, 0, 16, 13, 13)
		})
		for i, p := range [][2]float64{{-36, -56}, {34, -18}, {-24, 46}, {38, 60}, {4, -64}} {
			tw := math.Sin(iceClock*2.3 + float64(i)*1.9 + cx*0.01)
			if tw <= 0 {
				continue
			}
			tw = tw * tw * tw
			o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendLighter}
			o.GeoM.Translate(-sprPad-16*S, -sprPad-16*S)
			f := (0.35 + 0.35*tw) * sc
			o.GeoM.Scale(f, f)
			o.GeoM.Rotate(iceClock * 0.6)
			o.GeoM.Translate(p[0]*S*sc*xs, p[1]*S*sc)
			o.GeoM.Rotate(rot)
			o.GeoM.Translate(float64(X(cx)), float64(Y(cy)))
			o.ColorScale.ScaleAlpha(float32(tw))
			scr.DrawImage(st, o)
		}
	}
}

var iceClock float64

// ---- chips ----

var chipDenoms = []Cash{1, 5, 25, 100, 500, 1000, 5000, 10000, 100000, 1000000, 10000000, 50000000, 100000000, 500000000, 1000000000}

// technoVal is what the Techno Chip is worth: whatever you type in beside the tray.
var technoVal Cash = 1e15

func stdChip(d Cash) bool {
	for _, c := range chipDenoms {
		if c == d {
			return true
		}
	}
	return false
}

// parseCash reads an amount typed by hand: 2500, 1,000,000, 5e20, 2.5Qi.
func parseCash(s string) (Cash, bool) {
	s = strings.ToLower(strings.NewReplacer(",", "", " ", "", "_", "").Replace(s))
	mult := 1.0
	for _, u := range []struct {
		s string
		v float64
	}{{"qi", 1e18}, {"sx", 1e21}, {"sp", 1e24}, {"oc", 1e27}, {"no", 1e30}, {"dc", 1e33}, {"k", 1e3}, {"m", 1e6}, {"b", 1e9}, {"t", 1e12}, {"q", 1e15}} {
		if strings.HasSuffix(s, u.s) {
			s, mult = strings.TrimSuffix(s, u.s), u.v
			break
		}
	}
	f, err := strconv.ParseFloat(s, 64)
	if f *= mult; err != nil || math.IsNaN(f) || f < 1 || f > float64(maxCash) {
		return 0, false
	}
	return whole(f), true
}

// technoUI is the box where you set the Techno Chip's value.
func (a *App) technoUI() {
	txt("Techno Chip value", 348, 667, 13, rgb(120, 240, 255), -1)
	if a.field(&a.technoS, 346, 677, 124, 27, 14, fmtT(technoVal)) {
		a.focus = nil
	}
	if v, ok := parseCash(a.technoS); ok && v != technoVal {
		technoVal = v
		a.save()
	}
}

// the size of a chip in the tray
const trayR = 18

type traySlot struct {
	d       Cash
	x, y, r float64
	techno  bool
}

func (t traySlot) draw(x, y float64) {
	if !t.techno {
		chip(x, y, t.r, t.d, true)
		return
	}
	r := t.r
	sprite(fmt.Sprint("techno|", r, t.d), x-r-1, y-r-1, 2*r+2, 2.2*r+2, func() { chipTechno(r+1, r+1, r, t.d, true) })
	chipTwinkle(x, y, r)
}

// tray is the rack of chips you bet with: two rows of eight, every chip in the game, with the
// Techno Chip last.
func tray(bal Cash) []traySlot {
	var out []traySlot
	x, y := 22.0, 646.0
	for i, d := range chipDenoms {
		if i == 8 { // second row
			x, y = 22, 692
		}
		out = append(out, traySlot{d, x + trayR, y, trayR, false})
		x += 2*trayR + 4
	}
	return append(out, traySlot{technoVal, x + trayR, y, trayR, true})
}

func chipLabel(d Cash) string {
	if d >= 1000000000000 {
		return fmt.Sprint(idiv(d, 1000000000000), "T")
	}
	if d >= 1000000000 {
		return fmt.Sprint(idiv(d, 1000000000), "B")
	}
	if d >= 1000000 {
		return fmt.Sprint(idiv(d, 1000000), "M")
	}
	if d >= 1000 {
		return fmt.Sprint(idiv(d, 1000), "K")
	}
	return fmt.Sprint(d)
}

func chipCol(d Cash) col {
	switch {
	case d >= 1000:
		return rgb(240, 190, 0)
	case d >= 500:
		return rgb(125, 45, 175)
	case d >= 100:
		return rgb(28, 28, 28)
	case d >= 25:
		return rgb(20, 150, 60)
	case d >= 5:
		return rgb(205, 20, 20)
	}
	return rgb(120, 130, 150)
}

func chip(x, y, r float64, d Cash, label bool) {
	sprite(fmt.Sprint("chip|", r, d, label), x-r-1, y-r-1, 2*r+2, 2.2*r+2, func() { chipRaw(r+1, r+1, r, d, label) })
	if d >= 100000 {
		chipTwinkle(x, y, r)
	}
}

// chipTwinkle is the 100K chip's shimmer.
func chipTwinkle(x, y, r float64) {
	st := spriteImg("pstar", 32, 32, func() {
		poly(cWhite, 16, 0, 19, 13, 32, 16, 19, 19, 16, 32, 13, 19, 0, 16, 13, 13)
	})
	for i := 0; i < 3; i++ {
		tw := math.Sin(iceClock*2.6 + float64(i)*2.1 + x*0.02)
		if tw <= 0 {
			continue
		}
		tw = tw * tw
		an := float64(i)*2.3 + 0.6
		o := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendLighter}
		o.GeoM.Translate(-sprPad-16*S, -sprPad-16*S)
		f := r / 36 * (0.5 + 0.6*tw)
		o.GeoM.Scale(f, f)
		o.GeoM.Rotate(iceClock * 0.8)
		o.GeoM.Translate(float64(X(x+math.Cos(an)*r*0.62)), float64(Y(y+math.Sin(an)*r*0.62)))
		o.ColorScale.ScaleAlpha(float32(tw))
		scr.DrawImage(st, o)
	}
}

func chipRaw(x, y, r float64, d Cash, label bool) {
	if !stdChip(d) {
		chipTechno(x, y, r, d, label)
		return
	}
	switch {
	case d >= 50000000:
		chipHuge(x, y, r, d, label)
	case d >= 10000000:
		chip10M(x, y, r, label)
	case d >= 1000000:
		chip1M(x, y, r, label)
	case d >= 100000:
		chip100K(x, y, r, label)
	case d >= 10000:
		chip10K(x, y, r, label)
	case d >= 5000:
		chip5K(x, y, r, label)
	case d >= 1000:
		chip1K(x, y, r, label)
	default:
		chipDraw(x, y, r, d, label, chipCol(d), cWhite, rgb(20, 20, 20))
	}
}

func chipText(s string, x, y, r float64, ink col) {
	sz := r * 0.56
	if len(s) > 2 {
		sz = r * 0.44
	}
	if len(s) > 3 {
		sz = r * 0.38
	}
	txt(s, x, y, sz, ink, 0)
}

func rimMarks(x, y, r float64, n int, r0, r1, w float64, c col, off float64) {
	for i := 0; i < n; i++ {
		a := off + float64(i)*2*math.Pi/float64(n)
		line(x+r*r0*math.Cos(a), y+r*r0*math.Sin(a), x+r*r1*math.Cos(a), y+r*r1*math.Sin(a), r*w, c)
	}
}

func rimGems(x, y, r float64, n int, at, size float64, c col, off float64) {
	for i := 0; i < n; i++ {
		a := off + float64(i)*2*math.Pi/float64(n)
		cx, cy := x+r*at*math.Cos(a), y+r*at*math.Sin(a)
		ux, uy := math.Cos(a)*r*size, math.Sin(a)*r*size
		vx, vy := -math.Sin(a)*r*size*0.6, math.Cos(a)*r*size*0.6
		poly(c, cx+ux, cy+uy, cx+vx, cy+vy, cx-ux, cy-uy, cx-vx, cy-vy)
	}
}

// 1K: gold with a doubled rim pattern.
func chip1K(x, y, r float64, label bool) {
	g := rgb(236, 178, 0)
	circle(x, y+r*0.1, r, rgba(0, 0, 0, 90))
	circle(x, y, r, g)
	rimMarks(x, y, r, 8, 0.74, 0.97, 0.24, cWhite, 0)
	rimMarks(x, y, r, 8, 0.8, 0.92, 0.1, rgb(120, 80, 0), math.Pi/8)
	ring(x, y, r*0.98, r*0.05, rgba(0, 0, 0, 120))
	circle(x, y, r*0.66, cWhite)
	ring(x, y, r*0.6, r*0.07, g)
	ring(x, y, r*0.5, r*0.03, g)
	if label {
		chipText("1K", x, y, r, rgb(90, 60, 0))
	}
}

// 5K: magenta with diamond inlays and a gold edge.
func chip5K(x, y, r float64, label bool) {
	m := rgb(205, 30, 115)
	gold := rgb(255, 205, 60)
	circle(x, y+r*0.1, r, rgba(0, 0, 0, 90))
	circle(x, y, r, gold)
	circle(x, y, r*0.93, m)
	rimGems(x, y, r, 8, 0.8, 0.14, cWhite, 0)
	rimMarks(x, y, r, 8, 0.74, 0.86, 0.06, gold, math.Pi/8)
	circle(x, y, r*0.66, gold)
	circle(x, y, r*0.61, cWhite)
	ring(x, y, r*0.52, r*0.04, m)
	if label {
		chipText("5K", x, y, r, rgb(120, 10, 60))
	}
}

// 10K: black and gold with gem studs.
func chip10K(x, y, r float64, label bool) {
	gold, blk := rgb(255, 200, 50), rgb(16, 16, 20)
	circle(x, y+r*0.1, r, rgba(0, 0, 0, 100))
	circle(x, y, r, gold)
	circle(x, y, r*0.92, blk)
	rimMarks(x, y, r, 16, 0.72, 0.88, 0.07, gold, 0)
	rimGems(x, y, r, 4, 0.8, 0.13, rgb(120, 230, 255), math.Pi/4)
	circle(x, y, r*0.68, gold)
	circle(x, y, r*0.63, blk)
	ring(x, y, r*0.55, r*0.03, gold)
	ring(x, y, r*0.48, r*0.02, rgba(255, 200, 50, 160))
	if label {
		chipText("10K", x, y, r, gold)
	}
}

// 100K: the showpiece. Rainbow jewelled rim, platinum band, crowned centre.
func chip100K(x, y, r float64, label bool) {
	gold := rgb(255, 210, 70)
	circle(x, y+r*0.1, r, rgba(0, 0, 0, 110))
	circle(x, y, r, gold)
	const n = 24
	for i := 0; i < n; i++ {
		a0, a1 := float64(i)*2*math.Pi/n, float64(i+1)*2*math.Pi/n
		wedge(x, y, r*0.7, r*0.94, a0, a1, hsv(float64(i)/n))
	}
	rimGems(x, y, r, 12, 0.82, 0.1, cWhite, math.Pi/12)
	ring(x, y, r*0.94, r*0.04, gold)
	circle(x, y, r*0.72, gold)
	circle(x, y, r*0.67, rgb(238, 242, 250))
	rimMarks(x, y, r, 24, 0.58, 0.66, 0.03, rgb(170, 180, 200), 0)
	circle(x, y, r*0.56, gold)
	circle(x, y, r*0.52, rgb(18, 22, 60))
	ring(x, y, r*0.45, r*0.02, rgba(255, 210, 70, 180))
	star(x, y-r*0.3, r*0.11, gold)
	star(x, y+r*0.31, r*0.08, rgb(150, 230, 255))
	if label {
		chipText("100K", x, y, r, gold)
	}
}

// chip1M: black and platinum, set with ice-blue stones.
func chip1M(x, y, r float64, label bool) {
	plat := rgb(226, 232, 242)
	circle(x, y+r*0.1, r, rgba(0, 0, 0, 110))
	circle(x, y, r, plat)
	circle(x, y, r*0.93, rgb(14, 14, 20))
	rimMarks(x, y, r, 16, 0.72, 0.93, 0.06, plat, math.Pi/16)
	rimGems(x, y, r, 16, 0.83, 0.085, rgb(150, 230, 255), 0)
	ring(x, y, r*0.7, r*0.05, plat)
	circle(x, y, r*0.65, rgb(30, 34, 50))
	ring(x, y, r*0.56, r*0.025, rgb(150, 230, 255))
	star(x, y-r*0.37, r*0.12, cWhite)
	star(x, y+r*0.38, r*0.09, plat)
	if label {
		chipText("1M", x, y, r, cWhite)
	}
}

// chip10M: crimson and gold with a full spectrum band - the top of the rack.
func chip10M(x, y, r float64, label bool) {
	gold := rgb(255, 214, 80)
	circle(x, y+r*0.1, r, rgba(0, 0, 0, 110))
	circle(x, y, r, gold)
	circle(x, y, r*0.94, rgb(124, 8, 32))
	const n = 12
	for i := 0; i < n; i++ {
		a0 := float64(i) * 2 * math.Pi / n
		wedge(x, y, r*0.76, r*0.94, a0, a0+math.Pi/n, gold)
	}
	rimGems(x, y, r, 12, 0.85, 0.08, cWhite, math.Pi/24)
	ring(x, y, r*0.74, r*0.04, gold)
	for i := 0; i < 24; i++ {
		a0, a1 := float64(i)*2*math.Pi/24, float64(i+1)*2*math.Pi/24
		wedge(x, y, r*0.56, r*0.71, a0, a1, hsv(float64(i)/24))
	}
	circle(x, y, r*0.57, gold)
	circle(x, y, r*0.52, rgb(22, 6, 12))
	poly(gold, x-r*0.2, y-r*0.26, x-r*0.2, y-r*0.4, x-r*0.1, y-r*0.33, x, y-r*0.44, x+r*0.1, y-r*0.33, x+r*0.2, y-r*0.4, x+r*0.2, y-r*0.26)
	star(x, y+r*0.38, r*0.09, gold)
	if label {
		chipText("10M", x, y+r*0.04, r, gold)
	}
}

// chipHuge covers 50M and up: one design, colour-coded by size, flashier as it climbs.
func chipHuge(x, y, r float64, d Cash, label bool) {
	rim, body, ink := rgb(60, 220, 200), rgb(4, 60, 66), col(cWhite) // 50M: teal
	bands := 0
	switch {
	case d >= 1000000000: // 1B: black with a double spectrum
		rim, body, ink, bands = cWhite, rgb(6, 6, 10), cWhite, 2
	case d >= 500000000: // 500M: white gold
		rim, body, ink, bands = rgb(255, 226, 120), rgb(250, 246, 232), rgb(120, 80, 0), 1
	case d >= 100000000: // 100M: royal blue
		rim, body = rgb(140, 190, 255), rgb(14, 34, 130)
	}
	circle(x, y+r*0.1, r, rgba(0, 0, 0, 110))
	circle(x, y, r, rim)
	circle(x, y, r*0.94, body)
	rimMarks(x, y, r, 20, 0.76, 0.94, 0.05, rim, 0)
	rimGems(x, y, r, 10, 0.85, 0.085, cWhite, math.Pi/10)
	ring(x, y, r*0.74, r*0.04, rim)
	for b := 0; b < bands; b++ {
		r0 := 0.6 - float64(b)*0.1
		for i := 0; i < 24; i++ {
			a0, a1 := float64(i)*2*math.Pi/24, float64(i+1)*2*math.Pi/24
			wedge(x, y, r*r0, r*(r0+0.1), a0, a1, hsv(float64(i)/24+float64(b)*0.5))
		}
	}
	circle(x, y, r*0.5, body)
	ring(x, y, r*0.5, r*0.03, rim)
	star(x, y-r*0.34, r*0.1, rim)
	star(x, y+r*0.35, r*0.08, rim)
	if label {
		chipText(chipLabel(d), x, y, r, ink)
	}
}

// technoCol is the Techno Chip's neon: it runs through the spectrum by value, red at the
// bottom to violet at a sextillion and beyond.
func technoCol(d Cash) col {
	t := math.Log10(math.Max(1, float64(d))) / 21
	return hsv(0.77 * math.Min(1, t))
}

// chipTechno: black glass with a fat neon strip. It is worth whatever you set it to.
func chipTechno(x, y, r float64, d Cash, label bool) {
	n := technoCol(d)
	pale := rgb(uint8((int(n.R)+255)/2), uint8((int(n.G)+255)/2), uint8((int(n.B)+255)/2))
	circle(x, y+r*0.1, r, rgba(0, 0, 0, 110))
	circle(x, y, r, rgb(4, 5, 12))
	// the strip: a wide glow with a hot core
	ring(x, y, r*0.84, r*0.3, rgba(n.R, n.G, n.B, 70))
	ring(x, y, r*0.84, r*0.17, n)
	ring(x, y, r*0.84, r*0.05, pale)
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		x0, y0 := x+r*0.74*math.Cos(a), y+r*0.74*math.Sin(a)
		x1, y1 := x+r*0.56*math.Cos(a+0.3), y+r*0.56*math.Sin(a+0.3)
		line(x0, y0, x1, y1, r*0.09, n)
		circle(x1, y1, r*0.075, pale)
	}
	circle(x, y, r*0.5, rgb(8, 10, 22))
	ring(x, y, r*0.5, r*0.07, n)
	if label {
		s := fmtT(d)
		if d >= 1e6 {
			s = shortN(float64(d))
		}
		sz := r * 0.5
		if tw := txtW(s, sz); tw > r*0.84 {
			sz *= r * 0.84 / tw
		}
		txt(s, x, y, sz, pale, 0)
	}
}

// chipGrey is the "can't afford it" look.
func chipGrey(x, y, r float64, d Cash) {
	sprite(fmt.Sprint("chipg|", r, d), x-r-1, y-r-1, 2*r+2, 2.2*r+2, func() {
		chipDraw(r+1, r+1, r, d, true, rgb(92, 96, 92), rgb(150, 154, 150), rgb(105, 105, 105))
	})
}

func chipDraw(x, y, r float64, d Cash, label bool, c, light, ink col) {
	circle(x, y+r*0.1, r, rgba(0, 0, 0, 90))
	circle(x, y, r, c)
	for i := 0; i < 6; i++ {
		a := float64(i) * math.Pi / 3
		line(x+r*0.74*math.Cos(a), y+r*0.74*math.Sin(a), x+r*0.97*math.Cos(a), y+r*0.97*math.Sin(a), r*0.3, light)
	}
	ring(x, y, r*0.98, r*0.05, rgba(0, 0, 0, 120))
	circle(x, y, r*0.66, light)
	ring(x, y, r*0.6, r*0.07, c)
	if label {
		s := chipLabel(d)
		sz := r * 0.62
		if len(s) > 2 {
			sz = r * 0.5
		}
		if len(s) > 3 {
			sz = r * 0.4
		}
		txt(s, x, y, sz, ink, 0)
	}
}

// chipStack draws a small pile representing amt, bottom chip centered at x,y.
func chipStack(x, y, r float64, amt Cash) {
	if amt <= 0 {
		return
	}
	ds := []Cash{100000, 10000, 5000, 1000, 500, 100, 25, 5, 1}
	var chips []Cash
	rem := amt
	for _, d := range ds {
		for rem >= d && len(chips) < 40 {
			chips = append(chips, d)
			rem -= d
		}
	}
	if len(chips) > 7 {
		chips = chips[:7]
	}
	for i := len(chips) - 1; i >= 0; i-- {
		chip(x, y-float64(len(chips)-1-i)*r*0.24, r, chips[i], false)
	}
}

// ---- widgets ----

func (a *App) hot(x, y, w, h float64) bool {
	return a.mx >= x && a.mx < x+w && a.my >= y && a.my < y+h
}

func (a *App) button(label string, x, y, w, h float64, on bool) bool {
	hov := on && a.hot(x, y, w, h)
	sprite(fmt.Sprint("btn|", label, w, h, on, hov), x, y, w, h+6, func() { buttonRaw(label, w, h, on, hov) })
	if hov && a.click {
		sfx("click")
		return true
	}
	return false
}

// field is a one-line text box. Click to type; returns true when Enter is pressed in it.
func (a *App) field(s *string, x, y, w, h float64, maxLen int, hint string) bool {
	on := a.focus == s
	if a.click {
		if a.hot(x, y, w, h) {
			a.focus, a.focusMax, on = s, maxLen, true
		} else if on {
			a.focus, on = nil, false
		}
	}
	sprite(fmt.Sprint("field|", w, h, on), x, y, w, h, func() {
		rrect(0, 0, w, h, 7, rgb(12, 12, 12))
		c := rgb(90, 90, 90)
		if on {
			c = cGold
		}
		rrectS(1, 1, w-2, h-2, 6, 1.5, c)
	})
	sz := h * 0.56
	show, c := *s, col(cWhite)
	if show == "" && !on {
		show, c = hint, rgb(140, 140, 140)
	}
	for txtW(show, sz) > w-20 && len(show) > 1 {
		show = show[1:]
	}
	txt(show, x+10, y+h/2, sz, c, -1)
	if on && int(a.now*2)%2 == 0 {
		cx := x + 11 + txtW(show, sz)
		rect(cx, y+h*0.2, 2, h*0.6, cWhite)
	}
	return on && a.enter
}

// btnKinds colours a button by what kind of thing it does, going by how its label starts.
var btnKinds = []struct {
	words      []string
	edge, body col
}{
	// the two menu settings
	{[]string{"Luck: on"}, rgb(110, 230, 90), rgb(22, 74, 10)},
	{[]string{"Luck: off"}, rgb(150, 150, 150), rgb(52, 52, 52)},
	{[]string{"Short numbers"}, rgb(120, 150, 255), rgb(26, 30, 96)},
	// go ahead: start a round, take a card, stay in
	{[]string{"Deal", "Start", "Play", "Spin", "Roll", "Hit", "Draw", "Call", "Check", "Higher", "Rebet", "Reveal", "Go to War", "Join", "Open table", "Host", "Apply", "Got it", "Quick Pick", "Next", "Continue", "Again", "Resume"}, rgb(70, 200, 105), rgb(10, 66, 30)},
	// back out or destroy
	{[]string{"Fold", "Surrender", "Wipe", "Remove", "Leave", "Cancel", "Kick", "Lower", "Discard"}, rgb(230, 80, 80), rgb(86, 12, 16)},
	// put more in
	{[]string{"Raise", "Bet", "Double", "Split", "Max", "Pot", "1/2 Pot", "All in", "+", "-"}, rgb(255, 160, 50), rgb(92, 44, 0)},
	// hold where you are
	{[]string{"Stand", "Stay", "Pass"}, rgb(90, 160, 255), rgb(12, 40, 100)},
	// money in or out of the bank
	{[]string{"Buy", "Cash Out", "Upgrade ", "Standard", "Premium", "Elite", "Royal", "Imperial", "Take"}, rgb(255, 214, 60), rgb(84, 62, 0)},
	// wear it
	{[]string{"Equip", "Fit"}, rgb(60, 215, 205), rgb(0, 62, 62)},
	// augment abilities
	{[]string{"Pulse", "Coin flip"}, rgb(200, 120, 255), rgb(58, 16, 96)},
	// rooms
	{[]string{"The Club", "VIP Room", "Billionaire", "Trillionaire", "Main Floor"}, rgb(190, 150, 90), rgb(48, 30, 12)},
}

func btnCols(label string) (edge, body col) {
	for _, k := range btnKinds {
		for _, w := range k.words {
			if strings.HasPrefix(label, w) {
				return k.edge, k.body
			}
		}
	}
	return rgb(70, 70, 70), rgb(14, 14, 14) // settings, navigation and the rest stay plain
}

func buttonRaw(label string, w, h float64, on, hov bool) {
	r := math.Min(12, h*0.28)
	rrect(0, 4, w, h, r, rgba(0, 0, 0, 110))
	edge, body := btnCols(label)
	if hov {
		edge, body = rgb(255, 210, 40), rgb(body.R+34, body.G+34, body.B+34)
	}
	if !on {
		edge, body = rgb(45, 45, 45), rgb(14, 14, 14)
	}
	rrect(0, 0, w, h, r, edge)
	rrect(2, 2, w-4, h-4, r-2, body)
	rrect(5, 4, w-10, h*0.4, r-3, rgba(255, 255, 255, 16))
	tc := cWhite
	if !on {
		tc = rgb(105, 105, 105)
	}
	sz := h * 0.46
	if tw := txtW(label, sz); tw > w-24 {
		sz *= (w - 24) / tw
	}
	otxtRaw(label, w/2, h/2, sz, tc, 0)
}

func plaque(x, y, w float64, amount string, name string, you bool) {
	sprite(fmt.Sprint("plq|", w, amount, name, you), x-w/2, y, w, 76, func() { plaqueRaw(w/2, 0, w, amount, name, you) })
}

func plaqueRaw(x, y, w float64, amount string, name string, you bool) {
	rrect(x-w/2, y, w, 40, 4, rgb(120, 0, 0))
	rect(x-w/2+3, y+3, w-6, 34, rgb(165, 8, 8))
	asz := 25.0
	if tw := txtW(amount, asz); tw > w-12 {
		asz *= (w - 12) / tw
	}
	otxtRaw(amount, x, y+19, asz, cWhite, 0)
	nw := w * 0.72
	bg, fg := rgb(215, 215, 215), rgb(40, 40, 40)
	if you {
		bg, fg = rgb(255, 214, 0), rgb(40, 30, 0)
	}
	rrect(x-nw/2, y+40, nw, 34, 3, rgb(60, 60, 60))
	rect(x-nw/2+3, y+42, nw-6, 29, bg)
	// long names shrink to fit the plate
	sz := 22.0
	if tw := txtW(name, sz); tw > nw-14 {
		sz *= (nw - 14) / tw
	}
	txt(name, x, y+56, sz, fg, 0)
}

func banner(s string, y, size float64, c color.Color) {
	if s == "" {
		return
	}
	w := txtW(s, size) + 60
	sprite(fmt.Sprint("ban|", s, size, c), 640-w/2, y-size, w, size*2, func() {
		rrect(0, size*0.2, w, size*1.6, size*0.8, rgba(0, 0, 0, 120))
		otxtRaw(s, w/2, size, size, c, 0)
	})
}

func feltBG() {
	b := scr.Bounds()
	w, h := float32(b.Dx()), float32(b.Dy())
	cx, cy := w/2, h*0.46
	rad := float32(math.Hypot(float64(w), float64(h))) * 0.62
	in, out := tbl().in, tbl().out
	vs := []ebiten.Vertex{{DstX: cx, DstY: cy, SrcX: 1, SrcY: 1, ColorR: in[0], ColorG: in[1], ColorB: in[2], ColorA: 1}}
	var is []uint16
	const n = 48
	for i := 0; i <= n; i++ {
		a := float64(i) * 2 * math.Pi / n
		vs = append(vs, ebiten.Vertex{DstX: cx + rad*float32(math.Cos(a)), DstY: cy + rad*float32(math.Sin(a)), SrcX: 1, SrcY: 1, ColorR: out[0], ColorG: out[1], ColorB: out[2], ColorA: 1})
		if i > 0 {
			is = append(is, 0, uint16(i), uint16(i+1))
		}
	}
	scr.Fill(tbl().base)
	scr.DrawTriangles(vs, is, whitePx, nil)
}

func ease(t float64) float64 {
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return 1 - math.Pow(1-t, 3)
}

func die(cx, cy, sz float64, n int, rot float64) {
	spriteRot(fmt.Sprint("die|", sz, n), cx, cy, sz+6, sz+6, rot, func() { dieRaw(sz/2+3, sz/2+3, sz, n, 0) })
}

func dieRaw(cx, cy, sz float64, n int, rot float64) {
	p := &vector.Path{}
	c, s := math.Cos(rot), math.Sin(rot)
	tr := func(x, y float64) (float32, float32) { return X(cx + x*c - y*s), Y(cy + x*s + y*c) }
	h := sz / 2
	r := sz * 0.16
	corners := [][2]float64{{-h, -h}, {h, -h}, {h, h}, {-h, h}}
	for i := 0; i < 4; i++ {
		a, b := corners[i], corners[(i+1)%4]
		dx, dy := (b[0]-a[0])/sz, (b[1]-a[1])/sz
		x0, y0 := tr(a[0]+dx*r, a[1]+dy*r)
		x1, y1 := tr(b[0]-dx*r, b[1]-dy*r)
		if i == 0 {
			p.MoveTo(x0, y0)
		} else {
			p.LineTo(x0, y0)
		}
		p.LineTo(x1, y1)
		bx, by := tr(b[0], b[1])
		nb := corners[(i+2)%4]
		ex, ey := tr(b[0]+(nb[0]-b[0])/sz*r, b[1]+(nb[1]-b[1])/sz*r)
		p.ArcTo(bx, by, ex, ey, L(r))
	}
	p.Close()
	fillP(p, rgb(250, 250, 250))
	strokeP(p, 2, rgb(150, 150, 150))
	pip := func(x, y float64) {
		px, py := cx+(x*c-y*s)*sz*0.27, cy+(x*s+y*c)*sz*0.27
		circle(px, py, sz*0.085, rgb(20, 20, 20))
	}
	if n%2 == 1 {
		pip(0, 0)
	}
	if n >= 2 {
		pip(-1, -1)
		pip(1, 1)
	}
	if n >= 4 {
		pip(1, -1)
		pip(-1, 1)
	}
	if n == 6 {
		pip(-1, 0)
		pip(1, 0)
	}
}

// ---- sprite cache: static vector art is rendered once per scale ----

const sprPad = 3

var (
	sprites  = map[string]*ebiten.Image{}
	spritesS float64
)

func purgeSprites() {
	if spritesS != S || len(sprites) > 2500 {
		for _, im := range sprites {
			im.Deallocate()
		}
		sprites = map[string]*ebiten.Image{}
		spritesS = S
	}
}

// spriteImg renders fn (local logical coords, origin top-left) into a cached image.
func spriteImg(key string, w, h float64, fn func()) *ebiten.Image {
	if im, ok := sprites[key]; ok {
		return im
	}
	im := ebiten.NewImage(int(math.Ceil(w*S))+2*sprPad, int(math.Ceil(h*S))+2*sprPad)
	ps, pox, poy := scr, OX, OY
	scr, OX, OY = im, sprPad, sprPad
	fn()
	scr, OX, OY = ps, pox, poy
	sprites[key] = im
	return im
}

func sprite(key string, x, y, w, h float64, fn func()) {
	im := spriteImg(key, w, h, fn)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(math.Round(float64(X(x)))-sprPad, math.Round(float64(Y(y)))-sprPad)
	scr.DrawImage(im, op)
}

// spriteAbs is sprite() for code that draws in absolute table coordinates.
func spriteAbs(key string, x, y, w, h float64, fn func()) {
	sprite(key, x, y, w, h, func() {
		OX -= x * S
		OY -= y * S
		fn()
	})
}

// spriteRot draws a cached w x h sprite centered at cx,cy with rotation.
func spriteRot(key string, cx, cy, w, h, rot float64, fn func()) {
	im := spriteImg(key, w, h, fn)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-sprPad-w*S/2, -sprPad-h*S/2)
	op.GeoM.Rotate(rot)
	op.GeoM.Translate(float64(X(cx)), float64(Y(cy)))
	scr.DrawImage(im, op)
}

func arcPath(cx, cy, r, a0, a1 float64) *vector.Path {
	p := &vector.Path{}
	p.MoveTo(X(cx+r*math.Cos(a0)), Y(cy+r*math.Sin(a0)))
	p.Arc(X(cx), Y(cy), L(r), float32(a0), float32(a1), vector.Clockwise)
	return p
}

func pill(s string, x, y, size float64, bg, fg color.Color) {
	tw := txtW(s, size) + size*1.2
	h := size * 1.5
	sprite(fmt.Sprint("pill|", s, size, bg, fg), x-tw/2, y-h/2, tw, h, func() {
		rrect(0, 0, tw, h, h/2, bg)
		txt(s, tw/2, h/2, size, fg, 0)
	})
}

func chipScaled(x, y, r float64, d Cash) {
	const br = 29.0
	im := spriteImg(fmt.Sprint("chipfly|", br, d), 2*br+2, 2.2*br+2, func() { chipRaw(br+1, br+1, br, d, true) })
	k := r / br
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-sprPad-(br+1)*S, -sprPad-(br+1)*S)
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(float64(X(x)), float64(Y(y)))
	scr.DrawImage(im, op)
}

type pileCol struct {
	d Cash
	n int
}

// every chip, biggest first
var pileDs = []Cash{1000000000000000, 1000000000, 500000000, 100000000, 50000000, 10000000, 1000000, 100000, 10000, 5000, 1000, 500, 100, 25, 5, 1}

// pileDsNow slots your Techno Chip into the list by value, so stacks and piles are built
// from it and show its colour.
func pileDsNow() []Cash {
	if stdChip(technoVal) || technoVal == pileDs[0] {
		return pileDs
	}
	out := make([]Cash, 0, len(pileDs)+1)
	done := false
	for _, d := range pileDs {
		if !done && technoVal > d {
			out, done = append(out, technoVal), true
		}
		out = append(out, d)
	}
	return out
}

func pileCols(amt Cash) []pileCol {
	var cols []pileCol
	for _, d := range pileDsNow() {
		if q := idiv(amt, d); q > 0 {
			cols = append(cols, pileCol{d, int(min(q, 1000))})
			amt -= q * d
		}
	}
	return cols
}

// chipPile draws amt as side-by-side stacks, one per denomination.
func chipPile(x, y, r float64, amt Cash) {
	cols := pileCols(amt)
	sp := 2*r + 3
	for i, c := range cols {
		cx := x + (float64(i)-float64(len(cols)-1)/2)*sp
		for k := 0; k < c.n && k < 14; k++ {
			chip(cx, y-float64(k)*r*0.24, r, c.d, false)
		}
	}
}

// pileTop is where a chip of denomination d lands on the pile for amt.
func pileTop(x, y, r float64, amt, d Cash) (float64, float64) {
	cols := pileCols(amt)
	sp := 2*r + 3
	for i, c := range cols {
		if c.d == d {
			k := c.n - 1
			if k > 13 {
				k = 13
			}
			return x + (float64(i)-float64(len(cols)-1)/2)*sp, y - float64(k)*r*0.24
		}
	}
	return x, y
}

// seatPile is the stack of chips beside a name plate showing how much that player has.
// It breaks the amount into smaller chips than strictly needed so a bigger stack looks bigger.
func seatPile(x, y, w float64, amt Cash) { seatPileR(x, y, w, amt, 11) }

func seatPileR(x, y, w float64, amt Cash, r float64) {
	ds := pileDsNow()
	start := len(ds) - 1
	for i, d := range ds {
		if idiv(amt, d) >= 4 {
			start = i
			break
		}
	}
	var cols []pileCol
	rem := amt
	for _, d := range ds[start:] {
		if q := idiv(rem, d); q > 0 && len(cols) < 3 {
			cols = append(cols, pileCol{d, int(min(q, 1000))})
			rem -= q * d
		}
	}
	for i, c := range cols {
		cx := x - w/2 - r - 15 - float64(len(cols)-1-i)*(2*r+2) // clear of the turn highlight
		for k := 0; k < c.n && k < 14; k++ {
			chip(cx, y+60-float64(k)*r*0.26, r, c.d, false)
		}
	}
}

// eraseRect wipes a rectangle of the current target back to transparent.
func eraseRect(x, y, w, h float64) {
	op := &ebiten.DrawImageOptions{Blend: ebiten.BlendClear}
	op.GeoM.Scale(float64(L(w))/3, float64(L(h))/3)
	op.GeoM.Translate(float64(X(x)), float64(Y(y)))
	scr.DrawImage(whitePx, op)
}
