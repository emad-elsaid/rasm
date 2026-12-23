// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

// Decoder handles one encoded format; Animated is optional for still formats.
type Decoder struct {
	Format   int
	Detect   func([]byte) bool
	Probe    func([]byte) (ImageInfo, bool)
	Decode   func([]byte, ImagePlan) (*ImBuf, error)
	Animated func([]byte) bool
}
