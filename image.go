// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"container/list"
	"crypto/sha256"
	"fmt"
	"image"
	"io/fs"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
)

// Image fit modes.
const (
	FitFill = iota
	FitContain
	FitCover
	FitNone
	FitScaleDown
)

type imageSource struct {
	path  string
	idle  *list.Element
	info  imbuf.ImageInfo
	holds int
	slot  int

	anim        *imbuf.Anim // GIF / animated WebP (nil: still)
	animFrame   *imbuf.ImBuf
	animDue     time.Time // when the next frame is due
	animChecked bool
	animLoading chan struct{} // closed when the one loader is done
	animStep    bool          // a tick is decoding its next frame

	waiters []imageDamage
}

func (s *imageSource) playbackBytes() int64 {
	size := int64(s.anim.Size())
	if s.animFrame != nil {
		size += int64(s.animFrame.Size)
	}

	return size
}

func animDelay(delay time.Duration) time.Duration {
	if delay <= 0 {
		return 100 * time.Millisecond // Keep animations moving even when a frame specifies no delay.
	}

	return delay
}

func imageNoteTimed(ctx *Context, v *TimedImage, rect image.Rectangle) {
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

	view := imageDamage{ctx: ctx, rect: rect}
	if !slices.Contains(views, view) {
		c.timed[v] = append(views, view)
	}
}

type imagePass struct {
	cache *ImageCache
	held  []*imageSource
	keys  []gpu.PixmapKey
	outer *imagePass
}

// A redraw replaces the waiters it fully covers.
func imagePassBegin(ctx *Context, rect image.Rectangle) *imagePass {
	c := ctx.ImageCache()
	c.mu.Lock()
	defer c.mu.Unlock()

	p := ctx.imagePass.begin(c)
	c.dropViews(ctx, rect, ctx.FullDirty)

	return p
}

func (p *imagePass) begin(c *ImageCache) *imagePass {
	if p.cache != nil {
		outer := *p

		*p = imagePass{outer: &outer}
	}

	p.cache = c

	return p
}

func (p *imagePass) hold(s *imageSource) {
	s.holds++

	p.held = append(p.held, s)
}

func (p *imagePass) holdPixels(key gpu.PixmapKey) {
	if key == (gpu.PixmapKey{}) {
		return
	}

	if p.cache.heldPixels == nil {
		p.cache.heldPixels = make(map[gpu.PixmapKey]int)
	}

	p.cache.heldPixels[key]++

	p.keys = append(p.keys, key)
}

func (p *imagePass) endPass() {
	if len(p.held) > 0 {
		c := p.cache
		c.mu.Lock()

		for _, key := range p.keys {
			c.heldPixels[key]--
			if c.heldPixels[key] == 0 {
				delete(c.heldPixels, key)
			}
		}

		for _, s := range p.held {
			s.holds--
			c.retainIdle(s)
		}

		c.mu.Unlock()
		clear(p.held)
		clear(p.keys)
	}

	if p.outer != nil {
		*p = *p.outer
	} else {
		p.held = p.held[:0]
		p.keys = p.keys[:0]
		p.cache = nil
	}
}

func imageVisibleIn(views []imageDamage, ctx *Context) bool {
	if ctx == nil {
		return slices.ContainsFunc(views, func(view imageDamage) bool { return view.ctx.AnimationsEnabled() })
	}

	return slices.ContainsFunc(views, func(view imageDamage) bool { return view.ctx == ctx })
}

