// SPDX-License-Identifier: GPL-3.0-or-later

package widgetstate_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/internal/widgetstate"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestColorField_ColorValue(t *testing.T) {
	w := &struct {
		rasm.Base
		widgetstate.ColorField
		widgetstate.Background
	}{}
	rasm.InitBase(w, &w.ColorField, &w.Background)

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
	n := swatch.New("", rasm.Color{}, swatch.Opt{})
	apply := button.New("Apply", button.Opt{OnClick: func() { n.SetValueColor([4]float32{1.5, -1, 0.5, 1}) }})
	session := coretest.New(column.New(column.Opt{}, apply, n), 240, 100)

	defer session.Close()

	session.Click(10, 10, 0)
	require.Equal(t, [4]float32{1, 0, 0.5, 1}, n.Color)

	undo, _ := session.Ctx.History.Depth()
	require.Equal(t, 1, undo)

	session.Click(10, 10, 0)

	undo, _ = session.Ctx.History.Depth()
	require.Equal(t, 1, undo)
}
