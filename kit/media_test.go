// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/internal/videoclip"

	"github.com/stretchr/testify/require"
)

func TestVideoData_Video(t *testing.T) {
	t.Run("NilVideo", func(t *testing.T) {
		require.Nil(t, NewVideo(""))
		var v *Video
		require.Equal(t, VideoError, v.State())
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
		require.Zero(t, v.Texture(0, 10, 10))
	})

	t.Run("VideoMissingFile", func(t *testing.T) {
		require.Contains(t, VideoBackends(), "H.264")
		require.True(t, VideoSupported())
		v := NewVideo("movie.mp4")
		require.NotNil(t, v)
		require.Equal(t, VideoLoading, v.State())
		require.NoError(t, v.Err())
		require.Equal(t, 1.0, v.Volume())
		require.False(t, v.Muted())
		require.False(t, v.AudioEffects())
		require.False(t, v.HasAudio())
		require.Zero(t, v.Time())
		require.Zero(t, v.Duration())
		_, _, ok := v.Size()
		require.False(t, ok)

		var states []int
		var gotData any
		v.SetListener(func(_ *Video, state int, data any) {
			states = append(states, state)
			gotData = data
		}, "tag")

		require.Equal(t, 7, v.Texture(7, 100, 100))
		require.Equal(t, VideoError, v.State())
		require.ErrorIs(t, v.Err(), os.ErrNotExist)
		require.Equal(t, []int{VideoError}, states)
		require.Equal(t, "tag", gotData)

		// The texture passed in comes back unchanged; no first frame is invented.
		require.Equal(t, 7, v.Texture(7, 100, 100))
		require.Len(t, states, 1, "the state does not change twice")

		checkVideoErrorControls(t, v)
	})

	t.Run("VideoPlayback", func(t *testing.T) {
		v := NewVideoFS(videoclip.Files, "sample.mp4")
		var states []int
		v.SetListener(func(_ *Video, state int, _ any) {
			states = append(states, state)
		}, nil)

		v.Pause()
		require.NoError(t, v.Err())
		require.Equal(t, 4*time.Second, v.Duration())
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

		v.Seek(1520 * time.Millisecond)
		require.NoError(t, v.Err())
		require.Equal(t, 1500*time.Millisecond, v.Time())
		require.Equal(t, tex, v.Texture(tex, 48, 48))
		_, _, rgba, _, _ = gpu.TextureData(tex)
		require.NotEqual(t, first, string(rgba))

		v.Seek(10 * time.Second)
		require.LessOrEqual(t, (v.Time() - 47*time.Second/12).Abs(), time.Microsecond)
		v.Play()
		advanceVideoTexture(v, tex)
		require.Equal(t, VideoEnded, v.State())

		v.Play()
		require.Zero(t, v.Time())
		v.SetLoop(true)
		v.Seek(4 * time.Second)
		advanceVideoTexture(v, tex)
		require.Zero(t, v.Time())
		require.Equal(t, []int{VideoPaused, VideoPlaying, VideoEnded, VideoPlaying}, states)
	})

	t.Run("VideoInvalidSource", func(t *testing.T) {
		files := fstest.MapFS{"corrupt.mp4": {Data: []byte("not a movie")}}
		v := NewVideoFS(files, "corrupt.mp4")
		v.Play()
		require.ErrorIs(t, v.Err(), ErrVideoUnsupported)
		require.Equal(t, VideoError, v.State())
		require.Zero(t, v.Texture(0, 0, 0))
	})
}

func checkVideoErrorControls(t *testing.T, v *Video) {
	t.Helper()

	v.Pause()
	v.Play()
	require.Equal(t, VideoError, v.State())

	v.SetRate(1.0 / 1000.0)
	require.Equal(t, 1.0/16.0, v.rate)
	v.SetRate(99)
	require.Equal(t, 16.0, v.rate)
	v.SetRate(0)
	v.SetRate(math.NaN())
	require.Equal(t, 16.0, v.rate)

	v.SetVolume(2)
	require.Equal(t, 1.0, v.Volume())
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
	v.SetControls(true)
	require.True(t, v.controls)
	v.SetPoster("poster.png")
	require.Equal(t, "poster.png", v.poster.path)

	// Seek clamps to [0, duration] with duration unknown; time shows the seek.
	v.Seek(2500 * time.Millisecond)
	require.Equal(t, 2500*time.Millisecond, v.Time())
	v.Seek(-3 * time.Second)
	require.Zero(t, v.Time())
	require.Zero(t, v.Duration())
}

