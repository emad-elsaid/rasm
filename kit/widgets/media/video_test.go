// Tests for the video node widget and its transport controls.
// SPDX-License-Identifier: GPL-3.0-or-later
package media

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func mustMeasureW(t *testing.T, n *kit.Node) int {
	t.Helper()
	w, _ := n.Widget.(kit.Measurer).Measure(testRD)
	return w
}

func TestVideoNode(t *testing.T) {
	n := NewVideo().BaseWidget()
	require.NotNil(t, n)
	require.Equal(t, kit.RoleVideo, n.Meta.A11yRole)

	v := kit.NewVideo("movie.mp4")
	kit.SetNodeVideo(n, v, kit.FitContain)
	require.Equal(t, kit.FitContain, n.ImageFit)
	require.Same(t, v, kit.NodeVideo(n))
	_, _, ok := kit.NodeImageSize(n)
	require.False(t, ok, "no frame or poster pixels exist")

	require.Equal(t, kit.IRound(300*testRD.Px()), mustMeasureW(t, n))
	kit.SetNodeVideo(n, nil, 0)
	require.Nil(t, n.Image)
}

func TestVideoNodeControls(t *testing.T) {
	r := drawRig(220, 120)
	n := NewVideo().BaseWidget()
	n.X, n.Y, n.W, n.H = 0, 0, 220, 120
	v := kit.NewVideo("movie.mp4")
	kit.VideoSetControls(v, true)
	kit.SetNodeVideo(n, v, kit.FitContain)
	n.Widget.(kit.Drawer).Draw(testRD)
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
	n := NewVideo().BaseWidget()
	kit.SetNodeVideo(n, v, kit.FitFill)

	w, h, ok := kit.NodeImageSize(n)
	require.True(t, ok, "the poster is a still: the size comes from it")
	require.Equal(t, 8, w)
	require.Equal(t, 6, h)

	r := drawRig(20, 16)
	n.X, n.Y, n.W, n.H = 0, 0, 20, 16
	n.Widget.(kit.Drawer).Draw(testRD)
	require.NotZero(t, pixel(r, 10, 8)&0x00FFFFFF, "the poster draws where the frame would")
}
