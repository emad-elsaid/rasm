// SPDX-License-Identifier: GPL-3.0-or-later
package video

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/internal/videoclip"

	"github.com/stretchr/testify/require"
)

func TestOpen(t *testing.T) {
	t.Run("NilVideo", func(t *testing.T) {
		require.Nil(t, Open(""))

		var v *Player

		require.Equal(t, Error, v.State())
		require.Zero(t, v.Time())
		require.Zero(t, v.Duration())

		w, h, ok := v.Size()

		require.False(t, ok)
		require.Zero(t, w)
		require.Zero(t, h)
		require.Zero(t, v.Volume())
		require.False(t, v.Muted())
		require.False(t, v.AudioEffects())
		require.False(t, v.HasAudio())
		require.Zero(t, v.Texture(nil, 10, 10))
	})

	t.Run("ZeroValue", func(t *testing.T) {
		var v Player

		prev := gpu.NewTexture(1, 1, nil, 0)
		require.Same(t, prev, v.Texture(prev, 100, 100))
		require.Equal(t, Error, v.State())
		require.ErrorIs(t, v.Err(), os.ErrNotExist)
	})

	t.Run("VideoMissingFile", func(t *testing.T) {
		require.Contains(t, Backends(), "H.264")
		require.True(t, Supported())

		v := Open("movie.mp4")
		require.NotNil(t, v)
		require.Equal(t, Loading, v.State())
		require.NoError(t, v.Err())

		require.InDelta(t, 1.0, v.Volume(), 0)
		require.False(t, v.Muted())
		require.False(t, v.AudioEffects())
		require.False(t, v.HasAudio())
		require.Zero(t, v.Time())
		require.Zero(t, v.Duration())

		_, _, ok := v.Size()
		require.False(t, ok)

		var (
			states  []int
			gotData any
		)

		v.SetListener(func(_ *Player, state int, data any) {
			states = append(states, state)
			gotData = data
		}, "tag")

		prev := gpu.NewTexture(1, 1, nil, 0)
		require.Same(t, prev, v.Texture(prev, 100, 100))
		require.Equal(t, Error, v.State())
		require.ErrorIs(t, v.Err(), os.ErrNotExist)
		require.Equal(t, []int{Error}, states)
		require.Equal(t, "tag", gotData)

		// The texture passed in comes back unchanged; no first frame is invented.
		require.Same(t, prev, v.Texture(prev, 100, 100))
		require.Len(t, states, 1, "the state does not change twice")

		checkErrorControls(t, v)
	})

	t.Run("VideoPlayback", func(t *testing.T) {
		v := OpenFS(videoclip.Files(), "sample.mp4")

		var states []int

		v.SetListener(func(_ *Player, state int, _ any) {
			states = append(states, state)
		}, nil)

		v.Pause()
		require.NoError(t, v.Err())
		require.Equal(t, 4*time.Second, v.Duration())

		w, h, ok := v.Size()
		require.True(t, ok)
		require.Equal(t, [2]int{192, 96}, [2]int{w, h})

		tex := v.Texture(nil, 48, 48)
		require.NotNil(t, tex)

		defer tex.Free()

		w, h, rgba, gen, ok := tex.Data()
		require.True(t, ok)
		require.Equal(t, [2]int{48, 24}, [2]int{w, h})

		first := string(rgba)

		require.Same(t, tex, v.Texture(tex, 48, 48))

		_, _, _, nextGen, _ := tex.Data()
		require.Equal(t, gen, nextGen, "paused frame is not uploaded twice")

		require.True(t, tex.Update(0, 0, 1, 1, []byte{rgba[0] ^ 255, 0, 0, 0}, 4))
		require.Same(t, tex, v.Texture(tex, 48, 48))

		_, _, rgba, _, _ = tex.Data()
		require.Equal(t, first[:4], string(rgba[:4]), "restore an externally modified frame")

		v.Seek(1520 * time.Millisecond)
		require.NoError(t, v.Err())
		require.Equal(t, 1500*time.Millisecond, v.Time())
		require.Same(t, tex, v.Texture(tex, 48, 48))

		_, _, rgba, _, _ = tex.Data()
		require.NotEqual(t, first, string(rgba))

		v.Seek(10 * time.Second)
		require.LessOrEqual(t, (v.Time() - 47*time.Second/12).Abs(), time.Microsecond)
		v.Play()
		advanceVideoTexture(v, tex)
		require.Equal(t, Ended, v.State())

		v.Play()
		require.Zero(t, v.Time())
		v.SetLoop(true)
		v.Seek(4 * time.Second)
		advanceVideoTexture(v, tex)
		require.Zero(t, v.Time())
		require.Equal(t, []int{Paused, Playing, Ended, Playing}, states)
	})

	t.Run("VideoInvalidSource", func(t *testing.T) {
		files := fstest.MapFS{"corrupt.mp4": {Data: []byte("not a movie")}}
		v := OpenFS(files, "corrupt.mp4")
		v.Play()
		require.ErrorIs(t, v.Err(), ErrUnsupported)
		require.Equal(t, Error, v.State())
		require.Zero(t, v.Texture(nil, 0, 0))
	})
}

