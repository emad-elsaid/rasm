// Video and sound state machines without a decoder or audio device.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVideoNoDecoder(t *testing.T) {
	require.Nil(t, NewVideo(""))
	require.Equal(t, "", VideoBackends())
	require.False(t, VideoSupported())
	require.Equal(t, VideoError, VideoState(nil))
	require.Zero(t, VideoTime(nil))
	require.Zero(t, VideoDuration(nil))
	w, h, ok := VideoSize(nil)
	require.False(t, ok)
	require.Zero(t, w)
	require.Zero(t, h)
	require.Zero(t, VideoVolume(nil))
	require.False(t, VideoMuted(nil))
	require.False(t, VideoAudioEffects(nil))
	require.False(t, VideoHasAudio(nil))
	require.Zero(t, VideoTexture(nil, 0, 10, 10))

	v := NewVideo("movie.mp4")
	require.NotNil(t, v)
	require.Equal(t, VideoLoading, VideoState(v))
	require.NoError(t, v.Err())
	require.Equal(t, 1.0, VideoVolume(v))
	require.False(t, VideoMuted(v))
	require.False(t, VideoAudioEffects(v))
	require.False(t, VideoHasAudio(v))
	require.Zero(t, VideoTime(v))
	require.Zero(t, VideoDuration(v))
	_, _, ok = VideoSize(v)
	require.False(t, ok)

	var states []int
	var gotData any
	VideoSetListener(v, func(_ *Video, state int, data any) {
		states = append(states, state)
		gotData = data
	}, "tag")

	// No decoder: the first request fails, exactly as an undecodable file does.
	require.Equal(t, 7, VideoTexture(v, 7, 100, 100))
	require.Equal(t, VideoError, VideoState(v))
	require.ErrorIs(t, v.Err(), ErrVideoUnsupported)
	require.Equal(t, []int{VideoError}, states)
	require.Equal(t, "tag", gotData)

	// The texture passed in comes back unchanged; no first frame is invented.
	require.Equal(t, 7, VideoTexture(v, 7, 100, 100))
	require.Len(t, states, 1, "the state does not change twice")

	// Controls keep the C's values while the player stays in error.
	VideoPause(v)
	VideoPlay(v)
	require.Equal(t, VideoError, VideoState(v))
	VideoSetRate(v, 1.0/1000.0)
	require.Equal(t, 1.0/16.0, v.rate)
	VideoSetRate(v, 99)
	require.Equal(t, 16.0, v.rate)
	VideoSetRate(v, 0)
	VideoSetRate(v, math.NaN())
	require.Equal(t, 16.0, v.rate)
	VideoSetVolume(v, 2)
	require.Equal(t, 1.0, VideoVolume(v))
	VideoSetVolume(v, -1)
	require.Zero(t, VideoVolume(v))
	VideoSetVolume(v, math.Inf(1))
	require.Zero(t, VideoVolume(v))
	VideoSetLoop(v, true)
	require.True(t, v.loop)
	VideoSetMuted(v, true)
	require.True(t, VideoMuted(v))
	VideoSetAudioEffects(v, true)
	require.True(t, VideoAudioEffects(v))
	VideoSetControls(v, true)
	require.True(t, v.controls)
	VideoSetPoster(v, "poster.png")
	require.Equal(t, "poster.png", v.poster)

	// Seek clamps to [0, duration] with duration unknown; time shows the seek.
	VideoSeek(v, 2.5)
	require.Equal(t, 2.5, VideoTime(v))
	VideoSeek(v, -3)
	require.Zero(t, VideoTime(v))
	VideoSeek(v, math.NaN())
	require.Zero(t, VideoTime(v))
	require.Zero(t, VideoDuration(v))
}

func TestSoundNoOutput(t *testing.T) {
	require.Nil(t, NewSound(""))
	require.False(t, SoundSupported())
	require.Equal(t, SoundError, SoundState(nil))
	require.Zero(t, SoundVolume(nil))
	require.Zero(t, SoundTime(nil))
	require.Zero(t, SoundDuration(nil))

	s := NewSound("track.mp3")
	require.NotNil(t, s)
	require.Equal(t, SoundError, SoundState(s))
	require.ErrorIs(t, s.Err(), ErrSoundUnsupported)
	require.Equal(t, 1.0, SoundVolume(s))
	require.Zero(t, SoundTime(s))
	require.Zero(t, SoundDuration(s))

	SoundSeek(s, 2.5)
	require.Equal(t, 2.5, SoundTime(s))
	SoundSeek(s, -1)
	require.Zero(t, SoundTime(s))
	SoundSeek(s, math.NaN())
	require.Zero(t, SoundTime(s))
	SoundSetVolume(s, 4)
	require.Equal(t, 1.0, SoundVolume(s))
	SoundSetVolume(s, -2)
	require.Zero(t, SoundVolume(s))
	SoundSetVolume(s, 0.5)
	SoundSetVolume(s, math.NaN())
	require.Zero(t, SoundVolume(s), "NaN is silence")
	SoundSetVolume(s, math.Inf(1))
	require.Equal(t, 1.0, SoundVolume(s))
	SoundSetVolume(s, math.Inf(-1))
	require.Zero(t, SoundVolume(s))
	SoundSetVolume(s, math.Copysign(0, -1))
	require.Zero(t, math.Signbit(SoundVolume(s)), "-0 becomes +0")

	// An ended or paused sound still reports the decoder failure first.
	SoundPause(s)
	require.Equal(t, SoundError, SoundState(s))
	SoundPlay(s)
	require.Equal(t, SoundError, SoundState(s))
	require.Zero(t, SoundDuration(s))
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
			require.Equal(t, tc.want, SoundState(tc.s))
		})
	}
	ended := &Sound{ended: true, duration: 3}
	require.Equal(t, 3.0, SoundTime(ended))
	ended.duration = 0
	ended.at = 2
	require.Equal(t, 2.0, SoundTime(ended))
}
