// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"
	"image/color"
	"time"

	"github.com/emad-elsaid/rasm/theme"
)

type paintTracks struct {
	values map[any]*paintTrack[float32]
	styles map[any]*paintTrack[theme.WCol]
}

type paintTrack[T comparable] struct {
	from, to T
	start    time.Time
	timing   theme.Transition
	state    int
	used     bool
}

func transitionFraction(t theme.Transition, elapsed time.Duration) float32 {
	if elapsed >= t.Duration || t.Duration <= 0 {
		return 1
	}

	x := max(0, float32(elapsed)/float32(t.Duration))
	if t.Smooth {
		return x * x * (3 - 2*x)
	}

	return x * (2 - x)
}

func (p *paintTracks) finish(full bool) {
	pruneTracks(p.values, full)
	pruneTracks(p.styles, full)
}

func pruneTracks[T comparable](tracks map[any]*paintTrack[T], full bool) {
	for key, t := range tracks {
		if full && !t.used {
			delete(tracks, key)
		}

		t.used = false
	}
}

func paintChannel[T comparable](tracks *map[any]*paintTrack[T], key any, target T) *paintTrack[T] {
	if t := (*tracks)[key]; t != nil {
		t.used = true

		return t
	}

	if *tracks == nil {
		*tracks = make(map[any]*paintTrack[T])
	}

	t := &paintTrack[T]{from: target, to: target, used: true}

	(*tracks)[key] = t

	return t
}

func (t *paintTrack[T]) sample(rd *Renderer, target T, timing theme.Transition, mix func(T, T, float32) T) T {
	ctx := rd.Ctx
	now := ctx.paintTime
	value := t.to

	if t.from != t.to {
		f := transitionFraction(t.timing, now.Sub(t.start))
		if f < 1 {
			value = mix(t.from, t.to, f)
		} else {
			t.from = t.to
		}
	}

	if timing.Duration <= 0 {
		t.from, t.to = target, target

		return target
	}

	if t.to != target {
		t.from, t.to = value, target
		t.timing, t.start = timing, now
	}

	if t.from != t.to {
		if ctx.painting == nil {
			ctx.painting = make(map[*Base]image.Rectangle)
		}

		n := rd.painting
		m := max(damageMargin(n, nodeInPopup(n)), n.Box().Reach)

		ctx.painting[n] = Pixels(n.Box().X-m, n.Box().Y-m, n.Box().W+2*m, n.Box().H+2*m)
	}

	return value
}

func lerpPaint(a, b, f float32) float32 {
	return a + (b-a)*f
}

func lerpPalette(a, b theme.WCol, f float32) theme.WCol {
	channel := func(x, y uint8) uint8 {
		return uint8(lerpPaint(float32(x), float32(y), f) + 0.5)
	}
	mix := func(x, y color.NRGBA) color.NRGBA {
		return color.NRGBA{channel(x.R, y.R), channel(x.G, y.G), channel(x.B, y.B), channel(x.A, y.A)}
	}

	b.Inner = mix(a.Inner, b.Inner)
	b.InnerSel = mix(a.InnerSel, b.InnerSel)
	b.Outline = mix(a.Outline, b.Outline)
	b.OutlineSel = mix(a.OutlineSel, b.OutlineSel)
	b.Text = mix(a.Text, b.Text)
	b.TextSel = mix(a.TextSel, b.TextSel)
	b.Item = mix(a.Item, b.Item)

	b.Shadetop = int16(lerpPaint(float32(a.Shadetop), float32(b.Shadetop), f))
	b.Shadedown = int16(lerpPaint(float32(a.Shadedown), float32(b.Shadedown), f))

	return b
}
