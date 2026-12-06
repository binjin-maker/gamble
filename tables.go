package main

import (
	"math"
	"math/rand"
)

// Tables are the rooms of the casino. Each has its own crowd, stakes, look and set of games.
type Table struct {
	name, blurb, lock string
	stack             int64 // what each bot sits down with
	blind             int64 // Hold'em big blind
	minBet            int64
	luck              float64
	house             string // skin the dealer uses
	games             []string
	in, out           [3]float32
	base              col
}

var tables = []Table{
	{name: "Main Floor", blurb: "", stack: 500, blind: 10, house: "Classic",
		in: [3]float32{0.07, 0.46, 0.13}, out: [3]float32{0.01, 0.2, 0.05}, base: rgb(3, 51, 13)},
	{name: "The Club", blurb: "+10% luck  ·  neon crowd, 5K stacks", lock: "Own the Neon or Ice skin to get into the Club",
		stack: 5000, blind: 100, luck: 0.10, house: "Neon",
		games: []string{"Texas Hold'em", "Blackjack", "Blackjack+", "Hi-Lo", "Watattac", "Crazy 8s", "Roulette", "Slots", "Craps", "Keno"},
		in:    [3]float32{0.36, 0.07, 0.44}, out: [3]float32{0.04, 0.02, 0.15}, base: rgb(10, 5, 38)},
	{name: "VIP Room", blurb: "+15% luck  ·  high rollers, 100K stacks  ·  1,000 minimum", lock: "Own the Pure Gold or Diamond skin to enter the VIP Room",
		stack: 100000, blind: 2000, minBet: 1000, luck: 0.15, house: "Pure Gold",
		games: []string{"Texas Hold'em", "Five Card Draw", "Three Card Poker", "Blackjack+", "Watattac", "Baccarat"},
		in:    [3]float32{0.30, 0.06, 0.09}, out: [3]float32{0.04, 0.02, 0.03}, base: rgb(10, 5, 8)},
	{name: "Billionaire's Table", blurb: "+20% luck  ·  billion-buckaroo stacks  ·  1,000,000 minimum", lock: "Own the Obsidian, Cosmic or Singularity skin to sit at the Billionaire's Table",
		stack: 1000000000, blind: 2000000, minBet: 1000000, luck: 0.20, house: "Cosmic",
		games: []string{"Texas Hold'em", "Five Card Draw", "Three Card Poker", "Blackjack+", "Watattac", "Baccarat", "Hi-Lo"},
		in:    [3]float32{0.13, 0.13, 0.19}, out: [3]float32{0.01, 0.01, 0.03}, base: rgb(3, 3, 8)},
	{name: "Trillionaire's Table", blurb: "+25% luck  ·  trillion-buckaroo stacks  ·  1,000,000,000 minimum", lock: "Own the Phantom, Solar or Infinity skin to sit at the Trillionaire's Table",
		stack: 1000000000000, blind: 2000000000, minBet: 1000000000, luck: 0.25, house: "Infinity",
		games: []string{"Texas Hold'em", "Five Card Draw", "Three Card Poker", "Blackjack+", "Watattac", "Baccarat", "Hi-Lo"},
		in:    [3]float32{0.04, 0.22, 0.20}, out: [3]float32{0.0, 0.03, 0.04}, base: rgb(0, 8, 10)},
}

var curTable int
var botSkins = map[string]int{}
var botFx = map[string]int{} // each bot's move effect

func tbl() *Table { return &tables[curTable] }

// botStack is what a bot sits down (or rebuys) with. On the Main Floor the two regulars
// with the nicer decks (Emerald, Royal) are the better-off ones.
func botStack(name string) int64 {
	if k := botSkins[name]; curTable == 0 && (k == 2 || k == 3) {
		return 7500
	}
	return tbl().stack
}

func skinIdx(name string) int {
	for i, k := range skins {
		if k.name == name {
			return i
		}
	}
	return 0
}

func (t *Table) has(game string) bool {
	if t.games == nil {
		return true
	}
	for _, g := range t.games {
		if g == game {
			return true
		}
	}
	return false
}

func (a *App) tableOpen(i int) bool {
	tri := a.owned[skinIdx("Phantom")] || a.owned[skinIdx("Solar")] || a.owned[skinIdx("Infinity")]
	bil := tri
	for i, k := range skins { // any deck from Obsidian up
		bil = bil || (k.price >= 10000000 && a.owned[i])
	}
	if i == 4 {
		return tri
	}
	vip := bil || a.owned[skinIdx("Pure Gold")] || a.owned[skinIdx("Diamond")] || a.owned[skinIdx("Ruby")]
	switch i {
	case 3:
		return bil
	case 1:
		return vip || a.owned[skinIdx("Neon")] || a.owned[skinIdx("Ice")]
	case 2:
		return vip
	}
	return true
}

