// Tests for the video node widget and its transport controls.
// SPDX-License-Identifier: GPL-3.0-or-later
package video

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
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
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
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

func mustMeasureW(t *testing.T, n *kit.Node) int {
	t.Helper()
	w, _ := n.Class.Measure(testRD, n)
	return w
}

func TestVideoNode(t *testing.T) {
	n := kit.NewNode("video")
	require.NotNil(t, n)
	require.Equal(t, kit.RoleVideo, n.Class.A11yRole)

	v := kit.NewVideo("movie.mp4")
	kit.SetNodeVideo(n, v, kit.FitContain)
	require.Equal(t, kit.FitContain, n.ImageFit)
	require.Same(t, v, kit.NodeVideo(n))
	_, _, ok := kit.NodeImageSize(n)
	require.False(t, ok, "no frame or poster pixels exist")

	require.Equal(t, kit.IRound(300*kit.Px()), mustMeasureW(t, n))
	kit.SetNodeVideo(n, nil, 0)
	require.Nil(t, n.Image)
}

func TestVideoNodeControls(t *testing.T) {
	r := drawRig(220, 120)
	n := kit.NewNode("video")
	n.X, n.Y, n.W, n.H = 0, 0, 220, 120
	v := kit.NewVideo("movie.mp4")
	kit.VideoSetControls(v, true)
	kit.SetNodeVideo(n, v, kit.FitContain)
	n.Class.Draw(testRD, n)
	ink := 0
	for y := 0; y < 120; y++ {
		for x := 0; x < 220; x++ {
			if pixel(r, x, y)&0x00FFFFFF != 0 {
				ink++
			}
		}
	}
	require.Greater(t, ink, 0, "the controls draw over the empty frame")

	rb, _, _, ok := videoControlsRects(n)
	require.True(t, ok)
	require.Equal(t, 1, videoPress(n, &kit.InputEvent{X: rb.Xmin + rb.W()/2, Y: rb.Ymin + rb.H()/2}))
	require.Equal(t, kit.VideoError, kit.VideoState(v))
	require.Equal(t, 1, videoKey(n, &kit.InputEvent{Keysym: "space"}))
	require.Zero(t, videoKey(n, &kit.InputEvent{Keysym: "return"}))
}

func TestVideoPosterFallback(t *testing.T) {
	path := writeCachePNG(t, 8, 6)
	v := kit.NewVideo("movie.mp4")
	kit.VideoSetPoster(v, path)
	n := kit.NewNode("video")
	kit.SetNodeVideo(n, v, kit.FitFill)

	w, h, ok := kit.NodeImageSize(n)
	require.True(t, ok, "the poster is a still: the size comes from it")
	require.Equal(t, 8, w)
	require.Equal(t, 6, h)

	r := drawRig(20, 16)
	n.X, n.Y, n.W, n.H = 0, 0, 20, 16
	n.Class.Draw(testRD, n)
	require.NotZero(t, pixel(r, 10, 8)&0x00FFFFFF, "the poster draws where the frame would")
}
