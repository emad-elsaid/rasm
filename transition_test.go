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
	hover int
	color [4]uint8
}

func (*motionProbe) Measure(*rasm.Renderer) (int, int) {
	return 100, 40
}

func (p *motionProbe) Draw(rd *rasm.Renderer) {
	p.color = rd.WidgetState(&rd.Theme.Regular, p.hover).Inner
}

func TestRenderer_WidgetState(t *testing.T) {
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
}
