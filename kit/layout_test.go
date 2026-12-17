// Tests for the layout passes and the first classes.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"github.com/emad-elsaid/bui-go/kit/theme"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func labelNode(text string) *Node {
	n := NewLabel().BaseWidget()
	n.Text = text
	return n
}

func TestIsHorizontalStack(t *testing.T) {
	cases := []struct {
		name string
		mk   func() *Node
		want bool
	}{
		{"row", func() *Node { return NewRow().BaseWidget() }, true},
		{"split", func() *Node { return NewSplit().BaseWidget() }, true},
		{"column", func() *Node { return NewColumn().BaseWidget() }, false},
		{"grid", func() *Node { return NewGrid().BaseWidget() }, false},
		{"frame", func() *Node { return NewFrame().BaseWidget() }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, IsHorizontalStack(tc.mk()))
		})
	}
	require.False(t, IsHorizontalStack(nil))
}

func TestColumnLayout(t *testing.T) {
	col := NewColumn().BaseWidget()
	a, b := labelNode("AAAA"), labelNode("BB")
	col.Add(a)
	col.Add(b)

	w, h := Natural(col, testRD)
	// the widest label plus padding, stacked with the button space
	wa, ha := Natural(a, testRD)
	_, hb := Natural(b, testRD)
	require.GreaterOrEqual(t, w, wa)
	require.GreaterOrEqual(t, h, ha+hb+spaceY())

	// arrangement places children top to bottom at full width
	testFrame(gpu.NewRaster(400, 300))
	col.X, col.Y = 0, 0
	col.W, col.H = 200, h
	testRD.columnArrange(col)
	require.Equal(t, 0, a.X)
	require.Equal(t, b.Y, a.Y+a.H+spaceY())
	require.Equal(t, 200, a.W)
	require.Equal(t, 200, b.W)

	// the aligned stack rounds only the ends
	SetPropNum(col, "align", 1)
	testRD.columnArrange(col)
	require.Equal(t, CnrTL|CnrTR, a.Corners)
	require.Equal(t, CnrBL|CnrBR, b.Corners)
	SetPropNum(col, "align", 0)
}

func TestRowLayoutWeights(t *testing.T) {
	row := NewRow().BaseWidget()
	a, b := labelNode("A"), labelNode("B")
	SetPropNum(a, "weight", 3)
	SetPropNum(b, "weight", 1)
	row.Add(a)
	row.Add(b)
	row.X, row.Y = 0, 0
	row.W, row.H = 400, 20
	testRD.rowArrange(row)
	// 3:1 over the width minus the gap, to integer rounding
	avail := 400 - spaceX()
	require.InDelta(t, avail*3/4, a.W, 1)
	require.InDelta(t, avail/4, b.W, 1)
	require.Equal(t, a.X+a.W+spaceX(), b.X)
}

func TestFillSharesSpareHeight(t *testing.T) {
	col := NewColumn().BaseWidget()
	filler := NewColumn().BaseWidget()
	SetPropNum(filler, "fill", 1)
	plain := labelNode("plain")
	col.Add(filler)
	col.Add(plain)

	_, nh := Natural(plain, testRD)
	_, fh := Natural(filler, testRD) // an empty column is one unit tall
	col.X, col.Y = 0, 0
	col.W, col.H = 100, fh+nh+100 // 100 spare over both naturals
	testRD.columnArrange(col)
	spare := 100 - spaceY()                   // minus the one inter-child gap
	require.InDelta(t, fh+spare, filler.H, 2) // the filler takes the spare
	require.Equal(t, nh, plain.H)
}

func TestGridArrange(t *testing.T) {
	g := NewGrid().BaseWidget() // init sets columns 2
	require.Equal(t, 2, g.Columns)
	a, b, c := labelNode("a"), labelNode("b"), labelNode("c")
	g.Add(a)
	g.Add(b)
	g.Add(c)
	g.X, g.Y = 0, 0
	g.W, g.H = 100, 90
	testRD.gridArrange(g)
	require.Equal(t, 0, a.X)
	require.Equal(t, 52, b.X) // cw 48 + gap 4
	require.Equal(t, 0, c.X)  // second row
	require.Greater(t, c.Y, a.Y)
}

func TestEpochRemeasure(t *testing.T) {
	n := labelNode("short")
	w1, _ := Natural(n, testRD)
	// the setter stales; a raw field write would not, in the C too
	require.True(t, SetPropStr(n, "text", "a much longer label text here"))
	require.Zero(t, n.NatGen)
	w2, _ := Natural(n, testRD)
	require.Greater(t, w2, w1)
}

