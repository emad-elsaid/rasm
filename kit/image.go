// Images on nodes: the shared source cache, the CSS object-fit bridge and
// the node image setters. Faithful port of kit/intern/image/cache.c,
// loader.c and draw.c's node section.
//
// The C loader decodes on worker threads and hands results to the UI
// thread through BK_image_poll. This port has no workers: a request
// decodes synchronously when it is queued, stays in the done list, and
// ImagePoll moves it into the cache exactly as BK_image_poll does. That
// keeps the observable order (request -> pending -> poll -> decoded)
// without goroutines or a notify thread.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"math"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/emad-elsaid/bui-go/gpu/imbuf"
)

const (
	imageDefaultBudget = 256 << 20 // 256 MiB
	imageMaxEntries    = 65536
	imagePriorityPref  = 0
	imagePriorityVis   = 1
)

// ImageCacheStats is BKImageStats.
type ImageCacheStats struct {
	Bytes     int64
	Budget    int64
	Entries   int
	Pending   int
	Decoded   int
	Failed    int
	Cancelled int
	Evicted   int
	DecodeMS  float64
}

type imageSource struct {
	path  string
	state int // 0 unknown, 1 read, -1 not an image
	info  imbuf.ImageInfo

	anim        *imbuf.Anim // GIF / animated WebP (nil: still)
	animFrame   *imbuf.ImBuf
	animDue     float64 // when the next frame is due
	animChecked bool
	animLoading chan struct{} // closed when the one loader is done
	animStep    bool          // a tick is decoding its next frame

	waiters map[*Context]imageWaiter // who drew it and where
}

// imageWaiter is an entry's waiter: the context and the drawn rect.
type imageWaiter struct {
	gen  uint64
	rect Rect
}

type imageKey struct {
	source string
	target imbuf.ImageFit
}

type imageEntry struct {
	source string
	target imbuf.ImageFit
	ib     *imbuf.ImBuf
	used   uint64
	bytes  int64
	prev   *imageEntry
	next   *imageEntry
	req    *imageRequest
}

type imageRequest struct {
	entry     *imageEntry
	target    imbuf.ImageFit
	ib        *imbuf.ImBuf
	cancelled bool
}

// imageMu guards imageCache: frames render concurrently, so every cache
// access locks it. User notify callbacks run after the unlock.
var imageMu sync.Mutex

var imageCache = struct {
	entries       map[imageKey]*imageEntry
	sources       map[string]*imageSource
	videos        map[*Video][]imageDamage
	lruHead       *imageEntry
	lruTail       *imageEntry
	bytes         int64
	budget        int64
	gen           uint64
	count         int
	pending       int
	stats         ImageCacheStats
	done          []*imageRequest
	notify        func(any)
	notifyArg     any
	notifyPending bool
}{budget: imageDefaultBudget, entries: map[imageKey]*imageEntry{}, sources: map[string]*imageSource{}}

func imageSourceGet(src string) *imageSource {
	imageMu.Lock()
	defer imageMu.Unlock()

	return imageSourceGetLocked(src)
}

func imageSourceGetLocked(src string) *imageSource {
	if src == "" {
		return nil
	}
	if imageCache.sources == nil {
		imageCache.sources = map[string]*imageSource{}
	}
	s := imageCache.sources[src]
	if s == nil {
		s = &imageSource{path: src}
		imageCache.sources[src] = s
	}

	return s
}

