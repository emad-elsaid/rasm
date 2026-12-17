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
	p := NewProgress().BaseWidget()
	p.Factor = 0.5
	p.X, p.Y, p.W, p.H = 0, 0, 100, 20
	p.Widget.(kit.Drawer).Draw(testRD)
	fill := kit.RGBA(testRD.ThemeSnapshot().Progress.Item)
	px := pixelAtRow10(r, 10)
	require.InDelta(t, fill[2], float64(px&0xFF)/255, 0.02, "the left half is the bar color")
	track := kit.RGBA(testRD.ThemeSnapshot().Progress.Inner)
	px = pixelAtRow10(r, 90)
	require.InDelta(t, track[2], float64(px&0xFF)/255, 0.02, "the right half is the track")
}