// more regulars, for when someone at the table busts out or cashes out
var botExtras = []string{"Rosa", "Gus", "Vera", "Otis", "June", "Earl", "Ruby", "Walt", "Nell", "Cash"}
var extraUsed = map[string]bool{}

func rollSkin() int {
	r, s := rand.Float64(), "Classic"
	switch curTable {
	case 0:
		switch {
		case r < 0.35:
		case r < 0.65:
			s = "Crimson"
		case r < 0.85:
			s = "Emerald"
		default:
			s = "Royal"
		}
	case 1:
		switch {
		case r < 0.55:
			s = "Neon"
		case r < 0.88:
			s = "Ice"
		case r < 0.98:
			s = "Pure Gold"
		default:
			s = "Diamond"
		}
	case 2:
		s = "Pure Gold"
		if r < 0.3 {
			s = "Diamond"
		}
	case 4:
		s = []string{"Aurora", "Phantom", "Phantom", "Solar", "Solar", "Infinity", "Circuit", "Inferno"}[rand.Intn(8)]
	case 3:
		switch {
		case r < 0.4:
			s = "Obsidian"
		case r < 0.7:
			s = "Ruby"
		case r < 0.88:
			s = "Cosmic"
		case r < 0.94:
			s = "Singularity"
		default:
			s = "Diamond"
		}
	}
	return skinIdx(s)
}

// rollFx picks a bot's move effect to suit the room: plain on the Main Floor, flashy in
// the Club, and matched to the deck in the VIP Room.
func rollFx(skin int) int {
	pick := func(names ...string) int {
		n := names[rand.Intn(len(names))]
		for i, e := range effects {
			if e.name == n {
				return i
			}
		}
		return 0
	}
	switch curTable {
	case 1:
		return pick("Stardust", "Neon Bolt", "Neon Bolt", "Frost", "Confetti", "Blue Flame", "Comet", "Rainbow")
	case 4:
		return pick("Plasma", "Blizzard", "Dragon Fire", "Starfall", "Void Rift", "Rainbow Storm", "Big Bang")
	case 3:
		return pick("Supernova", "Aurora", "Lightning", "Ruby Sparks", "Lava", "Event Horizon", "Diamond Dust")
	case 2:
		if skins[skin].name == "Diamond" {
			return pick("Diamond Dust", "Diamond Dust", "Galaxy")
		}
		return pick("Pure Gold Sparkles", "Pure Gold Sparkles", "Galaxy", "Comet")
	}
	return pick("None", "None", "White Trail", "White Trail", "Gold Sparkles", "Ember")
}

// rollBotSkins decides what deck each regular brought tonight.
func rollBotSkins() {
	extraUsed = map[string]bool{}
	for _, n := range append(append([]string{}, botNames...), botExtras...) {
		botSkins[n] = rollSkin()
		botFx[n] = rollFx(botSkins[n])
	}
}

// botRefill is the between-hands look at a bot's bankroll. need is what it has to cover,
// target what a normal rebuy would bring it to. A bot whose pile has got silly for this
// room (or who'd have to reload a silly amount) leaves and someone new takes the seat.
// Returns how many chips appeared or left with them, and a line for the seat to say.
func (a *App) botRefill(name *string, stack *int64, x, y float64, need, target int64) (int64, string) {
	lim := 30 * botStack(*name)
	rich, short := *stack > lim, *stack < need
	if !rich && !short {
		return 0, ""
	}
	old, was := *name, *stack
	to := max(botStack(old), target)
	line := pick("Reloading. ", "Buying back in. ", "More chips. ")
	if rich || to > lim {
		var free []string
		for _, n := range botExtras {
			if !extraUsed[n] && n != old {
				free = append(free, n)
			}
		}
		if len(free) == 0 { // everyone's been through already: start the list over
			extraUsed = map[string]bool{}
			for _, n := range botExtras {
				if n != old {
					free = append(free, n)
				}
			}
		}
		delete(extraUsed, old)
		*name = free[rand.Intn(len(free))]
		extraUsed[*name] = true
		botSkins[*name] = rollSkin()
		botFx[*name] = rollFx(botSkins[*name])
		to = botStack(*name)
		if to < need {
			to = max(to, target)
		}
		if rich {
			a.say(old + " cashes out with " + fmtN(was) + ". " + *name + " takes the seat.")
		} else {
			a.say(old + " is out. " + *name + " takes the seat.")
		}
		line = pick("Deal me in. ", "Room for one more? ", "Evening, all. ")
	}
	*stack = to
	// the new chips arrive from off the table
	for k := 0; k < 6; k++ {
		a.fly(pileCols(to)[0].d, x+rnd(40), -40, x+rnd(16), y+24, 16, 12, float64(k)*0.07, func() { sfx("chip") }).noFx = true
	}
	return to - was, line + fmtN(to) + "."
}

