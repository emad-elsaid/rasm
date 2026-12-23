// SPDX-License-Identifier: GPL-3.0-or-later

package column

import (
	"math"
	"strings"
	"testing"

	gridw "github.com/emad-elsaid/rasm/widgets/grid"
	roww "github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/split"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestColumn_Arrange(t *testing.T) {
	t.Run("FractionalFill", func(t *testing.T) {
		rd := rasm.NewRenderer()
		a, b := New(Opt{}), New(Opt{})
		a.SetFill(true)
		b.SetFill(true)

		col := New(Opt{Spacing: new(0)}, a, b)

		rasm.Arrange(col, 1.5, 0.25, 100.5, 51.5, rd)
		require.Equal(t, rasm.R(1.5, 0.25, 100.5, 25.75), a.LayoutRect)
		require.InDelta(t, a.LayoutRect.Ymax, b.LayoutRect.Ymin, 0)
		require.InDelta(t, col.LayoutRect.Ymax, b.LayoutRect.Ymax, 0)
		require.Equal(t, a.Y+a.H, b.Y)
	})

	t.Run("ColumnLayout", func(t *testing.T) {
		rd := rasm.NewRenderer()
		col := New(Opt{})
		a, b := label.New("AAAA", label.Opt{}), label.New("BB", label.Opt{})
		col.Add(a)
		col.Add(b)

		w, h := rasm.Natural(col, rd)
		// the widest label plus padding, stacked with the button space
		wa, ha := rasm.Natural(a, rd)
		_, hb := rasm.Natural(b, rd)

		require.GreaterOrEqual(t, w, wa)
		require.GreaterOrEqual(t, h, ha+hb+2)

		// arrangement places children top to bottom at full width
		rasm.Arrange(col, 0, 0, 200, h, rd)
		require.Equal(t, 0, a.X)
		require.Equal(t, b.Y, a.Y+a.H+2)
		require.Equal(t, 200, a.W)
		require.Equal(t, 200, b.W)

		// the aligned stack rounds only the ends
		col.SetAlign(true)
		col.Arrange(rd)
		require.Equal(t, rasm.CnrTL|rasm.CnrTR, a.Corners)
		require.Equal(t, rasm.CnrBL|rasm.CnrBR, b.Corners)
		col.SetAlign(false)
	})

	t.Run("FillSharesSpareHeight", func(t *testing.T) {
		rd := rasm.NewRenderer()
		col := New(Opt{})
		filler := New(Opt{})
		filler.SetFill(true)

		plain := label.New("plain", label.Opt{})

		col.Add(filler)
		col.Add(plain)

		_, nh := rasm.Natural(plain, rd)
		_, fh := rasm.Natural(filler, rd) // an empty column is one unit tall

		rasm.Arrange(col, 0, 0, 100, fh+nh+100, rd)

		spare := float32(100 - 2)                 // minus the one inter-child gap
		require.InDelta(t, fh+spare, filler.H, 2) // the filler takes the spare
		require.InDelta(t, nh, plain.LayoutRect.H(), 0)
	})

	t.Run("RenderSmoke", func(t *testing.T) {
		rd := rasm.NewRenderer()
		// a tree laid out and drawn through the toolkit into the raster
		r := gpu.NewRaster(300, 200)
		rd.BeginFrame(r, 300, 200)

		root := New(Opt{})
		root.SetPadding(8)

		t1 := label.New("Hello rasm", label.Opt{})
		t2 := label.New("from pure Go", label.Opt{})

		root.Add(t1)
		root.Add(t2)

		w, h := rasm.Natural(root, rd)
		rasm.Arrange(root, 0, 0, w, h, rd)

		root.Shown = root.LayoutRect.Snap()
		rasm.DrawTree(root, rd)

		lit := 0

		for _, p := range r.Pixels() {
			if p != 0 {
				lit++
			}
		}

		require.Greater(t, lit, 30)
	})

	t.Run("ThemeSwitchArrangesEverything", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := gpu.NewRaster(200, 100)
		root := New(Opt{})
		root.SetPadding(4)

		lbl := label.New("hi", label.Opt{})
		root.Add(lbl)

		ctx := rasm.NewContext(root)

		ctx.WinW, ctx.WinH = 200, 100

		rd.BeginFrame(r, 200, 100)
		ctx.Layout()

		placed := lbl.X

		require.True(t, ctx.SetTheme("light"))
		ctx.Layout() // re-arranges at the new epoch even when rects match
		require.Equal(t, placed, lbl.X)
	})
}

