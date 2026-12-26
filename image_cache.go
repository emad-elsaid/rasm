// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"
	"slices"
	"sync"
	"time"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/internal/imagecache"
)

// ImageCache owns decoded images, animation playback and redraw subscriptions. Its zero value is ready to use.
type ImageCache struct {
	mu        sync.Mutex
	store     imagecache.Store
	decoders  imbuf.Decoders
	epoch     *byte // Unique refresh token without retaining the cache in a widget.
	decode    func(string, imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit)
	sources   map[string]*imageSource
	timed     map[*TimedImage][]imageDamage
	notify    func(any)
	notifyArg any
}

// NewImageCache selects specialized codecs for an isolated cache with a 256 MiB budget.
func NewImageCache(codecs ...imbuf.Decoder) *ImageCache {
	return &ImageCache{decoders: imbuf.NewDecoders(codecs...)}
}

// SetBudget sets the eviction threshold in bytes, treating negative values as zero.
func (c *ImageCache) SetBudget(bytes int64) {
	c.mu.Lock()
	c.store.SetBudget(bytes)
	c.mu.Unlock()
}

// SetNotify registers a callback that may call Poll when results are ready.
func (c *ImageCache) SetNotify(fn func(any), data any) {
	c.mu.Lock()

	c.notify, c.notifyArg = fn, data
	c.mu.Unlock()
}

// Stats returns current usage and cumulative decode counters.
func (c *ImageCache) Stats() ImageCacheStats {
	c.mu.Lock()
	defer c.mu.Unlock()

	return ImageCacheStats(c.store.Stats())
}

// Info probes the source on first use and caches its header.
func (c *ImageCache) Info(src string) (imbuf.ImageInfo, bool) {
	return c.probe(src, nil)
}

// Poll publishes completed requests and returns their count.
func (c *ImageCache) Poll() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.store.Poll(func(path string, info imbuf.ImageInfo) {
		if s := c.sourceLocked(path); s.state <= 0 {
			s.info, s.state = info, 1
		}
	})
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

		return slices.ContainsFunc(s.waiters, func(view imageDamage) bool {
			return view.key == ib.Key
		})
	})
}

// Whole computes the whole-image target, deferring sizing until the header is available.
func (c *ImageCache) Whole(src string, want imbuf.ImageFit) (imbuf.ImageFit, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.wholeLocked(src, want)
}

// Get starts a synchronous decode on a miss and returns nil until Poll.
func (c *ImageCache) Get(src string, target imbuf.ImageFit) *imbuf.ImBuf {
	return c.cached(src, nil, target)
}

// Scaled requests a whole-image fit and may return nil, true while pending.
func (c *ImageCache) Scaled(src string, want imbuf.ImageFit) (*imbuf.ImBuf, bool) {
	c.mu.Lock()

	whole, ok := c.wholeLocked(src, want)
	if !ok {
		c.mu.Unlock()

		return nil, false
	}

	ib, req := c.store.Lookup(src, whole)
	c.mu.Unlock()
	c.run(req, nil)

	return ib, true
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

	c.epoch = new(byte)
	c.store.Clear()

	var views []imageDamage

	for _, s := range c.sources {
		views = append(views, s.waiters...)
	}

	c.sources = nil
	c.mu.Unlock()
	queueImageViews(views)
}

// Exit discards requests, playback state and statistics while retaining configuration.
func (c *ImageCache) Exit() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.epoch = new(byte)
	c.store.Reset()

	c.sources = nil

	for v := range c.timed {
		v.forgetCache(c)
	}

	c.timed = nil
}

// Tick advances visible animations and damages changed rectangles.
func (c *ImageCache) Tick() bool {
	return c.tickVisible(nil)
}

func (c *ImageCache) cached(src string, data []byte, target imbuf.ImageFit) *imbuf.ImBuf {
	c.mu.Lock()

	ib, req := c.store.Lookup(src, target)
	c.mu.Unlock()
	c.run(req, data)

	return ib
}