// botCard deals a card in that bot's own deck.
func botCard(v *vcard, name string) *vcard {
	v.skin, v.fx = botSkins[name], botFx[name]
	v.house = true
	return v
}

// tableDecor is the room dressing drawn over the felt.
func tableDecor() {
	switch curTable {
	case 1:
		spriteAbs("decor1", 0, 0, 1280, 720, func() {
			for i, c := range []col{rgba(255, 60, 210, 16), rgba(60, 230, 255, 14), rgba(255, 60, 210, 12)} {
				x := 200 + float64(i)*440
				poly(c, x-30, 0, x+30, 0, x+250, 720, x-250, 720)
			}
			for _, y := range []float64{2, 713} {
				line(0, y, 1280, y, 7, rgba(255, 60, 210, 50))
				line(0, y, 1280, y, 2.5, rgb(255, 120, 225))
				line(0, y+5, 1280, y+5, 1.5, rgba(70, 232, 255, 200))
			}
		})
	case 4:
		spriteAbs("decor4", 0, 0, 1280, 720, func() {
			// northern lights behind a triple gold frame
			for l, c := range []col{rgb(40, 240, 150), rgb(60, 200, 255), rgb(170, 100, 255)} {
				for x := 0.0; x < 1280; x += 4 {
					y := 150 + float64(l)*150 + math.Sin(x*0.008+float64(l)*2)*60
					line(x, y, x, y+170, 4.4, rgba(c.R, c.G, c.B, 13))
				}
			}
			for k, c := range []col{rgb(255, 214, 80), rgb(255, 255, 255), rgb(255, 214, 80)} {
				o := 5 + float64(k)*5
				rrectS(o, o, 1280-2*o, 720-2*o, 14-float64(k)*3, 2.2-float64(k)*0.6, c)
			}
			for _, p := range [][2]float64{{5, 360}, {1275, 360}, {640, 5}, {640, 715}, {5, 5}, {1275, 5}, {5, 715}, {1275, 715}} {
				poly(cWhite, p[0], p[1]-11, p[0]+11, p[1], p[0], p[1]+11, p[0]-11, p[1])
				poly(rgb(255, 214, 80), p[0], p[1]-7, p[0]+7, p[1], p[0], p[1]+7, p[0]-7, p[1])
			}
		})
	case 3:
		spriteAbs("decor3", 0, 0, 1280, 720, func() {
			seed := uint32(77)
			for i := 0; i < 150; i++ { // a night sky
				seed = seed*1664525 + 1013904223
				x, y := float64(seed>>8%1280), float64(seed>>19%720)
				if i%11 == 0 {
					star(x, y, 5, rgba(255, 255, 255, 110))
				} else {
					circle(x, y, 1+float64(seed>>30)/2, rgba(255, 255, 255, 70))
				}
			}
			rrectS(5, 5, 1270, 710, 14, 2.5, rgb(226, 232, 242))
			rrectS(10, 10, 1260, 700, 10, 1, rgba(255, 214, 80, 200))
			for _, p := range [][2]float64{{5, 360}, {1275, 360}, {640, 5}, {640, 715}, {5, 5}, {1275, 5}, {5, 715}, {1275, 715}} {
				poly(rgb(255, 214, 80), p[0], p[1]-9, p[0]+9, p[1], p[0], p[1]+9, p[0]-9, p[1])
			}
		})
	case 2:
		spriteAbs("decor2", 0, 0, 1280, 720, func() {
			for i := -8; i < 16; i++ {
				x := float64(i) * 90
				line(x, 0, x+720, 720, 1, rgba(255, 215, 100, 11))
				line(x+720, 0, x, 720, 1, rgba(255, 215, 100, 11))
			}
			rrectS(5, 5, 1270, 710, 14, 2.5, rgb(214, 170, 60))
			rrectS(10, 10, 1260, 700, 10, 1, rgba(255, 230, 150, 120))
			for _, p := range [][2]float64{{5, 360}, {1275, 360}, {640, 5}, {640, 715}} {
				poly(rgb(255, 232, 150), p[0], p[1]-9, p[0]+9, p[1], p[0], p[1]+9, p[0]-9, p[1])
			}
		})
	}
}
