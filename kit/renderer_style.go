// Renderer-local style metrics.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// Scale returns the local view scale, falling back to the context or process scale.
func (rd *Renderer) Scale() float32 {
	if rd != nil && rd.ViewScale > 0 {
		return rd.ViewScale
	}
	if rd != nil && rd.Ctx != nil {
		return rd.Ctx.Scale()
	}

	return Scale()
}

// Unit is the renderer-context equivalent of Unit.
func (rd *Renderer) Unit() int {
	scale := rd.Scale()
	dpi := int(72*scale + 1e-4)
	px := max(1, dpi/64)

	return IRound(18*(float32(dpi)/72)) + 2*px
}

// Px is the renderer-context equivalent of Px.
func (rd *Renderer) Px() float32 {
	dpi := int(72*rd.Scale() + 1e-4)

	return float32(max(1, dpi/64))
}

// Pad is the renderer-context equivalent of Pad.
func (rd *Renderer) Pad() int {
	return int(FloorF(0.4*float32(rd.Unit()) + 0.5))
}

// IconSize is the renderer-context equivalent of IconSize.
func (rd *Renderer) IconSize() int {
	return IRound(0.8 * float32(rd.Unit()))
}

// WidgetRadius returns a widget's corner radius at this renderer's scale.
func (rd *Renderer) WidgetRadius(w *WCol) float32 {
	return w.Roundness * float32(rd.Unit())
}

// SpaceX returns horizontal widget spacing at this renderer's scale.
func (rd *Renderer) SpaceX() int {
	return IRound(0.2 * float32(rd.Unit()))
}

// SpaceY returns vertical widget spacing at this renderer's scale.
func (rd *Renderer) SpaceY() int {
	return max(1, IRound(2*rd.Scale()))
}

// ThemeSnapshot returns the renderer context's immutable theme, or its theme
// snapshot when the renderer is not attached to a context.
func (rd *Renderer) ThemeSnapshot() *Theme {
	if rd != nil && rd.Ctx != nil {
		return rd.Ctx.ThemeSnapshot()
	}
	if rd != nil && rd.Theme != nil {
		return rd.Theme
	}

	return ActiveTheme()
}
