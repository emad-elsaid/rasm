// SPDX-License-Identifier: GPL-3.0-or-later

package enum

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/a11y"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/menutest"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

func TestPickerEnumSegment(t *testing.T) {
	t.Run("EnumSegmentsSelectAndHover", func(t *testing.T) {
		ctx, root := menutest.PickerRig(t)
		e := New("", nil, "", Opt{})
		e.Items = []string{"Low", "Mid", "High"}
		root.Add(e)
		ctx.Layout()
		e.X, e.Y, e.W, e.H = 10, 10, 90, kit.Unit()

		w, h := e.Measure(testRD)

		expected := 0
		for i := range e.Items {
			expected += pickerEnumSegW(testRD, e, i)
		}
		require.Equal(t, expected, w)
		require.Equal(t, kit.Unit(), h)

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
		require.Equal(t, 1, e.Press(&kit.InputEvent{X: s2.Xmin + 2, Y: 12}))
		require.InDelta(t, 2, e.Value, 0)
		// press outside: no change
		e.Press(&kit.InputEvent{X: 5, Y: 12})
		require.InDelta(t, 2, e.Value, 0)

		// hover marks the segment hot and redraws
		require.Equal(t, 1, e.PointerMove(&kit.InputEvent{X: s1.Xmin + 2, Y: 12}))
		require.Equal(t, 1, e.Hot)
		require.Zero(t, e.PointerMove(&kit.InputEvent{X: s1.Xmin + 2, Y: 12}))
		require.Equal(t, 1, e.Leave())
		require.Equal(t, -1, e.Hot)

		// vertical layout stacks under the label
		ev := New("", nil, "", Opt{})
		ev.SetVertical(true)
		ev.Label = "Mode"
		ev.Items = []string{"A", "B"}
		vw, vh := kit.Natural(ev, testRD)
		require.GreaterOrEqual(t, vw, int(testRD.TextWidth("Mode", false)))
		require.Equal(t, 2*kit.Unit()+kit.Unit(), vh)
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
		var group kit.A11yNode
		found := false

		for _, n := range nodes {
			if n.Role == uint16(kit.RoleRadioGroup) {
				group, found = n, true
				break
			}
		}
		require.True(t, found)
		require.Equal(t, uint16(kit.RoleRadioGroup), group.Role)

		for i, name := range enum.Items {
			s := pickerEnumSegment(testRD, enum, i)
			item := menutest.A11yByName(t, nodes, name)
			require.Equal(t, uint16(kit.RoleRadio), item.Role)
			require.Equal(t, float32(s.Xmin), item.X)
			require.Equal(t, float32(s.Ymin), item.Y)
			require.Equal(t, float32(s.W()), item.W)
			require.Equal(t, float32(s.H()), item.H)
			require.NotZero(t, item.Flags&kit.A11yCheckable)
			if i == int(enum.Value) {
				require.NotZero(t, item.Flags&kit.A11yChecked)
			}
		}

		high := menutest.A11yByName(t, nodes, "High")
		require.True(t, a11y.Action(ctx, &kit.A11yRequest{ID: high.ID, Action: kit.A11yClick}))
		require.Equal(t, 2.0, enum.Value)
	})
}

func TestEnum_Press(t *testing.T) {
	en := New("", nil, "", Opt{})
	en.Items = []string{"One", "Two", "Three"}
	en.SetVertical(true)
	en.Value = 2
	w, h := kit.Natural(en, testRD)
	require.Equal(t, 3*kit.Unit(), h)
	// a vertical press picks by y
	en.X, en.Y, en.W, en.H = 0, 0, w, h
	require.Equal(t, 1, en.Press(&kit.InputEvent{Y: kit.Unit() + 2}))
	require.InDelta(t, 1.0, en.Value, 0)
}

func a11yRig() (*kit.Context, *kit.Base) {
	kit.SetScale(1)
	kit.MeasureReset()
	root := column.New(column.Opt{}).BaseWidget()
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func TestNew(t *testing.T) {
	en := New("Axis", []string{"X", "Y"}, "Y", Opt{Vertical: true, IconOnly: true})
	require.Equal(t, "enum", en.Type())
	require.True(t, en.Vertical)
	require.True(t, en.IconOnly)
	require.Equal(t, 1, int(en.Value))
}
