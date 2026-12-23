// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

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
const ErrSoundUnsupported sentinel = "rasm: no audio output in this build"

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
