// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestContext_Scale(t *testing.T) {
	a := rasm.NewContext(column.New(column.Opt{}))
	b := rasm.NewContext(column.New(column.Opt{}))

	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	global := rasm.Scale()

	a.SetScale(2)

	require.Equal(t, float32(2), a.Scale())
	require.Equal(t, global, b.Scale())
	require.Equal(t, global, rasm.Scale())

	b.SetScale(0.1)
	require.Equal(t, float32(0.5), b.Scale())
	require.Equal(t, float32(2), a.Scale())
}

func TestContext_ThemeSnapshot(t *testing.T) {
	a := rasm.NewContext(column.New(column.Opt{}))
	b := rasm.NewContext(column.New(column.Opt{}))

	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	require.True(t, a.SetTheme("light"))
	require.NotSame(t, a.ThemeSnapshot(), b.ThemeSnapshot())
	require.Same(t, a.Theme, a.ThemeSnapshot())
	require.Equal(t, rasm.ActiveTheme(), b.ThemeSnapshot())
}

func TestContext_Render(t *testing.T) {
	t.Run("RetryAfterSubmissionFailure", func(t *testing.T) {
		ctx := rasm.NewContext(nil)
		defer ctx.Free()

		r := gpu.NewRaster(32, 24)
		failure := errors.New("submission failed")

		r.AttachSink(&gpu.FuncSink{EndFrameFunc: func() error { return failure }})

		n, err := ctx.Render(r, 32, 24, true)
		require.ErrorIs(t, err, failure)
		require.Zero(t, n)
		require.True(t, ctx.NeedsRender())

		r.DetachSink()

		n, err = ctx.Render(r, 32, 24, false)
		require.NoError(t, err)
		require.Equal(t, 1, n)
		require.False(t, ctx.NeedsRender())
	})

	t.Run("ExternalPluginWidget", func(t *testing.T) {
		n := newDot()
		require.NotNil(t, n)
		require.Equal(t, "plugin-dot", n.Type())
		require.Same(t, n, n.Widget)
		require.Nil(t, n.Parent)
		require.Equal(t, float32(1), n.Weight)

		root := column.New(column.Opt{})
		require.True(t, root.Add(n))

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		r := gpu.NewRaster(120, 80)
		_, drawErr := ctx.Render(r, 120, 80, true)
		require.NoError(t, drawErr)

		require.Positive(t, n.W)
		require.Positive(t, n.H)

		x, y := n.X+n.W/2, n.Y+n.H/2
		require.Less(t, y*r.Width()+x, len(r.Pixels()))

		pix := r.Pixels()[y*r.Width()+x]
		require.Equal(t, uint32(0x00FF0000), pix, "the plugin's Draw reached the raster")
	})

	t.Run("ContextsRenderWithIndependentStyles", func(t *testing.T) {
		activeTheme, activeScale := rasm.ActiveTheme(), rasm.Scale()
		aLabel, bLabel := label.New("Context style", label.Opt{}), label.New("Context style", label.Opt{})
		a, b := rasm.NewContext(aLabel), rasm.NewContext(bLabel)
		t.Cleanup(a.Free)
		t.Cleanup(b.Free)

		require.True(t, a.SetTheme("light"))
		a.SetScale(2)
		require.True(t, b.SetTheme("dark"))
		b.SetScale(1)

		aRaster, bRaster := gpu.NewRaster(180, 50), gpu.NewRaster(180, 50)
		_, drawErr := a.Render(aRaster, 180, 50, true)
		require.NoError(t, drawErr)

		_, drawErr = b.Render(bRaster, 180, 50, true)
		require.NoError(t, drawErr)

		aWidth, aHeight := rasm.Natural(a.Root, a.RD)
		bWidth, bHeight := rasm.Natural(b.Root, b.RD)
		require.NotEqual(t, [2]int{aWidth, aHeight}, [2]int{bWidth, bHeight})
		require.NotEqual(t, aRaster.Pixels(), bRaster.Pixels())

		b.SetScale(2)

		bRaster = gpu.NewRaster(180, 50)
		_, drawErr = b.Render(bRaster, 180, 50, true)
		require.NoError(t, drawErr)
		require.Equal(t, a.Scale(), b.Scale())
		require.NotEqual(
			t,
			aRaster.Pixels(),
			bRaster.Pixels(),
			"context themes still render independently at equal scale",
		)
		require.Same(t, activeTheme, rasm.ActiveTheme())
		require.Equal(t, activeScale, rasm.Scale())
	})

	t.Run("ConcurrentContexts", func(t *testing.T) {
		const workers = 4

		var wg sync.WaitGroup

		for i := range workers {
			wg.Add(1)

			go func(i int) {
				defer wg.Done()

				root := concurrentTree("context " + string(rune('A'+i)))
				ctx := rasm.NewContext(root)

				r := gpu.NewRaster(320, 200)
				for frame := range 8 {
					_, drawErr := ctx.Render(r, 320, 200, frame == 0)
					require.NoError(t, drawErr)
					assert.Len(t, r.Pixels(), 320*200)
				}
			}(i)
		}

		wg.Wait()
	})

	// Race test: asserts nothing, run with -race.
	t.Run("ConcurrentSettingsChanges", func(t *testing.T) {
		rasm.SetScale(1)
		rasm.SetFont("")
		rasm.SetFontSize(11)
		rasm.SetTextShadow(true)
		rasm.SetTextShadowStyle(1)
		rasm.SetAnimations(true)
		t.Cleanup(func() {
			rasm.SetScale(1)
			rasm.SetFont("")
			rasm.SetFontSize(11)
			rasm.SetTextShadow(true)
			rasm.SetTextShadowStyle(1)
			rasm.SetAnimations(true)
		})

		const workers = 3

		stop := make(chan struct{})

		var wg sync.WaitGroup

		for range workers {
			wg.Go(func() {
				ctx := rasm.NewContext(concurrentTree("Label text"))
				r := gpu.NewRaster(400, 300)

				for {
					select {
					case <-stop:
						return
					default:
						_, drawErr := ctx.Render(r, 400, 300, true)
						require.NoError(t, drawErr)
					}
				}
			})
		}

		for i := range 200 {
			name := []string{"light", "dark"}[i%2]

			_ = rasm.SetTheme(name)

			rasm.SetScale(float32(0.75 + float64(i%4)*0.25))
			rasm.SetFontSize(float32(9 + i%6))
			rasm.SetTextShadow(i%3 != 0)
			rasm.SetTextShadowStyle(i % 3)
			rasm.SetAnimations(i%2 == 0)
		}

		close(stop)
		wg.Wait()
	})

	t.Run("RenderFullAndClean", func(t *testing.T) {
		ctx, r, _ := renderRig(t)
		require.True(t, ctx.NeedsRender() || ctx.LayoutDirty)

		regions, renderErr := ctx.Render(r, 200, 100, true)
		require.NoError(t, renderErr)
		require.Equal(t, 1, regions)
		require.True(t, slices.ContainsFunc(r.Pixels(), func(p uint32) bool { return p != 0 }))
		require.False(t, ctx.NeedsRender())

		regions, renderErr = ctx.Render(r, 200, 100, false)

		require.NoError(t, renderErr)
		require.Equal(t, 0, regions)
	})

	t.Run("RenderCommandsReplayMatchesCPU", func(t *testing.T) {
		const width, height = 160, 64

		directRaster := gpu.NewRaster(width, height)
		recordingRaster := gpu.NewRaster(width, height)
		replayRaster := gpu.NewRaster(width, height)

		directRoot := column.New(column.Opt{}).BaseWidget()
		directRoot.Add(label.New("Command replay", label.Opt{}))

		directContext := rasm.NewContext(directRoot)
		_, drawErr := directContext.Render(directRaster, width, height, true)
		require.NoError(t, drawErr)

		recordingRoot := column.New(column.Opt{}).BaseWidget()
		recordingRoot.Add(label.New("Command replay", label.Opt{}))

		recordingContext := rasm.NewContext(recordingRoot)
		commands := gpu.NewCommandBuffer()
		recordingRaster.AttachSink(commands)

		_, drawErr = recordingContext.Render(recordingRaster, width, height, true)
		require.NoError(t, drawErr)
		recordingRaster.DetachSink()

		backend := gpu.NewSoftwareBackend(replayRaster)
		require.NoError(t, commands.Replay(backend))
		require.Equal(t, directRaster.Pixels(), replayRaster.Pixels())
	})

	t.Run("RenderDamageRegions", func(t *testing.T) {
		ctx, r, root := renderRig(t)
		_, drawErr := ctx.Render(r, 200, 100, true)
		require.NoError(t, drawErr)

		before := append([]uint32(nil), r.Pixels()...)

		rasm.As[*label.Label](root.Child(0)).SetText("changed") // the label property change damages it

		regions, renderErr := ctx.Render(r, 200, 100, false)

		require.NoError(t, renderErr)
		require.Equal(t, 1, regions)
		require.False(t, ctx.NeedsRender())
		require.NotEqual(t, before, r.Pixels(), "the label’s pixels were repainted")
	})
}

func concurrentTree(text string) *rasm.Base {
	root := column.New(column.Opt{}).BaseWidget()
	for range 4 {
		root.Add(label.New(text, label.Opt{}))
	}

	return root
}
