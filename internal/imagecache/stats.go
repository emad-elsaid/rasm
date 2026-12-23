// SPDX-License-Identifier: GPL-3.0-or-later

package imagecache

import (
	"time"
)

// Stats summarizes memory use, pending requests and decode activity.
type Stats struct {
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
