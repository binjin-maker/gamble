package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Scene interface {
	Frame(a *App)
	Idle() bool
}

type step struct {
	at float64
	fn func()
}

type Queue struct {
	steps  []step
	cursor float64
}

type App struct {
	scene Scene
	menu  *Menu
	bal   int64
	sound bool

	mx, my            float64
	down              bool
	click, clickLatch bool
	now, dt           float64
	last              time.Time
	fixedDt           float64
	q                 Queue

	toast    string
	toastT   float64
	typed    string
	savedB   int64
	savedS   bool
	off      *ebiten.Image
	hook     func(a *App)
	flies    []*flyChip
	seen     map[string]bool
	helpOpen string
	confirm  bool
	quitAsk  bool
	wipeAsk  bool
	name     string  // online username
	focus    *string // text field being typed into
	focusMax int
	enter    bool
	enterL   bool
	quit     bool
	updT     float64
	broke    brokeState
	luckLv   int
	grace    int
	aug      [4]int // rarity owned of each augment (0 = none)
	slots    [2]int // augment fitted in each slot, -1 = empty
	pulse    int    // pulse charges
	goldN    int    // wins counted by the Gold augment
	coinUsed bool
	crate    *crateSpin
	blue     int64 // starting money inside bal
	lastBal  int64
	rsb, rsg int64 // this round's stake: blue part, green part
	rret     int64 // returned so far this round
	savedBl  int64
	title    string
	skin     int
	owned    map[int]bool
	fx       int
	ownedFx  map[int]bool
	parts    []part
	frames   int
}

func (a *App) after(d float64, fn func()) {
	if a.q.cursor < a.now {
		a.q.cursor = a.now
	}
	a.q.cursor += d
	a.q.steps = append(a.q.steps, step{a.q.cursor, fn})
}

func (a *App) busy() bool { return len(a.q.steps) > 0 }

func (a *App) runQueue() {
	for len(a.q.steps) > 0 && a.q.steps[0].at <= a.now {
		fn := a.q.steps[0].fn
		a.q.steps = a.q.steps[1:]
		fn()
	}
}

type flyChip struct {
	d              int64
	px, py         float64
	noFx           bool
	fx             int // someone else's move effect (online)
	x0, y0, x1, y1 float64
	r0, r1         float64
	t0, dur        float64
	land           func()
}

// by says whose chip this is: yours wears your effect, a bot's wears theirs.
func (f *flyChip) by(name string, me bool) {
	f.noFx = !me
	if !me {
		f.fx = botFx[name]
	}
}

func (a *App) fly(d int64, x0, y0, x1, y1, r0, r1, delay float64, land func()) *flyChip {
	dist := math.Hypot(x1-x0, y1-y0)
	f := &flyChip{d: d, px: x0, py: y0, x0: x0, y0: y0, x1: x1, y1: y1, r0: r0, r1: r1, t0: a.now + delay, dur: 0.22 + dist/2600, land: land}
	a.flies = append(a.flies, f)
	return f
}

func (a *App) drawFlies() {
	keep := a.flies[:0]
	for _, f := range a.flies {
		t := (a.now - f.t0) / f.dur
		if t < 0 {
			keep = append(keep, f)
			continue
		}
		if t >= 1 {
			if f.land != nil {
				f.land()
			}
			continue
		}
		e := t * t * (3 - 2*t)
		x, y := f.x0+(f.x1-f.x0)*e, f.y0+(f.y1-f.y0)*e-math.Sin(t*math.Pi)*46
		r := f.r0 + (f.r1-f.r0)*e
		if !f.noFx {
			a.trail(f.px, f.py, x, y)
		} else if f.fx > 0 {
			a.trailFx(f.fx, f.px, f.py, x, y)
		}
		f.px, f.py = x, y
		chipScaled(x, y, r*(1+0.18*math.Sin(t*math.Pi)), f.d)
		keep = append(keep, f)
	}
	a.flies = keep
}

