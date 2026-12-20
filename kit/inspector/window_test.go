// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

type testWindow struct {
	kit.HostWindow
	raster  *gpu.Raster
	cb      kit.WindowCallbacks
	next    func()
	open    bool
	noTimer bool
}

func (w *testWindow) Show() {
	w.open = true
}

func (w *testWindow) IsOpen() bool {
	return w.open
}

func (w *testWindow) Free() {
	w.open = false
}

func (w *testWindow) Raster() *gpu.Raster {
	return w.raster
}

func (w *testWindow) SetCallbacks(cb kit.WindowCallbacks) {
	w.cb = cb
}

func (w *testWindow) Request() {}

func (w *testWindow) RendererName() string {
	return "software"
}

func (w *testWindow) CanSchedule() bool {
	return true
}

func (w *testWindow) After(_ time.Duration, f func()) kit.Timer {
	if w.noTimer {
		return nil
	}
	w.next = f

	return w
}

func (w *testWindow) Stop() {
	w.next = nil
}

type pollingWindow struct {
	*testWindow
	poll func()
}

func (w *pollingWindow) PollPending() {
	w.poll()
}

func TestWindow_Show(t *testing.T) {
	b := button.New("Inspect", button.Opt{})
	root := column.New(column.Opt{}, b)
	ctx := coretest.Bind(root)
	defer ctx.Free()
	tools := New(ctx)
	require.ErrorIs(t, tools.Show(), kit.ErrNoHost)
	parent := &testWindow{open: true, raster: gpu.NewRaster(300, 180)}
	ctx.SetHost(parent)
	ctx.Render(parent.raster, 300, 180, true)

	t.Run("failed open releases trace and panel", func(t *testing.T) {
		var panel *kit.Context
		ctx.NewWindow = func(_ string, c *kit.Context, _, _ int) (kit.HostWindow, error) {
			panel = c

			return nil, kit.ErrNoHost
		}
		require.ErrorIs(t, tools.Show(), kit.ErrNoHost)
		require.Nil(t, ctx.Trace)
		require.Nil(t, panel.Root)
	})

	t.Run("child shortcuts dispatch", func(t *testing.T) {
		ctx.NewWindow = func(_ string, _ *kit.Context, _, _ int) (kit.HostWindow, error) { return &testWindow{}, nil }
		require.NoError(t, tools.Show())
		defer tools.Close()
		p := tools.panel
		p.Render(gpu.NewRaster(1040, 720), 1040, 720, true)
		tree := tools.view.tree
		p.Motion(tree.X+50, tree.RowY(0)+5, 0)
		p.Key("", "c", kit.Ctrl|kit.Shift)
		require.NotNil(t, ctx.Trace.Pick)
		p.Key("", "Escape", 0)
		require.Nil(t, ctx.Trace.Pick)
		p.Key("", "f", kit.Ctrl)
		require.Same(t, &tools.view.search.Base, p.Focus)
	})
	t.Run("failed timer releases trace", func(t *testing.T) {
		child := &testWindow{noTimer: true}
		ctx.NewWindow = func(_ string, _ *kit.Context, _, _ int) (kit.HostWindow, error) { return child, nil }
		defer tools.Close()
		require.ErrorIs(t, tools.Show(), kit.ErrNoHost)
		require.False(t, child.open)
		require.Nil(t, ctx.Trace)
	})
	t.Run("close during independent child dispatch", func(t *testing.T) {
		ctx.NewWindow = func(_ string, _ *kit.Context, _, _ int) (kit.HostWindow, error) {
			return &pollingWindow{&testWindow{}, tools.Close}, nil
		}
		require.NoError(t, tools.Show())
		require.NotPanics(t, parent.next)
		require.Nil(t, ctx.Trace)
		require.Nil(t, parent.next)
	})

	t.Run("hotkey observes live changes and reopens after close", func(t *testing.T) {
		var child *testWindow
		ctx.NewWindow = func(_ string, c *kit.Context, w, h int) (kit.HostWindow, error) {
			child = &testWindow{raster: gpu.NewRaster(w, h)}
			c.SetHost(child)

			return child, nil
		}
		ctx.Bind("f12", func() { require.NoError(t, tools.Show()) })
		ctx.Key("", "F12", 0)
		ctx.KeyRelease("F12", 0)
		require.NotNil(t, child)
		first := child
		require.NoError(t, tools.Show())
		require.Same(t, first, child)
		require.True(t, child.open)
		require.NotSame(t, ctx.Root, tools.panel.Root)
		tools.panel.Render(child.raster, 1040, 720, true)
		f := tools.view.picker
		tools.panel.Press(f.X+5, f.Y+5, 0)
		tools.panel.Release(f.X+5, f.Y+5, 0)
		root.Add(button.New("Added", button.Opt{}))
		ctx.Motion(b.X+5, b.Y+5, 0)
		ctx.Press(b.X+5, b.Y+5, 0)
		ctx.Release(b.X+5, b.Y+5, 0)
		ctx.Render(parent.raster, 300, 180, false)
		child.next()
		require.Len(t, tools.view.nodes, 3)
		require.Same(t, &b.Base, tools.view.Selected)
		require.Positive(t, tools.view.Last.Draws)
		require.Positive(t, tools.panel.Render(child.raster, 1040, 720, false))

		child.cb.OnClose(nil, child)
		child.next()
		require.False(t, first.open)
		require.Nil(t, first.next)
		require.Nil(t, ctx.Trace)
		require.True(t, parent.open)
		require.NoError(t, tools.Show())
		require.NotSame(t, first, child)
		old := child
		parent.open = false
		ctx.SetHost(&testWindow{open: true, raster: parent.raster})
		require.NoError(t, tools.Show())
		require.False(t, old.open)
		require.True(t, child.open)
		ctx.Free()
		require.False(t, child.open)
		require.ErrorIs(t, tools.Show(), kit.ErrNoHost)
	})
}
