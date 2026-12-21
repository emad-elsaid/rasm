// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

type motionProbe struct {
	rasm.Base
	target, shown float32
	layouts       int
	hover         int
	color         [4]uint8
}

func (*motionProbe) Measure(*rasm.Renderer) (int, int) {
	return 100, 40
}

func (p *motionProbe) Arrange(*rasm.Renderer) {
	p.layouts++
}

func (p *motionProbe) Draw(rd *rasm.Renderer) {
	p.color = rd.WidgetState(&rd.Theme.Regular, p.hover).Inner
	if rd.ClipVisible(rasm.R(0, 0, 40, 20)) {
		p.shown = rd.Tween("width", p.target, rd.Theme.Motion.Hover)
		rd.Fill(0, 0, p.shown, 20, rd.Theme.Text)
	}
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

		if anim.Available() {
			require.Greater(t, p.shown, float32(10))
			require.Less(t, p.shown, p.target)
		}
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

		if anim.Available() {
			require.NotEqual(t, start, middle)
			require.NotEqual(t, p.color, middle)
		}
	})

	t.Run("retarget without layout or idle repaint", func(t *testing.T) {
		p := &motionProbe{target: 20}
		rasm.InitBase(p)

		s := coretest.New(p, 100, 40)

		defer s.Close()

		r := s.Frame()

		require.Equal(t, float32(20), p.shown)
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

		if !anim.Available() {
			require.Equal(t, p.target, p.shown)
			require.False(t, s.Ctx.Animating())
			require.Zero(t, render())

			return
		}

		require.Equal(t, float32(20), p.shown)
		s.Advance(50 * time.Millisecond)
		require.Positive(t, render())
		require.Equal(t, float32(80), p.shown)
		require.NotEqual(t, r.Pixels()[70], r.Pixels()[90])

		p.target = 40
		p.Invalidate()
		render()
		require.Equal(t, float32(80), p.shown)

		now := time.Hour

		s.Ctx.SetAnimationClock(func() time.Duration { return now })

		now += 50 * time.Millisecond

		render()
		require.Equal(t, float32(50), p.shown)

		now += 50 * time.Millisecond

		render()

		require.Equal(t, p.target, p.shown)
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

			defer anim.SetReducedMotion(anim.ReducedMotion())
			defer rasm.SetAnimations(rasm.AnimationsEnabled())

			if mode == "disabled" {
				rasm.SetAnimations(false)
			} else {
				anim.SetReducedMotion(true)
			}

			s.Frame()
			require.Equal(t, p.target, p.shown)
			require.False(t, s.Ctx.Animating())
		})
	}
}
