// SPDX-License-Identifier: GPL-3.0-or-later

// Package videoclip embeds a sample video for playback examples.
package videoclip

import "embed"

// Files contains sample.mp4.
//
//go:embed sample.mp4
var Files embed.FS // shared: demos read the same embedded MP4 without a disk dependency.