func TestParseVector(t *testing.T) {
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
			require.Equal(t, tc.want, parseVector(tc.in, len(tc.want)))
		})
	}

	require.True(t, math.IsInf(parseVector("[-inf]", 1)[0], -1))
}

type component struct {
	rasm.Base
	rasm.NumericRange
}

func newComponent() *component {
	c := &component{}
	rasm.InitBase(c, &c.NumericRange)

	return c
}

func TestColumn_Key(t *testing.T) {
	t.Run("PasteFullVectorOnly", func(t *testing.T) {
		root := New(Opt{})

		root.Vector = true
		for range 16 {
			root.Add(newComponent())
		}

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.ClipboardSet("[" + strings.Repeat("1,", 16) + "42]")

		paste := &rasm.InputEvent{Keysym: "v", Mods: rasm.Ctrl | rasm.Alt}
		root.Key(paste)
		require.Zero(t, rasm.As[*component](root.Child(0)).Value)

		last := newComponent()
		root.Add(last)
		root.Key(paste)
		require.InDelta(t, 42, last.Value, 0)
	})

	root := New(Opt{})

	root.Vector = true

	ctx := rasm.NewContext(root)
	a, b := newComponent(), newComponent()

	a.Value, b.Value = 1, 2
	root.Add(a)
	root.Add(b)

	require.Equal(t, 1, root.Key(&rasm.InputEvent{Keysym: "c", Mods: rasm.Ctrl | rasm.Alt}))
	require.Equal(t, "[1.000, 2.000]", ctx.ClipboardGet())

	ctx.ClipboardSet("[4, 5]")
	require.Equal(t, 1, root.Key(&rasm.InputEvent{Keysym: "v", Mods: rasm.Ctrl | rasm.Alt}))
	require.InDelta(t, 4.0, a.Value, 0)
	require.InDelta(t, 5.0, b.Value, 0)

	// without both modifiers it is not the vector's key
	require.Zero(t, root.Key(&rasm.InputEvent{Keysym: "c", Mods: rasm.Ctrl}))
}

func TestNew(t *testing.T) {
	t.Run("StackMapping", func(t *testing.T) {
		a, b := label.New("a", label.Opt{}), label.New("b", label.Opt{})
		col := New(Opt{
			Desc: "tip", Weight: 2, Fill: true, Disabled: true, Hidden: true,
			Align:   true,
			Spacing: new(6),
			Padding: 4,
		}, a, b)
		require.Equal(t, "column", col.Type())
		require.Len(t, col.Kids, 2)
		require.Same(t, a, col.Child(0))
		require.Same(t, b, col.Child(1))

		require.Equal(t, "tip", col.Desc)
		require.InDelta(t, 2, col.Weight, 1e-6)
		require.Equal(t, 1, col.Fill)
		require.True(t, col.Align)
		require.Zero(t, col.Enabled())
		require.Zero(t, col.Visible())
		require.Equal(t, 6, col.Spacing)
		require.Equal(t, 4, col.Padding)

		def := New(Opt{})
		require.InDelta(t, 1, def.Weight, 1e-6)
		require.Equal(t, -1, def.Spacing)
		require.Equal(t, 0, def.Padding)
		require.False(t, def.Align)

		row := roww.New(roww.Opt{}, a)
		require.Equal(t, "row", row.Type())

		grid := gridw.New(gridw.Opt{Columns: new(3)})
		require.Equal(t, "grid", grid.Type())
		require.Equal(t, 3, grid.Columns)
		require.Equal(t, 2, gridw.New(gridw.Opt{}).Columns)
	})

	t.Run("ZeroValueConfigs", func(t *testing.T) {
		require.Equal(t, 0, New(Opt{Spacing: new(0)}).Spacing)
		require.Equal(t, 0, gridw.New(gridw.Opt{Columns: new(0)}).Columns)

		left, right := label.New("l", label.Opt{}), label.New("r", label.Opt{})
		split.New(left, right, split.Opt{Factor: new(0.0)})
		require.Zero(t, left.Weight)
		require.InDelta(t, 1, right.Weight, 1e-6)

		sep := separator.New(separator.Opt{Factor: new(0.0)})
		require.Zero(t, sep.Factor)
		require.InDelta(t, 0.5, separator.New(separator.Opt{}).Factor, 1e-9)

		sc := scroll.New(nil, scroll.Opt{Rows: new(0.0)})
		require.Equal(t, 0, sc.Rows)
		require.Equal(t, 8, scroll.New(nil, scroll.Opt{}).Rows)
	})
}
