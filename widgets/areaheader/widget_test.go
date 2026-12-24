// SPDX-License-Identifier: GPL-3.0-or-later

package areaheader

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/stretchr/testify/require"
)

func regionSetup() {
}

func TestScaledHeaderHeight(t *testing.T) {
	regionSetup()

	testRD := rasm.NewRenderer()
	h := New(rasm.Opt{})
	b1 := button.New("", button.Opt{})

	b1.Text = "View"

	b2 := button.New("", button.Opt{})

	b2.Text = "Options"

	sp := separator.New(separator.Opt{}).BaseWidget()

	h.Add(b1)
	h.Add(sp)
	h.Add(b2)
	require.True(t, isHeaderSpacer(sp))
	require.False(t, isHeaderSpacer(&b1.Base))

	w, hh := rasm.Natural(h, testRD)
	gap := 0.2 * testRD.LayoutUnit()
	w1, _ := rasm.Natural(b1, testRD)
	w2, _ := rasm.Natural(b2, testRD)
	require.InDelta(t, 16*testRD.Scale()+w1+w2+2*gap, w, 0)
	require.InDelta(t, scaledHeaderHeight(testRD), hh, 0)
	require.InDelta(t, 26*testRD.Scale(), scaledHeaderHeight(testRD), 0)

	rasm.Arrange(h, 10, 5, 400, hh, testRD)

	ofs := scalar.IRound(8 * testRD.Scale())
	y := h.Y + (h.H-testRD.Unit())/2

	require.Equal(t, h.X+ofs, b1.X)
	require.Equal(t, y, b1.Y)
	require.Equal(t, testRD.Unit(), b1.H)
	require.InDelta(t, b1.LayoutRect.Xmin+w1+gap, sp.LayoutRect.Xmin, 0)
	require.Positive(t, sp.W) // the spacer takes the slack
	require.Equal(t, sp.X+sp.W, b2.X)
	require.Equal(t, testRD.Unit(), sp.H)
}

func TestIsHeaderSpacer(t *testing.T) {
	sp := separator.New(separator.Opt{})
	hdr := New(
		rasm.Opt{},
		label.New("a", label.Opt{}),
		sp,
		button.New("b", button.Opt{}),
	)
	require.Equal(t, "areaheader", hdr.Type())
	require.False(t, isHeaderSpacer(hdr.Kids[0]))
	require.True(t, isHeaderSpacer(hdr.Kids[1]))
	require.False(t, isHeaderSpacer(hdr.Kids[2]))
}
