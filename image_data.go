// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"io/fs"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
)

// ImageData gives a widget an image source, fit mode and animation frame.
type ImageData struct {
	component
	ref        *imageRef
	ImageFit   int
	ImageFrame int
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
		n.owner.Relayout()
	}

	n.owner.Invalidate()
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

	n.owner.Relayout()
	n.owner.Invalidate()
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
	n.owner.Relayout()
	n.owner.Invalidate()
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
		n.owner.Invalidate()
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
	n.owner.Relayout()
	n.owner.Invalidate()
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
		c := n.owner.Ctx().ImageCache()
		if info, ok := c.probe(r.source.resolve(c)); ok {
			return info.Width, info.Height, true
		}
	case imageRefTimed:
		return r.timed.frameSize(n.owner.Ctx())
	}

	return 0, 0, false
}

func (n *ImageData) imageState() *ImageData {
	return n
}
