// SPDX-License-Identifier: GPL-3.0-or-later

package column

import (
	"math"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestColumnLayout(t *testing.T) {
	rd := kit.NewRenderer()
	col := New(Opt{})
	a, b := label.New("AAAA", label.Opt{}), label.New("BB", label.Opt{})
	col.Add(a)
	col.Add(b)

	w, h := kit.Natural(col, rd)
	// the widest label plus padding, stacked with the button space
	wa, ha := kit.Natural(a, rd)
	_, hb := kit.Natural(b, rd)
	require.GreaterOrEqual(t, w, wa)
	require.GreaterOrEqual(t, h, ha+hb+2)

	// arrangement places children top to bottom at full width
	col.X, col.Y = 0, 0
	col.W, col.H = 200, h
	col.Arrange(rd)
	require.Equal(t, 0, a.X)
	require.Equal(t, b.Y, a.Y+a.H+2)
	require.Equal(t, 200, a.W)
	require.Equal(t, 200, b.W)

	// the aligned stack rounds only the ends
	col.SetAlign(true)
	col.Arrange(rd)
	require.Equal(t, kit.CnrTL|kit.CnrTR, a.Corners)
	require.Equal(t, kit.CnrBL|kit.CnrBR, b.Corners)
	col.SetAlign(false)
}

func TestFillSharesSpareHeight(t *testing.T) {
	rd := kit.NewRenderer()
	col := New(Opt{})
	filler := New(Opt{})
	filler.SetFill(true)
	plain := label.New("plain", label.Opt{})
	col.Add(filler)
	col.Add(plain)

	_, nh := kit.Natural(plain, rd)
	_, fh := kit.Natural(filler, rd) // an empty column is one unit tall
	col.X, col.Y = 0, 0
	col.W, col.H = 100, fh+nh+100 // 100 spare over both naturals
	col.Arrange(rd)
	spare := 100 - 2                          // minus the one inter-child gap
	require.InDelta(t, fh+spare, filler.H, 2) // the filler takes the spare
	require.Equal(t, nh, plain.H)
}

func TestKitRenderSmoke(t *testing.T) {
	rd := kit.NewRenderer()
	// a tree laid out and drawn through the kit into the raster
	r := gpu.NewRaster(300, 200)
	rd.BeginFrame(r, 300, 200)

	root := New(Opt{})
	root.SetPadding(8)
	t1 := label.New("Hello kit", label.Opt{})
	t2 := label.New("from pure Go", label.Opt{})
	root.Add(t1)
	root.Add(t2)

	w, h := kit.Natural(root, rd)
	kit.Arrange(root, 0, 0, w, h, rd)
	root.Shown = kit.R(0, 0, w, h)
	kit.DrawTree(root, rd)

	lit := 0

	for _, p := range r.Pixels() {
		if p != 0 {
			lit++
		}
	}
	require.Greater(t, lit, 30)
}

func TestThemeSwitchArrangesEverything(t *testing.T) {
	rd := kit.NewRenderer()
	r := gpu.NewRaster(200, 100)
	root := New(Opt{})
	root.SetPadding(4)
	lbl := label.New("hi", label.Opt{})
	root.Add(lbl)
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 200, 100
	rd.BeginFrame(r, 200, 100)
	ctx.Layout()
	placed := lbl.X
	require.NoError(t, kit.SetTheme("light"))
	ctx.Layout() // re-arranges at the new epoch even when rects match
	require.Equal(t, placed, lbl.X)
	require.NoError(t, kit.SetTheme("dark"))
}

func TestParseVectorSignsAndHexFractions(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		want     []float64
	}{
		{"negative hex", "[-0x10, 0x2]", []float64{-16, 2}},
		{"plus hex", "(+0x10)", []float64{16}},
		{"negative hex exponent", "[-0x1p3]", []float64{-8}},
		{"fractional hex no exponent", "[0x1.8, 0x.8]", []float64{1.5, 0.5}},
		{"negative fractional hex", "[-0x1.8]", []float64{-1.5}},
		{"negative decimal", "[-1.5, 2e1]", []float64{-1.5, 20}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, parseVector(tc.in))
		})
	}
	require.True(t, math.IsInf(parseVector("[-inf]")[0], -1))
}

type component struct {
	kit.Base
	kit.NumericRange
}

func newComponent() *component {
	c := &component{}
	kit.InitBase(c, &c.NumericRange)

	return c
}

func TestVectorKeyCopyPaste(t *testing.T) {
	root := New(Opt{})
	root.Vector = true
	ctx := kit.NewContext(root)
	a, b := newComponent(), newComponent()
	a.Value, b.Value = 1, 2
	root.Add(a)
	root.Add(b)

	require.Equal(t, 1, root.Key(&kit.InputEvent{Keysym: "c", Mods: kit.Ctrl | kit.Alt}))
	require.Equal(t, "[1.000, 2.000]", ctx.ClipboardGet())

	ctx.ClipboardSet("[4, 5]")
	require.Equal(t, 1, root.Key(&kit.InputEvent{Keysym: "v", Mods: kit.Ctrl | kit.Alt}))
	require.InDelta(t, 4.0, a.Value, 0)
	require.InDelta(t, 5.0, b.Value, 0)

	// without both modifiers it is not the vector's key
	require.Zero(t, root.Key(&kit.InputEvent{Keysym: "c", Mods: kit.Ctrl}))
}
