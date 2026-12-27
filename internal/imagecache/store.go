// SPDX-License-Identifier: GPL-3.0-or-later

// Package imagecache tracks decoded images and their pending requests under the caller's lock.
package imagecache

import (
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
)

const defaultBudget = 256 << 20

type key struct {
	source string
	target imbuf.ImageFit
}

type entry struct {
	key
	ib      *imbuf.ImBuf
	used    uint64
	bytes   int64
	prev    *entry
	next    *entry
	req     *Request
	cleared bool
}

type residentHeader struct {
	info    imbuf.ImageInfo
	refs    int
	cleared bool
}

// Store keeps recently used images for at least two frames.
type Store struct {
	entries    map[key]*entry
	headers    map[string]residentHeader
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

// ChargedBytes includes decoded pixels, entries and the source header index.
func (c *Store) ChargedBytes() int64 {
	const (
		entryBytes  = int64(unsafe.Sizeof(entry{}) + unsafe.Sizeof(key{}))
		headerBytes = int64(unsafe.Sizeof("") + unsafe.Sizeof(residentHeader{}))
	)

	return c.stats.Bytes + int64(len(c.entries))*entryBytes + int64(len(c.headers))*headerBytes
}

// CurrentInfo excludes pre-clear sizing metadata kept to match retained fits.
func (c *Store) CurrentInfo(src string) imbuf.ImageInfo {
	header := c.headers[src]
	if header.cleared {
		return imbuf.ImageInfo{}
	}

	return header.info
}

// Whole uses cleared dimensions only to recover an existing fit.
func (c *Store) Whole(src string, info imbuf.ImageInfo, want imbuf.ImageFit) (imbuf.ImageFit, bool) {
	if src == "" {
		return imbuf.ImageFit{}, false
	}

	if info.Width > 0 {
		return imbuf.WholeFit(info, want)
	}

	if header := c.headers[src]; header.cleared && header.info.Width > 0 {
		fit, ok := imbuf.WholeFit(header.info, want)
		if ok && c.entries[keyOf(src, fit)] != nil {
			return fit, true
		}
	}

	want.Fit += imbuf.FitWhole

	return want, true
}

// Peek refreshes a published result without starting another decode.
func (c *Store) Peek(src string, target imbuf.ImageFit) *imbuf.ImBuf {
	if e := c.entries[keyOf(src, target)]; e != nil && e.ib != nil {
		c.touch(e)

		return e.ib
	}

	return nil
}

// Lookup returns an existing image or grants one caller a request to decode unlocked.
func (c *Store) Lookup(src string, target imbuf.ImageFit, info imbuf.ImageInfo) (*imbuf.ImBuf, *Request) {
	if src == "" {
		return nil, nil
	}

	if c.entries == nil {
		c.entries = map[key]*entry{}
		c.headers = map[string]residentHeader{}
	}

	cacheKey := keyOf(src, target)
	if e, ok := c.entries[cacheKey]; ok {
		c.touch(e)

		return e.ib, nil
	}

	e := &entry{key: cacheKey, used: c.gen}

	c.entries[cacheKey] = e
	c.front(e)

	header := c.headers[src]
	header.refs++

	if info.Width > 0 {
		header.info = info
	}

	c.headers[src] = header

	req := &Request{entry: e, target: target}

	e.req = req
	c.stats.Pending++

	return nil, req
}

// Complete queues the result unless Reset discarded the request during decoding.
func (c *Store) Complete(req *Request) bool {
	e := req.entry
	if c.entries[e.key] != e || e.req != req {
		return false
	}

	c.stats.DecodeTime += req.duration

	c.done = append(c.done, req)

	return true
}

// Poll publishes decoded pixels and indexes their source dimensions.
func (c *Store) Poll() int {
	done := c.done

	c.done = nil

	for _, req := range done {
		e := req.entry

		e.req = nil
		c.stats.Pending--

		if req.ib == nil {
			c.stats.Failed++
			if e.ib == nil {
				c.free(e)
			}

			continue
		}

		c.stats.Decoded++

		if e.target.Fit >= imbuf.FitWhole && req.target.Fit < imbuf.FitWhole {
			e = c.rekey(e, req.target)
		}

		c.touch(e)

		if e.ib == nil || (e.cleared && !req.cleared) {
			c.stats.Bytes -= e.bytes

			e.ib = req.ib
			e.cleared = req.cleared
			e.bytes = int64(req.ib.Size)

			c.stats.Bytes += e.bytes
		}

		header := c.headers[e.source]
		if req.cleared && header.info.Width > 0 {
			continue
		}

		if req.info.Width > 0 && req.info.Height > 0 {
			header.info = req.info
		} else if header.cleared || header.info.Width == 0 || header.info.Height == 0 {
			header.info = imbuf.ImageInfo{
				Format: req.ib.FType, Width: req.ib.SrcX, Height: req.ib.SrcY,
				Frames: req.ib.Frames, Flags: req.ib.SrcFlags,
			}
		}

		header.cleared = req.cleared
		c.headers[e.source] = header
	}

	return len(done)
}

// FrameBegin ages entries and evicts unused images over the budget.
func (c *Store) FrameBegin(visible func(string, *imbuf.ImBuf) bool) {
	c.gen++

	e := c.lruTail

	for e != nil && c.ChargedBytes() > c.limit() {
		prev := e.prev
		if c.gen-e.used <= 1 {
			break // LRU order: everything before it is newer
		}

		if e.req == nil && !visible(e.source, e.ib) {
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
		} else {
			c.stats.Bytes -= e.bytes

			e.ib, e.bytes = nil, 0
			e.req.cleared = true

			header := c.headers[e.source]

			header.cleared = true
			c.headers[e.source] = header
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
	e.used = c.gen
	if e != c.lruHead {
		c.unlink(e)
		c.front(e)
	}
}

func (c *Store) free(e *entry) {
	delete(c.entries, e.key)
	c.unlink(e)

	header := c.headers[e.source]
	header.refs--

	if header.refs == 0 {
		delete(c.headers, e.source)
	} else {
		c.headers[e.source] = header
	}

	c.stats.Bytes -= e.bytes
}

func (c *Store) rekey(e *entry, target imbuf.ImageFit) *entry {
	if existing := c.entries[keyOf(e.source, target)]; existing != nil {
		c.free(e)

		return existing
	}

	delete(c.entries, e.key)

	e.target = target
	c.entries[e.key] = e

	return e
}