func TestDamageMovedTracksShown(t *testing.T) {
	r := gpu.NewRaster(400, 300)
	root := NewColumn().BaseWidget()
	ctx := NewContext(root)
	testFrame(r)
	testRD.ClipReset(400, 300)
	root.X, root.Y, root.W, root.H = 0, 0, 400, 300
	reach := ctx.damageMoved(root, true, false)
	require.GreaterOrEqual(t, reach, 0)
	require.Equal(t, R(0, 0, 400, 300), root.Shown)

	// a move damages old and new; a fresh context is full-dirty, so the
	// frame loop clears that flag first (as drawing does)
	ctx.FullDirty = false
	ctx.Dirty = nil
	ctx.damageGrown(root.Shown, 3)
	require.Len(t, ctx.Dirty, 1)
}

func TestThemeSwitch(t *testing.T) {
	require.Equal(t, "dark", ThemeName())
	dark := ActiveTheme().Text
	require.NoError(t, SetTheme("Blender Light"))
	require.Equal(t, "light", ThemeName())
	require.NotEqual(t, dark, ActiveTheme().Text)
	require.True(t, ThemeIsLight())
	require.ErrorIs(t, SetTheme("no-such-theme"), ErrUnknownTheme)
	require.Equal(t, "light", ThemeName()) // stays
	// and back
	require.NoError(t, SetTheme("dark"))
}

func TestThemeEnvInit(t *testing.T) {
	oldTheme, oldName, oldLight := ActiveTheme(), ThemeName(), ThemeIsLight()
	oldMarked, oldDef := themeMarked.Load(), activeDef
	defer func() {
		setActiveTheme(*oldTheme)
		setThemeName(oldName)
		themeLight.Store(oldLight)
		themeMarked.Store(oldMarked)
		activeDef = oldDef
	}()
	reset := func(env string) *Context {
		t.Setenv("BUI_THEME", env)
		themeMarked.Store(false)
		setActiveTheme(theme.DarkTheme)
		setThemeName("dark")
		themeLight.Store(false)
		activeDef = nil
		ctx := NewContext(NewColumn())
		t.Cleanup(ctx.Free)
		return ctx
	}

	reset("light")
	require.True(t, ThemeIsLight())
	require.Equal(t, "light", ThemeName())

	reset("dark")
	require.False(t, ThemeIsLight())

	// Blender's preset names resolve too
	reset("Blender Light")
	require.True(t, ThemeIsLight())

	// unknown names keep the default and the env is not consulted again
	reset("no-such-theme")
	require.False(t, ThemeIsLight())
	t.Setenv("BUI_THEME", "light")
	require.False(t, ThemeIsLight())

	// an explicit SetTheme wins over the environment
	t.Setenv("BUI_THEME", "light")
	themeMarked.Store(false)
	setActiveTheme(theme.DarkTheme)
	setThemeName("dark")
	themeLight.Store(false)
	activeDef = nil
	require.NoError(t, SetTheme("dark"))
	ctx := NewContext(NewColumn())
	t.Cleanup(ctx.Free)
	require.False(t, ThemeIsLight())
}

func TestKitRenderSmoke(t *testing.T) {
	// a tree laid out and drawn through the kit into the raster
	r := gpu.NewRaster(300, 200)
	testFrame(r)
	testRD.ClipReset(300, 200)

	root := NewColumn().BaseWidget()
	SetPropNum(root, "padding", 8)
	t1 := labelNode("Hello kit")
	t2 := labelNode("from pure Go")
	root.Add(t1)
	root.Add(t2)

	w, h := Natural(root, testRD)
	Arrange(root, 0, 0, w, h, testRD)
	root.Shown = R(0, 0, w, h)
	DrawTree(root, testRD)

	lit := 0

	for _, p := range r.Pixels() {
		if p != 0 {
			lit++
		}
	}
	require.Greater(t, lit, 30)
}

func TestBoxDraws(t *testing.T) {
	r := gpu.NewRaster(100, 60)
	testFrame(r)
	testRD.ClipReset(100, 60)
	box := NewBox().BaseWidget()
	box.X, box.Y, box.W, box.H = 5, 5, 80, 40
	DrawTree(box, testRD)
	lit := 0

	for _, p := range r.Pixels() {
		if p != 0 {
			lit++
		}
	}
	require.Greater(t, lit, 100) // the box's inner fill
}

func TestTextInEllipsizes(t *testing.T) {
	r := gpu.NewRaster(200, 24)
	testFrame(r)
	testRD.ClipReset(200, 24)
	// wide text in a narrow rect: drawn, and narrower than the full text
	full := "the quick brown fox jumps over the lazy dog"
	rect := R(0, 0, 80, 24)
	drawn := testRD.TextIn(rect, full, ActiveTheme().Text, AlignLeft, false)
	require.Less(t, drawn, testRD.TextWidth(full, false))
	require.Greater(t, drawn, float32(10))
}

