// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"time"
	_ "unsafe"
)

// The runtime maintains one monotonic origin across hosts and media (Go issue 67401).
//
//go:linkname nanotime runtime.nanotime
func nanotime() int64

// Now returns a shared monotonic timestamp with an unspecified origin. Zero means unset.
func Now() time.Duration {
	return time.Second + time.Duration(nanotime())
}
