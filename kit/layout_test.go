// Tests for the layout passes and the first classes.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/theme"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func TestDamageMovedTracksShown(t *testing.T) {
	r := gpu.NewRaster(400, 300)
	root := newTestStack()
	ctx := NewContext(root)
	testFrame(r)
	testRD.ClipReset(400, 300)
	root.X, root.Y, root.W, root.H = 0, 0, 400, 300
	reach := ctx.damageMoved(&root.Base, true, false)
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
	reset := func(env string) {
		t.Setenv("BUI_THEME", env)
		themeMarked.Store(false)
		setActiveTheme(theme.DarkTheme)
		setThemeName("dark")
		themeLight.Store(false)
		activeDef = nil
		ctx := NewContext(newTestStack())
		t.Cleanup(ctx.Free)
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
	ctx := NewContext(newTestStack())
	t.Cleanup(ctx.Free)
	require.False(t, ThemeIsLight())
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
