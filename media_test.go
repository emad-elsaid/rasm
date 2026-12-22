// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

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
		require.InDelta(t, 1.0, s.Volume(), 0)
		require.Zero(t, s.Time())
		require.Zero(t, s.Duration())

		s.Seek(2500 * time.Millisecond)
		require.Equal(t, 2500*time.Millisecond, s.Time())
		s.Seek(-time.Second)
		require.Zero(t, s.Time())
		s.SetVolume(4)
		require.InDelta(t, 1.0, s.Volume(), 0)
		s.SetVolume(-2)
		require.Zero(t, s.Volume())

		s.SetVolume(0.5)
		s.SetVolume(math.NaN())
		require.Zero(t, s.Volume(), "NaN is silence")
		s.SetVolume(math.Inf(1))
		require.InDelta(t, 1.0, s.Volume(), 0)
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