// imageSourceInfo probes the header once; the file is read outside imageMu.
func imageSourceInfo(s *imageSource, data []byte) (imbuf.ImageInfo, bool) {
	imageMu.Lock()
	if s.state != 0 {
		info, ok := s.info, s.state > 0
		imageMu.Unlock()

		return info, ok
	}
	imageMu.Unlock()

	var i imbuf.ImageInfo
	var ok bool
	if data != nil {
		i, ok = imbuf.Probe(data)
	} else {
		i, ok = imbuf.ProbeFile(s.path)
	}
	imageMu.Lock()
	defer imageMu.Unlock()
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

// -- settings and statistics (BUI_kit.h) ------------------------------

// SetImageBudget is BK_image_set_budget.
func SetImageBudget(bytes int64) {
	if bytes < 0 {
		bytes = 0
	}
	imageMu.Lock()
	imageCache.budget = bytes
	imageMu.Unlock()
}

// SetImageThreads is BK_image_set_threads: a no-op, requests decode synchronously.
func SetImageThreads(int) {}

// SetImageNotify is BK_image_set_notify. The callback is still called
// when a result is ready; a host's callback may call ImagePoll.
func SetImageNotify(fn func(any), data any) {
	imageMu.Lock()
	imageCache.notify = fn
	imageCache.notifyArg = data
	imageMu.Unlock()
}

// ImageStats is BK_image_stats.
func ImageStats() ImageCacheStats {
	imageMu.Lock()
	defer imageMu.Unlock()
	st := imageCache.stats
	st.Bytes = imageCache.bytes
	st.Budget = imageCache.budget
	st.Entries = imageCache.count
	st.Pending = imageCache.pending

	return st
}

// ImageProbeFile is BK_image_probe_file.
func ImageProbeFile(path string) (imbuf.ImageInfo, bool) {
	return imbuf.ProbeFile(path)
}

// ImageInfo is BK_image_info: the source's header, probed once.
func ImageInfo(src string) (imbuf.ImageInfo, bool) {
	return probeImageInfo(src, nil)
}

func probeImageInfo(src string, data []byte) (imbuf.ImageInfo, bool) {
	s := imageSourceGet(src)
	if s == nil {
		return imbuf.ImageInfo{}, false
	}

	return imageSourceInfo(s, data)
}

// -- the cache ---------------------------------------------------------

// Lock order: imageMu is a leaf, held only for bookkeeping, never over IO or decode.

func imageKeyOf(source string, target imbuf.ImageFit) imageKey {
	return imageKey{source: source, target: target}
}

func imageLRUUnlink(e *imageEntry) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		imageCache.lruHead = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		imageCache.lruTail = e.prev
	}
	e.prev, e.next = nil, nil
}

func imageLRUFront(e *imageEntry) {
	e.prev = nil
	e.next = imageCache.lruHead
	if imageCache.lruHead != nil {
		imageCache.lruHead.prev = e
	} else {
		imageCache.lruTail = e
	}
	imageCache.lruHead = e
}

func imageLRUTouch(e *imageEntry) {
	if e != imageCache.lruHead {
		imageLRUUnlink(e)
		imageLRUFront(e)
	}
}

func imageEntryAccount(e *imageEntry) {
	var b int64
	if e.ib != nil {
		b = int64(e.ib.Size) // entry_account sums ib->size
	}
	imageCache.bytes += b - e.bytes
	e.bytes = b
}

func imageEntryFree(e *imageEntry) {
	if e == nil {
		return
	}
	delete(imageCache.entries, imageKeyOf(e.source, e.target))
	imageLRUUnlink(e)
	imageCache.bytes -= e.bytes
	e.bytes = 0
	e.ib = nil
	imageCache.count--
}

func imageEntryRekey(e *imageEntry, target imbuf.ImageFit) {
	old := e.target
	delete(imageCache.entries, imageKeyOf(e.source, old))
	e.target = target
	if _, ok := imageCache.entries[imageKeyOf(e.source, target)]; ok {
		e.target = old
	}
	imageCache.entries[imageKeyOf(e.source, e.target)] = e
}

const imageMaxFileBytes = 256 << 20

var imageEpoch atomic.Uint64

type imageFile struct {
	path string
	fsys fs.FS
	load func() (string, []byte)
}

