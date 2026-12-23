// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// A11yID is an opaque, process-local identity for comparison; its zero value identifies no node.
type A11yID struct {
	token *byte
	item  int
	Key   uint64 // SetSubtree requires a nonzero key unique within the holder.
}

// NewA11yID returns a distinct identity for an accessibility tree root.
func NewA11yID() A11yID {
	return A11yID{token: new(byte)}
}
