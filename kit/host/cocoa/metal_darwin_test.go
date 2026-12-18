//go:build integration && metaltest && !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestWindow_DetachMetal(t *testing.T) {
	t.Setenv(selection.RendererEnv, selection.Metal)
	var err, reason error
	var recovered bool
	mainThread(func() {
		ctx := kit.NewContext(column.New(column.Opt{}))
		defer ctx.Free()
		var w *Window
		w, err = NewWindow("Metal recovery", ctx, 180, 120)
		if err != nil {
			return
		}
		defer w.Free()
		w.Show()
		w.RunFor(150 * time.Millisecond)
		if w.backend == nil || w.Frames() == 0 {
			return
		}
		count := w.Frames()
		w.backend.Close()
		w.RenderNow()
		w.RunFor(100 * time.Millisecond)
		reason = w.GPUErr()
		recovered = w.RendererName() == selection.Software && !w.raster.SinkAttached() && w.metalLayer == 0 &&
			w.Frames() > count && send(w.layer, "contents") != 0
	})
	require.NoError(t, err)
	require.ErrorContains(t, reason, "closed")
	require.True(t, recovered, "software redraw after loss of Metal backend")
}
