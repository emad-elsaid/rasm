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

// FileDropHandler accepts local paths from a native drop, returning true to stop propagation.
type FileDropHandler interface {
	DropFiles(paths []string) bool
}