func TestMetricsFormulas(t *testing.T) {
	// scale 1: dpi 72, px 1, unit 20, pad 8, font 11, line height 16
	require.Equal(t, 20, Unit())
	require.InDelta(t, 1.0, Px(), 0)
	require.Equal(t, 8, Pad())
	require.InDelta(t, 11.0, testRD.FontSize(), 0)
	require.InDelta(t, 16.0, testRD.LineHeight(), 0)

	// scale 0.75: dpi 54, px max(1, 54/64) = 1, unit round(13.5)+2 = 16
	SetScale(0.75)
	require.Equal(t, 16, Unit())
	require.InDelta(t, 1.0, Px(), 0)
	// the clamp floor
	SetScale(0.1)
	require.InDelta(t, 0.5, Scale(), 0)
	SetScale(1)
}

func TestEmptyClipBlocksEverything(t *testing.T) {
	r := gpu.NewRaster(50, 20)
	testFrame(r)
	testRD.ClipReset(50, 20)
	testRD.ClipPush(10, 10, 5, 5) // intersects [10..15]
	testRD.ClipPush(20, 20, 5, 5) // empty: everything is clipped now
	testRD.Fill(0, 0, 50, 20, [4]uint8{255, 255, 255, 255})

	for _, p := range r.Pixels() {
		require.Zero(t, p)
	}
	testRD.ClipPop() // back to [10..15]
	testRD.Fill(0, 0, 50, 20, [4]uint8{255, 255, 255, 255})
	require.NotZero(t, pxAt(r, 12, 12))
	require.Zero(t, pxAt(r, 0, 0))
}

func TestEllipsisAlwaysDraws(t *testing.T) {
	r := gpu.NewRaster(40, 20)
	testFrame(r)
	testRD.ClipReset(40, 20)
	w := testRD.TextIn(R(0, 0, 6, 20), "some long text", ActiveTheme().Text, AlignLeft, false)
	require.Greater(t, w, float32(0)) // at least the ellipsis
}

func TestSeparatorLineFlag(t *testing.T) {
	r := gpu.NewRaster(40, 20)
	testFrame(r)
	testRD.ClipReset(40, 20)
	sep := NewSeparator().BaseWidget()
	sep.X, sep.Y, sep.W, sep.H = 0, 0, 40, 8
	DrawTree(sep, testRD)
	require.Zero(t, pxAt(r, 20, 4)) // no NF_LINE: nothing
	SetPropNum(sep, "line", 1)
	DrawTree(sep, testRD)
	require.NotZero(t, pxAt(r, 20, 4)) // the faint line
}

func TestThemeSwitchArrangesEverything(t *testing.T) {
	r := gpu.NewRaster(200, 100)
	root := NewColumn().BaseWidget()
	SetPropNum(root, "padding", 4)
	lbl := labelNode("hi")
	root.Add(lbl)
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 100
	testFrame(r)
	testRD.ClipReset(200, 100)
	ctx.Layout()
	placed := lbl.X
	require.NoError(t, SetTheme("light"))
	ctx.Layout() // re-arranges at the new epoch even when rects match
	require.Equal(t, placed, lbl.X)
	require.NoError(t, SetTheme("dark"))
}

type layoutRendererProbe struct {
	Base
	measured, arranged *Renderer
}

func newLayoutRendererProbe() *layoutRendererProbe {
	w := &layoutRendererProbe{}
	InitBase(w)
	return w
}

func (*layoutRendererProbe) WidgetInfo() Metadata {
	return Metadata{Name: "layout renderer probe"}
}

func (w *layoutRendererProbe) Measure(rd *Renderer) (int, int) {
	w.measured = rd
	return 20, 10
}

func (w *layoutRendererProbe) Arrange(rd *Renderer) {
	w.arranged = rd
}

func TestLayoutUsesActiveFrameRenderer(t *testing.T) {
	for _, render := range []bool{false, true} {
		t.Run(map[bool]string{false: "standalone", true: "render"}[render], func(t *testing.T) {
			probe := newLayoutRendererProbe()
			ctx := NewContext(probe)
			t.Cleanup(ctx.Free)
			ctx.WinW, ctx.WinH = 100, 50

			if render {
				r := gpu.NewRaster(100, 50)
				ctx.Render(r, 100, 50, true)
				require.NotSame(t, ctx.RD, probe.measured)
				require.Same(t, probe.measured, probe.arranged)
			} else {
				ctx.Layout()
				require.Same(t, ctx.RD, probe.measured)
				require.Same(t, probe.measured, probe.arranged)
			}
		})
	}
}

func pxAt(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}
