// Tests for the progress bar.
// SPDX-License-Identifier: GPL-3.0-or-later
package meter

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestProgressDrawsBar(t *testing.T) {
	r := drawRig(120, 20)
	p := kit.NewNode("progress")
	p.Factor = 0.5
	p.X, p.Y, p.W, p.H = 0, 0, 100, 20
	p.Class.Draw(testRD, p)
	fill := kit.RGBA(kit.ActiveTheme().Progress.Item)
	px := pixel(r, 10, 10)
	require.InDelta(t, fill[2], float64(px&0xFF)/255, 0.02, "the left half is the bar color")
	track := kit.RGBA(kit.ActiveTheme().Progress.Inner)
	px = pixel(r, 90, 10)
	require.InDelta(t, track[2], float64(px&0xFF)/255, 0.02, "the right half is the track")
}