func imageNextDue(ctx *Context) time.Time {
	c := ctx.ImageCache()

	if !ctx.AnimationsEnabled() {
		return time.Time{}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	var due time.Time

	for v, views := range c.timed {
		if v.Advance != nil && imageVisibleIn(views, ctx) {
			due = earlierDeadline(due, v.Deadline)
		}
	}

	for _, s := range c.active {
		if s.anim != nil && s.animFrame != nil && imageVisibleIn(s.waiters, ctx) {
			due = earlierDeadline(due, s.animDue)
		}
	}

	return due
}

type imageSubscription struct {
	source string
	epoch  imageEpoch
}

func (sub imageSubscription) register(ctx *Context, rect image.Rectangle, key gpu.PixmapKey) {
	if ctx == nil || sub.source == "" || rect.Empty() {
		return
	}

	c := ctx.ImageCache()
	c.mu.Lock()

	if sub.epoch != c.epoch {
		refresh := sub.epoch.lifetime == c.epoch.lifetime
		c.mu.Unlock()

		if refresh {
			ctx.queueImageDamage(rect)
		}

		return
	}

	defer c.mu.Unlock()

	s := c.pin(sub.source)
	view := imageDamage{ctx, rect, key}

	if !slices.Contains(s.waiters, view) {
		s.waiters = append(s.waiters, view)
	}
}

type imageDamage struct {
	ctx  *Context
	rect image.Rectangle
	key  gpu.PixmapKey
}

// queueImageViews runs unlocked because host wakeups can reenter the cache.
func queueImageViews(views []imageDamage) {
	for _, view := range views {
		view.ctx.queueImageDamage(view.rect)
	}
}

func tickImages(ctx *Context) bool {
	return ctx.ImageCache().tickVisible(ctx)
}

type imageFile struct {
	path string
	fsys fs.FS
	load func(imageEpoch) (string, []byte)
}

func newImageFile(fsys fs.FS, path string) imageFile {
	f := imageFile{path: path, fsys: fsys}
	if fsys != nil && path != "" {
		var (
			mu    sync.Mutex
			epoch imageEpoch
			key   string
			data  []byte
		)

		f.load = func(current imageEpoch) (string, []byte) {
			mu.Lock()
			defer mu.Unlock()

			if epoch != current || key == "" {
				b, err := imbuf.ReadFileLimit(fsys, path, 0)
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

func (f imageFile) resolve(epoch imageEpoch) (string, []byte) {
	if f.load != nil {
		return f.load(epoch)
	}

	return f.path, nil
}

func (f imageFile) info(c *ImageCache) (imbuf.ImageInfo, bool) {
	return f.infoAt(c, c.currentEpoch())
}

func (f imageFile) infoAt(c *ImageCache, epoch imageEpoch) (imbuf.ImageInfo, bool) {
	for {
		src, data := f.resolve(epoch)
		info, ok := c.probeAt(src, data, epoch)
		current := c.currentEpoch()

		if epoch == current {
			return info, ok
		}

		if current.lifetime != epoch.lifetime {
			return imbuf.ImageInfo{}, false
		}

		epoch = current
	}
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

func (r *imageRef) drawFrame(
	ctx *Context,
	target imbuf.ImageFit,
	animate, zoom bool,
) (ib *imbuf.ImBuf, sub imageSubscription, cropped bool) {
	var file imageFile

	switch r.kind {
	case imageRefOwned:
		return r.owned, sub, false
	case imageRefBorrowed:
		return r.borrowed, sub, false
	case imageRefTimed:
		if r.timed == nil {
			return nil, sub, false
		}

		if frame := r.timed.Frame; frame != nil {
			return frame, sub, false
		}

		file = r.timed.fallback
	case imageRefSource:
		file = r.source
	default:
		return nil, sub, false
	}

	c := ctx.ImageCache()
	epoch := c.currentEpoch()

	if zoom && r.kind == imageRefSource {
		target = file.zoomRaster(c, epoch, target)

		current := c.currentEpoch()
		if current.lifetime != epoch.lifetime {
			return nil, sub, false
		}

		epoch = current
	}

	sub, data, frame := file.resolveFrame(ctx, c, epoch, r.kind == imageRefSource && animate)

	if frame != nil || sub.source == "" {
		return frame, sub, false
	}

	ib, ok := c.loadWhole(sub.source, data, target, sub.epoch)
	if !ok {
		return nil, sub, false
	}

	if ib == nil {
		// Poll here because synchronous decoding does not wake the UI thread.
		c.Poll()

		ib = c.peekWhole(sub.source, target)
	}

	return ib, sub, true
}

func (f imageFile) resolveFrame(
	ctx *Context,
	c *ImageCache,
	epoch imageEpoch,
	animate bool,
) (imageSubscription, []byte, *imbuf.ImBuf) {
	for {
		src, data := f.resolve(epoch)

		var frame *imbuf.ImBuf

		if animate && (ctx == nil || ctx.AnimationsEnabled()) {
			frame = c.animFrameAt(ctx, src, data, epoch)
		}

		current := c.currentEpoch()
		if current == epoch {
			return imageSubscription{src, epoch}, data, frame
		}

		if current.lifetime != epoch.lifetime {
			return imageSubscription{}, nil, nil
		}

		epoch = current
	}
}

// zoomRaster bounds the whole vector raster, including content outside a cover crop.
func (f imageFile) zoomRaster(c *ImageCache, epoch imageEpoch, target imbuf.ImageFit) imbuf.ImageFit {
	const maxSide = 2048

	if target.Fit != imbuf.FitCover && max(target.BoxW, target.BoxH) <= maxSide {
		return target
	}

	info, ok := f.infoAt(c, epoch)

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

func cropImageSource(src [4]float32, ib *imbuf.ImBuf) [4]float32 {
	kx := ib.Crop[2] / float32(ib.SrcX)
	ky := ib.Crop[3] / float32(ib.SrcY)

	src[0] = ib.Crop[0] + src[0]*kx
	src[1] = ib.Crop[1] + src[1]*ky

	src[2] *= kx
	src[3] *= ky

	return src
}

// NodeHasImage reports whether the node has an image source.
func NodeHasImage(w Widget) bool {
	n := BaseOf(w)

	return n != nil && nodeImageRef(n) != nil
}
