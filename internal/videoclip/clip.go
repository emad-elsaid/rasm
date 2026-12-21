// SPDX-License-Identifier: GPL-3.0-or-later

// Package videoclip embeds a sample video for playback examples.
package videoclip

import "embed"

//go:embed sample.mp4
var files embed.FS // shared: demos read the same embedded MP4 without a disk dependency.

// Files returns the read-only file system containing sample.mp4.
func Files() embed.FS {
	return files
}
