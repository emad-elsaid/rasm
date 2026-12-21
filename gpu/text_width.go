// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"hash/maphash"
	"math/rand/v2"
	"strings"
	"sync/atomic"
	"unsafe"
)

// shared: width-only queries share the run budget and cacheMu with drawing.
var gWidths = widthCache{budget: gSlots.budget}

type widthCache struct {
	table  atomic.Pointer[widthTable]
	budget int64
}

type widthTable struct {
	hot   atomic.Uint32
	slots []atomic.Pointer[measuredWidth]
	used  int64
	next  int
}

type measuredWidth struct {
	identity *maphash.Seed
	text     string
	width    float32
}

// Keep only the slot identity so cached widths cannot pin an evicted font.
func (w *measuredWidth) matches(key runKey) bool {
	return w != nil && w.identity == key.slot.identity && w.text == key.text
}

func (c *widthCache) measure(key runKey) float32 {
	t := c.table.Load()
	if t != nil {
		if hit := t.slots[t.hot.Load()].Load(); hit.matches(key) {
			return hit.width
		}
	}

	hash := maphash.String(*key.slot.identity, key.text)
	if t != nil {
		a, b := t.indices(hash)
		if hit := t.slots[a].Load(); hit.matches(key) {
			t.promote(a)

			return hit.width
		}

		if hit := t.slots[b].Load(); hit.matches(key) {
			t.promote(b)

			return hit.width
		}
	}

	var width float32

	if run, found := gRuns.get(key); found {
		width = run.advance
	} else {
		width = measureRun(key.slot, key.text)
	}

	c.store(key, hash, width)

	return width
}

// Sample promotions to avoid a shared write on every rotating label.
func (t *widthTable) promote(i int) {
	if byte(rand.Uint64()) == 0 {
		t.hot.Store(uint32(i))
	}
}

// Two independent positions keep colliding labels from continually displacing each other.
func (t *widthTable) indices(hash uint64) (int, int) {
	n := uint64(len(t.slots))

	return int(uint64(uint32(hash)) * n >> 32), int((hash >> 32) * n >> 32)
}

func (c *widthCache) store(key runKey, hash uint64, width float32) {
	cacheMu.Lock()
	defer cacheMu.Unlock()

	s := key.slot

	const (
		entryBytes = int64(unsafe.Sizeof(measuredWidth{}))
		slotBytes  = int64(unsafe.Sizeof(atomic.Pointer[measuredWidth]{}))
	)

	n := c.budget / (slotBytes + 2*entryBytes)
	cost := entryBytes + int64(len(key.text))

	if n == 0 || cost > c.budget-n*slotBytes || gSlots.peekLocked(slotKey{s.family, s.px, s.flags}) != s {
		return
	}

	t := c.table.Load()
	if t == nil {
		t = &widthTable{slots: make([]atomic.Pointer[measuredWidth], n), used: n * slotBytes}
		c.table.Store(t)
	}

	a, b := t.indices(hash)
	first, second := t.slots[a].Load(), t.slots[b].Load()

	if first.matches(key) || second.matches(key) {
		return
	}

	if first != nil && second == nil {
		a = b
	}

	t.remove(a)

	for t.used+cost > c.budget {
		t.remove(t.next)

		t.next = (t.next + 1) % len(t.slots)
	}

	entry := &measuredWidth{s.identity, strings.Clone(key.text), width}
	t.slots[a].Store(entry)
	t.hot.Store(uint32(a))

	t.used += cost
}

func (t *widthTable) remove(i int) {
	if old := t.slots[i].Load(); old != nil {
		t.used -= int64(unsafe.Sizeof(*old)) + int64(len(old.text))
		t.slots[i].Store(nil)
	}
}

func (c *widthCache) reset() {
	c.table.Store(nil)
}
