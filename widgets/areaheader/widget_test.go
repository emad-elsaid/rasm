// SPDX-License-Identifier: GPL-3.0-or-later

package areaheader

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestAreaheader_Layout(t *testing.T) {
	testRD := rasm.NewRenderer()
	h := rasm.Init(&Areaheader{})
	b1 := rasm.Init(&button.Button{String: "View"})
	b2 := rasm.Init(&button.Button{String: "Options"})

	sp := rasm.Init(&separator.Separator{}).BaseWidget()

	h.Add(b1)
	h.Add(sp)
	h.Add(b2)
	require.True(t, isHeaderSpacer(sp))
	require.False(t, isHeaderSpacer(&b1.Base))

	w, hh := rasm.Layout(h, testRD, rasm.Loose(0)).Preferred()
	gap := 0.2 * testRD.LayoutUnit()
	w1, _ := rasm.Layout(b1, testRD, rasm.Loose(0)).Preferred()
	w2, _ := rasm.Layout(b2, testRD, rasm.Loose(0)).Preferred()
	require.InDelta(t, 16*testRD.Scale()+w1+w2+2*gap, w, 0)
	require.InDelta(t, 26*testRD.Scale(), hh, 0)

	rasm.Layout(h, testRD, rasm.Tight(400, hh)).At(testRD, 10, 5)

	ofs := scalar.IRound(8 * testRD.Scale())
	y := h.Box().Y + (h.Box().H-testRD.Unit())/2

	require.Equal(t, h.Box().X+ofs, b1.Box().X)
	require.Equal(t, y, b1.Box().Y)
	require.Equal(t, testRD.Unit(), b1.Box().H)
	require.InDelta(t, b1.Box().LayoutRect.Xmin+w1+gap, sp.Box().LayoutRect.Xmin, 0)
	require.Positive(t, sp.Box().W) // the spacer takes the slack
	require.Equal(t, sp.Box().X+sp.Box().W, b2.Box().X)
	require.Equal(t, testRD.Unit(), sp.Box().H)
}

func TestIsHeaderSpacer(t *testing.T) {
	sp := rasm.Init(&separator.Separator{})
	hdr := rasm.Init(
		&Areaheader{
			Content: []rasm.Widget{
				rasm.Init(&text.Text{String: "a"}),
				sp,
				rasm.Init(&button.Button{String: "b"}),
			},
		},
	)
	require.Equal(t, "areaheader", hdr.Type())
	require.False(t, isHeaderSpacer(hdr.ChildBase(0)))
	require.True(t, isHeaderSpacer(hdr.ChildBase(1)))
	require.False(t, isHeaderSpacer(hdr.ChildBase(2)))
}
