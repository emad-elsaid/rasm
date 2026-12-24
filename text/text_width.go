// SPDX-License-Identifier: GPL-3.0-or-later

package text

import (
	"encoding/binary"
	"strings"
	"sync/atomic"
	"unsafe"
)

type widthCache struct {
	table  atomic.Pointer[widthTable]
	budget int64
}

type widthTable struct {
	slots []atomic.Pointer[measuredWidth]
	used  int64
	next  int
}

type measuredWidth struct {
	identity *uint64
	text     string
	width    float32
}

const widthMix = 0x9e3779b97f4a7c15

// Keep only the slot identity so cached widths cannot pin an evicted font.
func (w *measuredWidth) matches(key runKey) bool {
	return w != nil && w.identity == key.slot.identity && w.text == key.text
}

func widthHash(h uint64, text string) uint64 {
	for i := range len(text) {
		h = (h ^ uint64(text[i])) * 1099511628211
	}

	return (h ^ h>>32) * widthMix
}

func (c *widthCache) measure(s *fontSlot, text string) float32 {
	key := runKey{s, text}
	if t := c.table.Load(); t != nil {
		if hit := t.slots[t.primary(key)].Load(); hit.matches(key) {
			return hit.width
		}

		if hit := t.slots[t.secondary(key)].Load(); hit.matches(key) {
			return hit.width
		}
	}

	return c.miss(s, text)
}

func (c *widthCache) miss(s *fontSlot, text string) float32 {
	key := runKey{s, text}

	var width float32

	if run, found := key.slot.owner.runs.get(layoutKey{runKey: key}); found {
		width = run.advance
	} else {
		width = measureRun(s, text)
	}

	c.store(key, width)

	return width
}

// Probe by length and suffix first; only collisions need a full text hash.
func (t *widthTable) primary(key runKey) int {
	text := key.text
	h := *key.slot.identity + uint64(len(text))

	if len(text) >= 4 {
		h ^= uint64(binary.LittleEndian.Uint32([]byte(text[len(text)-4:])))
	} else {
		h = widthHash(h, text)
	}

	return int((h * widthMix >> 32) * uint64(len(t.slots)) >> 32)
}

func (t *widthTable) secondary(key runKey) int {
	h := widthHash(*key.slot.identity, key.text)

	return int((h >> 32) * uint64(len(t.slots)) >> 32)
}

func (c *widthCache) store(key runKey, width float32) {
	s := key.slot
	s.owner.mu.Lock()
	defer s.owner.mu.Unlock()

	const (
		entryBytes = int64(unsafe.Sizeof(measuredWidth{}))
		slotBytes  = int64(unsafe.Sizeof(atomic.Pointer[measuredWidth]{}))
	)

	n := c.budget / (slotBytes + 2*entryBytes)
	cost := entryBytes + int64(len(key.text))

	if n == 0 || cost > c.budget-n*slotBytes || s.owner.slots.peekLocked(slotKey{s.family, s.px, s.flags}) != s {
		return
	}

	t := c.table.Load()
	if t == nil {
		t = &widthTable{slots: make([]atomic.Pointer[measuredWidth], n), used: n * slotBytes}
		c.table.Store(t)
	}

	a, b := t.primary(key), t.secondary(key)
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
