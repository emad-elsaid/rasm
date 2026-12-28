// SPDX-License-Identifier: GPL-3.0-or-later

package app_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestWindow_Bind(t *testing.T) {
	var empty *app.Window

	empty.Bind("x", func() {})()

	a := app.New()
	defer a.Close()

	w := a.NewWindow("shortcuts", rasm.Init(&column.Column{}))

	w.Bind("ctrl+k", nil)()

	var (
		calls  []string
		unbind func()
	)

	unbind = w.Bind("ctrl+k", func() {
		calls = append(calls, "first")

		unbind()
	})

	removeNext := w.Bind("ctrl+k", func() { calls = append(calls, "second") })

	require.Equal(t, 1, w.Ctx.Key("", "k", input.Ctrl))
	require.Equal(t, []string{"first"}, calls)
	unbind()
	require.Equal(t, 1, w.Ctx.Key("", "k", input.Ctrl))
	require.Equal(t, []string{"first", "second"}, calls)
	removeNext()
	require.Zero(t, w.Ctx.Key("", "k", input.Ctrl))
}

func TestWindow_RenderRaster(t *testing.T) {
	a := app.New()
	defer a.Close()

	w := a.NewWindow("headless", &column.Column{})

	var frame *gpu.Raster

	w.Ctx.A11y.Publisher = func([]a11y.Node, a11y.ID) {
		frame = w.Raster
		w.Close()
	}

	got := w.RenderRaster(100, 80, true)
	require.Nil(t, w.Ctx)
	require.Nil(t, w.Raster)
	require.NotNil(t, frame)
	require.Same(t, frame, got)
}

func TestWindow_App(t *testing.T) {
	var empty *app.Window

	require.Nil(t, empty.App())

	type widgetCache int

	a := app.New()
	defer a.Close()

	first := a.NewWindow("first", rasm.Init(&column.Column{}))
	second := a.NewWindow("second", rasm.Init(&column.Column{}))
	require.Same(t, a, first.App())

	child := rasm.NewContext(nil)
	child.RD.TextResources()

	defer child.Free()

	child.InheritResources(first.Ctx)

	shared := rasm.Cache[widgetCache](first.Ctx)
	*shared++

	for _, ctx := range []*rasm.Context{child, second.Ctx} {
		require.Same(t, shared, rasm.Cache[widgetCache](ctx))
		require.Same(t, first.Ctx.ImageCache(), ctx.ImageCache())
		require.Same(t, first.Ctx.RD.TextResources(), ctx.RD.TextResources())
	}

	other := app.New()
	defer other.Close()

	require.Zero(t, *rasm.Cache[widgetCache](other.NewWindow("other", rasm.Init(&column.Column{})).Ctx))

	override := rasm.NewImageCache()
	first.Ctx.SetImageCache(override)
	require.NotSame(t, override, second.Ctx.ImageCache())
	first.Ctx.SetImageCache(nil)
	require.Same(t, first.Ctx.ImageCache(), second.Ctx.ImageCache())
	require.Same(t, first.Ctx.GPU(), child.GPU())
	require.Same(t, first.Ctx.GPU(), second.Ctx.GPU())

	first.Close()
	require.Equal(t, 1, int(*rasm.Cache[widgetCache](second.Ctx)))
	require.NotNil(t, second.Ctx)
	a.Close()
	require.Nil(t, second.Ctx)
	require.Nil(t, a.NewWindow("late", rasm.Init(&column.Column{})))
}
