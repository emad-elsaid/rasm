// SPDX-License-Identifier: GPL-3.0-or-later

package enum

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestPickerEnumSegment(t *testing.T) {
	t.Run("EnumSegmentsSelectAndHover", func(t *testing.T) {
		rd := rasm.NewRenderer()
		ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))
		e := rasm.Init(&Enum{})

		e.Items = []string{"Low", "Mid", "High"}
		root.Add(e)
		ctx.Layout()

		e.X, e.Y, e.W, e.H = 10, 10, 90, rasm.Unit()

		w, h := e.Layout(rd, rasm.Constraints{MaxHeight: rasm.Unbounded})

		var expected float32

		for i := range e.Items {
			expected = max(expected, pickerEnumSegW(rd, e, i))
		}

		require.GreaterOrEqual(t, w, expected*float32(len(e.Items)))
		require.InDelta(t, rasm.Unit(), h, 0)

		// horizontal segments split the width evenly
		s0, s1, s2 := pickerEnumSegment(
			rd,
			e,
			0,
		), pickerEnumSegment(
			rd,
			e,
			1,
		), pickerEnumSegment(
			rd,
			e,
			2,
		)
		require.Equal(t, 10, s0.Min.X)
		require.Equal(t, s0.Max.X, s1.Min.X)
		require.Equal(t, s1.Max.X, s2.Min.X)
		require.Equal(t, 100, s2.Max.X)

		// press the third segment
		require.Equal(t, 1, e.Press(&input.Event{X: s2.Min.X + 2, Y: 12}))
		require.InDelta(t, 2, e.Value, 0)
		// press outside: no change
		e.Press(&input.Event{X: 5, Y: 12})
		require.InDelta(t, 2, e.Value, 0)

		// hover marks the segment hot and redraws
		require.Equal(t, 1, e.PointerMove(&input.Event{X: s1.Min.X + 2, Y: 12}))
		require.Equal(t, 1, e.Hot)
		require.Zero(t, e.PointerMove(&input.Event{X: s1.Min.X + 2, Y: 12}))
		require.Equal(t, 1, e.Leave())
		require.Equal(t, -1, e.Hot)

		// vertical layout stacks under the label
		ev := rasm.Init(&Enum{})
		ev.SetVertical(true)

		ev.Label = "Mode"
		ev.Items = []string{"A", "B"}

		vw, vh := rasm.Natural(ev, rd)
		require.GreaterOrEqual(t, vw, float32(int(rd.TextWidth("Mode", false))))
		require.InDelta(t, 2*rasm.Unit()+rasm.Unit(), vh, 0)
	})

	t.Run("A11yEnumSegmentsAndSelection", func(t *testing.T) {
		rd := rasm.NewRenderer()
		ctx, root := coretest.A11yRig(t, &column.Column{})

		defer ctx.Free()

		enum := rasm.Init(&Enum{})

		enum.Items = []string{"Low", "Mid", "High"}
		enum.Value = 1
		enum.X, enum.Y, enum.W, enum.H = 5, 6, 150, 20
		root.Add(enum)

		nodes, _ := a11y.Tree(ctx, "")

		coretest.A11yByRole(t, nodes, a11y.RoleRadioGroup)

		for i, name := range enum.Items {
			s := pickerEnumSegment(rd, enum, i)
			item := coretest.A11yByName(t, nodes, name)
			require.Equal(t, uint16(a11y.RoleRadio), item.Role)
			require.InDelta(t, float32(s.Min.X), item.X, 0)
			require.InDelta(t, float32(s.Min.Y), item.Y, 0)
			require.InDelta(t, float32(s.Dx()), item.W, 0)
			require.InDelta(t, float32(s.Dy()), item.H, 0)
			require.NotZero(t, item.Flags&a11y.Checkable)

			if i == int(enum.Value) {
				require.NotZero(t, item.Flags&a11y.Checked)
			}
		}

		high := coretest.A11yByName(t, nodes, "High")
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: high.ID, Action: a11y.Click}))
		require.InDelta(t, 2.0, enum.Value, 0)
	})
}

