// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/internal/imagecache"
)

// ImageCacheStats summarizes memory use, pending requests and decode activity.
type ImageCacheStats imagecache.Stats

type imageSource struct {
	path  string
	state int // 0 unknown, 1 read, -1 not an image
	info  imbuf.ImageInfo

	anim        *imbuf.Anim // GIF / animated WebP (nil: still)
	animFrame   *imbuf.ImBuf
	animDue     time.Duration // when the next frame is due
	animChecked bool
	animLoading chan struct{} // closed when the one loader is done
	animStep    bool          // a tick is decoding its next frame

	waiters []imageDamage
}

// ImageCache owns decoded images, animation playback and redraw subscriptions. Its zero value is ready to use.
type ImageCache struct {
	mu        sync.Mutex
	store     imagecache.Store
	epoch     *byte // Unique refresh token without retaining the cache in a widget.
	decode    func(string, imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit)
	sources   map[string]*imageSource
	timed     map[*TimedImage][]imageDamage
	notify    func(any)
	notifyArg any
}

// shared: package functions and contexts without an explicit cache use the same images.
var imageCache = NewImageCache()

// NewImageCache returns an isolated cache with a 256 MiB budget.
func NewImageCache() *ImageCache {
	return &ImageCache{}
}

// ImageCache returns the context's cache or the shared default for nil or unconfigured contexts.
func (ctx *Context) ImageCache() *ImageCache {
	if ctx != nil && ctx.images != nil {
		return ctx.images
	}

	return imageCache
}

// SetImageCache detaches old subscriptions and selects a new cache, or the shared default for nil.
func (ctx *Context) SetImageCache(cache *ImageCache) {
	if cache == imageCache {
		cache = nil
	}

	if ctx.images == cache {
		return
	}

	imageForgetContext(ctx)

	ctx.images = cache
	ctx.LayoutDirty = true
	ctx.FullDirty = true

	if ctx.Host != nil {
		ctx.Request()
	}
}

// SetImageBudget sets the cache budget in bytes, treating negative values as zero.
func SetImageBudget(bytes int64) {
	imageCache.SetBudget(bytes)
}

// SetImageNotify registers a callback that may call ImagePoll when results are ready.
func SetImageNotify(fn func(any), data any) {
	imageCache.SetNotify(fn, data)
}

// ImageStats returns a snapshot of shared image cache usage and activity.
func ImageStats() ImageCacheStats {
	return imageCache.Stats()
}

// ImageProbeFile reads image metadata from a file without decoding its pixels.
func ImageProbeFile(path string) (imbuf.ImageInfo, bool) {
	return imbuf.ProbeFile(path)
}

// ImageInfo returns cached header information, probing the source on first use.
func ImageInfo(src string) (imbuf.ImageInfo, bool) {
	return imageCache.Info(src)
}

// ImagePoll applies completed requests to the cache and returns the number processed.
func ImagePoll() int {
	return imageCache.Poll()
}

// ImageFrameBegin advances the cache generation for a new frame.
func ImageFrameBegin() {
	imageCache.FrameBegin()
}

// ImageCacheWhole computes a whole-image target, deferring sizing if the header is unknown.
func ImageCacheWhole(src string, want imbuf.ImageFit) (imbuf.ImageFit, bool) {
	return imageCache.Whole(src, want)
}

// ImageCacheGet returns a cached image or starts a synchronous decode and returns nil until ImagePoll.
func ImageCacheGet(src string, target imbuf.ImageFit) *imbuf.ImBuf {
	return imageCache.Get(src, target)
}

// ImageCacheScaled requests a whole-image fit and may return nil, true while the result is pending.
func ImageCacheScaled(src string, want imbuf.ImageFit) (*imbuf.ImBuf, bool) {
	return imageCache.Scaled(src, want)
}

// ImageCachePrefetch requests a decode for target, preferring a reusable whole image.
func ImageCachePrefetch(src string, target imbuf.ImageFit) {
	imageCache.Prefetch(src, target)
}

