// SPDX-License-Identifier: GPL-3.0-or-later

package checkbox

import (
	"image"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestOptionRect(t *testing.T) {
	rd := rasm.NewRenderer()
	unit := rd.Unit()
	labeled, _ := optionRect(rd, image.Rect(0, 0, unit*2, unit))
	unlabeled, _ := optionRect(rd, image.Rect(0, 0, int(0.7*float32(unit)), unit))
	require.InDelta(t, labeled.Dx(), unlabeled.Dx(), 1)

	for _, scale := range []float32{1, 1.5} {
		rd.ViewScale = scale

		unit := int(rd.LayoutUnit())
		normal, normalX := optionRect(rd, image.Rect(10, 20, 200, 20+unit))
		tall, tallX := optionRect(rd, image.Rect(10, 20, 200, 20+unit*4))
		require.Equal(t, normal.Size(), tall.Size())
		require.Equal(t, normalX, tallX)
		require.InDelta(t, 20+unit*2, float64(tall.Min.Y+tall.Max.Y)/2, 0.5)
		require.Equal(t, normal.Max.X+rd.Pad(), normalX)

		narrow, x := optionRect(rd, image.Rect(10, 20, 13, 20+unit*4))
		require.LessOrEqual(t, narrow.Max.X, 13)
		require.LessOrEqual(t, x, 13)
		require.Equal(t, narrow.Dx(), narrow.Dy())
	}
}

func TestCheckbox_Init(t *testing.T) {
	t.Run("ValueCallback", func(t *testing.T) {
		checked := true

		cb := rasm.Init(&Checkbox{
			Label:      text.Text{String: "Check"},
			Value:      1,
			Defval:     0,
			DefaultSet: true,
			OnChange:   func(v bool) { checked = v },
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
		cb := rasm.Init(&Checkbox{Label: text.Text{String: "Option"}})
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

		r := gpu.NewRaster(240, rasm.Unit())
		whites := func() int {
			_, drawErr := ctx.Render(r, 240, rasm.Unit(), true)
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
		cb := rasm.Init(&Checkbox{Label: text.Text{String: "Option"}})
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

func TestBoolean_Press(t *testing.T) {
	for _, sequence := range []string{"click/undo/redo", "click/click/undo", "click/undo/click/redo", "undo/click/undo/undo"} {
		t.Run(sequence, func(t *testing.T) {
			var changes []bool

			box := rasm.Init(&Checkbox{OnChange: func(value bool) { changes = append(changes, value) }})
			root := rasm.Init(&column.Column{Content: []rasm.Widget{box}})
			old := coretest.New(root, 80, 40)

			defer old.Close()

			var depth, limit int

			for op := range strings.SplitSeq(sequence, "/") {
				before := depth

				switch op {
				case "click":
					old.Click(box.X+2, box.Y+2, 0)

					depth, limit = depth+1, depth+1
				case "undo":
					require.Equal(t, depth > 0, old.Ctx.History.Undo())

					depth = max(0, depth-1)
				case "redo":
					require.Equal(t, depth < limit, old.Ctx.History.Redo())

					depth = min(limit, depth+1)
				}

				require.Equal(t, depth%2 != 0, box.Value != 0)

				if depth != before {
					require.Equal(t, []bool{depth%2 != 0}, changes)
				} else {
					require.Empty(t, changes)
				}

				changes = nil
			}

			root.Remove(box)

			next := coretest.New(box, 80, 40)
			defer next.Close()

			next.Click(2, 2, 0)
			require.False(t, old.Ctx.History.Undo())
			require.False(t, old.Ctx.History.Redo())
			old.Click(2, 2, 0)
			require.True(t, next.Ctx.History.Undo())
			require.False(t, next.Ctx.History.Undo())
			require.Equal(t, []bool{depth%2 == 0, depth%2 != 0}, changes)
			require.Equal(t, depth%2 != 0, box.Value != 0)
			next.Frame()
		})
	}
}

func TestBoolean_TrackPress(t *testing.T) {
	t.Run("motion during activation", func(t *testing.T) {
		b := rasm.Init(&Checkbox{Label: text.Text{String: "B"}, Value: 1})

		var ctx *rasm.Context

		a := rasm.Init(&Checkbox{
			Label: text.Text{String: "A"},
			OnChange: func(bool) {
				ctx.Motion(ctx.PointerX, ctx.PointerY, 0)
			},
		})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{b, a}}), 240, 100)

		defer s.Close()

		ctx = s.Ctx
		s.Click(10, a.Y+5, 0)
		require.NotZero(t, a.Value)
		require.NotZero(t, b.Value)
	})

	t.Run("motion during release", func(t *testing.T) {
		a := rasm.Init(&Checkbox{Label: text.Text{String: "A"}})
		b := rasm.Init(&Checkbox{Label: text.Text{String: "B"}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{a, b}}), 240, 100)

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
		a := rasm.Init(&Checkbox{Label: text.Text{String: "A"}})
		b := rasm.Init(&Checkbox{Label: text.Text{String: "B"}, Value: 1})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{a, b}}), 240, 100)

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
			a := rasm.Init(&Checkbox{Label: text.Text{String: "A"}})
			a.SetHTML(html)

			b := rasm.Init(&Checkbox{Label: text.Text{String: "B"}})
			c := rasm.Init(&Checkbox{Label: text.Text{String: "C"}, Disabled: true})
			d := rasm.Init(&Checkbox{Label: text.Text{String: "D"}})
			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{a, b, c, d}}), 240, 140)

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
