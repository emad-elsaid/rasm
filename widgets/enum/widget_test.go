// SPDX-License-Identifier: GPL-3.0-or-later

package enum

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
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

		w, h := e.Measure(rd)

		var expected float32

		for i := range e.Items {
			expected += pickerEnumSegW(rd, e, i)
		}

		require.InDelta(t, expected, w, 0)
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
		ctx, root := a11yRig()
		a11y.Install(ctx)

		enum := rasm.Init(&Enum{})

		enum.Items = []string{"Low", "Mid", "High"}
		enum.Value = 1
		enum.X, enum.Y, enum.W, enum.H = 5, 6, 150, 20
		root.Add(enum)

		nodes, _ := a11y.Tree(ctx, "")

		var group a11y.Node

		found := false

		for _, n := range nodes {
			if n.Role == uint16(a11y.RoleRadioGroup) {
				group, found = n, true

				break
			}
		}

		require.True(t, found)
		require.Equal(t, uint16(a11y.RoleRadioGroup), group.Role)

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

func a11yRig() (*rasm.Context, *rasm.Base) {
	root := rasm.Init(&column.Column{}).BaseWidget()
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func TestEnum_Init(t *testing.T) {
	en := rasm.Init(&Enum{Label: "Axis", Items: []string{"X", "Y"}, Initial: "Y", Vertical: true, IconOnly: true})
	require.Equal(t, "enum", en.Type())
	require.True(t, en.Vertical)
	require.True(t, en.IconOnly)
	require.Equal(t, 1, int(en.Value))
}
