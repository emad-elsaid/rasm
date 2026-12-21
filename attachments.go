// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// ClipboardImage holds encoded, untrusted bytes owned by the recipient.
type ClipboardImage struct {
	MIME string
	Data []byte
}

// ImageClipboard is an optional host capability for reading encoded images.
type ImageClipboard interface {
	ClipImage() (ClipboardImage, bool)
}

// HasImageClipboard reports whether the host has an image reader, independent of clipboard contents.
func (ctx *Context) HasImageClipboard() bool {
	if ctx == nil {
		return false
	}

	if h, ok := ctx.Host.(interface{ hasImageClipboard() bool }); ok {
		return h.hasImageClipboard()
	}

	_, ok := ctx.Host.(ImageClipboard)

	return ok
}

// ClipboardImage reads an image without falling back to cached clipboard text.
func (ctx *Context) ClipboardImage() (ClipboardImage, bool) {
	if ctx != nil {
		if host, ok := ctx.Host.(ImageClipboard); ok {
			return host.ClipImage()
		}
	}

	return ClipboardImage{}, false
}

// FileDropHandler accepts local paths from a native drop, returning true to stop propagation.
type FileDropHandler interface {
	DropFiles(paths []string) bool
}

// DropFiles routes a native drop in window pixels from the hit widget up to its ancestors.
func (ctx *Context) DropFiles(x, y int, paths []string) bool {
	if ctx == nil || len(paths) == 0 || ctx.Modal != nil {
		return false
	}

	for n := range ctx.HitAt(x, y).Lineage() {
		if !n.Enabled() {
			return false
		}

		if handler, ok := n.Widget.(FileDropHandler); ok && handler.DropFiles(paths) {
			return true
		}
	}

	return false
}
