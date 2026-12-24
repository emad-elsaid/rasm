// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"github.com/emad-elsaid/rasm/text"
)

// Caches owns reusable resources for windows on one UI goroutine.
type Caches struct {
	entries map[any]any
	fonts   *text.Resources
}

// Cache returns the shared zero-initialized T for this UI owner, or a temporary T for a detached widget.
func Cache[T any](ctx *Context) *T {
	if ctx == nil {
		return new(T)
	}

	c := ctx.cacheOwner()
	if value := cached[T](c); value != nil {
		return value
	}

	if c.entries == nil {
		c.entries = make(map[any]any)
	}

	value := new(T)

	c.entries[(*T)(nil)] = value

	return value
}

func cached[T any](c *Caches) *T {
	value, _ := c.entries[(*T)(nil)].(*T)

	return value
}

// Close releases the collection after its windows have closed.
func (c *Caches) Close() {
	c.releaseImages()

	*c = Caches{}
}

func (c *Caches) releaseImages() {
	if images := cached[ImageCache](c); images != nil {
		images.Exit()
		delete(c.entries, (*ImageCache)(nil))
	}
}
