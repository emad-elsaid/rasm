// SPDX-License-Identifier: GPL-3.0-or-later

package imagecache

import (
	"time"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
)

// Request reserves a single decode until Poll publishes its result.
type Request struct {
	entry    *entry
	target   imbuf.ImageFit
	ib       *imbuf.ImBuf
	info     imbuf.ImageInfo
	duration time.Duration
	refresh  uint64
}

// Decode prepares the result outside the lock and reports whether it produced pixels.
func (req *Request) Decode(
	set *imbuf.Decoders, data []byte, decode func(string, imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit),
) bool {
	start := time.Now()

	if data == nil && decode != nil {
		req.ib, req.target = decode(req.entry.source, req.target)
	} else {
		var err error

		if data == nil {
			data, err = imbuf.ReadFileLimit(nil, req.entry.source, 0)
		}

		if err == nil {
			req.ib, req.target, req.info, _ = set.DecodeFitInfo(data, req.target)
		}
	}

	req.duration = time.Since(start).Truncate(time.Microsecond)

	return req.ib != nil
}
