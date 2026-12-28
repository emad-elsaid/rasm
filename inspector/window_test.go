// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type testWindow struct {
	rasm.HostWindow
	raster  *gpu.Raster
	cb      rasm.WindowCallbacks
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

func (w *testWindow) SetCallbacks(cb rasm.WindowCallbacks) {
	w.cb = cb
}

func (w *testWindow) Request() {}

func (w *testWindow) RendererName() string {
	return "software"
}

func (w *testWindow) CanSchedule() bool {
	return true
}

func (w *testWindow) After(_ time.Duration, f func()) rasm.Timer {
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
	b := rasm.Init(&button.Button{Caption: text.Text{Text: "Inspect"}})
	root := rasm.Init(&column.Column{Content: []rasm.Widget{b}})
	ctx := coretest.Bind(root)

	defer ctx.Free()

	tools := New(ctx)
	require.ErrorIs(t, tools.Show(), rasm.ErrNoHost)

	parent := &testWindow{open: true, raster: gpu.NewRaster(300, 180)}
	ctx.SetHost(parent)

	_, drawErr := ctx.Render(parent.raster, 300, 180, true)
	require.NoError(t, drawErr)

	t.Run("failed open releases trace and panel", func(t *testing.T) {
		var panel *rasm.Context

		ctx.NewWindow = func(_ string, c *rasm.Context, _, _ int) (rasm.HostWindow, error) {
			panel = c

			return nil, rasm.ErrNoHost
		}

		require.ErrorIs(t, tools.Show(), rasm.ErrNoHost)
		require.Nil(t, ctx.Trace)
		require.Nil(t, panel.Root)
	})

	t.Run("child shortcuts dispatch", func(t *testing.T) {
		ctx.NewWindow = func(_ string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) { return &testWindow{}, nil }

		require.NoError(t, tools.Show())

		defer tools.Close()

		p := tools.panel
		_, drawErr := p.Render(gpu.NewRaster(1040, 720), 1040, 720, true)
		require.NoError(t, drawErr)

		tree := tools.view.tree
		p.Motion(tree.X+50, tree.RowY(0)+5, 0)
		p.Key("", "c", input.Ctrl|input.Shift)
		require.NotNil(t, ctx.Trace.Pick)
		p.Key("", "Escape", 0)
		require.Nil(t, ctx.Trace.Pick)

		p.Key("", "f", input.Ctrl)
		require.Same(t, &tools.view.search.Base, p.Focus)
	})
	t.Run("failed timer releases trace", func(t *testing.T) {
		child := &testWindow{noTimer: true}

		ctx.NewWindow = func(_ string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) { return child, nil }

		defer tools.Close()

		require.ErrorIs(t, tools.Show(), rasm.ErrNoHost)
		require.False(t, child.open)
		require.Nil(t, ctx.Trace)
	})
	t.Run("close during independent child dispatch", func(t *testing.T) {
		ctx.NewWindow = func(_ string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) {
			return &pollingWindow{&testWindow{}, tools.Close}, nil
		}

		require.NoError(t, tools.Show())
		require.NotPanics(t, parent.next)
		require.Nil(t, ctx.Trace)
		require.Nil(t, parent.next)
	})

	t.Run("hotkey observes live changes and reopens after close", func(t *testing.T) {
		var child *testWindow

		ctx.NewWindow = func(_ string, c *rasm.Context, w, h int) (rasm.HostWindow, error) {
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

		_, drawErr := tools.panel.Render(child.raster, 1040, 720, true)
		require.NoError(t, drawErr)

		f := tools.view.picker
		tools.panel.Press(f.X+5, f.Y+5, 0)
		tools.panel.Release(f.X+5, f.Y+5, 0)
		root.Add(rasm.Init(&button.Button{Caption: text.Text{Text: "Added"}}))
		ctx.Motion(b.X+5, b.Y+5, 0)
		ctx.Press(b.X+5, b.Y+5, 0)
		ctx.Release(b.X+5, b.Y+5, 0)

		_, drawErr = ctx.Render(parent.raster, 300, 180, false)
		require.NoError(t, drawErr)

		child.next()
		require.Len(t, tools.view.nodes, 5)
		require.Same(t, b.ChildBase(0), tools.view.Selected)
		require.Same(t, &b.Base, tools.view.Selected.Parent())
		require.Positive(t, tools.view.Last.Draws)

		regions, renderErr := tools.panel.Render(child.raster, 1040, 720, false)
		require.NoError(t, renderErr)
		require.Positive(t, regions)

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
		require.ErrorIs(t, tools.Show(), rasm.ErrNoHost)
	})
}
