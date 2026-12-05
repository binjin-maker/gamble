//go:build windows || darwin

package main

import "github.com/hajimehoshi/ebiten/v2/audio"

var actx *audio.Context

func playBuf(name string) {
	if actx == nil {
		actx = audio.NewContext(sr)
		buildSfx()
	}
	if b, ok := sfxBuf[name]; ok {
		p := actx.NewPlayerFromBytes(b)
		p.SetVolume(0.6)
		p.Play()
	}
}