func TestEnum_Layout(t *testing.T) {
	t.Run("large text rows and icon-only rows", func(t *testing.T) {
		rd := rasm.NewRenderer()

		rd.TextScale = 3

		e := rasm.Init(&Enum{Label: "Axis", Items: []string{"X", "Y"}, Vertical: true})
		w, h := rasm.Natural(e, rd)
		require.InDelta(t, 3*rd.RowHeight(), h, 0)
		rasm.Arrange(e, 0, 0, w, h, rd)
		require.InDelta(t, rd.RowHeight(), float32(pickerEnumSegment(rd, e, 0).Min.Y), 1)
		require.Equal(t, pickerEnumSegment(rd, e, 0).Max.Y, pickerEnumSegment(rd, e, 1).Min.Y)

		e = rasm.Init(&Enum{Label: "Axis", Items: []string{"X", "Y"}, Vertical: true, IconOnly: true})
		_, h = rasm.Natural(e, rd)
		require.InDelta(t, rd.RowHeight()+2*rd.LayoutUnit(), h, 0)

		e = rasm.Init(&Enum{Items: []string{"X", "Y"}, Vertical: true, IconOnly: true})
		_, h = rasm.Natural(e, rd)
		require.InDelta(t, 2*rd.LayoutUnit(), h, 0)
	})

	for _, scale := range []float32{1, 1.25, 1.5} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			rd := rasm.NewRenderer()

			rd.ViewScale = scale

			horizontal := rasm.Init(&Enum{Items: []string{"Dark", "Light"}})
			w, h := rasm.Natural(horizontal, rd)
			rasm.Arrange(horizontal, 0, 0, w, h, rd)

			for i := range horizontal.Items {
				segment := pickerEnumSegment(rd, horizontal, i)
				require.GreaterOrEqual(t, float32(segment.Dx()), pickerEnumSegW(rd, horizontal, i))
				require.Equal(t, pickerEnumSegment(rd, horizontal, 0).Dx(), segment.Dx())
			}

			labeled := rasm.Init(&Enum{Label: "Axis", Items: []string{"Dark", "Light"}})

			w, h = rasm.Natural(labeled, rd)
			rasm.Arrange(labeled, 0, 0, w, h, rd)
			require.GreaterOrEqual(t, float32(pickerEnumSegment(rd, labeled, 0).Min.X),
				text.PlainWidth(rd, "Axis")+2*float32(rd.Pad()))
			require.GreaterOrEqual(t, float32(pickerEnumSegment(rd, labeled, 1).Dx()), pickerEnumSegW(rd, labeled, 1))

			vertical := rasm.Init(&Enum{Label: "Axis", Items: []string{"X", "Y", "Z"}, Vertical: true})

			w, h = rasm.Natural(vertical, rd)
			rasm.Arrange(vertical, 0, 0, w, h, rd)
			require.GreaterOrEqual(t, float32(vertical.W), text.PlainWidth(rd, "Axis")+2*float32(rd.Pad()))

			icons := rasm.Init(&Enum{Items: []string{"Dark", "Light"}, IconOnly: true})

			w, _ = rasm.Natural(icons, rd)
			require.InDelta(t, 2*scalar.Ceil(rd.LayoutUnit()), w, 0)
		})
	}
}

func TestEnum_Press(t *testing.T) {
	rd := rasm.NewRenderer()
	en := rasm.Init(&Enum{})

	en.Items = []string{"One", "Two", "Three"}
	en.SetVertical(true)

	en.Value = 2

	w, h := rasm.Natural(en, rd)
	require.InDelta(t, 3*rasm.Unit(), h, 0)

	// a vertical press picks by y
	rasm.Arrange(en, 0, 0, w, h, rd)
	require.Equal(t, 1, en.Press(&input.Event{Y: rasm.Unit() + 2}))
	require.InDelta(t, 1.0, en.Value, 0)
}

func TestEnum_Init(t *testing.T) {
	en := rasm.Init(&Enum{Label: "Axis", Items: []string{"X", "Y"}, Initial: "Y", Vertical: true, IconOnly: true})
	require.Equal(t, "enum", en.Type())
	require.True(t, en.Vertical)
	require.True(t, en.IconOnly)
	require.Equal(t, 1, int(en.Value))
}
