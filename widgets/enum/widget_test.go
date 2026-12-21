// SPDX-License-Identifier: GPL-3.0-or-later

package enum

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/internal/menutest"
	"github.com/stretchr/testify/require"
)

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func TestPickerEnumSegment(t *testing.T) {
	t.Run("EnumSegmentsSelectAndHover", func(t *testing.T) {
		ctx, root := menutest.PickerRig(t)
		e := New("", nil, "", Opt{})

		e.Items = []string{"Low", "Mid", "High"}
		root.Add(e)
		ctx.Layout()

		e.X, e.Y, e.W, e.H = 10, 10, 90, rasm.Unit()

		w, h := e.Measure(testRD)

		expected := 0
		for i := range e.Items {
			expected += pickerEnumSegW(testRD, e, i)
		}

		require.Equal(t, expected, w)
		require.Equal(t, rasm.Unit(), h)

		// horizontal segments split the width evenly
		s0, s1, s2 := pickerEnumSegment(
			testRD,
			e,
			0,
		), pickerEnumSegment(
			testRD,
			e,
			1,
		), pickerEnumSegment(
			testRD,
			e,
			2,
		)
		require.Equal(t, 10, s0.Xmin)
		require.Equal(t, s0.Xmax, s1.Xmin)
		require.Equal(t, s1.Xmax, s2.Xmin)
		require.Equal(t, 100, s2.Xmax)

		// press the third segment
		require.Equal(t, 1, e.Press(&rasm.InputEvent{X: s2.Xmin + 2, Y: 12}))
		require.InDelta(t, 2, e.Value, 0)
		// press outside: no change
		e.Press(&rasm.InputEvent{X: 5, Y: 12})
		require.InDelta(t, 2, e.Value, 0)

		// hover marks the segment hot and redraws
		require.Equal(t, 1, e.PointerMove(&rasm.InputEvent{X: s1.Xmin + 2, Y: 12}))
		require.Equal(t, 1, e.Hot)
		require.Zero(t, e.PointerMove(&rasm.InputEvent{X: s1.Xmin + 2, Y: 12}))
		require.Equal(t, 1, e.Leave())
		require.Equal(t, -1, e.Hot)

		// vertical layout stacks under the label
		ev := New("", nil, "", Opt{})
		ev.SetVertical(true)

		ev.Label = "Mode"
		ev.Items = []string{"A", "B"}

		vw, vh := rasm.Natural(ev, testRD)
		require.GreaterOrEqual(t, vw, int(testRD.TextWidth("Mode", false)))
		require.Equal(t, 2*rasm.Unit()+rasm.Unit(), vh)
	})

	t.Run("A11yEnumSegmentsAndSelection", func(t *testing.T) {
		a11y.Install()

		ctx, root := a11yRig()
		enum := New("", nil, "", Opt{})

		enum.Items = []string{"Low", "Mid", "High"}
		enum.Value = 1
		enum.X, enum.Y, enum.W, enum.H = 5, 6, 150, 20
		root.Add(enum)

		nodes, _ := a11y.Tree(ctx, "")

		var group rasm.A11yNode

		found := false

		for _, n := range nodes {
			if n.Role == uint16(rasm.RoleRadioGroup) {
				group, found = n, true

				break
			}
		}

		require.True(t, found)
		require.Equal(t, uint16(rasm.RoleRadioGroup), group.Role)

		for i, name := range enum.Items {
			s := pickerEnumSegment(testRD, enum, i)
			item := menutest.A11yByName(t, nodes, name)
			require.Equal(t, uint16(rasm.RoleRadio), item.Role)
			require.Equal(t, float32(s.Xmin), item.X)
			require.Equal(t, float32(s.Ymin), item.Y)
			require.Equal(t, float32(s.W()), item.W)
			require.Equal(t, float32(s.H()), item.H)
			require.NotZero(t, item.Flags&rasm.A11yCheckable)

			if i == int(enum.Value) {
				require.NotZero(t, item.Flags&rasm.A11yChecked)
			}
		}

		high := menutest.A11yByName(t, nodes, "High")
		require.True(t, a11y.Action(ctx, &rasm.A11yRequest{ID: high.ID, Action: rasm.A11yClick}))
		require.Equal(t, 2.0, enum.Value)
	})
}

func TestEnum_Press(t *testing.T) {
	en := New("", nil, "", Opt{})

	en.Items = []string{"One", "Two", "Three"}
	en.SetVertical(true)

	en.Value = 2

	w, h := rasm.Natural(en, testRD)
	require.Equal(t, 3*rasm.Unit(), h)

	// a vertical press picks by y
	en.X, en.Y, en.W, en.H = 0, 0, w, h
	require.Equal(t, 1, en.Press(&rasm.InputEvent{Y: rasm.Unit() + 2}))
	require.InDelta(t, 1.0, en.Value, 0)
}

func a11yRig() (*rasm.Context, *rasm.Base) {
	rasm.SetScale(1)
	rasm.MeasureReset()

	root := column.New(column.Opt{}).BaseWidget()
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func TestNew(t *testing.T) {
	en := New("Axis", []string{"X", "Y"}, "Y", Opt{Vertical: true, IconOnly: true})
	require.Equal(t, "enum", en.Type())
	require.True(t, en.Vertical)
	require.True(t, en.IconOnly)
	require.Equal(t, 1, int(en.Value))
}
