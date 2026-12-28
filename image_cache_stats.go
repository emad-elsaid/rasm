// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "time"

// ImageCacheStats summarizes memory use, pending requests and decode activity.
type ImageCacheStats struct {
	Bytes      int64 // Decoded fits and idle animation buffers.
	Budget     int64
	Entries    int
	Sources    int // Resident source records, including up to 256 idle records, separate from pixel bytes.
	Pending    int
	Decoded    int
	Failed     int
	Evicted    int
	DecodeTime time.Duration
}
