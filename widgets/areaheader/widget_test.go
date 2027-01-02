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

	w, hh := rasm.Natural(h, testRD)
	gap := 0.2 * testRD.LayoutUnit()
	w1, _ := rasm.Natural(b1, testRD)
	w2, _ := rasm.Natural(b2, testRD)
	require.InDelta(t, 16*testRD.Scale()+w1+w2+2*gap, w, 0)
	require.InDelta(t, testRD.LayoutUnit()+testRD.SpaceY(), hh, 0)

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

	t.Run("scaled controls and bounded placement", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			textScale  float32
			viewScale  float32
			childScale float32
		}{
			{"default", 1, 1, 0},
			{"text", 2, 1, 0},
			{"ui", 1, 1.5, 0},
			{"child", 1, 1, 2},
		} {
			t.Run(tc.name, func(t *testing.T) {
				rd := rasm.NewRenderer()

				rd.TextScale, rd.ViewScale = tc.textScale, tc.viewScale

				child := rasm.Init(&button.Button{String: "View"})
				child.SetFontScale(tc.childScale)

				header := rasm.Init(&Areaheader{Content: []rasm.Widget{child}})
				_, childHeight := rasm.Natural(child, rd)
				_, height := rasm.Natural(header, rd)
				contentHeight := max(rd.LayoutUnit(), childHeight)
				require.InDelta(t, contentHeight+rd.SpaceY(), height, 0)

				for _, assigned := range []float32{height, height / 2, height * 4} {
					rasm.Arrange(header, 0, 0, 300, assigned, rd)

					want := min(assigned, contentHeight)
					require.InDelta(t, want, child.LayoutRect.H(), 0.001)
					require.InDelta(t, (assigned-want)/2, child.LayoutRect.Ymin, 0.001)
				}
			})
		}
	})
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
