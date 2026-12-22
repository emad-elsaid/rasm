// SPDX-License-Identifier: GPL-3.0-or-later

// Package image displays still and animated images.
package image

import (
	"github.com/emad-elsaid/rasm"
)

// Image displays the image attached to its node.
type Image struct {
	rasm.Base
	rasm.ImageData
}

// New displays the source fitted to the widget bounds.
func New(src string, o Opt) *Image {
	widget := &Image{}
	rasm.InitBase(widget, &widget.ImageData)
	o.Apply(widget)
	widget.SetImageSourceFS(o.FS, src, ParseFit(o.Fit))
	widget.SetHeldFrame(o.Frame)

	return widget
}

// SetSource changes the path, keeping the filesystem and fit.
func (n *Image) SetSource(src string) {
	if n != nil {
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
func (w *Image) Measure(rd *rasm.Renderer) (int, int) {
	if w, h, ok := w.ImageSize(); ok {
		return w, h
	}

	return rd.Unit(), rd.Unit()
}

// Draw fits the current image frame to the widget bounds.
func (w *Image) Draw(rd *rasm.Renderer) {
	box := [4]float32{float32(w.X), float32(w.Y), float32(w.W), float32(w.H)}
	rd.DrawNodeImageFit(&w.Base, w.ImageFit, w.ImageFrame, box, rasm.AlphaOr(w, 1, 0.5))
}

// WidgetInfo exposes the image as noninteractive content.
func (*Image) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "image", A11yRole: rasm.RoleImage}
}

// shared: parsing and formatting must agree on media fit names.
var fitNames = map[string]int{
	"fill":       rasm.FitFill,
	"contain":    rasm.FitContain,
	"cover":      rasm.FitCover,
	"none":       rasm.FitNone,
	"scale-down": rasm.FitScaleDown,
}

// ParseFit defaults unknown fit names to contain.
func ParseFit(name string) int {
	if fit, ok := fitNames[name]; ok {
		return fit
	}

	return rasm.FitContain
}

// FitName returns the fit name or contain for an unknown mode.
func FitName(index int) string {
	for name, fit := range fitNames {
		if fit == index {
			return name
		}
	}

	return "contain"
}
