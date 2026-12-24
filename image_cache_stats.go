// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "time"

// ImageCacheStats summarizes memory use, pending requests and decode activity.
type ImageCacheStats struct {
	Bytes      int64
	Budget     int64
	Entries    int
	Pending    int
	Decoded    int
	Failed     int
	Cancelled  int
	Evicted    int
	DecodeTime time.Duration
}
