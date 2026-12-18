// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/stretchr/testify/require"
)

func TestScreen_Release(t *testing.T) {
	for _, mode := range []string{"standalone", "bound", "custom"} {
		t.Run(mode, func(t *testing.T) {
			r := newScreenRig(t, 600)
			defer r.ctx.Free()
			headerOf(t, r.scr.area(0))
			r.layout()
			calls := 0
			if mode == "custom" {
				kit.BindEvent(r.ctx, kit.EvContextClick, func(kit.Event) { calls++ })
			}
			if mode != "standalone" {
				menu.Bind(r.ctx)
			}
			e := &kit.InputEvent{X: 2, Y: 2, Mods: kit.FromTouch}
			r.scr.Press(e)
			require.Equal(t, opJoin, r.scr.op)
			r.scr.Release(e)
			if mode == "custom" {
				require.Equal(t, 1, calls)
				require.Zero(t, r.ctx.PopupCount())

				return
			}
			require.Equal(t, 1, r.ctx.PopupCount())
		})
	}
}
