// Demo media generated at startup so the image page always has content.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"

	"github.com/emad-elsaid/bui-go/internal/videoclip"
)

type mediaAssets struct {
	fs       fs.FS
	gradient string
	checker  string
	anim     string
	video    string
}

// ready reports whether every asset was generated.
func (a mediaAssets) ready() bool {
	return a.gradient != "" && a.checker != "" && a.anim != "" && a.video != ""
}

var gifWriter = writeGIF

// makeAssets writes the demo media into a private subdirectory of dir. On
// failure it removes only that subdirectory and returns the zero value, so a
// partial set is never handed out.
func makeAssets(dir string) (mediaAssets, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return mediaAssets{}, err
	}
	own, err := os.MkdirTemp(dir, "assets-")
	if err != nil {
		return mediaAssets{}, err
	}
	a := mediaAssets{
		gradient: filepath.Join(own, "gradient.png"),
		checker:  filepath.Join(own, "checker.png"),
		anim:     filepath.Join(own, "pulse.gif"),
		video:    filepath.Join(own, "sample.mp4"),
	}
	fail := func(err error) (mediaAssets, error) {
		_ = os.RemoveAll(own)
		return mediaAssets{}, err
	}

	if err := writePNG(a.gradient, gradientImage(480, 120)); err != nil {
		return fail(err)
	}
	if err := writePNG(a.checker, checkerImage(180, 100)); err != nil {
		return fail(err)
	}
	if err := gifWriter(a.anim); err != nil {
		return fail(err)
	}
	clip, err := videoclip.Files.ReadFile("sample.mp4")
	if err != nil {
		return fail(err)
	}
	if err := os.WriteFile(a.video, clip, 0o600); err != nil {
		return fail(err)
	}
	return a, nil
}

func gradientImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			u := float64(x) / float64(w-1)
			v := float64(y) / float64(h-1)
			r := 0.15 + 0.75*u
			g := 0.20 + 0.55*v
			b := 0.55 + 0.35*math.Sin((u+v)*3.1)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(clamp01(r) * 255),
				G: uint8(clamp01(g) * 255),
				B: uint8(clamp01(b) * 255),
				A: 255,
			})
		}
	}
	return img
}

func checkerImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.RGBA{30, 34, 46, 255}
			if (x/18+y/18)%2 == 0 {
				c = color.RGBA{90, 130, 200, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func writeGIF(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := encodeGIF(f); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func encodeGIF(wr io.Writer) error {
	const w, h, frames = 320, 120, 18
	delays := make([]int, frames)
	out := make([]*image.Paletted, frames)
	for f := 0; f < frames; f++ {
		delays[f] = 7
		pal := color.Palette(palette.Plan9)
		frame := image.NewPaletted(image.Rect(0, 0, w, h), pal)
		t := float64(f) / float64(frames)
		cx := 40 + t*float64(w-80)
		cy := float64(h)/2 + 45*math.Sin(t*2*math.Pi)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				dx, dy := float64(x)-cx, float64(y)-cy
				if dx*dx+dy*dy < 28*28 {
					frame.SetColorIndex(x, y, uint8(pal.Index(color.RGBA{255, 190, 80, 255})))
					continue
				}
				frame.SetColorIndex(x, y, uint8(pal.Index(color.RGBA{18, 22, 34, 255})))
			}
		}
		out[f] = frame
	}
	return gif.EncodeAll(wr, &gif.GIF{Image: out, Delay: delays, LoopCount: 0})
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
