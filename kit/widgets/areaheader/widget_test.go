// SPDX-License-Identifier: GPL-3.0-or-later

package areaheader

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
	"github.com/stretchr/testify/require"
)

func regionSetup(t *testing.T) {
	t.Helper()
	kit.SetScale(1)
	kit.MeasureReset()
}

func TestAreaHeaderLayout(t *testing.T) {
	regionSetup(t)
	testRD := kit.NewRenderer()
	h := New(Opt{})
	b1 := button.New("", button.Opt{})
	b1.Text = "View"
	b2 := button.New("", button.Opt{})
	b2.Text = "Options"
	sp := separator.New(separator.Opt{}).BaseWidget()
	sp.Weight = 1
	h.Add(b1)
	h.Add(sp)
	h.Add(b2)
	require.True(t, isHeaderSpacer(sp))
	require.False(t, isHeaderSpacer(&b1.Base))

	w, hh := kit.Natural(h, testRD)
	gap := kit.IRound(0.2 * float32(testRD.Unit()))
	w1, _ := kit.Natural(b1, testRD)
	w2, _ := kit.Natural(b2, testRD)
	require.Equal(t, kit.IRound(8*testRD.Scale())*2+w1+w2+2*gap, w)
	require.Equal(t, scaledHeaderHeight(testRD), hh)
	require.Equal(t, kit.IRound(26*testRD.Scale()), scaledHeaderHeight(testRD))

	h.X, h.Y, h.W, h.H = 10, 5, 400, hh
	h.Arrange(testRD)
	ofs := kit.IRound(8 * testRD.Scale())
	y := h.Y + (h.H-testRD.Unit())/2
	require.Equal(t, h.X+ofs, b1.X)
	require.Equal(t, y, b1.Y)
	require.Equal(t, testRD.Unit(), b1.H)
	require.Equal(t, b1.X+w1+gap, sp.X)
	require.Greater(t, sp.W, 0) // the spacer takes the slack
	require.Equal(t, sp.X+sp.W, b2.X)
	require.Equal(t, testRD.Unit(), sp.H)
}

func TestAreaSpacerAndHeader(t *testing.T) {
	sp := separator.New(separator.Opt{})
	hdr := New(
		kit.Opt{},
		label.New("a", label.Opt{}),
		sp,
		button.New("b", button.Opt{}),
	)
	require.Equal(t, "areaheader", hdr.Type())
	require.Zero(t, hdr.Kids[0].Weight)
	require.InDelta(t, 1, sp.Weight, 1e-6)
	require.Zero(t, hdr.Kids[2].Weight)
}
