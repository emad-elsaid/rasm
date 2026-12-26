// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

// ID is an opaque, process-local identity for comparison; its zero value identifies no node.
type ID struct {
	token *byte
	item  int
	Key   uint64 // SetSubtree requires a nonzero key unique within the holder.
}

// NewID returns a distinct identity for an accessibility tree root.
func NewID() ID {
	return ID{token: new(byte)}
}
