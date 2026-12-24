// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/stretchr/testify/require"
)

func TestTextPage(t *testing.T) {
	page := textPage()
	app := app.New().NewWindowWith("Text", [2]int{1180, 760}, app.Opts{}, page)

	defer app.Close()

	app.Root.SetItem(page, flex.Item{Grow: 1})

	frame := app.RenderRaster(1180, 760, true)

	var (
		rows  int
		check func(*rasm.Base)
	)

	check = func(n *rasm.Base) {
		if c, ok := n.Widget.(*textComparison); ok {
			rows++

			require.NoError(t, c.err)
			require.NotNil(t, c.samples[1], c.title)

			a, b := c.samples[0], c.samples[1]
			require.False(t, slices.Equal(a.PX, b.PX), c.title)
			require.GreaterOrEqual(t, n.H, 27+b.H)
			t.Log(c.title, c.times, n.X, n.Y, n.W, n.H)

			start := (n.Y+27)*frame.Width() + n.X + 232 + b.W + 8
			for y := range b.H {
				offset := start + y*frame.Width()
				require.True(t, slices.EqualFunc(b.PX[y*b.W:][:b.W], frame.Pixels()[offset:][:b.W],
					func(x, y uint32) bool { return x&0xffffff == y&0xffffff }), c.title)
			}
		}

		for i := range n.ChildCount() {
			check(n.Kids[i])
		}
	}
	check(page.BaseWidget())
	require.Equal(t, 6, rows)
}
