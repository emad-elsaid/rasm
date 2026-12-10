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
	"math"
	"os"
	"sync"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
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
	info  gpu.ImageInfo

	anim        *gpu.Anim // GIF / animated WebP (nil: still)
	animFrame   *gpu.ImBuf
	animDue     float64 // when the next frame is due
	animChecked bool

	waiters map[*Context]imageWaiter // who drew it and where
}

// imageWaiter is an entry's waiter: the context and the drawn rect.
type imageWaiter struct {
	gen  uint64
	rect Rect
}

type imageKey struct {
	source string
	target gpu.ImageFit
}

type imageEntry struct {
	source string
	target gpu.ImageFit
	ib     *gpu.ImBuf
	used   uint64
	bytes  int64
	prev   *imageEntry
	next   *imageEntry
	req    *imageRequest
}

type imageRequest struct {
	entry     *imageEntry
	target    gpu.ImageFit
	ib        *gpu.ImBuf
	cancelled bool
}

// imageMu guards imageCache: frames render concurrently, so every cache
// access locks it. User notify callbacks run after the unlock.
var imageMu sync.Mutex

var imageCache = struct {
	entries       map[imageKey]*imageEntry
	sources       map[string]*imageSource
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

func imageSourceInfo(s *imageSource, info *gpu.ImageInfo) bool {
	imageMu.Lock()
	defer imageMu.Unlock()
	return imageSourceInfoLocked(s, info)
}

func imageSourceInfoLocked(s *imageSource, info *gpu.ImageInfo) bool {
	if s.state == 0 {
		if i, ok := gpu.ProbeFile(s.path); ok {
			s.info = i
			s.state = 1
		} else {
			s.state = -1
		}
	}
	*info = s.info
	return s.state > 0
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

// SetImageThreads is BK_image_set_threads. There is no worker pool here:
// requests decode synchronously, so the value is only clamped and kept
// for API parity.
func SetImageThreads(n int) {
	// No worker pool exists (decode is synchronous); kept for API parity.
	_ = ClampI(n, 0, 64)
}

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
func ImageProbeFile(path string) (gpu.ImageInfo, bool) { return gpu.ProbeFile(path) }

// ImageInfo is BK_image_info: the source's header, probed once.
func ImageInfo(src string) (gpu.ImageInfo, bool) {
	imageMu.Lock()
	defer imageMu.Unlock()
	s := imageSourceGetLocked(src)
	if s == nil {
		return gpu.ImageInfo{}, false
	}
	var info gpu.ImageInfo
	ok := imageSourceInfoLocked(s, &info)
	return info, ok
}

// -- the cache ---------------------------------------------------------

func imageKeyOf(source string, target gpu.ImageFit) imageKey {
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

func imageEntryRekey(e *imageEntry, target gpu.ImageFit) {
	old := e.target
	delete(imageCache.entries, imageKeyOf(e.source, old))
	e.target = target
	if _, ok := imageCache.entries[imageKeyOf(e.source, target)]; ok {
		e.target = old
	}
	imageCache.entries[imageKeyOf(e.source, e.target)] = e
}

// imageStartRequest queues a request. Unlike the C's worker, the decode
// happens here; ImagePoll still hands the result to the cache.
func imageStartRequest(e *imageEntry, priority int) {
	start := time.Now()
	data, err := os.ReadFile(e.source)
	var ib *gpu.ImBuf
	target := e.target
	if err == nil {
		if target.Fit >= gpu.FitWhole {
			want := target
			want.Fit -= gpu.FitWhole
			if info, ok := gpu.Probe(data); ok {
				if whole, ok := gpu.WholeFit(info, want); ok {
					target = whole
					ib, _ = gpu.DecodeFit(data, target)
				}
			}
		} else {
			ib, _ = gpu.DecodeFit(data, target)
		}
	}
	imageCache.stats.DecodeMS += float64(time.Since(start).Microseconds()) / 1000
	req := &imageRequest{entry: e, target: target, ib: ib}
	e.req = req
	imageCache.pending++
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

func imageLookupLocked(src string, target gpu.ImageFit, priority int) *imageEntry {
	if src == "" {
		return nil
	}
	if imageCache.entries == nil {
		imageCache.entries = map[imageKey]*imageEntry{}
	}
	key := imageKeyOf(src, target)
	if e, ok := imageCache.entries[key]; ok {
		e.used = imageCache.gen
		imageLRUTouch(e)
		return e
	}
	e := &imageEntry{source: src, target: target, used: imageCache.gen}
	imageCache.entries[key] = e
	imageLRUFront(e)
	imageCache.count++
	imageStartRequest(e, priority)
	return e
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
			if e.target.Fit >= gpu.FitWhole && req.target.Fit < gpu.FitWhole {
				imageEntryRekey(e, req.target)
			}
			e.ib = req.ib
			imageEntryAccount(e)
			e.used = imageCache.gen
			imageCache.stats.Decoded++
			if s := imageSourceGetLocked(e.source); s.state <= 0 {
				s.info = gpu.ImageInfo{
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
func ImageCacheWhole(src string, want gpu.ImageFit) (gpu.ImageFit, bool) {
	imageMu.Lock()
	defer imageMu.Unlock()
	return imageCacheWholeLocked(src, want)
}

func imageCacheWholeLocked(src string, want gpu.ImageFit) (gpu.ImageFit, bool) {
	if src == "" {
		return gpu.ImageFit{}, false
	}
	s := imageSourceGetLocked(src)
	if s.state <= 0 {
		w := want
		w.Fit += gpu.FitWhole
		return w, true
	}
	return gpu.WholeFit(s.info, want)
}

// ImageCacheGet is bk_image_cache_get. A first call queues the decode and
// returns nil; ImagePoll hands it to the cache and the next call returns it.
func ImageCacheGet(src string, target gpu.ImageFit) *gpu.ImBuf {
	imageMu.Lock()
	e := imageLookupLocked(src, target, imagePriorityVis)
	var ib *gpu.ImBuf
	if e != nil {
		ib = e.ib
	}
	imageMu.Unlock()
	imageFireNotify()
	return ib
}

// ImageCacheScaled is bk_image_cache_scaled.
func ImageCacheScaled(src string, want gpu.ImageFit) (*gpu.ImBuf, bool) {
	imageMu.Lock()
	whole, ok := imageCacheWholeLocked(src, want)
	if !ok {
		imageMu.Unlock()
		return nil, false
	}
	e := imageLookupLocked(src, whole, imagePriorityVis)
	var ib *gpu.ImBuf
	if e != nil {
		ib = e.ib
	}
	imageMu.Unlock()
	imageFireNotify()
	return ib, true
}

// ImageCachePrefetch is bk_image_cache_prefetch.
func ImageCachePrefetch(src string, target gpu.ImageFit) {
	imageMu.Lock()
	whole, ok := imageCacheWholeLocked(src, target)
	if !ok {
		whole = target
	}
	imageLookupLocked(src, whole, imagePriorityPref)
	imageMu.Unlock()
	imageFireNotify()
}

// ImagePrefetch is BK_image_prefetch.
func ImagePrefetch(src string, w, h, fit int) {
	t := gpu.ImageFit{Fit: fit, BoxW: w, BoxH: h, PosX: 0.5, PosY: 0.5}
	ImageCachePrefetch(src, t)
}

// ClearImageCache is BK_image_clear_cache: drops settled entries.
func ClearImageCache() {
	imageMu.Lock()
	defer imageMu.Unlock()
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
func ImageClearCache() { ClearImageCache() }

// ImageExit is BK_image_exit: no workers to join; requests and cache go.
func ImageExit() {
	imageMu.Lock()
	defer imageMu.Unlock()
	imageCache.done = nil
	imageCache.pending = 0
	for imageCache.lruTail != nil {
		e := imageCache.lruTail
		imageEntryFree(e)
	}
	imageCache.stats = ImageCacheStats{}
	imageCache.gen = 0
	imageCache.sources = map[string]*imageSource{}
}

// ImageTick is bk_image_tick's animation step. The synchronous player is
// driven by the caller (OpenAnim/Next); cached stills have nothing to step.
func imageSourceAnim(s *imageSource) *gpu.Anim {
	imageMu.Lock()
	defer imageMu.Unlock()
	return imageSourceAnimLocked(s)
}

func imageSourceAnimLocked(s *imageSource) *gpu.Anim {
	if s.animChecked {
		return s.anim
	}
	s.animChecked = true
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil
	}
	w, h := max(1, s.info.Width), max(1, s.info.Height)
	a, err := gpu.OpenAnim(data, w, h)
	if err != nil {
		return nil
	}
	s.anim = a
	if ib, delay := a.Next(); ib != nil {
		s.animFrame = ib
		s.animDue = NowSeconds() + animDelay(delay)
	}
	return a
}

// imageAnimFrame is the animated source's current frame, if it is an
// animation. It takes the cache lock because ImageTick writes animFrame.
func imageAnimFrame(src string) *gpu.ImBuf {
	imageMu.Lock()
	defer imageMu.Unlock()
	s := imageSourceGetLocked(src)
	if s == nil {
		return nil
	}
	if imageSourceAnimLocked(s) == nil || s.animFrame == nil {
		return nil
	}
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
	for _, s := range imageCache.sources {
		delete(s.waiters, ctx)
	}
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

// imageDamageWaiters damages the rects that drew the source.
func imageDamageWaiters(s *imageSource, gen uint64) {
	for ctx, w := range s.waiters {
		if w.gen+1 >= gen {
			ctx.DirtyRect(w.rect)
		}
	}
}

// ImageTick is bk_image_tick: shown animated sources advance and only their
// rects are damaged; true when a frame changed.
func ImageTick() bool {
	imageMu.Lock()
	defer imageMu.Unlock()
	if !AnimationsEnabled() { // reduced motion: animations hold their frame
		return false
	}
	now := NowSeconds()
	gen := imageCache.gen
	changed := false
	for _, s := range imageCache.sources {
		if s.anim == nil || s.animFrame == nil {
			continue
		}
		if !imageShown(s, gen) {
			continue // nobody shows it: paused, no decoding
		}
		if s.animDue > 0 && now < s.animDue {
			continue
		}
		if ib, delay := s.anim.Next(); ib != nil {
			s.animFrame = ib
			s.animDue = now + animDelay(delay)
			imageDamageWaiters(s, gen)
			changed = true
		} else {
			s.animDue = now + 0.1
		}
	}
	return changed
}

// -- image references on nodes (draw.c) --------------------------------

const (
	imageRefNone = iota
	imageRefOwned
	imageRefBorrowed
	imageRefSource
	imageRefVideo
)

type imageRef struct {
	kind     int
	owned    *gpu.ImBuf
	borrowed *gpu.ImBuf
	source   string
	video    *Video
}

func nodeImageRef(n *Node) *imageRef {
	if n == nil {
		return nil
	}
	r, _ := n.Image.(*imageRef)
	if r == nil || r.kind == imageRefNone {
		return nil
	}
	return r
}

func imageRefClear(n *Node) {
	if n != nil {
		n.Image = nil
	}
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

// SetNodeImage is BK_node_set_image: straight RGBA, copied and premultiplied.
func SetNodeImage(n *Node, rgba []byte, w, h int) {
	if n == nil {
		return
	}
	if len(rgba) == 0 || w <= 0 || h <= 0 {
		imageRefClear(n)
		relayout(n)
		invalidate(n)
		return
	}
	fresh := gpu.FromRGBA(rgba, w, h, 0)
	if fresh == nil {
		imageRefClear(n)
		relayout(n)
		invalidate(n)
		return
	}
	r := nodeImageRef(n)
	resized := r == nil || r.kind != imageRefOwned || r.owned == nil ||
		r.owned.X != w || r.owned.Y != h
	if resized {
		n.Image = &imageRef{kind: imageRefOwned, owned: fresh}
	} else if !samePixels(r.owned.Rect, fresh.Rect) {
		copy(r.owned.Rect, fresh.Rect)
		r.owned.Rekey()
	}
	if resized {
		relayout(n)
	}
	invalidate(n)
}

// SetNodeImBuf is BK_node_set_imbuf: a borrowed buffer.
func SetNodeImBuf(n *Node, ib *gpu.ImBuf) {
	if n == nil {
		return
	}
	if ib == nil {
		imageRefClear(n)
	} else {
		n.Image = &imageRef{kind: imageRefBorrowed, borrowed: ib}
	}
	relayout(n)
	invalidate(n)
}

// SetNodeImageSource is BK_node_set_image_source.
func SetNodeImageSource(n *Node, src string, fit int) {
	if n == nil {
		return
	}
	if src == "" {
		imageRefClear(n)
	} else {
		r := nodeImageRef(n)
		if r == nil || r.kind != imageRefSource || r.source != src {
			n.Image = &imageRef{kind: imageRefSource, source: src}
		}
	}
	n.ImageFit = fit
	relayout(n)
	invalidate(n)
}

// SetNodeImageFrame is BK_node_set_image_frame: 0 plays, n > 0 shows n - 1.
func SetNodeImageFrame(n *Node, frame int) {
	if n == nil {
		return
	}
	if frame < 0 {
		frame = 0
	}
	if n.ImageFrame != frame {
		n.ImageFrame = frame
		invalidate(n)
	}
}

// NodeImageSize is bk_node_image_size.
func NodeImageSize(n *Node) (w, h int, ok bool) {
	r := nodeImageRef(n)
	if r == nil {
		return 0, 0, false
	}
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
		if info, ok := ImageInfo(r.source); ok {
			return info.Width, info.Height, true
		}
	case imageRefVideo:
		if w, h, ok := videoSize(r.video); ok {
			return w, h, true
		}
	}
	return 0, 0, false
}

func nodeImageSize(n *Node) (int, int, bool) { return NodeImageSize(n) }

func (rd *Renderer) imageRefDraw(ctx *Context, r *imageRef, fit, frame int, box [4]float32, alpha float32) {
	if r == nil || rd.R == nil || box[2] <= 0 || box[3] <= 0 {
		return
	}
	target := gpu.ImageFit{
		Fit: fit, BoxW: max(1, int(box[2]+0.5)), BoxH: max(1, int(box[3]+0.5)),
		PosX: 0.5, PosY: 0.5, Frame: max(0, frame),
	}
	var ib *gpu.ImBuf
	var dst, src [4]float32
	switch r.kind {
	case imageRefOwned:
		ib = r.owned
		if ib == nil {
			return
		}
		gpu.ImageFitApply(target, ib.X, ib.Y, &dst, &src)
	case imageRefBorrowed:
		ib = r.borrowed
		if ib == nil {
			return
		}
		gpu.ImageFitApply(target, ib.X, ib.Y, &dst, &src)
	case imageRefVideo:
		poster := ""
		if r.video != nil {
			poster = r.video.poster
		}
		if poster == "" {
			return
		}
		whole, ok := ImageCacheWhole(poster, target)
		if !ok {
			return
		}
		ib = ImageCacheGet(poster, whole)
		if ib == nil {
			ImagePoll()
			if w, ok := ImageCacheWhole(poster, target); ok {
				ib = ImageCacheGet(poster, w)
			}
		}
		if ib == nil || ib.SrcX <= 0 || ib.SrcY <= 0 {
			return
		}
		gpu.ImageFitApply(target, ib.SrcX, ib.SrcY, &dst, &src)
		kx, ky := ib.Crop[2]/float32(ib.SrcX), ib.Crop[3]/float32(ib.SrcY)
		src[0] = ib.Crop[0] + src[0]*kx
		src[1] = ib.Crop[1] + src[1]*ky
		src[2] *= kx
		src[3] *= ky
	case imageRefSource:
		if frame == 0 {
			if anim := imageAnimFrame(r.source); anim != nil {
				ib = anim
				gpu.ImageFitApply(target, ib.X, ib.Y, &dst, &src)
				break
			}
		}
		whole, ok := ImageCacheWhole(r.source, target)
		if !ok {
			return
		}
		ib = ImageCacheGet(r.source, whole)
		if ib == nil {
			// No worker wakes the UI thread here: finish this source's
			// request in the same draw (the C host would poll first).
			ImagePoll()
			if w, ok := ImageCacheWhole(r.source, target); ok {
				ib = ImageCacheGet(r.source, w)
			}
		}
		if ib == nil || ib.SrcX <= 0 || ib.SrcY <= 0 {
			return
		}
		gpu.ImageFitApply(target, ib.SrcX, ib.SrcY, &dst, &src)
		kx := ib.Crop[2] / float32(ib.SrcX)
		ky := ib.Crop[3] / float32(ib.SrcY)
		src[0] = ib.Crop[0] + src[0]*kx
		src[1] = ib.Crop[1] + src[1]*ky
		src[2] *= kx
		src[3] *= ky
	default:
		return
	}
	dst[0] += box[0]
	dst[1] += box[1]
	if dst[2] <= 0 || dst[3] <= 0 {
		return
	}
	imgSource := ""
	switch r.kind {
	case imageRefSource:
		imgSource = r.source
	case imageRefVideo:
		if r.video != nil {
			imgSource = r.video.poster
		}
	}
	imageNoteWaiter(ctx, imgSource, Rect{int(math.Floor(float64(dst[0]))), int(math.Floor(float64(dst[1]))),
		int(math.Ceil(float64(dst[0] + dst[2]))), int(math.Ceil(float64(dst[1] + dst[3])))})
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
func (rd *Renderer) nodeImageDraw(n *Node, r Rect, alpha float32) {
	w, h, ok := NodeImageSize(n)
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
	rd.imageRefDraw(ctx, nodeImageRef(n), FitFill, n.ImageFrame, box, alpha)
}

func (rd *Renderer) imageMeasure(n *Node) (int, int) {
	if w, h, ok := NodeImageSize(n); ok {
		return w, h
	}
	return Unit(), Unit()
}

func (rd *Renderer) imageDraw(n *Node) {
	box := [4]float32{float32(n.X), float32(n.Y), float32(n.W), float32(n.H)}
	rd.imageRefDraw(n.Ctx(), nodeImageRef(n), n.ImageFit, n.ImageFrame, box, AlphaOr(n, 1, 0.5))
}

// imageBehaviour is the image class.
type imageBehaviour struct{}

func (imageBehaviour) ClassName() string { return "image" }
func (imageBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.imageMeasure(n)
}
func (imageBehaviour) Draw(rd *Renderer, n *Node) { rd.imageDraw(n) }

var imageClass = NewClass(imageBehaviour{}, ClassMeta{A11yRole: RoleImage, Caps: CapImageSource})

func init() { RegisterClass(imageClass) }
