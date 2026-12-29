// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	_ "embed"
	"math"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/frame"
)

type shaderView struct {
	rasm.Base

	mode, tile    int
	x, y, elapsed float64
	last          time.Time
	params        [5][5]float64
}

//go:embed effects.frag
var effects string // shared: the preview and source viewer show the same shader.

func shaderPage() *frame.Frame {
	page := surface(night)
	v := rasm.Init(&shaderView{x: .5, y: .5, tile: -1})
	place(page, v, 14, 62, 832, 522)

	tiles := glassLabels()
	place(page, tiles, 14, 62, 832, 522)

	code := rasm.Init(&codeview.Codeview{Source: effects, Language: "glsl", LineNumbers: true})
	code.SetVisible(false)
	place(page, code, 14, 62, 832, 522)

	show := action("Show code", nil)

	show.OnClick = func() {
		code.SetVisible(!code.Visible())
		v.SetVisible(!code.Visible())
		tiles.SetVisible(v.Visible() && v.mode == 3)

		if code.Visible() {
			show.SetText("Show effect")
		} else {
			show.SetText("Show code")
		}
	}
	place(page, show, 875, 12, 193, 34)
	place(page, label("Move the pointer", 1.1, white), 870, 82, 214, 36)

	hint := label("", .96, muted)
	place(page, hint, 870, 119, 214, 34)

	names := []string{"Neon flow", "Neon thread", "Smoke", "Liquid glass", "Sunrise"}

	controls := shaderControls(page, v)
	switcher(page, names, 0, 14, 12, 824, func(i int) {
		v.mode = i
		tiles.SetVisible(v.Visible() && i == 3)

		for j, group := range controls {
			group.SetVisible(j == i)
		}

		hint.SetText(
			[]string{"Guide the ribbons", "Pull the threads", "Stir the smoke", "Click a tile to light it", "Move the sun"}[i],
		)
		v.RequestFrame(0)
	})

	return page
}

func glassLabels() *frame.Frame {
	tiles := rasm.Init(&frame.Frame{})
	for i, name := range []string{"Coral", "Sky", "Mint", "Honey"} {
		place(tiles, label(name, 1.35, night), float32(i)*275+26, 221, 210, 48)
	}

	place(tiles, label("Lilac", 1.35, night), 26, 521, 210, 48)
	place(tiles, label("Midnight", 1.35, white), 576, 521, 210, 48)

	return tiles
}

func shaderControls(page *frame.Frame, v *shaderView) [5]*frame.Frame {
	var controls [5]*frame.Frame

	for i, fields := range [5][5]string{
		{"Threads", "Speed", "Spread", "Glow", "Color"},
		{"Threads", "Speed", "Spread", "Glow", "Color"},
		{"Swirl", "Speed", "Zoom", "Density", "Color"},
		{"Width", "Height", "Corners", "Bend", "Frost"},
		{"Tiles", "Sun height", "Light", "Stars", "Color"},
	} {
		controls[i] = surface(night)
		place(page, controls[i], 868, 195, 212, 360)

		v.params[i] = [5]float64{.55, .4, .45, .6, 0}
		for j, field := range fields {
			s := control(field, v.params[i][j], 0, 1, func(n float64) {
				v.params[i][j] = n
				v.RequestFrame(0)
			})
			place(controls[i], s, 0, float32(j)*120, 1100, 60)
		}
	}

	return controls
}

func (v *shaderView) Init() {
	rasm.InitBase(v)

	v.Meta.Flags = rasm.ClsInteractive | rasm.ClsDrags
}

func (v *shaderView) Frame() {
	now := v.Ctx().Now()
	if !v.last.IsZero() && v.Ctx().AnimationsEnabled() {
		v.elapsed += min(.1, now.Sub(v.last).Seconds())
	}

	v.last = now
	v.Invalidate()

	if v.animated() && v.Ctx().AnimationsEnabled() {
		v.RequestFrame(16 * time.Millisecond)
	}
}

