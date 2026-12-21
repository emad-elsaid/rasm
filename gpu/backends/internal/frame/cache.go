// A bounded FIFO cache shared by the presenters' image, mesh and text maps.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import "slices"

// Cache maps keys (a nil Cache reads as empty) to entries and evicts the oldest insertion past Max.
type Cache[K comparable, E any] struct {
	items map[K]E
	order []K
	max   int
}

// NewCache bounds resident textures per cache, defaulting to 256 for nonpositive limits.
func NewCache[K comparable, E any](limit int) *Cache[K, E] {
	if limit <= 0 {
		limit = 256
	}

	return &Cache[K, E]{items: map[K]E{}, max: limit}
}

// Get returns the entry for k.
func (c *Cache[K, E]) Get(k K) (E, bool) {
	if c == nil {
		var zero E

		return zero, false
	}

	e, ok := c.items[k]

	return e, ok
}

// Put returns the replaced or evicted entry so its resources can retire after submission.
func (c *Cache[K, E]) Put(k K, e E) (evicted E, ok bool) {
	if old, exists := c.items[k]; exists {
		c.items[k] = e

		return old, true
	}

	c.order = append(c.order, k)
	c.items[k] = e

	if len(c.order) > c.max {
		old := c.order[0]

		var zero K

		c.order[0] = zero // drop the key so eviction does not retain it
		c.order = c.order[1:]

		v := c.items[old]
		delete(c.items, old)

		return v, true
	}

	return evicted, false
}

// Delete removes k and its place in the eviction order.
func (c *Cache[K, E]) Delete(k K) {
	if c == nil {
		return
	}

	if _, ok := c.items[k]; !ok {
		return
	}

	delete(c.items, k)

	if i := slices.Index(c.order, k); i >= 0 {
		c.order = slices.Delete(c.order, i, i+1)
	}
}

// Each calls f for every live entry; f may delete or mutate entries.
func (c *Cache[K, E]) Each(f func(K, E)) {
	if c == nil {
		return
	}

	for k, e := range c.items {
		f(k, e)
	}
}

// Len returns the number of live entries.
func (c *Cache[K, E]) Len() int {
	if c == nil {
		return 0
	}

	return len(c.items)
}
