// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestContext_Scale(t *testing.T) {
	a := kit.NewContext(column.New(column.Opt{}))
	b := kit.NewContext(column.New(column.Opt{}))
	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	global := kit.Scale()
	a.SetScale(2)

	require.Equal(t, float32(2), a.Scale())
	require.Equal(t, global, b.Scale())
	require.Equal(t, global, kit.Scale())

	b.SetScale(0.1)
	require.Equal(t, float32(0.5), b.Scale())
	require.Equal(t, float32(2), a.Scale())
}

func TestContext_ThemeSnapshot(t *testing.T) {
	a := kit.NewContext(column.New(column.Opt{}))
	b := kit.NewContext(column.New(column.Opt{}))
	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	require.True(t, a.SetTheme("light"))
	require.NotSame(t, a.ThemeSnapshot(), b.ThemeSnapshot())
	require.Same(t, a.Theme, a.ThemeSnapshot())
	require.Equal(t, kit.ActiveTheme(), b.ThemeSnapshot())
}

func TestContext_Render(t *testing.T) {
	t.Run("ExternalPluginWidget", func(t *testing.T) {
		n := newDot()
		require.NotNil(t, n)
		require.Equal(t, "plugin-dot", n.Type())
		require.Same(t, n, n.Widget)
		require.Nil(t, n.Parent)
		require.Equal(t, float32(1), n.Weight)

		root := column.New(column.Opt{})
		require.True(t, root.Add(n))
		ctx := kit.NewContext(root)
		defer ctx.Free()

		r := gpu.NewRaster(120, 80)
		ctx.Render(r, 120, 80, true)

		require.Positive(t, n.W)
		require.Positive(t, n.H)
		x, y := n.X+n.W/2, n.Y+n.H/2
		require.Less(t, y*r.Width()+x, len(r.Pixels()))
		pix := r.Pixels()[y*r.Width()+x]
		require.Equal(t, uint32(0x00FF0000), pix, "the plugin's Draw reached the raster")
	})

	t.Run("ContextsRenderWithIndependentStyles", func(t *testing.T) {
		activeTheme, activeScale := kit.ActiveTheme(), kit.Scale()
		aLabel, bLabel := label.New("Context style", label.Opt{}), label.New("Context style", label.Opt{})
		a, b := kit.NewContext(aLabel), kit.NewContext(bLabel)
		t.Cleanup(a.Free)
		t.Cleanup(b.Free)

		require.True(t, a.SetTheme("light"))
		a.SetScale(2)
		require.True(t, b.SetTheme("dark"))
		b.SetScale(1)

		aRaster, bRaster := gpu.NewRaster(180, 50), gpu.NewRaster(180, 50)
		a.Render(aRaster, 180, 50, true)
		b.Render(bRaster, 180, 50, true)

		aWidth, aHeight := kit.Natural(a.Root, a.RD)
		bWidth, bHeight := kit.Natural(b.Root, b.RD)
		require.NotEqual(t, [2]int{aWidth, aHeight}, [2]int{bWidth, bHeight})
		require.NotEqual(t, aRaster.Pixels(), bRaster.Pixels())

		b.SetScale(2)
		bRaster = gpu.NewRaster(180, 50)
		b.Render(bRaster, 180, 50, true)
		require.Equal(t, a.Scale(), b.Scale())
		require.NotEqual(
			t,
			aRaster.Pixels(),
			bRaster.Pixels(),
			"context themes still render independently at equal scale",
		)
		require.Same(t, activeTheme, kit.ActiveTheme())
		require.Equal(t, activeScale, kit.Scale())
	})

	t.Run("ConcurrentContexts", func(t *testing.T) {
		const workers = 4
		var wg sync.WaitGroup

		for i := range workers {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				root := concurrentTree("context " + string(rune('A'+i)))
				ctx := kit.NewContext(root)

				r := gpu.NewRaster(320, 200)
				for frame := range 8 {
					ctx.Render(r, 320, 200, frame == 0)
					assert.Len(t, r.Pixels(), 320*200)
				}
			}(i)
		}
		wg.Wait()
	})

	// Race test: asserts nothing, run with -race.
	t.Run("ConcurrentSettingsChanges", func(t *testing.T) {
		kit.SetScale(1)
		kit.SetFont("")
		kit.SetFontSize(11)
		kit.SetTextShadow(true)
		kit.SetTextShadowStyle(1)
		kit.SetAnimations(true)
		t.Cleanup(func() {
			kit.SetScale(1)
			kit.SetFont("")
			kit.SetFontSize(11)
			kit.SetTextShadow(true)
			kit.SetTextShadowStyle(1)
			kit.SetAnimations(true)
		})

		const workers = 3
		stop := make(chan struct{})

		var wg sync.WaitGroup
		for range workers {
			wg.Go(func() {
				ctx := kit.NewContext(concurrentTree("Label text"))
				r := gpu.NewRaster(400, 300)

				for {
					select {
					case <-stop:
						return
					default:
						ctx.Render(r, 400, 300, true)
					}
				}
			})
		}

		for i := range 200 {
			name := []string{"light", "dark"}[i%2]
			_ = kit.SetTheme(name)
			kit.SetScale(float32(0.75 + float64(i%4)*0.25))
			kit.SetFontSize(float32(9 + i%6))
			kit.SetTextShadow(i%3 != 0)
			kit.SetTextShadowStyle(i % 3)
			kit.SetAnimations(i%2 == 0)
		}
		close(stop)
		wg.Wait()
	})

	t.Run("RenderFullAndClean", func(t *testing.T) {
		ctx, r, _ := renderRig(t)
		require.True(t, ctx.NeedsRender() || ctx.LayoutDirty)
		require.Equal(t, 1, ctx.Render(r, 200, 100, true))
		require.True(t, slices.ContainsFunc(r.Pixels(), func(p uint32) bool { return p != 0 }))
		require.False(t, ctx.NeedsRender())
		require.Equal(t, 0, ctx.Render(r, 200, 100, false))
	})

	t.Run("RenderCommandsReplayMatchesCPU", func(t *testing.T) {
		const width, height = 160, 64
		directRaster := gpu.NewRaster(width, height)
		recordingRaster := gpu.NewRaster(width, height)
		replayRaster := gpu.NewRaster(width, height)

		directRoot := column.New(column.Opt{}).BaseWidget()
		directRoot.Add(label.New("Command replay", label.Opt{}))
		directContext := kit.NewContext(directRoot)
		directContext.Render(directRaster, width, height, true)

		recordingRoot := column.New(column.Opt{}).BaseWidget()
		recordingRoot.Add(label.New("Command replay", label.Opt{}))
		recordingContext := kit.NewContext(recordingRoot)
		commands := gpu.NewCommandBuffer()
		recordingRaster.AttachSink(commands)
		recordingContext.Render(recordingRaster, width, height, true)
		recordingRaster.DetachSink()

		backend := gpu.NewSoftwareBackend(replayRaster)
		require.NoError(t, commands.Replay(backend))
		require.Equal(t, directRaster.Pixels(), replayRaster.Pixels())
	})

	t.Run("RenderDamageRegions", func(t *testing.T) {
		ctx, r, root := renderRig(t)
		ctx.Render(r, 200, 100, true)
		before := append([]uint32(nil), r.Pixels()...)
		kit.As[*label.Label](root.Child(0)).SetText("changed") // the label property change damages it
		regions := ctx.Render(r, 200, 100, false)
		require.Equal(t, 1, regions)
		require.False(t, ctx.NeedsRender())
		require.NotEqual(t, before, r.Pixels(), "the label’s pixels were repainted")
	})
}

func concurrentTree(text string) *kit.Base {
	root := column.New(column.Opt{}).BaseWidget()
	for range 4 {
		root.Add(label.New(text, label.Opt{}))
	}

	return root
}
