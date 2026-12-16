// Tests for the image node widget.
// SPDX-License-Identifier: GPL-3.0-or-later
package media

import (
	"bytes"
	stdimage "image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/imbuf"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

// drawRig points the shared test renderer at a fresh raster.
func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)
	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func writeCachePNG(t *testing.T, w, h int) string {
	t.Helper()
	img := stdimage.NewNRGBA(stdimage.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(16 * x), G: uint8(16 * y), B: 64, A: 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	path := filepath.Join(t.TempDir(), "cache.png")
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o644))
	return path
}

func TestImageMeasure(t *testing.T) {
	n := NewImage().BaseWidget()
	kit.SetNodeImBuf(n, imbuf.FromRGBA(make([]byte, 4*3*4), 4, 3, 0))
	w, h := n.Widget.(kit.Measurer).Measure(testRD)
	require.Equal(t, 4, w)
	require.Equal(t, 3, h)
}

func TestImageNodeDrawsSource(t *testing.T) {
	kit.ImageExit()
	defer kit.ImageExit()
	kit.SetImageBudget(1 << 20)
	path := writeCachePNG(t, 2, 2)
	n := NewImage().BaseWidget()
	require.NotNil(t, n)
	kit.SetNodeImageSource(n, path, kit.FitFill)
	n.X, n.Y, n.W, n.H = 0, 0, 2, 2
	r := drawRig(2, 2)
	n.Widget.(kit.Drawer).Draw(testRD)
	// the synchronous fallback decoded during the draw
	px := pixel(r, 0, 0)
	require.Equal(t, uint32(0xFF000040), px&0x00FFFFFF|0xFF000000)
	require.Equal(t, 1, kit.ImageStats().Decoded)
}
