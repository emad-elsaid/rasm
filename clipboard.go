// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Clipboard shares text and images with the host and keeps a local text fallback.
type Clipboard struct {
	ctx  *Context
	text *string
}

// Get reads the host clipboard, falling back to this context's last copy.
func (c *Clipboard) Get() string {
	s, _ := c.readText()

	return s
}

// PasteText reports whether text is available and the original recipient still has focus.
func (c *Clipboard) PasteText() (string, bool) {
	if c == nil || c.ctx == nil {
		return "", false
	}

	target := c.ctx.Focus
	s, ok := c.readText()

	return s, ok && target == c.ctx.Focus
}

// Set saves a local copy and updates the host clipboard when available.
func (c *Clipboard) Set(s string) {
	if c == nil || c.ctx == nil {
		return
	}

	c.text = &s
	c.ctx.Host.ClipSet(s)
}

// HasImageReader reports whether the host has an image reader, independent of clipboard contents.
func (c *Clipboard) HasImageReader() bool {
	if c == nil || c.ctx == nil {
		return false
	}

	if h, ok := c.ctx.Host.(interface{ hasImageClipboard() bool }); ok {
		return h.hasImageClipboard()
	}

	_, ok := c.ctx.Host.(ImageClipboard)

	return ok
}

// Image reads an image without falling back to cached clipboard text.
func (c *Clipboard) Image() (ClipboardImage, bool) {
	if c != nil && c.ctx != nil {
		if host, ok := c.ctx.Host.(ImageClipboard); ok {
			return host.ClipImage()
		}
	}

	return ClipboardImage{}, false
}

func (c *Clipboard) readText() (string, bool) {
	if c == nil || c.ctx == nil {
		return "", false
	}

	if s, ok := c.ctx.Host.ClipGet(); ok {
		return s, true
	}

	if c.text != nil {
		return *c.text, true
	}

	return "", false
}