// potTo slides a pot's chips over to whoever won it.
func (a *App) potTo(x0, y0, x1, y1 float64, amt int64, mine bool) {
	i := 0
	for _, c := range pileCols(amt) {
		for k := 0; k < c.n && i < 12; k++ {
			f := a.fly(c.d, x0+float64(i%4-2)*9, y0+float64(i%3)*4, x1, y1, 16, 13, 0.15+float64(i)*0.05, nil)
			f.noFx = !mine
			i++
		}
	}
}

func (a *App) setScene(s Scene) {
	if c, ok := a.scene.(interface{ Close(*App) }); ok && a.scene != s {
		c.Close(a)
	}
	a.focus = nil
	// walking away ends the round: whatever came back so far is all you get
	a.track()
	a.settle()
	a.helpOpen, a.confirm, a.wipeAsk = "", false, false
	a.parts = nil
	a.flies = nil
	a.q = Queue{}
	a.scene = s
}

func (a *App) say(s string) { a.toast, a.toastT = s, a.now }

func (a *App) win(n int64) {
	a.bal += n
}

func (a *App) Update() error {
	if a.quit {
		return ebiten.Termination
	}
	if ebiten.IsWindowBeingClosed() {
		if a.scene.Idle() && !a.busy() {
			return ebiten.Termination
		}
		a.confirm, a.quitAsk, a.wipeAsk, a.helpOpen = true, true, false, ""
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		a.clickLatch = true
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if ebiten.IsFullscreen() {
			ebiten.SetFullscreen(false)
		} else if a.helpOpen != "" {
			a.helpOpen = ""
		} else if a.confirm {
			a.confirm, a.quitAsk, a.wipeAsk = false, false, false
		} else if a.focus != nil {
			a.focus = nil
		} else if a.scene != Scene(a.menu) && a.tryLeave() {
			a.setScene(a.menu)
		}
	}
	if a.focus != nil {
		// typing goes into the focused text field
		for _, r := range ebiten.AppendInputChars(nil) {
			if r >= 32 && r < 127 && len(*a.focus) < a.focusMax {
				*a.focus += string(r)
			}
		}
		if d := inpututil.KeyPressDuration(ebiten.KeyBackspace); len(*a.focus) > 0 && (d == 1 || (d > 24 && d%3 == 0)) {
			*a.focus = (*a.focus)[:len(*a.focus)-1]
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
			a.enterL = true
		}
	}
	if t, ok := a.scene.(interface{ Tick(*App) }); ok {
		t.Tick(a)
	}
	// temporary: 2323 fills the bank, to make up for the balance the overflow bug ate
	for _, r := range ebiten.AppendInputChars(nil) {
		if a.focus != nil {
			break
		}
		a.typed += string(r)
		if len(a.typed) > 8 {
			a.typed = a.typed[len(a.typed)-8:]
		}
		if strings.HasSuffix(a.typed, "2323") {
			a.typed = ""
			a.lastBal += maxCash - a.bal
			a.bal = maxCash
			a.say("2323: bank filled to " + fmtN(maxCash))
			sfx("win")
		}
	}
	if a.hook != nil {
		a.hook(a)
	}
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	scr = screen
	if a.off != nil {
		scr = a.off
	}
	b := scr.Bounds()
	sw, sh := float64(b.Dx()), float64(b.Dy())
	S = math.Min(sw/W, sh/H)
	OX, OY = (sw-W*S)/2, (sh-H*S)/2

	t := time.Now()
	a.dt = t.Sub(a.last).Seconds()
	if a.fixedDt > 0 {
		a.dt = a.fixedDt
	}
	if a.dt > 0.1 {
		a.dt = 0.1
	}
	a.last = t
	a.now += a.dt
	iceClock = a.now
	a.frames++

	if a.hook == nil {
		cx, cy := ebiten.CursorPosition()
		a.mx, a.my = (float64(cx)-OX)/S, (float64(cy)-OY)/S
		a.down = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	}
	a.click = a.clickLatch
	a.clickLatch = false
	a.enter, a.enterL = a.enterL, false

	purgeSprites()
	if !a.tableOpen(curTable) {
		curTable = 0
	}
	luckChance = float64(luckLevels[a.luckLv].pct+skinLuck[a.skin]+fxLuck[a.fx]+a.augLuck())/100 + tbl().luck
	luckChance = min(luckChance, 0.99) // everything stacked would pass 100%: 99 is the ceiling
	a.runQueue()
	feltBG()
	tableDecor()

	broke := a.bal <= 0 && a.scene.Idle() && !a.busy()
	smx, sclick := a.mx, a.click
	modal := broke || a.confirm || a.helpOpen != ""
	if modal {
		a.mx, a.click = -9999, false
	}
	a.scene.Frame(a)
	a.drawFlies()
	a.drawParts()
	if modal {
		a.mx, a.click = smx, sclick
	}
	if a.helpOpen != "" {
		a.drawHelp()
	} else if a.confirm {
		a.drawConfirm()
	} else if broke {
		if a.broke.line == nil {
			a.broke.next(a.refill())
		}
		h := 236 + float64(len(a.broke.line))*30
		y := (H - h) / 2
		rect(-2000, -2000, 6000, 6000, rgba(0, 0, 0, 150))
		spriteAbs(fmt.Sprint("broke|", a.broke.line), 334, y-6, 612, h+12, func() {
			rrect(340, y, 600, h, 20, rgb(20, 60, 28))
			rrectS(340, y, 600, h, 20, 4, cGold)
			otxtRaw("Busted!", 640, y+56, 54, cGold, 0)
			for i, l := range a.broke.line {
				txt(l, 640, y+116+float64(i)*30, 22, cWhite, 0)
			}
			txt("It's starting money (blue): play with it, but the shop won't take it.", 640, y+h-104, 15, rgb(150, 205, 255), 0)
		})
		if a.button(a.broke.btn, 520, y+h-84, 240, 58, true) {
			a.bal = a.refill()
			a.blue, a.lastBal = a.bal, a.bal
			a.broke.line = nil
			sfx("chip")
		}
	}
	if a.toast != "" && a.now-a.toastT < 3 {
		al := 1.0
		if d := a.now - a.toastT; d > 2.5 {
			al = (3 - d) * 2
		}
		w := txtW(a.toast, 24) + 50
		rrect(640-w/2, 96, w, 44, 22, rgba(0, 0, 0, uint8(200*al)))
		txt(a.toast, 640, 117, 24, rgba(255, 220, 80, uint8(255*al)), 0)
	}
	// never restart for an update while sitting at an online table
	n, _ := a.scene.(*Net)
	if _, ready := updStatus(); ready && !modal && a.scene.Idle() && !a.busy() && (n == nil || n.mode != 2) {
		if a.updT == 0 {
			a.updT = a.now
			a.say("Update downloaded - restarting...")
		} else if a.now-a.updT > 1.6 {
			a.save()
			applyUpdate()
			a.updT = 0
		}
	}
	if !modal {
		a.augBar()
	}
	a.account()
	what := "In the lobby"
	switch sc := a.scene.(type) {
	case *Menu:
	case *Shop:
		what = "Browsing the shop"
	case *Net:
		what = sc.status()
	default:
		_ = sc
		if a.title != "" {
			what = "Playing " + a.title
			if curTable > 0 {
				what += " · " + tbl().name
			}
		}
	}
	setPresence(what, fmtN(a.bal)+" buckaroos")
	if a.bal != a.savedB || a.sound != a.savedS || a.blue != a.savedBl {
		a.save()
	}
	if a.off != nil {
		screen.DrawImage(a.off, nil)
	}
}