func newImageFile(fsys fs.FS, path string) imageFile {
	f := imageFile{path: path, fsys: fsys}
	if fsys != nil && path != "" {
		var mu sync.Mutex
		var epoch uint64
		var key string
		var data []byte
		f.load = func() (string, []byte) {
			mu.Lock()
			defer mu.Unlock()
			if current := imageEpoch.Load(); epoch != current || key == "" {
				b, err := imageReadFile(fsys, path)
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

func (f imageFile) resolve() (string, []byte) {
	if f.load != nil {
		return f.load()
	}

	return f.path, nil
}

func imageReadFile(fsys fs.FS, path string) ([]byte, error) {
	var st fs.FileInfo
	var err error
	if fsys == nil {
		st, err = os.Stat(path)
	} else {
		st, err = fs.Stat(fsys, path)
	}
	if err != nil {
		return nil, err
	}
	if st.Size() > imageMaxFileBytes {
		return nil, fmt.Errorf("image %s is too large", path)
	}
	if fsys != nil {
		return fs.ReadFile(fsys, path)
	}

	return os.ReadFile(path)
}

// imageDecode is the read+decode step; tests replace it.
var imageDecode = imageDecodeFile

func imageDecodeFile(source string, target imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
	data, err := imageReadFile(nil, source)
	if err != nil {
		return nil, target
	}

	return imageDecodeBytes(data, target)
}

func imageDecodeBytes(data []byte, target imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
	if target.Fit < imbuf.FitWhole {
		ib, _ := imbuf.DecodeFit(data, target)

		return ib, target
	}
	want := target
	want.Fit -= imbuf.FitWhole
	info, ok := imbuf.Probe(data)
	if !ok {
		return nil, target
	}
	whole, ok := imbuf.WholeFit(info, want)
	if !ok {
		return nil, target
	}
	ib, _ := imbuf.DecodeFit(data, whole)

	return ib, whole
}

// imageRun decodes for a request imageLookupLocked handed out, without
// imageMu, then queues the result unless the entry was dropped meanwhile.
func imageRun(e *imageEntry, req *imageRequest, data []byte) {
	start := time.Now()
	var ib *imbuf.ImBuf
	var target imbuf.ImageFit
	if data != nil {
		ib, target = imageDecodeBytes(data, req.target)
	} else {
		ib, target = imageDecode(e.source, req.target)
	}
	dur := float64(time.Since(start).Microseconds()) / 1000
	imageMu.Lock()
	defer imageMu.Unlock()
	if imageCache.entries[imageKeyOf(e.source, e.target)] != e || e.req != req {
		return // freed or cleared in flight: drop the result
	}
	imageCache.stats.DecodeMS += dur
	req.target, req.ib = target, ib
	imageCache.done = append(imageCache.done, req)
	imageCache.notifyPending = true
}

// imageFireNotify runs the host's notify callback after the cache lock is
// released, so the callback may call ImagePoll.
func imageFireNotify() {
	imageMu.Lock()
	fn, arg, pending := imageCache.notify, imageCache.notifyArg, imageCache.notifyPending
	imageCache.notifyPending = false
	imageMu.Unlock()
	if pending && fn != nil {
		fn(arg)
	}
}

// imageLookupLocked returns the entry and, for a new one, the request the
// caller must run with imageRun after unlocking (single flight per key).
func imageLookupLocked(src string, target imbuf.ImageFit) (*imageEntry, *imageRequest) {
	if src == "" {
		return nil, nil
	}
	if imageCache.entries == nil {
		imageCache.entries = map[imageKey]*imageEntry{}
	}
	key := imageKeyOf(src, target)
	if e, ok := imageCache.entries[key]; ok {
		e.used = imageCache.gen
		imageLRUTouch(e)

		return e, nil
	}
	e := &imageEntry{source: src, target: target, used: imageCache.gen}
	imageCache.entries[key] = e
	imageLRUFront(e)
	imageCache.count++
	req := &imageRequest{entry: e, target: target}
	e.req = req
	imageCache.pending++

	return e, req
}

// ImagePoll is BK_image_poll: hand finished decodes to the cache.
func ImagePoll() int {
	imageMu.Lock()
	defer imageMu.Unlock()
	done := imageCache.done
	imageCache.done = nil
	n := 0

	for _, req := range done {
		e := req.entry
		if e == nil {
			continue
		}
		if e.req == req {
			e.req = nil
		}
		if imageCache.pending > 0 {
			imageCache.pending--
		}
		if req.cancelled {
			imageCache.stats.Cancelled++
			imageEntryFree(e)
			n++
			continue
		}
		if req.ib != nil {
			if e.target.Fit >= imbuf.FitWhole && req.target.Fit < imbuf.FitWhole {
				imageEntryRekey(e, req.target)
			}
			e.ib = req.ib
			imageEntryAccount(e)
			e.used = imageCache.gen
			imageCache.stats.Decoded++
			if s := imageSourceGetLocked(e.source); s.state <= 0 {
				s.info = imbuf.ImageInfo{
					Format: req.ib.FType, Width: req.ib.SrcX, Height: req.ib.SrcY,
					Frames: req.ib.Frames, Flags: req.ib.SrcFlags,
				}
				s.state = 1
			}
		} else {
			imageCache.stats.Failed++
		}
		n++
	}

	return n
}

func imageEvict() {
	e := imageCache.lruTail
	for e != nil && (imageCache.bytes > imageCache.budget || imageCache.count > imageMaxEntries) {
		prev := e.prev
		if imageCache.gen-e.used <= 1 {
			break // LRU order: everything before it is newer
		}
		if e.req == nil {
			imageEntryFree(e)
			imageCache.stats.Evicted++
		}
		e = prev
	}
}

// ImageFrameBegin is bk_image_frame_begin: a drawn frame ages the cache.
func ImageFrameBegin() {
	imageMu.Lock()
	defer imageMu.Unlock()
	imageCache.gen++
	imageEvict()
}

// ImageCacheWhole is bk_image_cache_whole.
func ImageCacheWhole(src string, want imbuf.ImageFit) (imbuf.ImageFit, bool) {
	imageMu.Lock()
	defer imageMu.Unlock()

	return imageCacheWholeLocked(src, want)
}

func imageCacheWholeLocked(src string, want imbuf.ImageFit) (imbuf.ImageFit, bool) {
	if src == "" {
		return imbuf.ImageFit{}, false
	}
	s := imageSourceGetLocked(src)
	if s.state <= 0 {
		w := want
		w.Fit += imbuf.FitWhole

		return w, true
	}

	return imbuf.WholeFit(s.info, want)
}

// ImageCacheGet is bk_image_cache_get. A first call queues the decode and
// returns nil; ImagePoll hands it to the cache and the next call returns it.
func ImageCacheGet(src string, target imbuf.ImageFit) *imbuf.ImBuf {
	return cachedImage(src, nil, target)
}

func cachedImage(src string, data []byte, target imbuf.ImageFit) *imbuf.ImBuf {
	imageMu.Lock()
	e, req := imageLookupLocked(src, target)
	var ib *imbuf.ImBuf
	if e != nil {
		ib = e.ib
	}
	imageMu.Unlock()
	if req != nil {
		imageRun(e, req, data)
	}
	imageFireNotify()

	return ib
}

// ImageCacheScaled is bk_image_cache_scaled.
func ImageCacheScaled(src string, want imbuf.ImageFit) (*imbuf.ImBuf, bool) {
	imageMu.Lock()
	whole, ok := imageCacheWholeLocked(src, want)
	if !ok {
		imageMu.Unlock()

		return nil, false
	}
	e, req := imageLookupLocked(src, whole)
	var ib *imbuf.ImBuf
	if e != nil {
		ib = e.ib
	}
	imageMu.Unlock()
	if req != nil {
		imageRun(e, req, nil)
	}
	imageFireNotify()

	return ib, true
}

// ImageCachePrefetch is bk_image_cache_prefetch.
func ImageCachePrefetch(src string, target imbuf.ImageFit) {
	imageMu.Lock()
	whole, ok := imageCacheWholeLocked(src, target)
	if !ok {
		whole = target
	}
	e, req := imageLookupLocked(src, whole)
	imageMu.Unlock()
	if req != nil {
		imageRun(e, req, nil)
	}
	imageFireNotify()
}

// ImagePrefetch is BK_image_prefetch.
func ImagePrefetch(src string, w, h, fit int) {
	t := imbuf.ImageFit{Fit: fit, BoxW: w, BoxH: h, PosX: 0.5, PosY: 0.5}
	ImageCachePrefetch(src, t)
}

// ClearImageCache is BK_image_clear_cache: drops settled entries.
func ClearImageCache() {
	imageMu.Lock()
	defer imageMu.Unlock()
	imageEpoch.Add(1)

	for e := imageCache.lruTail; e != nil; {
		prev := e.prev
		if e.req == nil {
			imageEntryFree(e)
		}
		e = prev
	}
}

// ImageClearCache is BK_image_clear_cache (the C name near the other
// BK_image_* settings).
func ImageClearCache() {
	ClearImageCache()
}

// ImageExit is BK_image_exit: no workers to join; requests and cache go.
func ImageExit() {
	imageMu.Lock()
	defer imageMu.Unlock()
	imageEpoch.Add(1)
	imageCache.done = nil

	imageCache.pending = 0
	for imageCache.lruTail != nil {
		e := imageCache.lruTail
		imageEntryFree(e)
	}
	imageCache.stats = ImageCacheStats{}
	imageCache.gen = 0
	imageCache.sources = map[string]*imageSource{}
	imageCache.videos = nil
}

func imageSourceAnim(s *imageSource, data []byte) *imbuf.Anim {
	imageMu.Lock()
	for !s.animChecked && s.animLoading != nil {
		ch := s.animLoading
		imageMu.Unlock()
		<-ch // same source only: wait for its single loader
		imageMu.Lock()
	}
	if s.animChecked {
		a := s.anim
		imageMu.Unlock()

		return a
	}
	s.animLoading = make(chan struct{})
	w, h := max(1, s.info.Width), max(1, s.info.Height)
	imageMu.Unlock()

	var a *imbuf.Anim
	var first *imbuf.ImBuf
	var delay int
	if data == nil {
		data, _ = imageReadFile(nil, s.path)
	}
	if data != nil {
		if an, err := imbuf.OpenAnim(data, w, h); err == nil {
			a = an
			first, delay = a.Next()
		}
	}

	imageMu.Lock()
	defer imageMu.Unlock()
	s.animChecked = true
	s.anim = a
	if first != nil {
		s.animFrame = first
		s.animDue = NowSeconds() + animDelay(delay)
	}
	close(s.animLoading)
	s.animLoading = nil

	return a
}

// imageAnimFrame is the animated source's current frame, if it is an
// animation. It takes the cache lock because ImageTick writes animFrame.
func imageAnimFrame(src string, data []byte) *imbuf.ImBuf {
	s := imageSourceGet(src)
	if s == nil || imageSourceAnim(s, data) == nil {
		return nil
	}
	imageMu.Lock()
	defer imageMu.Unlock()

	return s.animFrame
}

func animDelay(ms int) float64 {
	if ms <= 0 {
		ms = 100 // a zero delay still animates (C's minimum frame time)
	}

	return float64(ms) / 1000
}

// imageForgetContext is bk_image_forget_context: drop a freed context's
// waiters so a stale context is never damaged or asked to redraw.
func imageForgetContext(ctx *Context) {
	imageMu.Lock()
	defer imageMu.Unlock()
	imageDropViews(ctx, Rect{}, true)

	for _, s := range imageCache.sources {
		delete(s.waiters, ctx)
	}
}

func imageNoteVideo(ctx *Context, v *Video, rect Rect) {
	if ctx == nil {
		return
	}
	imageMu.Lock()
	defer imageMu.Unlock()
	if imageCache.videos == nil {
		imageCache.videos = make(map[*Video][]imageDamage)
	}
	views := imageCache.videos[v]
	view := imageDamage{ctx, rect}
	if !slices.Contains(views, view) {
		imageCache.videos[v] = append(views, view)
	}
}

// bk_image_pass_begin: a redraw replaces the waiters it fully covers.
func imagePassBegin(ctx *Context, rect Rect) {
	imageMu.Lock()
	defer imageMu.Unlock()
	imageDropViews(ctx, rect, ctx.FullDirty)
}

func imageDropViews(ctx *Context, rect Rect, all bool) {
	for v, views := range imageCache.videos {
		views = slices.DeleteFunc(views, func(view imageDamage) bool {
			return view.ctx == ctx && (all || rectUnion(view.rect, rect) == rect)
		})
		if len(views) == 0 {
			delete(imageCache.videos, v)
		} else {
			imageCache.videos[v] = views
		}
	}
}

func (v *Video) damage() {
	imageMu.Lock()
	damage := slices.Clone(imageCache.videos[v])
	imageMu.Unlock()

	for _, d := range damage {
		d.ctx.DirtyRect(d.rect)
	}
}

func imageVisibleIn(views []imageDamage, ctx *Context) bool {
	return ctx == nil || slices.ContainsFunc(views, func(view imageDamage) bool { return view.ctx == ctx })
}

func imageNextDue(ctx *Context) float64 {
	if !AnimationsEnabled() {
		return 0
	}
	imageMu.Lock()
	defer imageMu.Unlock()
	due := 0.0

	for v, views := range imageCache.videos {
		if !imageVisibleIn(views, ctx) {
			continue
		}
		if d := v.deadline(); d > 0 && (due == 0 || d < due) {
			due = d
		}
	}

	for _, s := range imageCache.sources {
		if s.anim == nil || s.animFrame == nil || s.animDue <= 0 {
			continue
		}
		w, ok := s.waiters[ctx]
		if !ok || w.gen+1 < imageCache.gen {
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
	if ctx == nil || source == "" {
		return
	}
	imageMu.Lock()
	defer imageMu.Unlock()
	s := imageSourceGetLocked(source)
	if s == nil {
		return
	}
	if s.waiters == nil {
		s.waiters = map[*Context]imageWaiter{}
	}
	s.waiters[ctx] = imageWaiter{gen: imageCache.gen, rect: rect}
}

// imageShown is the C's waiter test: shown in this or the last generation.
func imageShown(s *imageSource, gen uint64) bool {
	for _, w := range s.waiters {
		if w.gen+1 >= gen && w.rect.Xmax > w.rect.Xmin {
			return true
		}
	}

	return false
}

type imageDamage struct {
	ctx  *Context
	rect Rect
}

// imageDamageWaiters collects the rects that drew the source; the caller delivers them unlocked.
func imageDamageWaiters(s *imageSource, gen uint64, out []imageDamage) []imageDamage {
	for ctx, w := range s.waiters {
		if w.gen+1 >= gen {
			out = append(out, imageDamage{ctx, w.rect})
		}
	}

	return out
}

// ImageTick is bk_image_tick: shown animated sources advance and only their
// rects are damaged; true when a frame changed.
func ImageTick() bool {
	return tickImages(nil)
}

func tickImages(ctx *Context) bool {
	if !AnimationsEnabled() { // reduced motion: animations hold their frame
		return false
	}
	now := NowSeconds()
	imageMu.Lock()
	gen := imageCache.gen

	var videos []*Video
	for v, views := range imageCache.videos {
		if !imageVisibleIn(views, ctx) {
			continue
		}
		if d := v.deadline(); d > 0 && now >= d {
			videos = append(videos, v)
		}
	}
	var due []*imageSource

	for _, s := range imageCache.sources {
		if s.anim == nil || s.animFrame == nil || s.animStep {
			continue
		}
		if !imageShown(s, gen) {
			continue // nobody shows it: paused, no decoding
		}
		if s.animDue > 0 && now < s.animDue {
			continue
		}
		s.animStep = true
		due = append(due, s)
	}
	imageMu.Unlock()

	for _, v := range videos {
		v.advance(now)
	}
	changed := len(videos) > 0
	var damage []imageDamage

	for _, s := range due {
		ib, delay := s.anim.Next() // the animStep flag makes this the only stepper
		imageMu.Lock()
		s.animStep = false
		if ib != nil {
			s.animFrame = ib
			s.animDue = now + animDelay(delay)
			damage = imageDamageWaiters(s, gen, damage)
			changed = true
		} else {
			s.animDue = now + 0.1
		}
		imageMu.Unlock()
	}

	for _, d := range damage { // the host may call back into the cache
		d.ctx.DirtyRect(d.rect)
	}

	return changed
}

// -- image references on nodes (draw.c) --------------------------------

const (
	_ = iota
	imageRefOwned
	imageRefBorrowed
	imageRefSource
	imageRefVideo
)

type imageRef struct {
	kind     int
	owned    *imbuf.ImBuf
	borrowed *imbuf.ImBuf
	source   imageFile
	video    *Video
}

// ImageData gives a widget an image source, fit mode and animation frame.
type ImageData struct {
	component
	ref        *imageRef
	ImageFit   int
	ImageFrame int
}

func nodeImageRef(n *Base) *imageRef {
	if d, ok := n.owner().(interface{ imageState() *ImageData }); ok {
		return d.imageState().ref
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

// SetImage is BK_node_set_image: straight RGBA, copied and premultiplied.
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

// SetImBuf is BK_node_set_imbuf: a borrowed buffer.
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

// SetImageSource is BK_node_set_image_source.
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

// SetImageFrame is BK_node_set_image_frame: 0 plays, n > 0 shows n - 1.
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

// ImageSize is bk_node_image_size.
func (n *ImageData) ImageSize() (w, h int, ok bool) {
	if n == nil || n.ref == nil {
		return 0, 0, false
	}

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
		if info, ok := probeImageInfo(r.source.resolve()); ok {
			return info.Width, info.Height, true
		}
	case imageRefVideo:
		if w, h, ok := r.video.Size(); ok {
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
	case imageRefVideo:
		if r.video == nil {
			return nil, "", false
		}
		imageNoteVideo(ctx, r.video, bounds)
		if frame := r.video.draw(); frame != nil {
			return frame, "", false
		}
		file = r.video.poster
	case imageRefSource:
		file = r.source
	default:
		return nil, "", false
	}

	source, data := file.resolve()
	if r.kind == imageRefSource && animate {
		if frame := imageAnimFrame(source, data); frame != nil {
			return frame, source, false
		}
	}

	whole, ok := ImageCacheWhole(source, target)
	if !ok {
		return nil, source, false
	}
	ib = cachedImage(source, data, whole)
	if ib == nil {
		// Poll here because no worker wakes the UI thread as in the C host.
		ImagePoll()
		if whole, ok := ImageCacheWhole(source, target); ok {
			ib = cachedImage(source, data, whole)
		}
	}

	return ib, source, true
}

func (rd *Renderer) imageRefDraw(ctx *Context, r *imageRef, fit, frame int, box [4]float32, alpha float32) {
	if r == nil || rd.R == nil || box[2] <= 0 || box[3] <= 0 {
		return
	}

	target := imbuf.ImageFit{
		Fit: fit, BoxW: max(1, int(box[2]+0.5)), BoxH: max(1, int(box[3]+0.5)),
		PosX: 0.5, PosY: 0.5, Frame: max(0, frame),
	}
	bounds := R(int(box[0]), int(box[1]), target.BoxW, target.BoxH)
	ib, imgSource, cropped := r.drawFrame(ctx, bounds, target, frame == 0)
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
		kx := ib.Crop[2] / float32(w)
		ky := ib.Crop[3] / float32(h)
		src[0] = ib.Crop[0] + src[0]*kx
		src[1] = ib.Crop[1] + src[1]*ky
		src[2] *= kx
		src[3] *= ky
	}

	dst[0] += box[0]
	dst[1] += box[1]
	if dst[2] <= 0 || dst[3] <= 0 {
		return
	}
	imageNoteWaiter(ctx, imgSource, Rect{
		Xmin: int(math.Floor(float64(dst[0]))),
		Ymin: int(math.Floor(float64(dst[1]))),
		Xmax: int(math.Ceil(float64(dst[0] + dst[2]))),
		Ymax: int(math.Ceil(float64(dst[1] + dst[3]))),
	})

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

// nodeImageDraw is bk_node_image_draw: intrinsic size, centered.
func (rd *Renderer) nodeImageDraw(n *Base, r Rect, alpha float32) {
	img, ok := n.owner().(interface{ imageState() *ImageData })
	if !ok {
		return
	}
	d := img.imageState()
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
