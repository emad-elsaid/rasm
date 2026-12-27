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
	cleared  bool
}

// Decode reads the source outside the lock and prepares the result for Complete.
func (req *Request) Decode(
	set *imbuf.Decoders, data []byte, decode func(string, imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit),
) {
	start := time.Now()

	switch {
	case data != nil:
		req.ib, req.target, req.info = decodeBytes(set, data, req.target)
	case decode != nil:
		req.ib, req.target = decode(req.entry.source, req.target)
	default:
		if encoded, err := imbuf.ReadFileLimit(nil, req.entry.source, 0); err == nil {
			req.ib, req.target, req.info = decodeBytes(set, encoded, req.target)
		}
	}

	req.duration = time.Since(start).Truncate(time.Microsecond)
}
