// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodal

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

type placement struct {
	preview, confirmed int
	cleanups           int
}

func (p *placement) PointerMove(e *kit.InputEvent) int {
	p.preview = e.X

	return 1
}

func (p *placement) Press(*kit.InputEvent) int {
	p.confirmed = p.preview

	return 1
}

func (p *placement) Destroy() {
	p.cleanups++
}

func TestScreenModal_Destroy(t *testing.T) {
	p := &placement{}
	w := New(p)
	require.Equal(t, kit.CursorCrosshair, w.Meta.Cursor)
	require.Equal(t, 1, w.PointerMove(&kit.InputEvent{X: 180}))
	require.Zero(t, p.confirmed)
	require.Equal(t, 1, w.Press(&kit.InputEvent{}))
	require.Equal(t, 180, p.confirmed)
	w.Destroy()
	w.Destroy()
	require.Equal(t, 1, p.cleanups)
}