// ClearImageCache drops entries without pending requests.
func ClearImageCache() {
	imageCache.Clear()
}

// ImageExit discards pending requests and resets the image cache.
func ImageExit() {
	imageCache.Exit()
}

// ImagePrefetch requests a centered image for a box of w by h pixels.
func ImagePrefetch(src string, w, h, fit int) {
	t := imbuf.ImageFit{Fit: fit, BoxW: w, BoxH: h, PosX: 0.5, PosY: 0.5}
	ImageCachePrefetch(src, t)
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
	c.store.FrameBegin()
	c.mu.Unlock()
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

	decode := c.decode
	if decode == nil {
		decode = imagecache.DecodeFile
	}

	req.Decode(data, decode)
	c.mu.Lock()

	ready := c.store.Complete(req)
	fn, arg := c.notify, c.notifyArg
	c.mu.Unlock()

	if ready && fn != nil {
		fn(arg)
	}
}

func imageSourceGet(src string) *imageSource {
	return imageCache.source(src)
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
		i, ok = imbuf.Probe(data)
	} else {
		i, ok = imbuf.ProbeFile(s.path)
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
		data, _ = imagecache.ReadFile(nil, s.path)
	}

	if data != nil {
		if an, err := imbuf.OpenAnim(data, w, h); err == nil {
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
		s.animDue = Now() + animDelay(delay)
	}

	close(s.animLoading)

	s.animLoading = nil

	return a
}

