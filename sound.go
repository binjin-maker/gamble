package main

import (
	"math"
	"math/rand"
)

const sr = 44100

var sfxBuf = map[string][]byte{}
var soundOn = func() bool { return true }

func tone(out []float64, at, dur, f0, f1, vol float64) []float64 {
	n0, n := int(at*sr), int(dur*sr)
	for len(out) < n0+n {
		out = append(out, 0)
	}
	ph := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		f := f0 + (f1-f0)*t
		ph += 2 * math.Pi * f / sr
		env := math.Min(1, float64(i)/60) * math.Pow(1-t, 2)
		out[n0+i] += (math.Sin(ph) + 0.3*math.Sin(2*ph)) * env * vol
	}
	return out
}

func noise(out []float64, at, dur, vol, lp float64) []float64 {
	n0, n := int(at*sr), int(dur*sr)
	for len(out) < n0+n {
		out = append(out, 0)
	}
	r := rand.New(rand.NewSource(7))
	v := 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n)
		v += (r.Float64()*2 - 1 - v) * lp
		out[n0+i] += v * math.Pow(1-t, 2) * vol
	}
	return out
}

func pcm(f []float64) []byte {
	b := make([]byte, len(f)*4)
	for i, v := range f {
		if v > 1 {
			v = 1
		} else if v < -1 {
			v = -1
		}
		s := int16(v * 30000)
		b[i*4], b[i*4+1] = byte(s), byte(s>>8)
		b[i*4+2], b[i*4+3] = byte(s), byte(s>>8)
	}
	return b
}

func buildSfx() {
	sfxBuf["click"] = pcm(tone(nil, 0, 0.04, 900, 600, 0.35))
	sfxBuf["card"] = pcm(noise(nil, 0, 0.09, 0.9, 0.35))
	c := tone(nil, 0, 0.05, 3100, 2900, 0.3)
	c = tone(c, 0.045, 0.07, 3600, 3300, 0.28)
	sfxBuf["chip"] = pcm(c)
	var w []float64
	for i, f := range []float64{523, 659, 784, 1047} {
		w = tone(w, float64(i)*0.09, 0.28, f, f, 0.3)
	}
	sfxBuf["win"] = pcm(w)
	var bw []float64
	for i, f := range []float64{523, 659, 784, 1047, 784, 1047, 1319, 1568} {
		bw = tone(bw, float64(i)*0.1, 0.35, f, f, 0.3)
	}
	sfxBuf["bigwin"] = pcm(bw)
	l := tone(nil, 0, 0.22, 300, 220, 0.3)
	l = tone(l, 0.18, 0.32, 220, 150, 0.3)
	sfxBuf["lose"] = pcm(l)
	sfxBuf["tick"] = pcm(tone(nil, 0, 0.025, 1700, 1500, 0.22))
	sfxBuf["dice"] = pcm(noise(noise(nil, 0, 0.06, 0.8, 0.6), 0.09, 0.07, 0.7, 0.6))
}

func sfx(name string) {
	if !soundOn() {
		return
	}
	playBuf(name)
}
