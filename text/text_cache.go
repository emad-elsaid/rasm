// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"container/list"
	"sync/atomic"
)

// Installed font bytes are charged once in the owner while dependents are cached.
type textCache[K comparable, V any] struct {
	owner        *Resources
	items        map[K]*list.Element
	order        list.List
	front        atomic.Pointer[textEntry[K, V]]
	used, budget int64
}

type textEntry[K comparable, V any] struct {
	key    K
	value  V
	cost   int64
	recent atomic.Bool
}

func newTextCache[K comparable, V any](owner *Resources, budget int64) *textCache[K, V] {
	return &textCache[K, V]{owner: owner, items: make(map[K]*list.Element), budget: budget}
}

func (c *textCache[K, V]) latest(key K) *textEntry[K, V] {
	if entry := c.front.Load(); entry != nil && entry.key == key {
		entry.mark()

		return entry
	}

	return nil
}

func (c *textCache[K, V]) get(key K) (V, bool) {
	if entry := c.latest(key); entry != nil {
		return entry.value, true
	}

	return c.lookup(key)
}

func (c *textCache[K, V]) entry(el *list.Element) *textEntry[K, V] {
	entry, ok := el.Value.(*textEntry[K, V])
	if !ok {
		panic("invalid text cache entry")
	}

	return entry
}

func (c *textCache[K, V]) lookup(key K) (V, bool) {
	c.owner.mu.RLock()
	defer c.owner.mu.RUnlock()

	if el := c.items[key]; el != nil {
		entry := c.entry(el)
		entry.mark()
		c.front.Store(entry)

		return entry.value, true
	}

	var zero V

	return zero, false
}

func (e *textEntry[K, V]) mark() {
	if !e.recent.Load() {
		e.recent.Store(true)
	}
}

func (c *textCache[K, V]) peekLocked(key K) V {
	if el := c.items[key]; el != nil {
		return c.entry(el).value
	}

	var zero V

	return zero
}

// Lazy work on an evicted value must not charge its replacement.
func chargeText[K, V comparable](c *textCache[K, V], key K, value V, bytes int64) {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()

	el := c.items[key]
	if el == nil {
		return
	}

	entry := c.entry(el)
	if entry.value != value {
		return
	}

	if bytes > c.budget-entry.cost {
		c.remove(el)

		return
	}

	entry.cost += bytes
	c.used += bytes
	c.trim()
}

func (c *textCache[K, V]) setBudgetLocked(bytes int64) {
	c.budget = bytes
	c.trim()
}

func (c *textCache[K, V]) put(key K, value V, cost int64) V {
	return c.putCurrent(key, value, cost, c.owner.generation.Load())
}

// A rescan may finish while a cache miss is resolving outside the lock.
func (c *textCache[K, V]) putCurrent(key K, value V, cost int64, generation *Generation) V {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()

	if generation != c.owner.generation.Load() {
		return value
	}

	result, _ := c.putLocked(key, value, cost)

	return result
}

func (c *textCache[K, V]) putLocked(key K, value V, cost int64) (result V, evicted bool) {
	if el := c.items[key]; el != nil {
		entry := c.entry(el)
		entry.mark()

		return entry.value, false
	}

	cost += 128
	if cost <= c.budget && cacheableText(c.owner, value) {
		entry := &textEntry[K, V]{key: key, value: value, cost: cost}

		c.items[key] = c.order.PushFront(entry)
		c.front.Store(entry)

		c.used += cost

		evicted = c.used > c.budget
		c.trim()
	}

	return value, evicted
}

func cacheableText(tr *Resources, value any) bool {
	if v, ok := value.(interface{ fontsResident(*Resources) bool }); ok {
		return v.fontsResident(tr)
	}

	return true
}

func (c *textCache[K, V]) remove(el *list.Element) {
	entry := c.entry(el)
	c.order.Remove(el)

	if c.front.Load() == entry {
		c.front.Store(nil)
	}

	c.used -= entry.cost
	delete(c.items, entry.key)
}

func (c *textCache[K, V]) prune() {
	for _, el := range c.items {
		entry := c.entry(el)
		if !cacheableText(c.owner, entry.value) {
			c.remove(el)
		}
	}
}

func (c *textCache[K, V]) trim() {
	// Give hits a second chance only under pressure, keeping reads shared.
	scans := len(c.items)
	for c.used > c.budget {
		el := c.order.Back()
		if scans > 0 && c.entry(el).recent.Swap(false) {
			c.order.MoveToFront(el)

			scans--

			continue
		}

		c.remove(el)
	}
}

func (c *textCache[K, V]) reset() {
	c.front.Store(nil)

	c.items = make(map[K]*list.Element)
	c.order.Init()

	c.used = 0
}
