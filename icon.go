package main

import (
	"image"
	"image/color"
	"math"
)

func iconImage(n int) *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, n, n))
	const ss = 4
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var r, g, b, al float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					fx := (float64(x)+(float64(sx)+0.5)/ss)/float64(n)*2 - 1
					fy := (float64(y)+(float64(sy)+0.5)/ss)/float64(n)*2 - 1
					d := math.Hypot(fx, fy)
					if d > 0.97 {
						continue
					}
					c := [3]float64{200, 20, 25}
					ang := math.Mod(math.Atan2(fy, fx)+2*math.Pi+math.Pi/6, math.Pi/3) - math.Pi/6
					switch {
					case d > 0.72 && math.Abs(ang) < 0.2:
						c = [3]float64{255, 255, 255}
					case d < 0.62 && d > 0.55:
						c = [3]float64{200, 20, 25}
					case d <= 0.55:
						c = [3]float64{255, 255, 255}
						if math.Abs(fx)*1.25+math.Abs(fy) < 0.36 {
							c = [3]float64{200, 20, 25}
						}
					case d < 0.68 && d >= 0.62:
						c = [3]float64{255, 255, 255}
					}
					r, g, b, al = r+c[0], g+c[1], b+c[2], al+1
				}
			}
			t := float64(ss * ss)
			if al > 0 {
				im.SetRGBA(x, y, color.RGBA{uint8(r / t), uint8(g / t), uint8(b / t), uint8(al / t * 255)})
			}
		}
	}
	return im
}

func appIcons() []image.Image {
	return []image.Image{iconImage(16), iconImage(32), iconImage(48), iconImage(256)}
}
