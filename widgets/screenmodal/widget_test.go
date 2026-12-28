// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodal

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

type placement struct {
	preview, confirmed int
	cleanups           int
}

func (p *placement) PointerMove(e *input.Event) int {
	p.preview = e.X

	return 1
}

func (p *placement) Press(*input.Event) int {
	p.confirmed = p.preview

	return 1
}

func (p *placement) Destroy() {
	p.cleanups++
}

func TestScreenModal_Destroy(t *testing.T) {
	p := &placement{}
	w := rasm.Init(&ScreenModal{Host: p})
	require.Equal(t, input.CursorCrosshair, w.Meta.Cursor)
	require.Equal(t, 1, w.PointerMove(&input.Event{X: 180}))
	require.Zero(t, p.confirmed)
	require.Equal(t, 1, w.Press(&input.Event{}))
	require.Equal(t, 180, p.confirmed)
	w.Destroy()
	w.Destroy()

	require.Equal(t, 1, p.cleanups)
}