// animFrame reads the current animation frame under the lock shared with ImageTick.
func (c *ImageCache) animFrame(src string, data []byte) *imbuf.ImBuf {
	s := c.source(src)
	if s == nil || c.sourceAnim(s, data) == nil {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	return s.animFrame
}

func animDelay(delay time.Duration) time.Duration {
	if delay <= 0 {
		return 100 * time.Millisecond // Keep animations moving even when a frame specifies no delay.
	}

	return delay
}

// imageForgetContext removes waiters so a freed context cannot receive redraw requests.
func imageForgetContext(ctx *Context) {
	c := ctx.ImageCache()
	c.mu.Lock()
	defer c.mu.Unlock()

	c.dropViews(ctx, Rect{}, true)
}

// TimedImage shares a changing frame and its redraw subscriptions across widgets on one UI goroutine.
type TimedImage struct {
	Frame    *imbuf.ImBuf        // Borrowed pixels, or nil to display the fallback.
	Prepare  func()              // Called before drawing to load the frame and schedule its successor.
	Deadline time.Duration       // Next advance in Now units, or zero to stop.
	Advance  func(time.Duration) // Updates the frame and calls Invalidate when due.

	fallback imageFile
	viewMu   sync.Mutex
	caches   map[*ImageCache]struct{}
}

// SetFallbackFS selects a still image from fsys, or disk if nil, while Frame is nil.
func (v *TimedImage) SetFallbackFS(fsys fs.FS, path string) {
	v.fallback = newImageFile(fsys, path)
	v.Invalidate()
}

// Size returns the current frame or fallback dimensions using the shared cache.
func (v *TimedImage) Size() (int, int, bool) {
	return v.frameSize(imageCache)
}

func imageNoteTimed(ctx *Context, v *TimedImage, rect Rect) {
	if ctx == nil || v == nil {
		return
	}

	c := ctx.ImageCache()
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.timed == nil {
		c.timed = make(map[*TimedImage][]imageDamage)
	}

	views := c.timed[v]
	if len(views) == 0 {
		v.noteCache(c)
	}

	view := imageDamage{ctx, rect}
	if !slices.Contains(views, view) {
		c.timed[v] = append(views, view)
	}
}

// A redraw replaces the waiters it fully covers.
func imagePassBegin(ctx *Context, rect Rect) {
	c := ctx.ImageCache()
	c.mu.Lock()
	defer c.mu.Unlock()

	c.dropViews(ctx, rect, ctx.FullDirty)
}

func (c *ImageCache) dropViews(ctx *Context, rect Rect, all bool) {
	covered := func(view imageDamage) bool {
		return view.ctx == ctx && (all || rectUnion(view.rect, rect) == rect)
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

// Invalidate requests a redraw of every visible copy across image caches.
func (v *TimedImage) Invalidate() {
	v.viewMu.Lock()

	caches := slices.Collect(maps.Keys(v.caches))
	v.viewMu.Unlock()

	var damage []imageDamage

	for _, c := range caches {
		c.mu.Lock()

		damage = append(damage, c.timed[v]...)
		c.mu.Unlock()
	}

	queueImageViews(damage)
}

func imageVisibleIn(views []imageDamage, ctx *Context) bool {
	if ctx == nil {
		return len(views) > 0
	}

	return slices.ContainsFunc(views, func(view imageDamage) bool { return view.ctx == ctx })
}

func imageNextDue(ctx *Context) time.Duration {
	c := ctx.ImageCache()

	if !AnimationsEnabled() {
		return 0
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	var due time.Duration

	for v, views := range c.timed {
		if !imageVisibleIn(views, ctx) {
			continue
		}

		if d := v.Deadline; v.Advance != nil && d > 0 && (due == 0 || d < due) {
			due = d
		}
	}

	for _, s := range c.sources {
		if s.anim == nil || s.animFrame == nil || s.animDue <= 0 {
			continue
		}

		if !imageVisibleIn(s.waiters, ctx) {
			continue
		}

		if due == 0 || s.animDue < due {
			due = s.animDue
		}
	}

	return due
}

// imageNoteWaiter records that the context drew this source.
func imageNoteWaiter(ctx *Context, source string, rect Rect) {
	if ctx == nil || source == "" || rect.Xmax <= rect.Xmin || rect.Ymax <= rect.Ymin {
		return
	}

	c := ctx.ImageCache()
	c.mu.Lock()
	defer c.mu.Unlock()

	s := c.sourceLocked(source)
	view := imageDamage{ctx, rect}

	if !slices.Contains(s.waiters, view) {
		s.waiters = append(s.waiters, view)
	}
}

type imageDamage struct {
	ctx  *Context
	rect Rect
}

// queueImageViews runs unlocked because host wakeups can reenter the cache.
func queueImageViews(views []imageDamage) {
	for _, view := range views {
		view.ctx.queueImageDamage(view.rect)
	}
}

// ImageTick advances visible animations, damages their rectangles and reports whether any frame changed.
func ImageTick() bool {
	return imageCache.Tick()
}

func tickImages(ctx *Context) bool {
	return ctx.ImageCache().tickVisible(ctx)
}

func (v *TimedImage) due(now time.Duration) bool {
	return v.Advance != nil && v.Deadline > 0 && v.Deadline <= now
}

func (c *ImageCache) tickVisible(ctx *Context) bool {
	if !AnimationsEnabled() { // reduced motion: animations hold their frame
		return false
	}

	now := Now()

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
			s.animDue = now + animDelay(delay)
			damage = append(damage, s.waiters...)
			changed = true
		} else {
			s.animDue = now + 100*time.Millisecond
		}

		c.mu.Unlock()
	}

	queueImageViews(damage)

	return changed
}

func (c *ImageCache) visibleFramesDue(ctx *Context, now time.Duration) ([]*TimedImage, []*imageSource) {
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

		if s.animDue > 0 && now < s.animDue {
			continue
		}

		s.animStep = true
		due = append(due, s)
	}

	return timed, due
}

func (v *TimedImage) frameSize(c *ImageCache) (int, int, bool) {
	if v.Frame != nil {
		return v.Frame.X, v.Frame.Y, true
	}

	if v.fallback.path != "" {
		if info, ok := c.probe(v.fallback.resolve(c)); ok {
			return info.Width, info.Height, true
		}
	}

	return 0, 0, false
}

func (v *TimedImage) noteCache(c *ImageCache) {
	v.viewMu.Lock()
	defer v.viewMu.Unlock()

	if v.caches == nil {
		v.caches = make(map[*ImageCache]struct{})
	}

	v.caches[c] = struct{}{}
}

func (v *TimedImage) forgetCache(c *ImageCache) {
	v.viewMu.Lock()
	delete(v.caches, c)
	v.viewMu.Unlock()
}

type imageFile struct {
	path string
	fsys fs.FS
	load func(*byte) (string, []byte)
}

func newImageFile(fsys fs.FS, path string) imageFile {
	f := imageFile{path: path, fsys: fsys}
	if fsys != nil && path != "" {
		var (
			mu    sync.Mutex
			epoch *byte
			key   string
			data  []byte
		)

		f.load = func(current *byte) (string, []byte) {
			mu.Lock()
			defer mu.Unlock()

			if epoch != current || key == "" {
				b, err := imagecache.ReadFile(fsys, path)
				if err != nil || len(b) == 0 {
					return "", nil
				}

				// Key by content so the shared cache never holds the widget's filesystem.
				key = fmt.Sprintf("\x00%x:%s", sha256.Sum256(b), path)
				data, epoch = b, current
			}

			return key, data
		}
	}

	return f
}

func (f imageFile) resolve(c *ImageCache) (string, []byte) {
	if f.load != nil {
		c.mu.Lock()

		epoch := c.epoch
		if epoch == nil {
			epoch = new(byte)
			c.epoch = epoch
		}

		c.mu.Unlock()

		return f.load(epoch)
	}

	return f.path, nil
}

const (
	_ = iota
	imageRefOwned
	imageRefBorrowed
	imageRefSource
	imageRefTimed
)

type imageRef struct {
	kind     int
	owned    *imbuf.ImBuf
	borrowed *imbuf.ImBuf
	source   imageFile
	timed    *TimedImage
}

// ImageData gives a widget an image source, fit mode and animation frame.
type ImageData struct {
	component
	ref        *imageRef
	ImageFit   int
	ImageFrame int
}

func nodeImageData(n *Base) *ImageData {
	if d, ok := n.owner().(interface{ imageState() *ImageData }); ok {
		return d.imageState()
	}

	return nil
}

func nodeImageRef(n *Base) *imageRef {
	if d := nodeImageData(n); d != nil {
		return d.ref
	}

	return nil
}

func samePixels(a, b []uint32) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

// SetImage copies straight RGBA pixels and premultiplies their color channels by alpha.
func (n *ImageData) SetImage(rgba []byte, w, h int) {
	if n == nil {
		return
	}

	if len(rgba) == 0 || w <= 0 || h <= 0 {
		n.SetImBuf(nil)

		return
	}

	fresh := imbuf.FromRGBA(rgba, w, h, 0)
	if fresh == nil {
		n.SetImBuf(nil)

		return
	}

	r := n.ref
	resized := r == nil || r.kind != imageRefOwned || r.owned == nil ||
		r.owned.X != w || r.owned.Y != h

	if resized {
		n.ref = &imageRef{kind: imageRefOwned, owned: fresh}
	} else if !samePixels(r.owned.Rect, fresh.Rect) {
		copy(r.owned.Rect, fresh.Rect)
		r.owned.Rekey()
	}

	if resized {
		Relayout(n.owner)
	}

	Invalidate(n.owner)
}

// SetImBuf borrows the image buffer without copying it.
func (n *ImageData) SetImBuf(ib *imbuf.ImBuf) {
	if n == nil {
		return
	}

	if ib == nil {
		n.ref = nil
	} else {
		n.ref = &imageRef{kind: imageRefBorrowed, borrowed: ib}
	}

	Relayout(n.owner)
	Invalidate(n.owner)
}

// SetImageSource selects a file and fit mode, clearing the image if src is empty.
func (n *ImageData) SetImageSource(src string, fit int) {
	n.SetImageSourceFS(nil, src, fit)
}

// SetImageSourceFS reads src from fsys, or from disk if fsys is nil.
func (n *ImageData) SetImageSourceFS(fsys fs.FS, src string, fit int) {
	if n == nil {
		return
	}

	if src == "" && fsys == nil {
		n.ref = nil
	} else {
		n.ref = &imageRef{kind: imageRefSource, source: newImageFile(fsys, src)}
	}

	n.ImageFit = fit
	Relayout(n.owner)
	Invalidate(n.owner)
}

// ImageFS returns the filesystem used by the node's image source.
func (n *ImageData) ImageFS() fs.FS {
	if n != nil && n.ref != nil {
		return n.ref.source.fsys
	}

	return nil
}

// SetImageFrame selects a one-based frame or resumes playback for nonpositive values.
func (n *ImageData) SetImageFrame(frame int) {
	if n == nil {
		return
	}

	if frame < 0 {
		frame = 0
	}

	if n.ImageFrame != frame {
		n.ImageFrame = frame
		Invalidate(n.owner)
	}
}

// SetTimedImage borrows an animated source or clears the image when src is nil.
func (n *ImageData) SetTimedImage(src *TimedImage, fit int) {
	if n == nil {
		return
	}

	if src == nil {
		n.ref = nil
	} else {
		n.ref = &imageRef{kind: imageRefTimed, timed: src}
	}

	n.ImageFit = fit
	Relayout(n.owner)
	Invalidate(n.owner)
}

// TimedImage returns the current timed source, or nil for other image types.
func (n *ImageData) TimedImage() *TimedImage {
	if n == nil || n.ref == nil {
		return nil
	}

	return n.ref.timed
}

// ImageSize returns the intrinsic dimensions in pixels and whether they are available.
func (n *ImageData) ImageSize() (w, h int, ok bool) {
	if n == nil || n.ref == nil {
		return 0, 0, false
	}

	c := n.owner.Ctx().ImageCache()
	r := n.ref

	switch r.kind {
	case imageRefOwned:
		if r.owned != nil {
			return r.owned.X, r.owned.Y, true
		}
	case imageRefBorrowed:
		if r.borrowed != nil {
			return r.borrowed.X, r.borrowed.Y, true
		}
	case imageRefSource:
		if info, ok := c.probe(r.source.resolve(c)); ok {
			return info.Width, info.Height, true
		}
	case imageRefTimed:
		if w, h, ok := r.timed.frameSize(c); ok {
			return w, h, true
		}
	}

	return 0, 0, false
}

func (n *ImageData) imageState() *ImageData {
	return n
}

func (r *imageRef) drawFrame(
	ctx *Context,
	bounds Rect,
	target imbuf.ImageFit,
	animate bool,
) (ib *imbuf.ImBuf, source string, cropped bool) {
	var file imageFile

	switch r.kind {
	case imageRefOwned:
		return r.owned, "", false
	case imageRefBorrowed:
		return r.borrowed, "", false
	case imageRefTimed:
		if r.timed == nil {
			return nil, "", false
		}

		imageNoteTimed(ctx, r.timed, bounds)

		if r.timed.Prepare != nil {
			r.timed.Prepare()
		}

		if frame := r.timed.Frame; frame != nil {
			return frame, "", false
		}

		file = r.timed.fallback
	case imageRefSource:
		file = r.source
	default:
		return nil, "", false
	}

	c := ctx.ImageCache()
	source, data := file.resolve(c)

	if r.kind == imageRefSource && animate {
		if frame := c.animFrame(source, data); frame != nil {
			return frame, source, false
		}
	}

	whole, ok := c.Whole(source, target)
	if !ok {
		return nil, source, false
	}

	ib = c.cached(source, data, whole)
	if ib == nil {
		// Poll here because synchronous decoding does not wake the UI thread.
		c.Poll()

		if whole, ok := c.Whole(source, target); ok {
			ib = c.cached(source, data, whole)
		}
	}

	return ib, source, true
}

func (rd *Renderer) imageBounds(box [4]float32) Rect {
	return Rect{
		Xmin: max(rd.Clip[0], int(math.Floor(float64(box[0])))),
		Ymin: max(rd.Clip[1], int(math.Floor(float64(box[1])))),
		Xmax: min(rd.Clip[2], int(math.Ceil(float64(box[0]+box[2])))),
		Ymax: min(rd.Clip[3], int(math.Ceil(float64(box[1]+box[3])))),
	}
}

// zoomRaster bounds the whole vector raster, including content outside a cover crop.
func (r *imageRef) zoomRaster(ctx *Context, target imbuf.ImageFit) imbuf.ImageFit {
	const maxSide = 2048

	if r.kind != imageRefSource || (target.Fit != imbuf.FitCover && max(target.BoxW, target.BoxH) <= maxSide) {
		return target
	}

	cache := ctx.ImageCache()
	info, ok := cache.probe(r.source.resolve(cache))

	if !ok || info.Flags&imbuf.ImageInfoVector == 0 {
		return target
	}

	whole, ok := imbuf.WholeFit(info, target)
	side := max(whole.BoxW, whole.BoxH)

	if !ok || side <= maxSide {
		return target
	}

	scale := float64(maxSide) / float64(side)

	whole.BoxW = max(1, int(math.Round(float64(whole.BoxW)*scale)))
	whole.BoxH = max(1, int(math.Round(float64(whole.BoxH)*scale)))

	return whole
}

func (rd *Renderer) imageRefDraw(ctx *Context, r *imageRef, fit, frame int, box [4]float32, alpha float32) {
	if r == nil || rd.R == nil || box[2] <= 0 || box[3] <= 0 {
		return
	}

	target := imbuf.ImageFit{
		Fit: fit, BoxW: max(1, int(box[2]+0.5)), BoxH: max(1, int(box[3]+0.5)),
		PosX: 0.5, PosY: 0.5, Frame: max(0, frame),
	}
	bounds := rd.imageBounds(box)

	if bounds.W() <= 0 || bounds.H() <= 0 {
		return
	}

	request := target
	if rd.ViewScale > 0 {
		request = r.zoomRaster(ctx, target)
	}

	ib, imgSource, cropped := r.drawFrame(ctx, bounds, request, frame == 0)
	if ib == nil {
		return
	}

	w, h := ib.X, ib.Y
	if cropped {
		w, h = ib.SrcX, ib.SrcY
		if w <= 0 || h <= 0 {
			return
		}
	}

	dst, src := imbuf.ImageFitApply(target, w, h)
	if cropped {
		src = cropImageSource(src, ib)
	}

	dst[0] += box[0]
	dst[1] += box[1]

	if dst[2] <= 0 || dst[3] <= 0 {
		return
	}

	imageNoteWaiter(ctx, imgSource, rd.imageBounds(dst))

	fi := 0
	if ib.Frames > 1 && frame > 0 {
		fi = min(frame-1, ib.Frames-1)
	}

	pm := ib.Pixmap(fi)
	if pm == nil {
		return
	}

	rd.R.DrawImage(dst[0], dst[1], dst[2], dst[3], pm, &src, alpha, 0)
}

func cropImageSource(src [4]float32, ib *imbuf.ImBuf) [4]float32 {
	kx := ib.Crop[2] / float32(ib.SrcX)
	ky := ib.Crop[3] / float32(ib.SrcY)

	src[0] = ib.Crop[0] + src[0]*kx
	src[1] = ib.Crop[1] + src[1]*ky

	src[2] *= kx
	src[3] *= ky

	return src
}

// nodeImageDraw centers the image at its intrinsic size.
func (rd *Renderer) nodeImageDraw(n *Base, r Rect, alpha float32) {
	d := nodeImageData(n)
	if d == nil {
		return
	}

	w, h, ok := d.ImageSize()
	if !ok {
		return
	}

	box := [4]float32{
		float32(r.Xmin + (r.W()-w)/2), float32(r.Ymin + (r.H()-h)/2),
		float32(w), float32(h),
	}
	ctx := rd.Ctx

	if ctx == nil {
		ctx = n.Ctx()
	}

	rd.imageRefDraw(ctx, d.ref, FitFill, d.ImageFrame, box, alpha)
}
