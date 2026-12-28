// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"container/list"
	"errors"
	"image"
	"slices"
	"sync"
	"time"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/internal/imagecache"
)

const idleSourceLimit = 256

type imageEpoch struct {
	lifetime *byte
	refresh  uint64
}

// ImageCache owns decoded images, animation playback and redraw subscriptions. Its zero value is ready to use.
type ImageCache struct {
	mu         sync.Mutex
	store      imagecache.Store
	decoders   imbuf.Decoders
	epoch      imageEpoch
	decode     func(string, imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit)
	sources    map[string]*imageSource
	idle       list.List
	idleBytes  int64
	active     []*imageSource
	heldPixels map[gpu.PixmapKey]*imageHold
	timed      map[*TimedImage][]imageDamage
	notify     func()
}

// NewImageCache selects specialized codecs for an isolated cache with a 256 MiB budget.
func NewImageCache(codecs ...imbuf.Decoder) *ImageCache {
	return &ImageCache{decoders: imbuf.NewDecoders(codecs...)}
}

// SetBudget sets the eviction threshold in bytes, treating negative values as zero.
func (c *ImageCache) SetBudget(bytes int64) {
	c.mu.Lock()
	c.store.SetBudget(bytes)
	c.trimPlayback()
	c.mu.Unlock()
}

// SetNotify registers a callback that may call Poll when results are ready.
func (c *ImageCache) SetNotify(fn func()) {
	c.mu.Lock()

	c.notify = fn
	c.mu.Unlock()
}

// Stats returns current usage and cumulative decode counters.
func (c *ImageCache) Stats() ImageCacheStats {
	c.mu.Lock()
	defer c.mu.Unlock()

	st := c.store.Stats()

	return ImageCacheStats{
		Bytes: st.Bytes + c.idleBytes, Budget: st.Budget, Entries: st.Entries, Sources: len(c.sources),
		Pending: st.Pending, Decoded: st.Decoded, Failed: st.Failed,
		Evicted: st.Evicted, DecodeTime: st.DecodeTime,
	}
}

// Info caches successful headers and retries failed probes on the next call.
func (c *ImageCache) Info(src string) (imbuf.ImageInfo, bool) {
	return c.probe(src, nil)
}

// Poll publishes completed requests and returns their count.
func (c *ImageCache) Poll() int {
	var damage []imageDamage

	c.mu.Lock()

	n := c.store.Poll(func(src string, fit imbuf.ImageFit, old, next *imbuf.ImBuf) {
		s := c.sources[src]
		if s == nil || fit.BoxW <= 0 {
			return
		}

		if next == nil {
			c.failFit(s, fit)

			return
		}

		if old != nil {
			if hold := c.heldPixels[old.Key]; hold != nil {
				delete(c.heldPixels, old.Key)

				hold.key = next.Key
				c.heldPixels[next.Key] = hold
			}
		}

		for i, view := range s.waiters {
			if view.pending == fit || c.resolvedFit(src, view.pending) == fit || (old != nil && view.key == old.Key) {
				s.waiters[i].key = next.Key
				s.waiters[i].pending = imbuf.ImageFit{}

				damage = append(damage, view)
			}
		}
	})
	c.trimPlayback()
	c.mu.Unlock()
	queueImageViews(damage)

	return n
}

// FrameBegin advances the generation and evicts unused images over budget.
func (c *ImageCache) FrameBegin() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.store.FrameBegin(func(source string, ib *imbuf.ImBuf) bool {
		s := c.sources[source]
		if s == nil || ib == nil {
			return false
		}

		return c.heldPixels[ib.Key] != nil || slices.ContainsFunc(s.waiters, func(view imageDamage) bool {
			return view.key == ib.Key
		})
	})
	c.trimPlayback()
}

// Whole computes the whole-image target, deferring sizing until the header is available.
func (c *ImageCache) Whole(src string, want imbuf.ImageFit) (imbuf.ImageFit, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.store.Whole(src, c.headerLocked(src), want)
}

// Get starts a synchronous decode on a miss and returns nil until Poll.
func (c *ImageCache) Get(src string, target imbuf.ImageFit) *imbuf.ImBuf {
	return c.cached(src, nil, target)
}

// Scaled requests a whole-image fit and may return nil, true while pending.
func (c *ImageCache) Scaled(src string, want imbuf.ImageFit) (*imbuf.ImBuf, bool) {
	ib, req, ok := c.lookupWhole(&imageSubscription{source: src, want: want})
	c.run(req, nil)

	return ib, ok
}

