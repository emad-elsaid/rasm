// SPDX-License-Identifier: GPL-3.0-or-later

// Package image displays icons, still images and animations.
package image

import (
	"image"
	"image/color"
	"io/fs"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Image displays the image attached to its node.
type Image struct {
	rasm.Base
	rasm.ImageData

	Icon   icons.Icon
	Tint   *color.NRGBA
	Source string // Initial path, consumed by Init.
	FS     fs.FS  // Initial filesystem, consumed by Init.
}

// Init binds the image at its final address.
func (n *Image) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n, &n.ImageData)

	if n.Source != "" || n.FS != nil {
		n.SetImageSourceFS(n.FS, n.Source, n.ImageFit)

		n.Source, n.FS = "", nil
	}

	n.ImageFrame = max(0, n.ImageFrame)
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

// Layout uses the source size or one widget unit if unavailable.
func (n *Image) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	if !n.Icon.IsZero() {
		size := 16 * rd.Scale()

		return size, size
	}

	if w, h, ok := n.ImageSize(); ok {
		return float32(w), float32(h)
	}

	return rd.LayoutUnit(), rd.LayoutUnit()
}

// Draw fits the current image frame to the widget bounds.
func (n *Image) Draw(rd *rasm.Renderer) {
	if n.Icon.IsZero() {
		box := [4]float32{float32(rd.Bounds.X), float32(rd.Bounds.Y), float32(rd.Bounds.W), float32(rd.Bounds.H)}
		rd.DrawNodeImageFit(&n.ImageData, n.ImageFit, n.ImageFrame, box, rasm.AlphaOr(n, 1, 0.5))

		return
	}

	if rd.Bounds.W <= 0 || rd.Bounds.H <= 0 {
		return
	}

	tint := n.Tint
	if n.Icon.Tint() != nil {
		tint = nil
	} else if tint == nil {
		tint = &rd.Foreground
	}

	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)
	rd.Icon(
		n.Icon,
		float32(rd.Bounds.X)+float32(rd.Bounds.W)/2,
		float32(rd.Bounds.Y)+float32(rd.Bounds.H)/2,
		tint,
		rasm.AlphaOr(n, 1, 0.5),
		0,
	)
	rd.ClipPop()
}

// Metadata exposes the image as noninteractive content.
func (*Image) Metadata() rasm.Metadata {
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

// IconLabel places a decorative icon beside a flexible text label.
func IconLabel(id icons.Icon, label *text.Text) *row.Row {
	mark := rasm.Init(&Image{Icon: id})
	mark.Meta.SetDecorative()

	if label.Color != nil {
		mark.Tint = new(*label.Color)
	}

	return rasm.Init(&row.Row{Spacing: flex.NoGap, Items: []flex.Item{
		{Widget: mark},
		{Widget: label, Grow: 1, Shrink: 1},
	}})
}

// IconCX returns the icon center along the x-axis, centering unlabeled icons in r.
func IconCX(rd *rasm.Renderer, r image.Rectangle, label string) float32 {
	if label != "" {
		return float32(r.Min.X) + 0.2*float32(rd.Unit()) + float32(rd.IconSize())*0.5
	}

	return float32(r.Min.X) + float32(r.Dx())*0.5
}

// LabelInset returns the space before the label for an icon and its padding.
func LabelInset(rd *rasm.Renderer) int {
	return rd.IconSize() + scalar.IRound(2*rd.Scale())
}

// IconOverhang covers a full-size leading icon in a smaller control, in widget units.
func IconOverhang(rd *rasm.Renderer, width, height int) float32 {
	unit, size := float32(rd.Unit()), float32(rd.IconSize())

	return max(0, 0.2*unit+size-float32(width), (size-float32(height))/2) / unit
}

// ChoiceAlpha dims inactive selection icons.
func ChoiceAlpha(icon icons.Icon, state int) float32 {
	alpha := float32(1)
	if state&rasm.STDisabled != 0 {
		alpha = 0.5
	}

	if state&(rasm.STSelect|rasm.STHover) == 0 {
		alpha *= 0.75
		if icon.Tint() != nil {
			alpha *= 0.8
		}
	}

	return alpha
}

// IconWidth includes the gap between a leading icon and its label.
func IconWidth(rd *rasm.Renderer, icon icons.Icon, label string) float32 {
	if icon.IsZero() {
		return 0
	}

	width := 16 * rd.Scale()
	if label != "" {
		width += 0.25 * rd.LayoutUnit()
	}

	return width
}

// DrawIcon uses the label's RGB and a separate icon opacity, then returns the space left for text.
func DrawIcon(
	rd *rasm.Renderer,
	r image.Rectangle,
	icon icons.Icon,
	label string,
	ink color.NRGBA,
	alpha float32,
) image.Rectangle {
	if icon.IsZero() {
		return r
	}

	var tint *color.NRGBA

	if icon.Tint() == nil {
		tint = &color.NRGBA{ink.R, ink.G, ink.B, 255}
	}

	rd.Icon(icon, IconCX(rd, r, label), float32(r.Min.Y)+float32(r.Dy())*0.5, tint, alpha, 0)

	r.Min.X += LabelInset(rd)

	return r
}
