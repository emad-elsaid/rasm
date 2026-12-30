// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

type motionProbe struct {
	rasm.Base

	target, shown float32
	initial       *float32
	layouts       int
	hover         int
	color         color.NRGBA
}

func (p *motionProbe) Layout(_ *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 100, 40
}

func (p *motionProbe) Placed(_ *rasm.Renderer) {
	p.layouts++
}

func (p *motionProbe) Draw(rd *rasm.Renderer) {
	p.color = rd.WidgetState(&rd.Theme.Regular, p.hover).Inner
	if rd.ClipVisible(rasm.Pixels(0, 0, 40, 20)) {
		if p.initial != nil {
			p.shown = rd.TweenFrom("width", *p.initial, p.target, rd.Theme.Motion.Hover)
		} else {
			p.shown = rd.Tween("width", p.target, rd.Theme.Motion.Hover)
		}

		rd.Fill(0, 0, p.shown, 20, rd.Theme.Text)
	}
}

func TestRenderer_TweenFrom(t *testing.T) {
	p := &motionProbe{initial: new(float32(20)), target: 100}
	rasm.InitBase(p)

	s := coretest.New(p, 100, 40)

	defer s.Close()

	s.Frame()
	require.InDelta(t, 20, p.shown, 0)

	*p.initial = 10

	s.Advance(50 * time.Millisecond)
	s.Frame()
	require.InDelta(t, 80, p.shown, 0)

	p.ForgetTween("width")
	s.Frame()
	require.InDelta(t, 10, p.shown, 0)
	s.Ctx.SetAnimations(false)
	s.Frame()
	require.InDelta(t, 100, p.shown, 0)
}

func TestRenderer_Tween(t *testing.T) {
	t.Run("repainting only the right side preserves the left transition", func(t *testing.T) {
		p := &motionProbe{target: 10}
		rasm.InitBase(p)

		s := coretest.New(p, 100, 40)

		defer s.Close()

		s.Frame()

		p.target = 40

		s.Frame()

		rd := rasm.RendererOf(p)
		rd.ClipReset(100, 40)
		rd.ClipPush(60, 0, 40, 40)

		rasm.DrawTree(p, rd)
		rd.ClipPop()
		s.Advance(50 * time.Millisecond)
		s.Frame()

		require.Greater(t, p.shown, float32(10))
		require.Less(t, p.shown, p.target)
	})

	t.Run("hover timing independent of color", func(t *testing.T) {
		p := &motionProbe{}
		rasm.InitBase(p)

		s := coretest.New(p, 100, 40)

		defer s.Close()

		th := *s.Ctx.ThemeSnapshot()

		th.Motion.Color.Duration = 0
		s.Ctx.Theme = &th
		s.Frame()

		start := p.color

		p.hover = rasm.STHover

		s.Frame()
		s.Advance(50 * time.Millisecond)
		s.Frame()

		middle := p.color

		s.Advance(50 * time.Millisecond)
		s.Frame()

		require.NotEqual(t, start, middle)
		require.NotEqual(t, p.color, middle)
	})

	t.Run("retarget without layout or idle repaint", func(t *testing.T) {
		p := &motionProbe{target: 20}
		rasm.InitBase(p)

		s := coretest.New(p, 100, 40)

		defer s.Close()

		r := s.Frame()

		require.InDelta(t, float32(20), p.shown, 0)
		require.False(t, s.Ctx.Animating())

		layouts := p.layouts
		render := func() int {
			regions, err := s.Ctx.Render(r, 100, 40, false)
			require.NoError(t, err)

			return regions
		}

		p.target = 100
		p.Invalidate()
		require.Positive(t, render())

		require.InDelta(t, float32(20), p.shown, 0)
		s.Advance(50 * time.Millisecond)
		require.Positive(t, render())
		require.InDelta(t, float32(80), p.shown, 0)
		require.NotEqual(t, r.Pixels()[70], r.Pixels()[90])

		p.target = 40
		p.Invalidate()
		render()
		require.InDelta(t, float32(80), p.shown, 0)

		var now time.Time

		s.Ctx.SetAnimationClock(func() time.Time { return now })

		now = now.Add(50 * time.Millisecond)

		render()
		require.InDelta(t, float32(50), p.shown, 0)

		s.Ctx.SetAnimationClock(nil)
		render()
		require.InDelta(t, float32(50), p.shown, 0)
		s.Advance(50 * time.Millisecond)

		render()

		require.InDelta(t, p.target, p.shown, 0)
		require.Equal(t, layouts, p.layouts)
		require.False(t, s.Ctx.Animating())
		require.Zero(t, render())
	})

	for _, mode := range []string{"disabled", "reduced"} {
		t.Run(mode, func(t *testing.T) {
			p := &motionProbe{}
			rasm.InitBase(p)

			s := coretest.New(p, 100, 40)

			defer s.Close()

			s.Frame()

			p.target = 100

			s.Frame()

			if mode == "disabled" {
				s.Ctx.SetAnimations(false)
			} else {
				s.Ctx.Playback.SetReducedMotion(true)
			}

			s.Frame()
			require.InDelta(t, p.target, p.shown, 0)
			require.False(t, s.Ctx.Animating())
		})
	}
}