func TestNewVideoFS(t *testing.T) {
	path := writeCachePNG(t, 4, 3)
	v := NewVideoFS(os.DirFS(filepath.Dir(path)), "missing.mp4")
	v.SetPoster(filepath.Base(path))
	v.Play()
	require.ErrorIs(t, v.Err(), os.ErrNotExist)
	w, h, ok := v.Size()
	require.True(t, ok)
	require.Equal(t, [2]int{4, 3}, [2]int{w, h})
}

func TestNewSound(t *testing.T) {
	t.Run("NilSound", func(t *testing.T) {
		require.Nil(t, NewSound(""))
		var s *Sound
		require.Equal(t, SoundError, s.State())
		require.Zero(t, s.Volume())
		require.Zero(t, s.Time())
		require.Zero(t, s.Duration())
	})

	t.Run("SoundNoOutput", func(t *testing.T) {
		require.False(t, SoundSupported())
		s := NewSound("track.mp3")
		require.NotNil(t, s)
		require.Equal(t, SoundError, s.State())
		require.ErrorIs(t, s.Err(), ErrSoundUnsupported)
		require.Equal(t, 1.0, s.Volume())
		require.Zero(t, s.Time())
		require.Zero(t, s.Duration())

		s.Seek(2500 * time.Millisecond)
		require.Equal(t, 2500*time.Millisecond, s.Time())
		s.Seek(-time.Second)
		require.Zero(t, s.Time())
		s.SetVolume(4)
		require.Equal(t, 1.0, s.Volume())
		s.SetVolume(-2)
		require.Zero(t, s.Volume())
		s.SetVolume(0.5)
		s.SetVolume(math.NaN())
		require.Zero(t, s.Volume(), "NaN is silence")
		s.SetVolume(math.Inf(1))
		require.Equal(t, 1.0, s.Volume())
		s.SetVolume(math.Inf(-1))
		require.Zero(t, s.Volume())
		s.SetVolume(math.Copysign(0, -1))
		require.Zero(t, math.Signbit(s.Volume()), "-0 becomes +0")

		// An ended or paused sound still reports the decoder failure first.
		s.Pause()
		require.Equal(t, SoundError, s.State())
		s.Play()
		require.Equal(t, SoundError, s.State())
		require.Zero(t, s.Duration())
	})
}

func TestSound_State(t *testing.T) {
	cases := []struct {
		name string
		s    *Sound
		want int
	}{
		{"missing", nil, SoundError},
		{"failed", &Sound{failed: true, playing: true}, SoundError},
		{"ended", &Sound{ended: true, playing: true, duration: 3 * time.Second}, SoundEnded},
		{"paused", &Sound{at: 1500 * time.Millisecond}, SoundPaused},
		{"playing", &Sound{playing: true}, SoundPlaying},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.s.State())
		})
	}
	ended := &Sound{ended: true, duration: 3 * time.Second}
	require.Equal(t, 3*time.Second, ended.Time())
	ended.duration = 0
	ended.at = 2 * time.Second
	require.Equal(t, 2*time.Second, ended.Time())
}

func TestVideo_Time(t *testing.T) {
	v := NewVideo("../internal/videoclip/sample.mp4")
	v.SetRate(2)

	for i := range 48 {
		require.NotNil(t, v.draw())
		require.NoError(t, v.Err())
		require.LessOrEqual(t, (v.Time() - time.Duration(i)*time.Second/12).Abs(), time.Microsecond)
		v.advance(v.deadline())
	}
	require.Equal(t, VideoEnded, v.State())
}

func TestVideo_Seek(t *testing.T) {
	v := NewVideo("../internal/videoclip/sample.mp4")
	v.Seek(3990 * time.Millisecond)
	require.NoError(t, v.Err())
	require.LessOrEqual(t, (v.Time() - 47*time.Second/12).Abs(), time.Microsecond)
	v.SetLoop(true)
	v.SetRate(2)
	v.draw()
	due := v.due
	v.advance(due - time.Millisecond)
	require.Greater(t, v.Time(), 3900*time.Millisecond)
	v.advance(due + 10*time.Millisecond)
	require.Zero(t, v.Time())
	require.LessOrEqual(t, (v.due - due - time.Second/24).Abs(), time.Microsecond)
	v.advance(due + time.Second)
	require.Zero(t, v.Time(), "wait for the new frame to be drawn")
}
