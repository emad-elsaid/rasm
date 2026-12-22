// SPDX-License-Identifier: GPL-3.0-or-later

// Package videoclip embeds a sample video for playback examples.
package videoclip

//go:generate go run ../../scripts/asset.go -- sample.go sample=sample.mp4

// Bytes returns a private copy of the sample MP4.
func Bytes() []byte {
	return []byte(sample)
}
