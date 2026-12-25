// SPDX-License-Identifier: GPL-3.0-or-later

package widgets_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestColorField_ColorValue(t *testing.T) {
	w := newPropFixture()

	var changes []rasm.Color

	w.OnChange = func() { changes = append(changes, w.ColorValue()) }
	w.SetColor([4]float32{1.5, -0.5, 0.25, 2})

	bg := [4]float32{2, 0, 0, 1}
	w.SetBG(bg)
	require.Equal(t, rasm.Color{1, 0, 0.25, 1}, w.ColorValue())
	require.True(t, w.HasBG)

	w.SetValueColor(rasm.Color{0, 2, 0, 1})
	w.SetValueColor(rasm.Color{0, 1, 0, 1})
	require.Equal(t, []rasm.Color{{0, 1, 0, 1}}, changes)
	require.Equal(t, bg, w.BG)
	w.SetBG([4]float32{})
	require.False(t, w.HasBG)
}

func TestColorField_SetValueColor(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)
	n := newPropFixture()
	root.Add(n)

	n.input(func() { n.SetValueColor([4]float32{1.5, -1, 0.5, 1}) })
	require.Equal(t, [4]float32{1, 0, 0.5, 1}, n.Color)

	undo, _ := ctx.History.Depth()
	require.Equal(t, 1, undo)

	n.input(func() { n.SetValueColor([4]float32{1.5, -1, 0.5, 1}) })

	undo, _ = ctx.History.Depth()
	require.Equal(t, 1, undo)
}
