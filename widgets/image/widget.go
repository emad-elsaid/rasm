// SPDX-License-Identifier: GPL-3.0-or-later

// Package image displays still and animated images.
package image

import (
	"io/fs"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
)

// Image displays the image attached to its node.
type Image struct {
	Source string
	FS     fs.FS
	Fit    string
	rasm.Base
	rasm.ImageData
}

// Init binds the image at its final address.
func (w *Image) Init() {
	if w.Widget != nil {
		return
	}

	rasm.InitBase(w, &w.ImageData)
	held := w.ImageFrame
	w.SetImageSourceFS(w.FS, w.Source, ParseFit(w.Fit))
	w.SetImageFrame(held)
}

// SetSource changes the path, keeping the filesystem and fit.
func (n *Image) SetSource(src string) {
	if n != nil {
		n.Source = src
		n.SetImageSourceFS(n.ImageFS(), src, n.ImageFit)
	}
}

// HeldFrame returns the zero-based frame, or nil while an animation plays.
func (n *Image) HeldFrame() *int {
	if n == nil || n.ImageFrame == 0 {
		return nil
	}

	f := n.ImageFrame - 1

	return &f
}

// SetHeldFrame holds a zero-based frame or resumes animation for nil or negative values.
func (n *Image) SetHeldFrame(frame *int) {
	if n == nil {
		return
	}

	index := 0
	if frame != nil && *frame >= 0 {
		index = *frame + 1
	}

	n.SetImageFrame(index)
}

// Measure uses the source size or one widget unit if unavailable.
func (n *Image) Measure(rd *rasm.Renderer) (width, height float32) {
	if w, h, ok := n.ImageSize(); ok {
		return float32(w), float32(h)
	}

	return rd.LayoutUnit(), rd.LayoutUnit()
}

// Draw fits the current image frame to the widget bounds.
func (n *Image) Draw(rd *rasm.Renderer) {
	box := [4]float32{float32(n.X), float32(n.Y), float32(n.W), float32(n.H)}
	rd.DrawNodeImageFit(&n.Base, n.ImageFit, n.ImageFrame, box, rasm.AlphaOr(n, 1, 0.5))
}

// WidgetInfo exposes the image as noninteractive content.
func (*Image) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "image", A11yRole: a11y.RoleImage}
}

// ParseFit defaults unknown fit names to contain.
func ParseFit(name string) int {
	switch name {
	case "fill":
		return rasm.FitFill
	case "cover":
		return rasm.FitCover
	case "none":
		return rasm.FitNone
	case "scale-down":
		return rasm.FitScaleDown
	}

	return rasm.FitContain
}

// FitName returns the fit name or contain for an unknown mode.
func FitName(index int) string {
	switch index {
	case rasm.FitFill:
		return "fill"
	case rasm.FitCover:
		return "cover"
	case rasm.FitNone:
		return "none"
	case rasm.FitScaleDown:
		return "scale-down"
	}

	return "contain"
}
