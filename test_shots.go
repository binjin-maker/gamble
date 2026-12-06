//go:build shots

package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// GAMBLR_SCRIPT: ops separated by ';'  e.g. "scene 1;click 900 660;wait 2;shot bj"
func setupTest(a *App) {
	script := os.Getenv("GAMBLR_SCRIPT")
	if script == "" {
		return
	}
	w, h := 1280, 720
	if s := os.Getenv("GAMBLR_SIZE"); s != "" {
		fmt.Sscanf(s, "%dx%d", &w, &h)
	}
	a.off = ebiten.NewImage(w, h)
	a.fixedDt = 1.0 / 30
	a.bal = 500
	a.mx, a.my = -100, -100
	ops := strings.Split(script, ";")
	i, lastF, until := 0, -1, 0.0
	a.hook = func(a *App) {
		if a.frames == lastF || a.frames < 3 {
			return
		}
		lastF = a.frames
		if a.now < until {
			return
		}
		if i >= len(ops) {
			os.Exit(0)
		}
		f := strings.Fields(ops[i])
		i++
		if len(f) == 0 {
			return
		}
		num := func(k int) float64 { v, _ := strconv.ParseFloat(f[k], 64); return v }
		switch f[0] {
		case "scene":
			rollBotSkins()
			a.setScene(a.menu.items[int(num(1))].mk(a))
		case "shop":
			a.setScene(&Shop{})
		case "fx":
			a.fx = int(num(1))
		case "tab":
			a.scene.(*Shop).tab = int(num(1))
		case "seenall":
			for k := range helpText {
				a.seen[k] = true
			}
		case "dbg":
			if g, ok := a.scene.(*Draw5); ok {
				acted := ""
				for _, s := range g.seats {
					acted += fmt.Sprint(s.acted, s.folded, len(s.cs), " ")
				}
				fmt.Println("DBG now", a.now, "stage", g.stage, "turn", g.turn, "wait", g.wait, "busy", a.busy(), "q", len(a.q.steps), "btn", g.btn, acted)
			}
		case "press":
			a.mx, a.my = num(1), num(2)
			a.down = true
		case "release":
			a.down = false
		case "table":
			curTable = int(num(1))
		case "aug": // aug <type> <rarity>: own it and fit it in the first free slot
			t := int(num(1))
			a.aug[t] = int(num(2))
			for k, st := range a.slots {
				if st < 0 {
					a.slots[k] = t
					break
				}
			}
		case "own":
			a.owned[int(num(1))] = true
		case "skin":
			a.skin, curSkin = int(num(1)), int(num(1))
			a.owned[a.skin] = true
		case "online":
			a.setScene(newNet(a))
		case "name":
			a.name = f[1]
		case "type":
			if a.focus != nil {
				*a.focus += strings.Join(f[1:], " ")
			}
		case "enter":
			a.enterL = true
		case "menu":
			a.setScene(a.menu)
		case "bal":
			a.bal = int64(num(1))
		case "move":
			a.mx, a.my = num(1), num(2)
		case "click":
			a.mx, a.my = num(1), num(2)
			a.clickLatch = true
		case "wait":
			until = a.now + num(1)
		case "icon":
			im := ebiten.NewImage(512, 512)
			ps, pS, pox, poy := scr, S, OX, OY
			scr, S, OX, OY = im, 4, 0, 0
			drawCard(51, 50, 62, 0.74, -0.2, 1, 1)
			chipRaw(92, 62, 25, 100, false)
			chipRaw(70, 96, 28, 25, false)
			chipRaw(96, 98, 28, 5, false)
			scr, S, OX, OY = ps, pS, pox, poy
			img := image.NewRGBA(image.Rect(0, 0, 512, 512))
			im.ReadPixels(img.Pix)
			fl, _ := os.Create("/tmp/shots/icon512.png")
			png.Encode(fl, img)
			fl.Close()
		case "shot":
			img := image.NewRGBA(image.Rect(0, 0, w, h))
			a.off.ReadPixels(img.Pix)
			fl, _ := os.Create("/tmp/shots/" + f[1] + ".png")
			png.Encode(fl, img)
			fl.Close()
			fmt.Println("shot", f[1], "bal", a.bal, "blue", a.blue, "green", a.green(), "idle", a.scene.Idle(), "busy", a.busy(), "rs", a.rsb, a.rsg, a.rret)
		}
	}
}
