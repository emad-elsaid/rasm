// SPDX-License-Identifier: GPL-3.0-or-later

// Package imagecache tracks decoded images and their pending requests under the caller's lock.
package imagecache

import (
	"time"
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
)

const defaultBudget = 256 << 20

// Stats summarizes memory use, pending requests and decode activity.
type Stats struct {
	Bytes      int64
	Budget     int64
	Entries    int
	Pending    int
	Decoded    int
	Failed     int
	Cancelled  int
	Evicted    int
	DecodeTime time.Duration
}

type key struct {
	source string
	target imbuf.ImageFit
}

type entry struct {
	source string
	target imbuf.ImageFit
	ib     *imbuf.ImBuf
	used   uint64
	bytes  int64
	prev   *entry
	next   *entry
	req    *Request
}

// Request reserves a single decode until Poll publishes its result.
type Request struct {
	entry    *entry
	target   imbuf.ImageFit
	ib       *imbuf.ImBuf
	duration time.Duration
}

// Store keeps recently used images for at least two frames.
type Store struct {
	entries    map[key]*entry
	lruHead    *entry
	lruTail    *entry
	budget     int64
	gen        uint64
	stats      Stats
	done       []*Request
	configured bool
}

// SetBudget sets the eviction threshold in bytes.
func (c *Store) SetBudget(bytes int64) {
	c.configured = true
	c.budget = max(0, bytes)
}

// Stats returns the current usage and cumulative decode counters.
func (c *Store) Stats() Stats {
	st := c.stats

	st.Budget = c.limit()
	st.Entries = len(c.entries)

	return st
}

// Lookup returns an existing image or grants one caller a request to decode unlocked.
func (c *Store) Lookup(src string, target imbuf.ImageFit) (*imbuf.ImBuf, *Request) {
	if src == "" {
		return nil, nil
	}

	if c.entries == nil {
		c.entries = map[key]*entry{}
	}

	key := keyOf(src, target)
	if e, ok := c.entries[key]; ok {
		e.used = c.gen
		c.touch(e)

		return e.ib, nil
	}

	e := &entry{source: src, target: target, used: c.gen}

	c.entries[key] = e
	c.front(e)

	req := &Request{entry: e, target: target}

	e.req = req
	c.stats.Pending++

	return nil, req
}

// Complete queues the result unless Reset discarded the request during decoding.
func (c *Store) Complete(req *Request) bool {
	e := req.entry
	if c.entries[keyOf(e.source, e.target)] != e || e.req != req {
		return false
	}

	c.stats.DecodeTime += req.duration

	c.done = append(c.done, req)

	return true
}

// Poll publishes decoded pixels and reports successful headers to the source registry.
func (c *Store) Poll(record func(string, imbuf.ImageInfo)) int {
	done := c.done

	c.done = nil

	for _, req := range done {
		e := req.entry

		e.req = nil
		c.stats.Pending--

		if req.ib != nil {
			if e.target.Fit >= imbuf.FitWhole && req.target.Fit < imbuf.FitWhole {
				c.rekey(e, req.target)
			}

			e.ib = req.ib
			e.bytes = int64(req.ib.Size)

			c.stats.Bytes += e.bytes

			e.used = c.gen
			c.stats.Decoded++

			record(e.source, imbuf.ImageInfo{
				Format: req.ib.FType, Width: req.ib.SrcX, Height: req.ib.SrcY,
				Frames: req.ib.Frames, Flags: req.ib.SrcFlags,
			})
		} else {
			c.stats.Failed++
		}
	}

	return len(done)
}

// FrameBegin ages entries and evicts unused images over the budget.
func (c *Store) FrameBegin() {
	c.gen++

	e := c.lruTail

	const entryBytes = int64(unsafe.Sizeof(entry{}) + unsafe.Sizeof(key{}))

	for e != nil && c.stats.Bytes+int64(len(c.entries))*entryBytes > c.limit() {
		prev := e.prev
		if c.gen-e.used <= 1 {
			break // LRU order: everything before it is newer
		}

		if e.req == nil {
			c.free(e)

			c.stats.Evicted++
		}

		e = prev
	}
}

// Clear drops settled entries, keeping in-flight requests.
func (c *Store) Clear() {
	for e := c.lruTail; e != nil; {
		prev := e.prev
		if e.req == nil {
			c.free(e)
		}

		e = prev
	}
}

// Reset discards all entries, requests and statistics, preserving the budget.
func (c *Store) Reset() {
	*c = Store{budget: c.budget, configured: c.configured}
}

func (c *Store) limit() int64 {
	if !c.configured {
		return defaultBudget
	}

	return c.budget
}

func keyOf(source string, target imbuf.ImageFit) key {
	return key{source: source, target: target}
}

func (c *Store) unlink(e *entry) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		c.lruHead = e.next
	}

	if e.next != nil {
		e.next.prev = e.prev
	} else {
		c.lruTail = e.prev
	}

	e.prev, e.next = nil, nil
}

func (c *Store) front(e *entry) {
	e.prev = nil
	e.next = c.lruHead

	if c.lruHead != nil {
		c.lruHead.prev = e
	} else {
		c.lruTail = e
	}

	c.lruHead = e
}

func (c *Store) touch(e *entry) {
	if e != c.lruHead {
		c.unlink(e)
		c.front(e)
	}
}

func (c *Store) free(e *entry) {
	delete(c.entries, keyOf(e.source, e.target))
	c.unlink(e)

	c.stats.Bytes -= e.bytes
}

func (c *Store) rekey(e *entry, target imbuf.ImageFit) {
	if _, ok := c.entries[keyOf(e.source, target)]; ok {
		return
	}

	delete(c.entries, keyOf(e.source, e.target))

	e.target = target
	c.entries[keyOf(e.source, e.target)] = e
}

// Decode reads the source outside the lock and prepares the result for Complete.
func (req *Request) Decode(
	set *imbuf.Decoders, data []byte, decode func(string, imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit),
) {
	start := time.Now()

	switch {
	case data != nil:
		req.ib, req.target = decodeBytes(set, data, req.target)
	case decode != nil:
		req.ib, req.target = decode(req.entry.source, req.target)
	default:
		if encoded, err := ReadFile(nil, req.entry.source); err == nil {
			req.ib, req.target = decodeBytes(set, encoded, req.target)
		}
	}

	req.duration = time.Since(start).Truncate(time.Microsecond)
}