// Prefetch requests a decode, preferring a reusable whole image.
func (c *ImageCache) Prefetch(src string, target imbuf.ImageFit) {
	if _, ok := c.Scaled(src, target); !ok {
		c.Get(src, target)
	}
}

// Clear drops settled entries, cached headers and animation frames.
func (c *ImageCache) Clear() {
	c.mu.Lock()

	c.epoch = imageEpoch{lifetime: c.epoch.lifetime, refresh: c.epoch.refresh + 1}
	c.store.Clear()

	var views []imageDamage

	for _, s := range c.active {
		views = append(views, s.waiters...)
	}

	c.resetSources()
	c.mu.Unlock()
	queueImageViews(views)
}

// Exit discards requests, playback state and statistics while retaining configuration.
func (c *ImageCache) Exit() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.epoch = imageEpoch{lifetime: new(byte)}
	c.store.Reset()

	c.resetSources()

	for v := range c.timed {
		v.forgetCache(c)
	}

	c.timed = nil
}

// Tick advances visible animations and damages changed rectangles.
func (c *ImageCache) Tick() bool {
	return c.tickVisible(nil)
}

func (c *ImageCache) failFit(s *imageSource, fit imbuf.ImageFit) {
	_, pending := c.store.Peek(s.path, c.resolvedFit(s.path, fit))
	if pending.BoxW > 0 {
		for i, view := range s.waiters {
			if view.pending == fit {
				s.waiters[i].pending = pending
			}
		}

		return
	}

	s.waiters = slices.DeleteFunc(s.waiters, func(view imageDamage) bool { return view.pending == fit })
	if s.idle == nil {
		c.retainIdle(s)
	}
}

func (c *ImageCache) resolvedFit(src string, pending imbuf.ImageFit) imbuf.ImageFit {
	if pending.Fit < imbuf.FitWhole {
		return pending
	}

	pending.Fit -= imbuf.FitWhole

	fit, _ := c.store.Whole(src, c.headerLocked(src), pending)

	return fit
}

func (c *ImageCache) currentEpoch() imageEpoch {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.epoch.lifetime == nil {
		c.epoch.lifetime = new(byte)
	}

	return c.epoch
}

func (c *ImageCache) resetSources() {
	c.sources = nil
	c.active = nil
	c.idle.Init()

	c.idleBytes = 0
}

func (c *ImageCache) lookupWhole(sub *imageSubscription) (*imbuf.ImBuf, *imagecache.Request, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if sub.epoch.lifetime != nil && sub.epoch != c.epoch {
		return nil, nil, false
	}

	info := c.headerLocked(sub.source)
	whole, ok := c.store.Whole(sub.source, info, sub.want)

	if !ok {
		return nil, nil, false
	}

	sub.fit = whole

	ib, req := c.store.Lookup(sub.source, whole, info)

	return ib, req, true
}

func (c *ImageCache) cached(src string, data []byte, target imbuf.ImageFit) *imbuf.ImBuf {
	c.mu.Lock()

	ib, req := c.store.Lookup(src, target, c.headerLocked(src))
	c.mu.Unlock()
	c.run(req, data)

	return ib
}

func (c *ImageCache) run(req *imagecache.Request, data []byte) bool {
	if req == nil {
		return true
	}

	decoded := req.Decode(&c.decoders, data, c.decode)
	c.mu.Lock()

	ready := c.store.Complete(req)
	fn := c.notify
	c.mu.Unlock()

	if ready && fn != nil {
		fn()
	}

	return decoded
}

func (c *ImageCache) newSource(src string) *imageSource {
	if c.sources == nil {
		c.sources = map[string]*imageSource{}
	}

	s := &imageSource{path: src}

	c.sources[src] = s

	return s
}

// source refreshes the recency of an existing source under c.mu.
func (c *ImageCache) source(src string) *imageSource {
	s := c.sources[src]
	if s != nil && s.idle != nil {
		c.idle.MoveToFront(s.idle)
	}

	return s
}

func (c *ImageCache) pin(src string) *imageSource {
	s := c.sources[src]
	switch {
	case s == nil:
		s = c.newSource(src)
	case s.idle == nil:
		return s
	default:
		c.idle.Remove(s.idle)

		c.idleBytes -= s.playbackBytes()

		s.idle = nil
	}

	s.slot = len(c.active)
	c.active = append(c.active, s)

	return s
}

