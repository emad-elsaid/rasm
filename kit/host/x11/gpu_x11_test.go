//go:build linux

// GL presenter wiring: the opt-in switch, the software fallback and one live
// EGL-on-X11 presentation check.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/gl"
	"github.com/emad-elsaid/bui-go/gpu/backends/vulkan"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/progress"
	roww "github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/stretchr/testify/require"
)

func TestRendererCandidates(t *testing.T) {
	t.Setenv("DISPLAY", "")
	cands := RendererCandidates()
	require.Len(t, cands, 3)

	require.Equal(t, selection.Vulkan, cands[0].Name)
	require.False(t, cands[0].Available)
	require.Equal(t, selection.GL, cands[1].Name)
	require.False(t, cands[1].Available)
	require.Equal(t, selection.Software, cands[2].Name)
	require.True(t, cands[2].Available)
	require.Contains(t, cands[0].Detail, "DISPLAY")
}

func TestWindow_GpuSetup(t *testing.T) {
	t.Run("GPUSkipsTransparentWindows", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		t.Setenv(gpuEnv, "")
		r := gpu.NewRaster(8, 8)
		auto := &Window{xid: 1, depth: 32, w: 8, h: 8, raster: r, gpuWanted: true}
		require.NoError(t, auto.gpuSetup(), "auto keeps transparent windows on software")
		require.False(t, r.SinkAttached())

		t.Setenv(gpuEnv, "gl")
		explicit := &Window{xid: 1, depth: 32, w: 8, h: 8, raster: r, gpuWanted: true}
		require.ErrorIs(t, explicit.gpuSetup(), ErrNoGLPresenter)
		require.False(t, r.SinkAttached())
	})

	t.Run("VulkanUnavailableFallsBackToSoftware", func(t *testing.T) {
		t.Setenv("DISPLAY", "")
		t.Setenv(gpuEnv, "vulkan")
		r := gpu.NewRaster(16, 16)
		w := &Window{xid: 1, depth: 24, w: 16, h: 16, raster: r, gpuWanted: true}
		require.ErrorIs(t, w.gpuSetup(), selection.ErrRendererUnavailable)
		require.Nil(t, w.vkBack)
		require.False(t, r.SinkAttached())
	})
}

// liveScene is a mostly flat kit scene: one panel header and three meters.
func liveScene() *kit.Base {
	root := column.New(column.Opt{}).BaseWidget()
	panel := panel.New("", panel.Opt{})
	panel.Text = "GL live"
	body := panel.Body

	for range 3 {
		row := roww.New(roww.Opt{}).BaseWidget()
		m := progress.New(0, progress.Opt{})
		m.Factor = 0.7
		m.Text = "70%"
		m.Weight = 0
		row.Add(m)
		body.Add(row)
	}
	root.Add(panel)

	return root
}

// compareNonEdge returns the non-edge pixel count and the worst channel diff,
// the same rule the H1 parity test uses.
func compareNonEdge(got, want []uint32, w int) (count, worst int) {
	h := min(len(got), len(want)) / w

	for y := range h {
		for x := range w {
			if edgePixel(got, x, y, w, h) || edgePixel(want, x, y, w, h) {
				continue
			}
			i := y*w + x
			count++

			for s := 0; s < 24; s += 8 {
				if d := channel(got[i], s) - channel(want[i], s); d > worst || -d > worst {
					if d < 0 {
						d = -d
					}
					worst = d
				}
			}
		}
	}

	return count, worst
}

// frameDiff returns the mean RGB difference and the count of pixels whose
// worst channel differs by more than 24.
func frameDiff(got, want []uint32) (mean float64, bad int) {
	n := min(len(got), len(want))
	if n == 0 {
		return 0, 0
	}
	var sum int64

	for i := range n {
		worst := 0

		for s := 0; s < 24; s += 8 {
			d := channel(got[i], s) - channel(want[i], s)
			if d < 0 {
				d = -d
			}
			sum += int64(d)
			worst = max(worst, d)
		}
		if worst > 24 {
			bad++
		}
	}

	return float64(sum) / float64(n*3), bad
}

// distinctColors counts the distinct RGB values in a frame.
func distinctColors(px []uint32) int {
	seen := make(map[uint32]struct{}, 16)
	for _, v := range px {
		seen[v&0x00FFFFFF] = struct{}{}
	}

	return len(seen)
}

