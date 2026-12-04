package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
)

//go:embed assets/icon16.png
var icon16 []byte

//go:embed assets/icon32.png
var icon32 []byte

//go:embed assets/icon48.png
var icon48 []byte

//go:embed assets/icon256.png
var icon256 []byte

func appIcons() []image.Image {
	var out []image.Image
	for _, b := range [][]byte{icon16, icon32, icon48, icon256} {
		if im, err := png.Decode(bytes.NewReader(b)); err == nil {
			out = append(out, im)
		}
	}
	return out
}
