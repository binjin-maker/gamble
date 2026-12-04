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
			a.setScene(a.menu.items[int(num(1))].mk(a))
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
		case "shot":
			img := image.NewRGBA(image.Rect(0, 0, w, h))
			a.off.ReadPixels(img.Pix)
			fl, _ := os.Create("/tmp/shots/" + f[1] + ".png")
			png.Encode(fl, img)
			fl.Close()
			fmt.Println("shot", f[1], "bal", a.bal)
		}
	}
}