func (c *ImageCache) retainIdle(s *imageSource) {
	if c.sources[s.path] != s || s.animLoading != nil || s.animStep || len(s.waiters) > 0 {
		return
	}

	if s.holds > 0 {
		return
	}

	last := len(c.active) - 1

	c.active[s.slot] = c.active[last]
	c.active[s.slot].slot = s.slot
	c.active[last] = nil
	c.active = c.active[:last]

	if s.info.Width == 0 && !s.animChecked {
		delete(c.sources, s.path)

		return
	}

	s.idle = c.idle.PushFront(s)

	c.idleBytes += s.playbackBytes()
	c.trimPlayback()

	if c.idle.Len() > idleSourceLimit {
		old, _ := c.idle.Remove(c.idle.Back()).(*imageSource)

		c.idleBytes -= old.playbackBytes()
		delete(c.sources, old.path)
	}
}

func (c *ImageCache) trimPlayback() {
	st := c.store.Stats()
	limit := max(0, st.Budget-c.store.ChargedBytes())

	for e := c.idle.Back(); e != nil && c.idleBytes > limit; {
		prev := e.Prev()
		s, _ := e.Value.(*imageSource)

		if s.anim != nil {
			c.idleBytes -= s.playbackBytes()

			s.anim, s.animFrame, s.animChecked = nil, nil, false

			if s.info.Width == 0 {
				c.idle.Remove(e)
				delete(c.sources, s.path)
			}
		}

		e = prev
	}
}

func (c *ImageCache) headerLocked(src string) imbuf.ImageInfo {
	if s := c.source(src); s != nil && s.info.Width > 0 {
		return s.info
	}

	return c.store.CurrentInfo(src)
}

func (c *ImageCache) probe(src string, data []byte) (imbuf.ImageInfo, bool) {
	return c.probeAt(src, data, c.currentEpoch())
}

