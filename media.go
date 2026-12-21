// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"errors"
	"time"
)

// Sound playback states.
const (
	SoundLoading = iota
	SoundPlaying
	SoundPaused
	SoundEnded
	SoundError
	SoundNoOutput
)

// ErrSoundUnsupported indicates that this build lacks audio output.
var ErrSoundUnsupported = errors.New("rasm: no audio output in this build") // shared: audio capability sentinel.

// Sound represents one audio track on the default output.
type Sound struct {
	source   string
	volume   float64
	at       time.Duration
	playing  bool
	ended    bool
	failed   bool
	duration time.Duration
}

// NewSound returns nil for an empty source and a player in SoundError otherwise.
func NewSound(src string) *Sound {
	if src == "" {
		return nil
	}

	return &Sound{source: src, volume: 1, playing: true, failed: true}
}

// SoundSupported reports whether an audio output backend exists.
func SoundSupported() bool {
	return false
}

// Err is the unsupported error for a sound in SoundError, else nil.
func (s *Sound) Err() error {
	if s != nil && s.failed {
		return ErrSoundUnsupported
	}

	return nil
}

// Play resumes playback or restarts a finished sound.
func (s *Sound) Play() {
	if s == nil {
		return
	}

	if s.ended {
		s.at = 0
		s.ended = false
	}

	s.playing = true
}

// Pause stops playback at the current position.
func (s *Sound) Pause() {
	if s == nil || !s.playing {
		return
	}

	s.at = s.Time()
	s.playing = false
}

// Seek moves to a position, clamped to the known track bounds.
func (s *Sound) Seek(t time.Duration) {
	if s == nil {
		return
	}

	if s.duration > 0 {
		t = min(t, s.duration)
	}

	s.at = max(0, t)
	s.ended = false
}

// SetVolume clamps the gain to [0, 1] and treats NaN as silence.
func (s *Sound) SetVolume(volume float64) {
	if s == nil {
		return
	}

	g := float32(volume)
	switch {
	case !(g > 0):
		g = 0
	case g > 1:
		g = 1
	}

	s.volume = float64(g)
}

// Volume returns the playback gain from 0 to 1.
func (s *Sound) Volume() float64 {
	if s == nil {
		return 0
	}

	return s.volume
}

// State returns the playback state or SoundError for a nil player.
func (s *Sound) State() int {
	if s == nil || s.failed {
		return SoundError
	}

	if s.ended {
		return SoundEnded
	}

	if !s.playing {
		return SoundPaused
	}

	return SoundPlaying
}

// Time returns the playback position.
func (s *Sound) Time() time.Duration {
	if s == nil {
		return 0
	}

	if s.ended {
		if s.duration > 0 {
			return s.duration
		}

		return s.at
	}

	return s.at
}

// Duration returns the track length, or zero if unknown.
func (s *Sound) Duration() time.Duration {
	if s == nil {
		return 0
	}

	return s.duration
}