func (c *ImageCache) run(req *imagecache.Request, data []byte) {
	if req == nil {
		return
	}

	req.Decode(&c.decoders, data, c.decode)
	c.mu.Lock()

	ready := c.store.Complete(req)
	fn, arg := c.notify, c.notifyArg
	c.mu.Unlock()

	if ready && fn != nil {
		fn(arg)
	}
}

func (c *ImageCache) source(src string) *imageSource {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.sourceLocked(src)
}

func (c *ImageCache) sourceLocked(src string) *imageSource {
	if src == "" {
		return nil
	}

	if c.sources == nil {
		c.sources = map[string]*imageSource{}
	}

	s := c.sources[src]
	if s == nil {
		s = &imageSource{path: src}
		c.sources[src] = s
	}

	return s
}

// sourceInfo probes the header once; the file is read outside c.mu.
func (c *ImageCache) sourceInfo(s *imageSource, data []byte) (imbuf.ImageInfo, bool) {
	c.mu.Lock()

	if s.state != 0 {
		info, ok := s.info, s.state > 0
		c.mu.Unlock()

		return info, ok
	}

	c.mu.Unlock()

	var (
		i  imbuf.ImageInfo
		ok bool
	)

	if data != nil {
		i, ok = c.decoders.Probe(data)
	} else {
		i, ok = c.decoders.ProbeFile(s.path)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if s.state == 0 {
		if ok {
			s.info = i
			s.state = 1
		} else {
			s.state = -1
		}
	}

	return s.info, s.state > 0
}

func (c *ImageCache) probe(src string, data []byte) (imbuf.ImageInfo, bool) {
	s := c.source(src)
	if s == nil {
		return imbuf.ImageInfo{}, false
	}

	return c.sourceInfo(s, data)
}

func (c *ImageCache) wholeLocked(src string, want imbuf.ImageFit) (imbuf.ImageFit, bool) {
	if src == "" {
		return imbuf.ImageFit{}, false
	}

	s := c.sourceLocked(src)
	if s.state <= 0 {
		w := want

		w.Fit += imbuf.FitWhole

		return w, true
	}

	return imbuf.WholeFit(s.info, want)
}

func (c *ImageCache) sourceAnim(s *imageSource, data []byte) *imbuf.Anim {
	c.mu.Lock()

	for !s.animChecked && s.animLoading != nil {
		ch := s.animLoading
		c.mu.Unlock()
		<-ch // same source only: wait for its single loader
		c.mu.Lock()
	}

	if s.animChecked {
		a := s.anim
		c.mu.Unlock()

		return a
	}

	s.animLoading = make(chan struct{})

	w, h := max(1, s.info.Width), max(1, s.info.Height)
	c.mu.Unlock()

	var (
		a     *imbuf.Anim
		first *imbuf.ImBuf
		delay time.Duration
	)

	if data == nil {
		data, _ = imbuf.ReadFileLimit(nil, s.path, 0)
	}

	if data != nil {
		if an, err := c.decoders.OpenAnim(data, w, h); err == nil {
			a = an
			first, delay = a.Next()
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	s.animChecked = true
	s.anim = a

	if first != nil {
		s.animFrame = first
		s.animDue = time.Now().Add(animDelay(delay))
	}

	close(s.animLoading)

	s.animLoading = nil

	return a
}

// animFrame reads the current animation frame under the lock shared with Tick.
func (c *ImageCache) animFrame(src string, data []byte) *imbuf.ImBuf {
	s := c.source(src)
	if s == nil || c.sourceAnim(s, data) == nil {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	return s.animFrame
}

func (c *ImageCache) dropViews(ctx *Context, rect image.Rectangle, all bool) {
	covered := func(view imageDamage) bool {
		return view.ctx == ctx && (all || view.rect.In(rect))
	}

	for _, s := range c.sources {
		s.waiters = slices.DeleteFunc(s.waiters, covered)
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

	for _, s := range c.sources {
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