func (a *App) Layout(ow, oh int) (int, int) {
	s := ebiten.Monitor().DeviceScaleFactor()
	return int(float64(ow) * s), int(float64(oh) * s)
}

// topBar draws home/sound/balance; returns true when home is clicked.
func (a *App) topBarMenu() { a.bar("", false) }

func (a *App) topBar(title string) bool { return a.bar(title, true) }

func (a *App) bar(title string, showHome bool) bool {
	a.title = title
	hv := showHome && a.hot(18, 14, 64, 60)
	hs := a.hot(1198, 14, 64, 60)
	spriteAbs(fmt.Sprint("bar|", title, showHome, hv, hs, a.sound, a.bal, a.blue, luckPct()), 0, 0, 1280, 84, func() { a.barRaw(title, showHome, hv, hs) })
	if hs && a.click {
		a.sound = !a.sound
		sfx("click")
	}
	if showHome {
		a.helpButton(title)
	}
	if hv && a.click {
		sfx("click")
		return a.tryLeave()
	}
	return false
}

// luckPct is your total luck right now: upgrade + equipped deck + move effect + room.
func luckPct() int { return int(luckChance*100 + 0.5) }

func (a *App) barRaw(title string, showHome, hv, hs bool) {
	// total luck, just right of the title (or of the Shop button in the lobby)
	lx := 196.0
	if title != "" {
		lx = 100 + txtW(title, 32) + 30
		if _, ok := helpText[title]; ok {
			lx += 44
		}
	}
	if title == "Online" {
		txt("luck is off online", lx, 45, 17, rgba(255, 255, 255, 120), -1)
	} else {
		line(lx+13, 48, lx+17, 60, 2.5, rgb(30, 140, 60))
		for _, p := range [][2]float64{{-6, -6}, {6, -6}, {-6, 6}, {6, 6}} {
			circle(lx+13+p[0], 42+p[1], 7, rgb(60, 200, 90))
		}
		circle(lx+13, 42, 3, rgb(150, 240, 160))
		otxtRaw(fmt.Sprintf("+%d%% luck", luckPct()), lx+32, 45, 22, rgb(150, 240, 160), -1)
	}
	c := rgb(14, 14, 14)
	if hv {
		c = rgb(60, 60, 60)
	}
	if showHome {
		rrect(18, 14, 64, 60, 10, c)
		poly(cWhite, 50, 24, 74, 46, 68, 46, 68, 64, 56, 64, 56, 52, 44, 52, 44, 64, 32, 64, 32, 46, 26, 46)
	}
	c = rgb(14, 14, 14)
	if hs {
		c = rgb(60, 60, 60)
	}
	rrect(1198, 14, 64, 60, 10, c)
	poly(cWhite, 1212, 37, 1222, 37, 1236, 25, 1236, 63, 1222, 51, 1212, 51)
	if a.sound {
		for i, r := range []float64{9, 17} {
			_ = i
			p := arcPath(1238, 44, r, -0.9, 0.9)
			strokeP(p, 3.5, cWhite)
		}
	} else {
		line(1242, 36, 1256, 52, 3.5, cWhite)
		line(1256, 36, 1242, 52, 3.5, cWhite)
	}
	if title != "" {
		otxtRaw(title, 100, 44, 32, cWhite, -1)
	}
	bs := fmtN(a.green())
	bw := txtW(bs, 34)
	otxtRaw(bs, 1178, 44, 34, cGold, 1)
	chipRaw(1178-bw-28, 44, 18, 25, false)
	// the little blue counter: starting money
	bl := fmtN(a.blue)
	bx := 1178 - bw - 28 - 34
	otxtRaw(bl, bx, 46, 26, rgb(120, 195, 255), 1)
	blw := txtW(bl, 26)
	circle(bx-blw-20, 46, 13, rgb(20, 70, 170))
	circle(bx-blw-20, 46, 11, rgb(60, 140, 240))
	circle(bx-blw-20, 46, 6, rgb(190, 225, 255))
}

func main() {
	initGfx()
	a := &App{bal: 500, sound: true, last: time.Now(), seen: map[string]bool{}, owned: map[int]bool{0: true}, ownedFx: map[int]bool{0: true, 1: true}, slots: [2]int{-1, -1}}
	a.load()
	a.lastBal = a.bal
	if a.name == "" {
		a.name = fmt.Sprintf("Player%04d", rand.Intn(10000))
	}
	soundOn = func() bool { return a.sound }
	curSkin = a.skin
	a.menu = newMenu()
	a.scene = a.menu
	cleanupOld()
	go checkUpdate()
	go discordLoop()
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetWindowTitle("Gamblr")
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetRunnableOnUnfocused(true) // hosted tables keep running in the background
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowIcon(appIcons())
	setupTest(a)
	if err := ebiten.RunGame(a); err != nil {
		os.Exit(1)
	}
	a.save()
}
