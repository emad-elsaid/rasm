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

func TestAreaheader_Measure(t *testing.T) {
	testRD := rasm.NewRenderer()
	h := rasm.Init(&Areaheader{})
	b1 := rasm.Init(&button.Button{Caption: text.Text{Text: "View"}})
	b2 := rasm.Init(&button.Button{Caption: text.Text{Text: "Options"}})

	sp := rasm.Init(&separator.Separator{}).BaseWidget()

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
	require.InDelta(t, 26*testRD.Scale(), hh, 0)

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
	sp := rasm.Init(&separator.Separator{})
	hdr := rasm.Init(
		&Areaheader{
			Content: []rasm.Widget{
				rasm.Init(&text.Text{Text: "a"}),
				sp,
				rasm.Init(&button.Button{Caption: text.Text{Text: "b"}}),
			},
		},
	)
	require.Equal(t, "areaheader", hdr.Type())
	require.False(t, isHeaderSpacer(hdr.ChildBase(0)))
	require.True(t, isHeaderSpacer(hdr.ChildBase(1)))
	require.False(t, isHeaderSpacer(hdr.ChildBase(2)))
}
