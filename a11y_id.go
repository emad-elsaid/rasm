// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// A11yID is an opaque, process-local identity for comparison; its zero value identifies no node.
type A11yID struct {
	token *byte
	item  int
	Key   uint64 // SetSubtree requires a nonzero key unique within the holder.
}