func checkErrorControls(t *testing.T, v *Player) {
	t.Helper()

	v.Pause()
	v.Play()
	require.Equal(t, Error, v.State())

	v.SetRate(1.0 / 1000.0)
	require.InDelta(t, 1.0/16.0, v.rate, 0)
	v.SetRate(99)
	require.InDelta(t, 16.0, v.rate, 0)
	v.SetRate(0)
	v.SetRate(math.NaN())
	require.InDelta(t, 16.0, v.rate, 0)

	v.SetVolume(2)
	require.InDelta(t, 1.0, v.Volume(), 0)
	v.SetVolume(-1)
	require.Zero(t, v.Volume())
	v.SetVolume(math.Inf(1))
	require.Zero(t, v.Volume())

	v.SetLoop(true)
	require.True(t, v.loop)
	v.SetMuted(true)
	require.True(t, v.Muted())
	v.SetAudioEffects(true)
	require.True(t, v.AudioEffects())
	v.SetPoster("poster.png")

	// Seek clamps to [0, duration] with duration unknown; time shows the seek.
	v.Seek(2500 * time.Millisecond)
	require.Equal(t, 2500*time.Millisecond, v.Time())
	v.Seek(-3 * time.Second)
	require.Zero(t, v.Time())
	require.Zero(t, v.Duration())
}

func TestOpenFS(t *testing.T) {
	path := writeCachePNG(t, 4, 3)
	v := OpenFS(os.DirFS(filepath.Dir(path)), "missing.mp4")
	v.SetPoster(filepath.Base(path))
	v.Play()
	require.ErrorIs(t, v.Err(), os.ErrNotExist)

	w, h, ok := v.Size()
	require.True(t, ok)
	require.Equal(t, [2]int{4, 3}, [2]int{w, h})
}

func TestPlayer_Time(t *testing.T) {
	v := Open("../../internal/videoclip/sample.mp4")
	v.SetRate(2)

	for i := range 48 {
		v.prepare()
		require.NotNil(t, v.image.Frame)
		require.NoError(t, v.Err())
		require.LessOrEqual(t, (v.Time() - time.Duration(i)*time.Second/12).Abs(), time.Microsecond)
		v.advance(v.image.Deadline)
	}

	require.Equal(t, Ended, v.State())
}

func TestPlayer_Seek(t *testing.T) {
	v := Open("../../internal/videoclip/sample.mp4")
	v.Seek(3990 * time.Millisecond)
	require.NoError(t, v.Err())
	require.LessOrEqual(t, (v.Time() - 47*time.Second/12).Abs(), time.Microsecond)
	v.SetLoop(true)
	v.SetRate(2)
	v.prepare()

	due := v.due
	v.advance(due - time.Millisecond)

	require.Greater(t, v.Time(), 3900*time.Millisecond)
	v.advance(due + 10*time.Millisecond)
	require.Zero(t, v.Time())
	require.LessOrEqual(t, (v.due - due - time.Second/24).Abs(), time.Microsecond)
	v.advance(due + time.Second)
	require.Zero(t, v.Time(), "wait for the new frame to be drawn")
}
