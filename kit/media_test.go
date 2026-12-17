// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNilVideo(t *testing.T) {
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
}

func TestVideoMissingFile(t *testing.T) {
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
	v.Seek(2.5)
	require.Equal(t, 2.5, v.Time())
	v.Seek(-3)
	require.Zero(t, v.Time())
	v.Seek(math.NaN())
	require.Zero(t, v.Time())
	require.Zero(t, v.Duration())
}

func TestVideoPosterFS(t *testing.T) {
	path := writeCachePNG(t, 4, 3)
	v := NewVideoFS(os.DirFS(filepath.Dir(path)), "missing.mp4")
	v.SetPoster(filepath.Base(path))
	v.Play()
	require.ErrorIs(t, v.Err(), os.ErrNotExist)
	w, h, ok := v.Size()
	require.True(t, ok)
	require.Equal(t, [2]int{4, 3}, [2]int{w, h})
}

func TestNilSound(t *testing.T) {
	require.Nil(t, NewSound(""))
	var s *Sound
	require.Equal(t, SoundError, s.State())
	require.Zero(t, s.Volume())
	require.Zero(t, s.Time())
	require.Zero(t, s.Duration())
}

func TestSoundNoOutput(t *testing.T) {
	require.False(t, SoundSupported())
	s := NewSound("track.mp3")
	require.NotNil(t, s)
	require.Equal(t, SoundError, s.State())
	require.ErrorIs(t, s.Err(), ErrSoundUnsupported)
	require.Equal(t, 1.0, s.Volume())
	require.Zero(t, s.Time())
	require.Zero(t, s.Duration())

	s.Seek(2.5)
	require.Equal(t, 2.5, s.Time())
	s.Seek(-1)
	require.Zero(t, s.Time())
	s.Seek(math.NaN())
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
}

func TestSoundStateMapping(t *testing.T) {
	cases := []struct {
		name string
		s    *Sound
		want int
	}{
		{"missing", nil, SoundError},
		{"failed", &Sound{failed: true, playing: true}, SoundError},
		{"ended", &Sound{ended: true, playing: true, duration: 3}, SoundEnded},
		{"paused", &Sound{at: 1.5}, SoundPaused},
		{"playing", &Sound{playing: true}, SoundPlaying},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.s.State())
		})
	}
	ended := &Sound{ended: true, duration: 3}
	require.Equal(t, 3.0, ended.Time())
	ended.duration = 0
	ended.at = 2
	require.Equal(t, 2.0, ended.Time())
}
