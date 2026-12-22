// SPDX-License-Identifier: GPL-3.0-or-later

// Clipboard policy shared by the hosts.

package hostutil

import (
	"strings"
	"sync/atomic"
	"time"
)

const (
	// ClipMaxBytes is the default native clipboard transfer budget.
	ClipMaxBytes = 16 << 20
	// ClipTimeout is the default wait for a native clipboard owner.
	ClipTimeout = 300 * time.Millisecond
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

// ClipSanitize drops invalid UTF-8 from received text.
func ClipSanitize(s string) string {
	return strings.ToValidUTF8(s, "")
}
