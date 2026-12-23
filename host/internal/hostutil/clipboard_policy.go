// SPDX-License-Identifier: GPL-3.0-or-later

package hostutil

import (
	"sync/atomic"
	"time"
)

// ClipboardPolicy holds one window's transfer limits; the zero value uses the defaults.
type ClipboardPolicy struct {
	bytes   atomic.Int64
	timeout atomic.Int64
}

// SetClipboardBudget sets the native transfer byte budget; nonpositive restores the default.
func (p *ClipboardPolicy) SetClipboardBudget(bytes int) {
	p.bytes.Store(int64(bytes))
}

// ClipboardBudget returns the native transfer byte budget.
func (p *ClipboardPolicy) ClipboardBudget() int {
	if n := p.bytes.Load(); n > 0 {
		return int(n)
	}

	return ClipMaxBytes
}

// SetClipboardTimeout sets the native read timeout; nonpositive restores the default.
func (p *ClipboardPolicy) SetClipboardTimeout(timeout time.Duration) {
	p.timeout.Store(int64(timeout))
}

// ClipboardTimeout returns how long to wait for a clipboard owner.
func (p *ClipboardPolicy) ClipboardTimeout() time.Duration {
	if d := p.timeout.Load(); d > 0 {
		return time.Duration(d)
	}

	return ClipTimeout
}
