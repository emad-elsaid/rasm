// SPDX-License-Identifier: GPL-3.0-or-later

package checkbox

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("ValueCallback", func(t *testing.T) {
		checked := true

		cb := New("Check", true, Opt{
			Default:  new(false),
			OnChange: func(v bool) { checked = v },
		})
		ctx := coretest.Bind(cb)

		defer ctx.Free()

		require.Equal(t, "checkbox", cb.Type())
		require.InDelta(t, 1, cb.Value, 1e-9)
		require.InDelta(t, 0, cb.Defval, 1e-9)
		cb.SetValue(0)
		require.False(t, checked)
	})

	t.Run("CheckboxToggleAndValueText", func(t *testing.T) {
		cb := New("Option", false, Opt{})
		ctx := rasm.NewContext(cb)
		ctx.SetAnimations(false)

		defer ctx.Free()

		require.Equal(t, 1, cb.Press(&input.Event{}))
		require.InDelta(t, 1.0, cb.Value, 0)

		s, ok := cb.ToText()
		require.True(t, ok)
		require.Equal(t, "True", s)
		require.True(t, cb.FromText("no"))
		require.InDelta(t, 0.0, cb.Value, 0)

		// checked and unchecked boxes draw different colors
		cb.SetValue(1)

		r := gpu.NewRaster(240, 24)
		whites := func() int {
			_, drawErr := ctx.Render(r, 240, 24, true)
			require.NoError(t, drawErr)

			n := 0

			for y := cb.Y; y < cb.Y+cb.H; y++ {
				for x := cb.X; x < cb.X+cb.H; x++ {
					if r.Pixels()[y*r.Width()+x]&0xFF > 200 {
						n++
					}
				}
			}

			return n
		}
		checked := whites() // the white checkmark

		cb.SetValue(0)

		unchecked := whites()
		require.Greater(t, checked, unchecked)
	})

	t.Run("HTMLCheckboxTogglesOnlyOnReleaseInside", func(t *testing.T) {
		cb := New("Option", false, Opt{})
		cb.SetHTML(true)

		ctx := rasm.NewContext(cb)

		defer ctx.Free()

		cb.Press(&input.Event{})

		cb.Release(&input.Event{})
		require.Zero(t, cb.Value)
		cb.Press(&input.Event{})
		require.Zero(t, cb.Value)
		cb.Release(&input.Event{Inside: true})
		require.InDelta(t, 1.0, cb.Value, 0)
	})
}

func TestBoolean_TrackPress(t *testing.T) {
	t.Run("motion during activation", func(t *testing.T) {
		b := New("B", true, Opt{})

		var ctx *rasm.Context

		a := New("A", false, Opt{OnChange: func(bool) {
			ctx.Motion(ctx.PointerX, ctx.PointerY, 0)
		}})
		s := coretest.New(column.New(column.Opt{}, b, a), 240, 100)

		defer s.Close()

		ctx = s.Ctx
		s.Click(10, a.Y+5, 0)
		require.NotZero(t, a.Value)
		require.NotZero(t, b.Value)
	})

	t.Run("motion during release", func(t *testing.T) {
		a := New("A", false, Opt{})
		b := New("B", false, Opt{})
		s := coretest.New(column.New(column.Opt{}, a, b), 240, 100)

		defer s.Close()

		a.SetEvents(true)
		rasm.On(a, rasm.Handlers{Release: func(rasm.Widget, int, int, int, int) {
			s.Ctx.Motion(10, b.Y+5, 0)
		}})
		s.Click(10, a.Y+5, 0)
		require.NotZero(t, a.Value)
		require.Zero(t, b.Value)
	})

	t.Run("ModeChangeDuringPress", func(t *testing.T) {
		a := New("A", false, Opt{})
		b := New("B", true, Opt{})
		s := coretest.New(column.New(column.Opt{}, a, b), 240, 100)

		defer s.Close()

		a.SetHTML(true)
		s.Press(10, 10, 0)
		a.SetHTML(false)
		s.Motion(10, b.Y+5, 0)
		s.Release(10, b.Y+5, 0)
		require.NotZero(t, b.Value)

		b.SetValue(0)
		s.Press(10, 10, 0)
		a.SetHTML(true)
		s.Motion(10, b.Y+5, 0)
		s.Release(10, b.Y+5, 0)
		require.NotZero(t, b.Value)
	})

	for _, html := range []bool{false, true} {
		t.Run(map[bool]string{false: "Sweep", true: "HTML"}[html], func(t *testing.T) {
			a := New("A", false, Opt{})
			a.SetHTML(html)

			b := New("B", false, Opt{})
			c := New("C", false, Opt{Disabled: true})
			d := New("D", false, Opt{})
			s := coretest.New(column.New(column.Opt{}, a, b, c, d), 240, 140)

			defer s.Close()

			s.Press(10, 10, 0)
			s.Motion(10, d.Y+5, 0)
			s.Release(10, d.Y+5, 0)
			require.Equal(t, !html, a.Value != 0)
			require.Equal(t, !html, b.Value != 0)
			require.Zero(t, c.Value)
			require.Equal(t, !html, d.Value != 0)
		})
	}
}
