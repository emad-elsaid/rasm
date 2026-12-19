// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"math"
	"sync"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

type frameProbe struct {
	kit.Base
	frames, draws, frees int
	drawN                [4]int
	onFrame              func()
}

func newFrameProbe() *frameProbe {
	n := &frameProbe{}
	kit.InitBase(n)

	return n
}

func (*frameProbe) Measure(*kit.Renderer) (int, int) {
	return 40, 24
}

func (n *frameProbe) Frame() {
	n.frames++
	if n.onFrame != nil {
		n.onFrame()
	}
}

func (n *frameProbe) Draw(*kit.Renderer) {
	n.draws++
	n.drawN = [4]int{n.X, n.Y, n.W, n.H}
}

func (n *frameProbe) Destroy() {
	n.frees++
}

func frameRig(t *testing.T) (*kit.Context, *frameProbe, *gpu.Raster) {
	t.Helper()
	n := newFrameProbe()
	ctx := kit.NewContext(column.New(column.Opt{}, n))
	t.Cleanup(ctx.Free)
	ctx.Configure(300, 200)

	return ctx, n, gpu.NewRaster(300, 200)
}

func TestContext_UpdateFrames(t *testing.T) {
	ctx, n, r := frameRig(t)
	ctx.Render(r, 300, 200, true)
	require.Equal(t, 1, n.frames, "the first render frames")
	require.GreaterOrEqual(t, n.draws, 1)
	require.Equal(t, [4]int{n.X, n.Y, n.W, n.H}, n.drawN)

	// a second frame with nothing pending: no frame callback
	ctx.Render(r, 300, 200, false)
	require.Equal(t, 1, n.frames)

	n.RequestFrame(0)
	require.True(t, ctx.Animating())
	ctx.Render(r, 300, 200, false)
	require.Equal(t, 2, n.frames)
	require.False(t, ctx.Animating())

	n.Free()
	require.Equal(t, 1, n.frees)
}

func TestBase_RequestFrame(t *testing.T) {
	var fire []func()
	var requested int
	ctx, n, r := frameRig(t)
	ctx.SetHost(kit.HostFuncs{
		RequestFunc:  func() { requested++ },
		CanSchedule_: true,
		AfterFunc: func(delay time.Duration, f func()) kit.Timer {
			fire = append(fire, f)

			return nil
		},
	})

	ctx.Render(r, 300, 200, true) // the first render ran its frame
	before := n.frames
	n.RequestFrame(math.MaxInt64)
	n.RequestFrame(time.Millisecond)
	require.Len(t, fire, 2)

	// A due timer fires before the next frame renders.
	fire[len(fire)-1]()

	require.True(t, ctx.Animating())
	require.Greater(t, requested, 0)
	ctx.Render(r, 300, 200, false)
	require.Equal(t, before+1, n.frames)

	// a demand frame requests the host right away
	requested = 0
	n.RequestFrame(0)
	require.Equal(t, 1, requested)
}

func TestContext_FrameNodes(t *testing.T) {
	t.Run("FreeDuringFrame", func(t *testing.T) {
		ctx, n, r := frameRig(t)
		other := newFrameProbe()
		ctx.Root.Add(other)
		n.onFrame = other.Free
		ctx.Render(r, 300, 200, true)
		require.Zero(t, other.frames)
		require.Equal(t, 1, other.frees)
	})

	t.Run("IndependentContexts", func(t *testing.T) {
		var wg sync.WaitGroup

		frames := make([]int, 2)
		for g := range frames {
			wg.Go(func() {
				r := gpu.NewRaster(120, 80)
				root := column.New(column.Opt{}).BaseWidget()
				ctx := kit.NewContext(root)
				root.X, root.Y, root.W, root.H = 0, 0, 120, 80
				defer ctx.Free()

				for range 40 {
					n := newFrameProbe()
					n.onFrame = func() {
						frames[g]++
					}
					root.Add(n)
					n.X, n.Y, n.W, n.H = 0, 0, 20, 20
					ctx.Configure(120, 80)
					ctx.Render(r, 120, 80, true)
					n.Free()
				}
			})
		}
		wg.Wait()
		require.Positive(t, frames[0])
		require.Positive(t, frames[1])
	})

	t.Run("PopupChildFreeRuns", func(t *testing.T) {
		ctx := kit.NewContext(column.New(column.Opt{}))
		t.Cleanup(ctx.Free)
		pop := column.New(column.Opt{})
		child := newFrameProbe()
		pop.Add(child)
		ctx.OpenPopup(pop, ctx.Root, nil)
		require.Equal(t, 1, ctx.PopupCount())
		ctx.ClosePopups()
		require.Zero(t, ctx.PopupCount())
		require.Equal(t, 1, child.frees, "a popup's children are freed, not detached")
	})
}
