// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

import "weak"

// ID is an opaque, process-local identity for comparison; its zero value identifies no node.
type ID struct {
	token *byte
	scope any // weak.Pointer[T] for an owner-supplied item or collection
	item  int
	Key   uint64 // SetSubtree requires a nonzero key unique within the holder.
}

// ItemID identifies an index within a live collection, or a single object at index zero, without retaining it.
func ItemID[T any](scope *T, index int) ID {
	return ID{scope: weak.Make(scope), item: index}
}
