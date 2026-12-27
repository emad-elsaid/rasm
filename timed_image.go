// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"io/fs"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
)

// TimedImage shares a changing frame and its redraw subscriptions across widgets on one UI goroutine.
type TimedImage struct {
	Frame    *imbuf.ImBuf    // Borrowed pixels, or nil to display the fallback.
	Prepare  func() bool     // Runs before the first visible copy per renderer frame; true requests a redraw of all copies at EndFrame.
	Deadline time.Time       // Next advance on the real clock, or zero to stop.
	Advance  func(time.Time) // Updates the frame and calls Invalidate when due.

	fallback imageFile
	viewMu   sync.Mutex
	caches   map[*ImageCache]struct{}
}

// SetFallbackFS selects a still image from fsys, or disk if nil, while Frame is nil.
func (v *TimedImage) SetFallbackFS(fsys fs.FS, path string) {
	v.fallback = newImageFile(fsys, path)
	v.Invalidate()
}

// Size returns the current frame or fallback dimensions.
func (v *TimedImage) Size() (width, height int, ok bool) {
	return v.frameSize(nil)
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

func (v *TimedImage) due(now time.Time) bool {
	return v.Advance != nil && !v.Deadline.IsZero() && !now.Before(v.Deadline)
}

func (v *TimedImage) frameSize(ctx *Context) (width, height int, ok bool) {
	if v.Frame != nil {
		return v.Frame.X, v.Frame.Y, true
	}

	if v.fallback.path != "" {
		c := ctx.ImageCache()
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