func channel(v uint32, shift int) int {
	return int(v >> shift & 0xFF)
}

func edgePixel(px []uint32, x, y, w, h int) bool {
	i := y*w + x
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w || ny >= h {
			continue
		}

		j := ny*w + nx
		for s := 0; s < 24; s += 8 {
			if channel(px[i], s)-channel(px[j], s) > 8 ||
				channel(px[j], s)-channel(px[i], s) > 8 {
				return true
			}
		}
	}

	return false
}

func compareGL(t *testing.T, win *Window, back *gl.Backend, what string) {
	t.Helper()
	ww, hh := win.GetSize()
	ref := gpu.NewRaster(ww, hh)
	kit.NewContext(liveScene()).Render(ref, ww, hh, true)

	// the surface follows the resize asynchronously: poll briefly
	var got []uint32
	var count, worst int
	deadline := time.Now().Add(2 * time.Second)

	for {
		got = make([]uint32, ww*hh)
		require.NoError(t, back.ReadSurfacePixels(got))
		fw, fh := back.FrameSize()
		require.Equal(t, ww, fw, "%s frame width", what)
		require.Equal(t, hh, fh, "%s frame height", what)
		count, worst = compareNonEdge(got, ref.Pixels(), ww)
		if count > ww*hh*6/10 || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Logf("%s window %dx%d: edge-free pixels=%d worst channel diff=%d",
		what, ww, hh, count, worst)
	require.Greater(t, count, ww*hh*6/10, "%s: too few edge-free pixels", what)
	require.LessOrEqual(t, worst, 4, "%s: edge-free pixels must match", what)

	mean, bad := frameDiff(got, ref.Pixels())
	t.Logf("%s mean channel diff %.4f, %d/%d pixels over tolerance",
		what, mean, bad, ww*hh)
	require.Less(t, mean, 2.2, "%s: mean RGB difference", what)
	require.Less(t, float64(bad)/float64(ww*hh), 0.08, "%s: over-tolerance share", what)
	require.Greater(t, distinctColors(got), 8, "%s: the window drew a real frame", what)
}

func compareVK(t *testing.T, win *Window, back *vulkan.Backend, what string) {
	t.Helper()
	ww, hh := win.GetSize()
	fw, fh := back.FrameSize()
	require.Equal(t, ww, fw, "%s frame width", what)
	require.Equal(t, hh, fh, "%s frame height", what)

	ref := gpu.NewRaster(ww, hh)
	kit.NewContext(liveScene()).Render(ref, ww, hh, true)
	want := ref.Pixels()

	// the WSI copy reaches the window asynchronously: poll briefly.
	var got []uint32
	var mean float64
	deadline := time.Now().Add(2 * time.Second)

	for {
		got = captureWindow(t, win, ww, hh)
		mean, _ = frameDiff(got, want)
		if mean < 2.2 || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	count, worst := compareNonEdge(got, want, ww)
	t.Logf("%s window %dx%d: edge-free pixels=%d worst channel diff=%d",
		what, ww, hh, count, worst)
	require.Greater(t, count, ww*hh*6/10, "%s: too few edge-free pixels", what)
	require.LessOrEqual(t, worst, 4, "%s: edge-free pixels must match", what)

	mean, bad := frameDiff(got, want)
	t.Logf("%s mean channel diff %.4f, %d/%d pixels over tolerance",
		what, mean, bad, ww*hh)
	require.Less(t, mean, 2.2, "%s: mean RGB difference", what)
	require.Less(t, float64(bad)/float64(ww*hh), 0.08, "%s: over-tolerance share", what)
	require.Greater(t, distinctColors(got), 8, "%s: the window drew a real frame", what)

	// the offscreen readback stays the reference and uses the target's
	// byte order (BGRA on X11), so it must match the same raster too.
	frame := make([]uint32, ww*hh)
	require.NoError(t, back.ReadFrame(frame))
	fmean, fbad := frameDiff(frame, want)
	t.Logf("%s offscreen frame mean channel diff %.4f, %d/%d pixels over tolerance",
		what, fmean, fbad, ww*hh)
	require.Less(t, fmean, 2.2, "%s: offscreen mean RGB difference", what)
	require.Less(t, float64(fbad)/float64(ww*hh), 0.08, "%s: offscreen over-tolerance share", what)
}
