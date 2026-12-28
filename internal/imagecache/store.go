// SPDX-License-Identifier: GPL-3.0-or-later

// Package imagecache tracks decoded images and their pending requests under the caller's lock.
package imagecache

import (
	"unsafe"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
)

type key struct {
	source string
	target imbuf.ImageFit
}

type entry struct {
	key

	ib            *imbuf.ImBuf
	used          uint64
	bytes         int64
	prev          *entry
	next          *entry
	pending       int
	requested     uint64
	width, height int
	refresh       uint64
}

type residentHeader struct {
	info    imbuf.ImageInfo
	refs    int
	refresh uint64
}

// Store keeps recently used images for at least two frames.
type Store struct {
	entries    map[key]*entry
	headers    map[string]residentHeader
	lruHead    *entry
	lruTail    *entry
	budget     int64
	gen        uint64
	refresh    uint64
	stats      Stats
	done       []*Request
	configured bool
}

const defaultBudget = 256 << 20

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
	if header.refresh != c.refresh {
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

	if header := c.headers[src]; header.refresh != c.refresh && header.info.Width > 0 {
		fit, ok := imbuf.WholeFit(header.info, want)
		if ok && c.entries[keyOf(src, fit)] != nil {
			return fit, true
		}
	}

	want.Fit += imbuf.FitWhole

	return want, true
}

// Peek returns published pixels or the fit still waiting for its first publication.
func (c *Store) Peek(src string, target imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
	e := c.entries[keyOf(src, target)]
	if e == nil {
		return nil, imbuf.ImageFit{}
	}

	if e.ib == nil {
		return nil, target
	}

	c.touch(e)

	return e.ib, imbuf.ImageFit{}
}

// Lookup may return retained pixels alongside a request to replace them.
func (c *Store) Lookup(src string, target imbuf.ImageFit, info imbuf.ImageInfo) (*imbuf.ImBuf, *Request) {
	if src == "" {
		return nil, nil
	}

	if c.entries == nil {
		c.entries = map[key]*entry{}
		c.headers = map[string]residentHeader{}
	}

	cacheKey := keyOf(src, target)
	header := c.headers[src]
	e := c.entries[cacheKey]

	if e != nil {
		c.touch(e)

		resized := info.Width > 0 && (info.Width != e.width || info.Height != e.height)
		if !resized || e.requested == c.refresh || target.Fit >= imbuf.FitWhole {
			return e.ib, nil
		}
	} else {
		e = &entry{key: cacheKey, used: c.gen}

		c.entries[cacheKey] = e
		c.front(e)

		header.refs++
	}

	if info.Width > 0 {
		header.info = info
		header.refresh = c.refresh
	}

	c.headers[src] = header

	req := &Request{entry: e, target: target, refresh: c.refresh}

	e.requested = c.refresh
	e.width, e.height = info.Width, info.Height
	e.pending++

	c.stats.Pending++

	return e.ib, req
}

// Complete queues the result unless Reset discarded the request during decoding.
func (c *Store) Complete(req *Request) bool {
	e := req.entry
	if c.entries[e.key] != e {
		return false
	}

	c.stats.DecodeTime += req.duration

	c.done = append(c.done, req)

	return true
}

// Poll reports first publications, replacements and final failures under the caller's lock.
func (c *Store) Poll(changed func(string, imbuf.ImageFit, *imbuf.ImBuf, *imbuf.ImBuf)) int {
	done := c.done

	c.done = nil

	for _, req := range done {
		e := req.entry

		e.pending--

		c.stats.Pending--

		if req.ib != nil {
			c.stats.Decoded++

			original := e.target
			if original.Fit >= imbuf.FitWhole && req.target.Fit < imbuf.FitWhole {
				e = c.rekey(e, req.target)
			}

			old := e.ib
			c.publish(e, req)

			if original != e.target {
				changed(e.source, original, nil, e.ib)
			}

			if old != e.ib {
				changed(e.source, e.target, old, e.ib)
			}

			continue
		}

		c.stats.Failed++
		if e.ib == nil && e.pending == 0 {
			c.free(e)
			changed(e.source, e.target, nil, nil)
		} else if req.refresh == e.requested {
			e.requested = e.refresh
			e.width, e.height = 0, 0

			if e.ib != nil {
				e.width, e.height = e.ib.SrcX, e.ib.SrcY
			}
		}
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

		if e.pending == 0 && !visible(e.source, e.ib) {
			c.free(e)

			c.stats.Evicted++
		}

		e = prev
	}
}

// Clear drops settled entries, keeping in-flight requests.
func (c *Store) Clear() {
	c.refresh++

	for e := c.lruTail; e != nil; {
		prev := e.prev
		if e.pending == 0 {
			c.free(e)
		} else {
			c.stats.Bytes -= e.bytes

			e.ib, e.bytes = nil, 0
		}

		e = prev
	}
}

// Reset discards all entries, requests and statistics, preserving the budget.
func (c *Store) Reset() {
	*c = Store{budget: c.budget, configured: c.configured}
}

func (c *Store) publish(e *entry, req *Request) {
	c.touch(e)

	if e.ib != nil && e.refresh >= req.refresh {
		return
	}

	c.stats.Bytes -= e.bytes

	e.ib, e.refresh, e.bytes = req.ib, req.refresh, int64(req.ib.Size)
	if e.pending == 0 {
		e.width, e.height = req.ib.SrcX, req.ib.SrcY
	}

	c.stats.Bytes += e.bytes

	header := c.headers[e.source]
	if req.refresh < header.refresh {
		return
	}

	if req.info.Width > 0 && req.info.Height > 0 {
		header.info = req.info
	} else if header.refresh < req.refresh || header.info.Width == 0 || header.info.Height == 0 {
		header.info = imbuf.ImageInfo{
			Format: req.ib.FType, Width: req.ib.SrcX, Height: req.ib.SrcY,
			Frames: req.ib.Frames, Flags: req.ib.SrcFlags,
		}
	}

	header.refresh = req.refresh
	c.headers[e.source] = header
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
