//go:build integration && metaltest && !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestWindow_DetachMetal(t *testing.T) {
	t.Setenv(selection.RendererEnv, selection.Metal)

	var (
		err, reason error
		reported    []error
		recovered   bool
	)

	mainThread(func() {
		ctx := rasm.NewContext(column.New(column.Opt{}))
		defer ctx.Free()

		ctx.OnRenderError = func(err error) { reported = append(reported, err) }

		var w *Window

		w, err = NewWindow("Metal recovery", ctx, 180, 120)
		if err != nil {
			return
		}
		defer w.Free()

		w.Show()

		if err = w.RunFor(150 * time.Millisecond); err != nil {
			return
		}

		if w.backend == nil || w.Frames() == 0 {
			return
		}

		count := w.Frames()
		w.backend.Close()

		reason = w.RenderNow()
		err = w.RunFor(100 * time.Millisecond)
		recovered = w.RendererName() == selection.Software && !w.raster.SinkAttached() && w.metalLayer == 0 &&
			w.Frames() > count && send(w.layer, "contents") != 0
	})
	require.NoError(t, err)
	require.ErrorContains(t, reason, "closed")
	require.Empty(t, reported)
	require.True(t, recovered, "software redraw after loss of Metal backend")
}