func (v *shaderView) PointerMove(e *input.Event) int {
	v.x = min(1, max(0, float64(e.Lx)/float64(v.W)))
	v.y = min(1, max(0, float64(e.Ly)/float64(v.H)))
	v.Invalidate()

	return 1
}

func (v *shaderView) Drag(e *input.Event) int {
	return v.PointerMove(e)
}

func (v *shaderView) Press(e *input.Event) int {
	v.PointerMove(e)

	if v.mode == 3 {
		v.tile = glassTile(v.x, v.y)
	}

	return 1
}

func (v *shaderView) Draw(rd *rasm.Renderer) {
	p := v.params[v.mode]

	err := rd.Shader(rasm.NodeRect(v), effects, gpu.Uniforms{
		"mode": float64(v.mode), "clock": v.elapsed, "mx": v.x, "my": v.y, "tile": float64(v.tile),
		"a": p[0], "b": p[1], "c": p[2], "d": p[3], "e": p[4],
	}, v.fallback)
	if err != nil {
		v.Ctx().ReportRenderError(err)
	}
}

func glassTile(x, y float64) int {
	if y < .5 {
		return min(3, int(x*4))
	}

	return 4 + min(1, int(x*2))
}

func (v *shaderView) animated() bool {
	if v.mode == 4 {
		return v.params[4][3] > 0
	}

	return v.mode != 3 && v.params[v.mode][1] > 0
}

func (v *shaderView) fallback(dst []byte, w, h int) {
	size := 2
	if v.mode == 4 {
		size += int(v.params[4][0] * 9)
	}

	for y := 0; y < h; y += size {
		for x := 0; x < w; x += size {
			ink := v.pixel(float64(x)/float64(w), float64(y)/float64(h)).Bytes()
			for j := y; j < min(y+size, h); j++ {
				for i := x; i < min(x+size, w); i++ {
					copy(dst[(j*w+i)*4:], ink[:])
				}
			}
		}
	}
}

func (v *shaderView) pixel(x, y float64) colors.Color {
	p := v.params[v.mode]
	t := v.elapsed * p[1] * 2
	dx, dy := x-v.x, y-v.y
	ink := mix(rgb(pink), rgb(mint), float32(p[4]))

	switch v.mode {
	case 2:
		wave := math.Sin(14*x*p[2] + t + 5*math.Sin(7*y+t) + 8*p[0]*math.Atan2(dy, dx))

		return mix(rgb(night), ink, float32((wave+1)*p[3]))
	case 3:
		r := math.Hypot(dx/(.09+p[0]*.2), dy/(.1+p[1]*.2))
		id := glassTile(x, y)

		if r < 1 {
			id = glassTile(x-p[3]*dx*.3, y-p[3]*dy*.3)
		}

		color := rgb([]int{coral, 0x83a4ea, mint, gold, violet, panel}[id])
		if id == v.tile || math.Abs(r-1) < .02+p[2]*.03 {
			return mix(color, rgb(white), .55)
		}

		if r < 1 {
			return mix(color, rgb(white), float32(.1+p[4]*.35))
		}

		return color
	case 4:
		alt := .72 + (x-.5)*(x-.5)*.55
		if y > alt {
			return rgb(night)
		}

		if math.Mod(math.Abs(math.Sin(x*72+y*236))*9673, 1) < p[3]*.008 {
			return mix(ink, rgb(white), float32(.6+.4*math.Sin(v.elapsed*3+x*50)))
		}

		sun := .85 - .42*p[1] + (v.y-.5)*.55

		return mix(rgb(night), ink, float32(math.Exp(-5*math.Hypot(dx, y-sun))*(1+p[2])))
	default:
		center := v.y + .19*math.Sin(float64(6+v.mode*5)*x+t)
		band := (y - center) / (.06 + .36*p[2])
		light := (.6 + .4*math.Cos(band*(15+p[0]*92))) * math.Exp(-band*band)
		shade := mix(ink, rgb(violet), float32(.5+.5*math.Cos(5*dx+t)))

		return mix(rgb(night), shade, float32(light*(.8+p[3])))
	}
}
