// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/internal/videoclip"
)

func TestVideoPlayback(t *testing.T) {
	v := NewVideoFS(videoclip.Files, "sample.mp4")
	var states []int
	v.SetListener(func(_ *Video, state int, _ any) {
		states = append(states, state)
	}, nil)

	v.Pause()
	require.NoError(t, v.Err())
	require.Equal(t, 4.0, v.Duration())
	w, h, ok := v.Size()
	require.True(t, ok)
	require.Equal(t, [2]int{192, 96}, [2]int{w, h})
	tex := v.Texture(0, 48, 48)
	require.Positive(t, tex)
	defer gpu.TextureFree(tex)

	w, h, rgba, gen, ok := gpu.TextureData(tex)
	require.True(t, ok)
	require.Equal(t, [2]int{48, 24}, [2]int{w, h})
	first := string(rgba)
	require.Equal(t, tex, v.Texture(tex, 48, 48))
	_, _, _, nextGen, _ := gpu.TextureData(tex)
	require.Equal(t, gen, nextGen, "paused frame is not uploaded twice")

	v.Seek(1.52)
	require.NoError(t, v.Err())
	require.InDelta(t, 1.5, v.Time(), 1e-6)
	require.Equal(t, tex, v.Texture(tex, 48, 48))
	_, _, rgba, _, _ = gpu.TextureData(tex)
	require.NotEqual(t, first, string(rgba))

	v.Seek(10)
	require.InDelta(t, 47.0/12, v.Time(), 1e-6)
	v.Play()
	advanceVideoTexture(v, tex)
	require.Equal(t, VideoEnded, v.State())

	v.Play()
	require.Zero(t, v.Time())
	v.SetLoop(true)
	v.Seek(4)
	advanceVideoTexture(v, tex)
	require.Zero(t, v.Time())
	require.Equal(t, []int{VideoPaused, VideoPlaying, VideoEnded, VideoPlaying}, states)
}

func advanceVideoTexture(v *Video, tex int) {
	v.Texture(tex, 48, 48)
	v.due = 1
	v.Texture(tex, 48, 48)
}

func TestVideoFrameTimestamps(t *testing.T) {
	v := NewVideo("../internal/videoclip/sample.mp4")
	v.SetRate(2)

	for i := range 48 {
		require.NotNil(t, v.draw())
		require.NoError(t, v.Err())
		require.InDelta(t, float64(i)/12, v.Time(), 1e-6)
		v.advance(v.deadline())
	}
	require.Equal(t, VideoEnded, v.State())
}

func TestVideoSeekBeforeLoadAndWrap(t *testing.T) {
	v := NewVideo("../internal/videoclip/sample.mp4")
	v.Seek(3.99)
	require.NoError(t, v.Err())
	require.InDelta(t, 47.0/12, v.Time(), 1e-6)
	v.SetLoop(true)
	v.SetRate(2)
	v.draw()
	due := v.due
	v.advance(due - 0.001)
	require.Greater(t, v.Time(), 3.9)
	v.advance(due + 0.01)
	require.Zero(t, v.Time())
	require.InDelta(t, due+1.0/24, v.due, 1e-6)
	v.advance(due + 1)
	require.Zero(t, v.Time(), "wait for the new frame to be drawn")
}

func TestVideoInvalidSource(t *testing.T) {
	files := fstest.MapFS{"corrupt.mp4": {Data: []byte("not a movie")}}
	v := NewVideoFS(files, "corrupt.mp4")
	v.Play()
	require.ErrorIs(t, v.Err(), ErrVideoUnsupported)
	require.Equal(t, VideoError, v.State())
	require.Zero(t, v.Texture(0, 0, 0))
}
