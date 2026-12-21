// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"
	"time"

	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/theme"
)

// Transition describes one paint change; a zero duration follows the target directly.
type Transition = theme.Transition

type paintTracks struct {
	values map[any]*paintTrack[float32]
	styles map[any]*paintTrack[WCol]
}

type paintTrack[T comparable] struct {
	from, to T
	start    time.Duration
	timing   Transition
	state    int
	used     bool
}

func (ctx *Context) motionEnabled() bool {
	return anim.Available() && ctx.AnimationsEnabled()
}

func transitionFraction(t Transition, elapsed time.Duration) float32 {
	if elapsed >= t.Duration || t.Duration <= 0 {
		return 1
	}

	x := max(0, float32(elapsed)/float32(t.Duration))
	if t.Smooth {
		return x * x * (3 - 2*x)
	}

	return x * (2 - x)
}

// Tween samples a visual at draw time, using a stable comparable key local to this widget.
func (rd *Renderer) Tween(key any, target float32, timing Transition) float32 {
	v := rd.tracks()
	if v == nil {
		return target
	}

	if math.IsNaN(float64(target)) || math.IsInf(float64(target), 0) {
		delete(v.values, key)

		return target
	}

	t := paintChannel(&v.values, key, target)

	return t.sample(rd, target, timing, lerpPaint)
}

// ForgetTween releases a removed part's paint tracks even if the widget is clipped.
func (n *Base) ForgetTween(key any) {
	if n.visuals != nil {
		delete(n.visuals.values, key)
		delete(n.visuals.styles, key)
	}
}

// WidgetState animates the widget's primary colors during drawing; use the package-level [WidgetState] for immediate colors.
func (rd *Renderer) WidgetState(palette *WCol, state int) WCol {
	w := WidgetState(palette, state)
	if state&STNoEmboss != 0 {
		w.Text = rd.Theme.Text
		if state&STDisabled != 0 {
			w.Text[3] /= 2
		} else if state&(STHover|STSelect) != 0 {
			w.Text = rd.Theme.TextHi
		}
	}

	return rd.ItemState(nil, w, state)
}

// ItemState animates each row or part independently using a stable, comparable key and its target colors.
func (rd *Renderer) ItemState(key any, target WCol, state int) WCol {
	v := rd.tracks()
	if v == nil {
		return target
	}

	const pressed = 1 << 30

	if key == nil && rd.painting.Pressed() {
		state |= pressed
	}

	t := paintChannel(&v.styles, key, target)
	change := state ^ t.state

	t.state = state

	m := rd.Theme.Motion
	timing := m.Color

	switch {
	case change == 0 && t.to == target:
		timing = t.timing
	case change&(STDisabled|STTextInput) != 0:
	case change&pressed != 0:
		timing = m.Press
	case change&STSelect != 0 && key != nil:
		timing = m.Selection
	case change&STSelect == 0 && change&STHover != 0:
		timing = m.Hover
	}

	return t.sample(rd, target, timing, lerpPalette)
}

func (rd *Renderer) tracks() *paintTracks {
	n := rd.painting
	if n == nil || rd.Ctx == nil {
		return nil
	}

	if !rd.Ctx.motionEnabled() {
		n.visuals = nil

		return nil
	}

	if n.visuals == nil {
		n.visuals = &paintTracks{}
	}

	return n.visuals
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

func (t *paintTrack[T]) sample(rd *Renderer, target T, timing Transition, mix func(T, T, float32) T) T {
	ctx := rd.Ctx
	now := ctx.paintTime
	value := t.to

	if t.from != t.to {
		f := transitionFraction(t.timing, now-t.start)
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
			ctx.painting = make(map[*Base]Rect)
		}

		n := rd.painting
		m := max(damageMargin(n, nodeInPopup(n)), n.Reach)

		ctx.painting[n] = R(n.X-m, n.Y-m, n.W+2*m, n.H+2*m)
	}

	return value
}

func lerpPaint(a, b, f float32) float32 {
	return a + (b-a)*f
}

func lerpPalette(a, b WCol, f float32) WCol {
	mix := func(x, y [4]uint8) [4]uint8 {
		for i := range x {
			x[i] = uint8(lerpPaint(float32(x[i]), float32(y[i]), f) + 0.5)
		}

		return x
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