func (c *ImageCache) probeAt(src string, data []byte, epoch imageEpoch) (imbuf.ImageInfo, bool) {
	if src == "" {
		return imbuf.ImageInfo{}, false
	}

	c.mu.Lock()

	if epoch != c.epoch {
		c.mu.Unlock()

		return imbuf.ImageInfo{}, false
	}

	if info := c.headerLocked(src); info.Width > 0 {
		c.mu.Unlock()

		return info, true
	}

	c.mu.Unlock()

	var (
		i  imbuf.ImageInfo
		ok bool
	)

	if data != nil {
		i, ok = c.decoders.Probe(data)
	} else {
		i, ok = c.decoders.ProbeFile(src)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if !ok || epoch != c.epoch {
		return imbuf.ImageInfo{}, false
	}

	s := c.pin(src)
	if s.info.Width == 0 {
		s.info = i
	}

	c.retainIdle(s)

	return s.info, true
}

func (c *ImageCache) peekWhole(src string, want imbuf.ImageFit) *imbuf.ImBuf {
	c.mu.Lock()
	defer c.mu.Unlock()

	ib, _, _ := c.peekWholeLocked(imageSubscription{source: src, want: want, epoch: c.epoch})

	return ib
}

func (c *ImageCache) peekWholeLocked(sub imageSubscription) (*imbuf.ImBuf, imbuf.ImageFit, bool) {
	if sub.epoch != c.epoch {
		return nil, imbuf.ImageFit{}, false
	}

	whole, ok := c.store.Whole(sub.source, c.headerLocked(sub.source), sub.want)
	if !ok {
		return nil, imbuf.ImageFit{}, false
	}

	ib, pending := c.store.Peek(sub.source, whole)
	if ib != nil || whole == sub.fit {
		return ib, pending, false
	}

	// A header probe resolves sizing before Poll rekeys a deferred request.
	if sub.fit.Fit >= imbuf.FitWhole {
		if _, deferred := c.store.Peek(sub.source, sub.fit); deferred.BoxW > 0 {
			return nil, deferred, false
		}
	}

	return nil, pending, pending.BoxW == 0 && whole.Fit < imbuf.FitWhole
}

func (c *ImageCache) openAnim(src string, data []byte, w, h int) (*imbuf.Anim, bool) {
	if data == nil {
		data, _ = imbuf.ReadFileLimit(nil, src, 0)
	}

	a, err := c.decoders.OpenAnim(data, w, h)
	if errors.Is(err, imbuf.ErrNotAnimation) {
		_, still := c.decoders.Probe(data)

		return nil, still
	}

	return a, a != nil
}

func (c *ImageCache) animFrameAt(ctx *Context, src string, data []byte, epoch imageEpoch) *imbuf.ImBuf {
	c.mu.Lock()

	if src == "" || epoch != c.epoch {
		c.mu.Unlock()

		return nil
	}

	s := c.pin(src)
	for !s.animChecked && s.animLoading != nil {
		ch := s.animLoading
		s.holds++
		c.mu.Unlock()
		<-ch // same source only: wait for its single loader
		c.mu.Lock()

		s.holds--
	}

	if ctx != nil && ctx.imagePass.cache == c && c.sources[src] == s {
		ctx.imagePass.hold(s)
	}

	if s.animChecked || c.sources[src] != s {
		frame := s.animFrame
		c.retainIdle(s)
		c.mu.Unlock()

		return frame
	}

	s.animLoading = make(chan struct{})

	w, h := s.info.Width, s.info.Height
	c.mu.Unlock()

	a, checked := c.openAnim(src, data, w, h)
	first, delay := a.Next()

	c.mu.Lock()
	defer c.mu.Unlock()

	close(s.animLoading)

	s.animLoading = nil
	if c.sources[src] != s {
		return nil
	}

	s.animChecked = checked
	s.anim = a

	if first != nil {
		s.animFrame = first
		s.animDue = time.Now().Add(animDelay(delay))
	}

	c.retainIdle(s)

	return first
}

func (c *ImageCache) dropViews(ctx *Context, rect image.Rectangle, all bool) {
	covered := func(view imageDamage) bool {
		return view.ctx == ctx && (all || view.rect.In(rect))
	}

	for _, s := range slices.Backward(c.active) {
		before := len(s.waiters)

		s.waiters = slices.DeleteFunc(s.waiters, func(view imageDamage) bool {
			if !covered(view) {
				return false
			}

			if ctx.imagePass.cache == c {
				ctx.imagePass.holdPixels(view.key)
			}

			return true
		})

		if before == len(s.waiters) {
			continue
		}

		if ctx.imagePass.cache == c {
			ctx.imagePass.hold(s)
		} else {
			c.retainIdle(s)
		}
	}

	for v, views := range c.timed {
		views = slices.DeleteFunc(views, covered)
		if len(views) == 0 {
			delete(c.timed, v)
			v.forgetCache(c)
		} else {
			c.timed[v] = views
		}
	}
}

func (c *ImageCache) tickVisible(ctx *Context) bool {
	if ctx != nil && !ctx.AnimationsEnabled() { // reduced motion: animations hold their frame
		return false
	}

	now := time.Now()

	timed, due := c.visibleFramesDue(ctx, now)

	for _, v := range timed {
		if v.due(now) {
			v.Advance(now)
		}
	}

	changed := len(timed) > 0

	var damage []imageDamage

	for _, s := range due {
		ib, delay := s.anim.Next() // the animStep flag makes this the only stepper

		c.mu.Lock()

		s.animStep = false
		if c.sources[s.path] != s {
			c.mu.Unlock()

			continue
		}

		if ib != nil {
			s.animFrame = ib
			s.animDue = now.Add(animDelay(delay))
			damage = append(damage, s.waiters...)
			changed = true
		} else {
			s.animDue = now.Add(100 * time.Millisecond)
		}

		c.retainIdle(s)
		c.mu.Unlock()
	}

	for _, view := range damage {
		if view.ctx.AnimationsEnabled() {
			view.ctx.queueImageDamage(view.rect)
		}
	}

	return changed
}

func (c *ImageCache) visibleFramesDue(ctx *Context, now time.Time) ([]*TimedImage, []*imageSource) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var timed []*TimedImage

	for v, views := range c.timed {
		if v.due(now) && imageVisibleIn(views, ctx) {
			timed = append(timed, v)
		}
	}

	var due []*imageSource

	for _, s := range c.active {
		if s.anim == nil || s.animFrame == nil || s.animStep {
			continue
		}

		if !imageVisibleIn(s.waiters, ctx) {
			continue
		}

		if now.Before(s.animDue) {
			continue
		}

		s.animStep = true
		due = append(due, s)
	}

	return timed, due
}
