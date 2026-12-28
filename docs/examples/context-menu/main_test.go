// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/stretchr/testify/require"
)

func TestMain(t *testing.T) {
	for name, open := range map[string]func() *app.Window{"object": object, "canvas": alternate} {
		t.Run(name, func(t *testing.T) {
			w := open()
			defer w.App().Close()

			w.RenderRaster(520, 220, true)
			w.Ctx.ContextMenu(21, 21, 0)
			require.Equal(t, 1, w.Ctx.Popups.Len())

			popup := rasm.As[*menu.Menu](w.Ctx.Popups.At(0))
			require.Equal(t, 21, popup.Placement().AtX)
			require.Equal(t, 21, popup.Placement().AtY)
		})
	}
}
