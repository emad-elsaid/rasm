// Standalone widget drawing: one Blender widget into a raster from a
// plain description instead of a node. Faithful port of kit_draw.c's
// BK_draw_widget, ws_state, wd_rect, wd_text_in, wd_number_texts,
// wd_text_at and wd_draw.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"math"

	"github.com/emad-elsaid/bui-go/gpu"
)

// WidgetKind selects the standalone widget drawing routine.
type WidgetKind int

// Standalone widget kinds correspond to BK_WIDGET_*.
const (
	WidgetKindButton      WidgetKind = 1 + iota // push button, text centered
	WidgetKindToggle                            // toggle button, selected = on
	WidgetKindCheckbox                          // option box + text, selected = checked
	WidgetKindRadio                             // round option + text, selected = chosen
	WidgetKindNumber                            // number field with step arrows
	WidgetKindSlider                            // number slider, value = fill factor
	WidgetKindText                              // text field
	WidgetKindMenu                              // menu button with pulldown arrows
	WidgetKindPulldown                          // header pulldown
	WidgetKindMenuItem                          // menu row, text2 = shortcut
	WidgetKindListItem                          // list row
	WidgetKindSwatch                            // color swatch, color = rgba
	WidgetKindProgress                          // progress bar, value = factor
	WidgetKindTab                               // tab, selected = current
	WidgetKindPanelHeader                       // panel header: arrow + title, open
	WidgetKindDisclosure                        // tree row: triangle + text, open
	WidgetKindMenuBack                          // menu/popup backdrop with shadow
	WidgetKindTooltipBack                       // tooltip backdrop
	WidgetKindSeparator                         // separator line
	WidgetKindLabel                             // text alone at text rect
	WidgetKindArrow                             // button with a triangle
	WidgetKindBox                               // box backdrop
)

// Widget state flags (BK_WS_*).
const (
	WsHover      = 1 << 0
	WsPressed    = 1 << 1
	WsSelected   = 1 << 2
	WsDisabled   = 1 << 3
	WsEditing    = 1 << 4 // text being typed
	WsHoverLeft  = 1 << 5 // number field: over the left arrow
	WsHoverRight = 1 << 6
	WsMixed      = 1 << 7 // checkbox: indeterminate
	WsFlat       = 1 << 8 // no emboss: backdrop on hover only
	WsOpen       = 1 << 9 // panel header / tree row expanded
)

// AlignAuto is the C's align = -1: the widget's own text placement.
const AlignAuto = -1

// WidgetSpec is BKWidgetDraw: what to draw and how.
// Rect, Clip and TextRect follow the C float layout: {x, y, w, h} for
// Rect, {x0, y0, x1, y1} for Clip (x1 <= x0: none) and TextRect
// ({w <= 0: the widget's own placement}).
type WidgetSpec struct {
	Kind     WidgetKind
	State    int
	Corners  int
	Align    int
	Rect     [4]float32
	Clip     [4]float32
	TextRect [4]float32
	Value    float32    // slider/progress factor; menu item 1/2 check off/on, 3 submenu; arrow direction
	Color    [4]float32 // swatch color; label text color (alpha < 0: theme, 0: no text)
	Aux      [4]float32 // disclosure triangle center x; menu item check box center
	Text     string     // label (may be empty)
	Text2    string     // number/slider value text; menu item shortcut
}

// DrawWidget returns the widget's text bounds and whether drawing proceeded.
func (rd *Renderer) DrawWidget(spec *WidgetSpec) (Rect, bool) {
	if rd == nil || rd.R == nil || spec == nil {
		return Rect{}, false
	}

	if spec.Clip[2] > spec.Clip[0] {
		x0 := int(FloorF(spec.Clip[0]))
		y0 := int(FloorF(spec.Clip[1]))
		rd.ClipPush(x0, y0, int(math.Ceil(float64(spec.Clip[2])))-x0, int(math.Ceil(float64(spec.Clip[3])))-y0)
		defer rd.ClipPop()
	}
	if rd.Clip[2] <= rd.Clip[0] || rd.Clip[3] <= rd.Clip[1] {
		return Rect{}, false
	}

	return rd.wdDraw(spec), true
}

// wsState is ws_state: BK_WS_* to ST_*.
func wsState(ws int) int {
	st := 0
	if ws&WsDisabled != 0 {
		st |= STDisabled
	} else if ws&WsHover != 0 {
		st |= STHover
	}
	if ws&(WsPressed|WsSelected) != 0 {
		st = (st &^ STHover) | STSelect
	}
	if ws&WsHoverLeft != 0 {
		st |= STHoverLeft
	}
	if ws&WsHoverRight != 0 {
		st |= STHoverRight
	}
	if ws&WsMixed != 0 {
		st |= STIndeterminate
	}
	if ws&WsFlat != 0 {
		st |= STNoEmboss
	}

	return st
}

// wdRect is wd_rect: the C float {x, y, w, h} to a max-exclusive rect.
func wdRect(f [4]float32) Rect {
	x0 := IRound(f[0])
	y0 := IRound(f[1])

	return Rect{x0, y0, IRound(f[0] + f[2]), IRound(f[1] + f[3])}
}

// wdTextIn is wd_text_in: bk_text_in with the margin narrowed when the
// caller sized the widget tighter than Blender's padding.
func (rd *Renderer) wdTextIn(r Rect, s string, color [4]uint8, align int) {
	if s == "" {
		return
	}
	tw := rd.TextWidth(s, false)
	pad := rd.Pad()
	if tw+2*float32(pad) > float32(r.W()) {
		pad = max(0, int(FloorF((float32(r.W())-tw)*0.5)))
	}
	rd.TextInPad(r, s, color, align, false, pad)
}

// wdNumberTexts is wd_number_texts: label left and value right, or the
// value (else the label) centered.
func (rd *Renderer) wdNumberTexts(r Rect, label, val string, color [4]uint8) {
	if label != "" && val != "" {
		vw := rd.TextWidth(val, false)
		lr := r
		lr.Xmax = int(float32(r.Xmax) - vw - float32(rd.Pad()))
		rd.TextIn(lr, label, color, AlignLeft, false)
		rd.TextIn(r, val, color, AlignRight, false)

		return
	}
	if val == "" {
		val = label
	}
	rd.TextIn(r, val, color, AlignCenter, false)
}

// wdTextAt is wd_text_at: text placed at text_rect from its x, vertically
// centered, or the widget's own placement when text_rect has no width.
func (rd *Renderer) wdTextAt(w *WidgetSpec, fallback Rect, s string, color [4]uint8, align int) {
	if s == "" {
		return
	}
	if w.TextRect[2] <= 0 {
		a := align
		if a < 0 {
			a = AlignLeft
		}
		rd.TextIn(fallback, s, color, a, false)

		return
	}
	tr := wdRect(w.TextRect)
	tw := rd.TextWidth(s, false)
	x := w.TextRect[0]

	switch align {
	case AlignCenter:
		x += (w.TextRect[2] - tw) * 0.5
	case AlignRight:
		x += w.TextRect[2] - tw
	}
	rd.TextOut(x, rd.TextBaseline(tr), s, color, false)
}

// wdOwnTextRect is the rect wd_text_at places text in.
func wdOwnTextRect(w *WidgetSpec, fallback Rect) Rect {
	if w.TextRect[2] > 0 {
		return wdRect(w.TextRect)
	}

	return fallback
}

func (w *WidgetSpec) textAlign(fallback int) int {
	if w.Align < 0 {
		return fallback
	}

	return w.Align
}

func (w *WidgetSpec) textColor(c [4]uint8) [4]uint8 {
	if w.State&WsDisabled != 0 {
		c[3] /= 2
	}

	return c
}

func (rd *Renderer) wdDraw(w *WidgetSpec) Rect {
	r := wdRect(w.Rect)
	st := wsState(w.State)

	switch w.Kind {
	case WidgetKindButton, WidgetKindToggle, WidgetKindArrow:
		rd.wdButton(w, r, st)
	case WidgetKindCheckbox, WidgetKindRadio:
		return rd.wdOption(w, r, st)
	case WidgetKindNumber, WidgetKindSlider, WidgetKindText:
		return rd.wdField(w, r, st)
	case WidgetKindMenu, WidgetKindPulldown:
		return rd.wdMenu(w, r, st)
	case WidgetKindMenuItem:
		return rd.wdMenuItem(w, r)
	case WidgetKindListItem, WidgetKindDisclosure:
		return rd.wdListItem(w, r, st)
	case WidgetKindSwatch:
		rd.wdSwatch(w, r, st&^STSelect)
	case WidgetKindProgress:
		wc := WidgetState(&rd.Theme.Progress, st&STDisabled)
		rd.WidgetProgress(&wc, r, w.Corners, w.Value)
		rd.TextIn(r, w.Text, wc.Text, AlignCenter, false)
	case WidgetKindTab:
		return rd.wdTab(w, r)
	case WidgetKindPanelHeader:
		return rd.wdPanelHeader(w, r, st)
	case WidgetKindMenuBack:
		rd.WidgetMenuBack(r, w.Corners)
	case WidgetKindTooltipBack:
		rd.WidgetTooltipBack(r)
	case WidgetKindBox:
		rd.WidgetBox(&rd.Theme.Box, r, w.Corners, nil)
	case WidgetKindSeparator:
		rd.wdSeparator(r, st)
	case WidgetKindLabel:
		return rd.wdLabel(w, r)
	}

	return r
}

func (rd *Renderer) wdButton(w *WidgetSpec, r Rect, st int) {
	theme := &rd.Theme.Regular
	if w.Kind == WidgetKindToggle {
		theme = &rd.Theme.Toggle
	}
	wc := WidgetState(theme, st)
	rd.WidgetBut(&wc, r, st, w.Corners) // flat: nothing unless hovered

	tc := wc.Text
	if st&STNoEmboss != 0 {
		tc = rd.Theme.Text
	}
	if w.Kind != WidgetKindArrow {
		rd.wdTextIn(r, w.Text, tc, w.textAlign(AlignCenter))

		return
	}

	dir := int(w.Value) // 0 right, 1 down, 2 left, 3 up
	d := byte('h')
	if dir >= 1 && dir <= 3 {
		d = "hvlt"[dir]
	}
	size := 0.2*min(float32(r.W()), float32(r.H())) + 0.5
	rd.Tria(float32(r.Xmin)+float32(r.W())*0.5, float32(r.Ymin)+float32(r.H())*0.5,
		d, RGBA(tc), size)
}

func (rd *Renderer) wdOption(w *WidgetSpec, r Rect, st int) Rect {
	wc := WidgetState(&rd.Theme.Option, st)
	if w.Kind == WidgetKindCheckbox {
		rd.WidgetOptionbut(&wc, &r, st)
	} else {
		rt, textX := rd.optionRect(r)
		wtb := rd.newWidgetBase()
		roundBoxEdges(rd, &wtb, CnrAll, rt, 0.5*float32(rt.H()))
		rd.widgetbaseDraw(&wtb, &wc)
		if st&STSelect != 0 {
			rd.R.Circle(
				float32(rt.Xmin)+float32(rt.W())*0.5,
				float32(rt.Ymin)+float32(rt.H())*0.5,
				float32(rt.H())*0.2, 0, RGBA(wc.Item))
		}
		r.Xmin = textX
	}

	rd.TextInPad(r, w.Text, w.textColor(wc.Text), AlignLeft, false, 0)

	return r
}

func (rd *Renderer) wdField(w *WidgetSpec, r Rect, st int) Rect {
	if w.Kind == WidgetKindText {
		if w.State&WsEditing != 0 {
			st = STSelect | STTextInput
		}
		wc := WidgetState(&rd.Theme.Textfield, st)
		rd.WidgetTextbut(&wc, r, st, w.Corners)
		rd.TextIn(r, w.Text, wc.Text, AlignLeft, false)

		return r
	}

	if w.State&WsEditing != 0 { // draw_editing: the caller draws the text
		wc := WidgetState(&rd.Theme.Textfield, STSelect|STTextInput)
		rd.WidgetTextbut(&wc, r, STSelect, w.Corners)

		return r
	}

	var wc WCol
	if w.Kind == WidgetKindNumber { // number_draw
		wc = WidgetState(&rd.Theme.Num, st)
		rd.WidgetNumbut(&wc, &r, st, w.Corners)
	} else { // slider_draw
		wc = WidgetState(&rd.Theme.Numslider, st)
		rd.WidgetNumslider(&wc, &r, st, w.Corners, w.Value)
	}
	rd.wdNumberTexts(r, w.Text, w.Text2, wc.Text)

	return r
}

func (rd *Renderer) wdMenu(w *WidgetSpec, r Rect, st int) Rect {
	if w.Kind == WidgetKindMenu {
		wc := WidgetState(&rd.Theme.Menu, st)
		rd.WidgetMenubut(&wc, &r, st, w.Corners)
		rd.wdTextIn(r, w.Text, wc.Text, w.textAlign(AlignLeft))

		return r
	}

	wc := WidgetState(&rd.Theme.Pulldown, st&^STSelect)
	pst := st
	if st&STSelect != 0 {
		pst = STHover
	}
	rd.WidgetPulldownbut(&wc, r, pst, w.Corners)
	rd.wdTextAt(w, r, w.Text, wc.Text, w.textAlign(AlignCenter))

	return wdOwnTextRect(w, r)
}

func (rd *Renderer) wdMenuItem(w *WidgetSpec, r Rect) Rect {
	mst := 0
	if w.State&WsDisabled != 0 {
		mst = STDisabled
	}
	if w.State&WsHover != 0 {
		mst |= STHover
	}
	if w.State&(WsSelected|WsPressed) != 0 {
		mst |= STActiveDefault
	}

	wc := WidgetStateMenuItem(&rd.Theme.MenuItem, mst)
	if mst&(STHover|STActiveDefault) != 0 {
		wr := r
		rd.WidgetMenuItemBut(&wc, &wr)
	}

	check := int(w.Value)
	if check == 1 || check == 2 { // menu_check_icon
		s := IRound(0.6 * float32(rd.Unit()))
		cr := R(int(w.Aux[0]-float32(s)*0.5), int(w.Aux[1]-float32(s)*0.5), s, s)
		cst := 0
		if check == 2 {
			cst = STSelect
		}
		oc := WidgetState(&rd.Theme.Option, cst)
		rd.WidgetOptionbut(&oc, &cr, cst)
	}

	rd.wdMenuText(w, r, wc.Text)
	if check == 3 {
		ac := wc.Text
		ac[3] = uint8(float32(ac[3]) * 0.8)
		rd.Icon(IconsLookup("RIGHTARROW"), float32(r.Xmax)-0.5*float32(rd.Unit()),
			float32(r.Ymin)+float32(r.H())*0.5, &ac, 1.0, 0.6*float32(rd.Unit()))
	}

	return wdOwnTextRect(w, r)
}

func (rd *Renderer) wdMenuText(w *WidgetSpec, r Rect, tc [4]uint8) {
	rd.ClipPush(r.Xmin, r.Ymin, r.W(), r.H())
	defer rd.ClipPop()
	rd.wdTextAt(w, r, w.Text, tc, AlignLeft)
	if w.Text2 == "" {
		return
	}

	sc := tc
	sc[3] = uint8(float32(sc[3]) * 0.55)
	sw := rd.TextWidth(w.Text2, false)
	right := float32(r.Xmax - rd.Pad())
	if w.TextRect[2] > 0 {
		right = w.TextRect[0] + w.TextRect[2]
	}
	rd.TextOut(right-sw, rd.TextBaseline(r), w.Text2, sc, false)
}

func (rd *Renderer) wdListItem(w *WidgetSpec, r Rect, st int) Rect {
	disclosure := w.Kind == WidgetKindDisclosure
	if !disclosure || st&(STHover|STSelect) != 0 {
		wc := WidgetState(&rd.Theme.ListItem, st&STSelect)
		rd.WidgetListItemBut(&wc, r, st&(STSelect|STHover))
	}

	tc := rd.Theme.ListItem.Text
	align := w.Align
	if disclosure {
		tc = rd.Theme.Text
		align = AlignLeft
	}
	if st&STSelect != 0 {
		tc = rd.Theme.ListItem.TextSel
	}
	tc = w.textColor(tc)

	if disclosure && w.Aux[0] > 0 {
		name := "DISCLOSURE_TRI_RIGHT"
		if w.State&WsOpen != 0 {
			name = "DISCLOSURE_TRI_DOWN"
		}
		rd.Icon(IconsLookup(name), w.Aux[0], float32(r.Ymin)+float32(r.H())*0.5, &tc, 0.8, 0)
	}
	rd.wdTextAt(w, r, w.Text, tc, align)

	return wdOwnTextRect(w, r)
}

func (rd *Renderer) wdSwatch(w *WidgetSpec, r Rect, st int) {
	wc := WidgetState(&rd.Theme.Regular, st)
	opaque := w.Color
	opaque[3] = 1
	rd.WidgetSwatch(&wc, r, st, w.Corners, opaque)
	if w.Color[3] < 1 {
		rd.ClipPush(r.Xmin+r.W()/2, r.Ymin-2, r.W(), r.H()+4)
		rd.WidgetSwatch(&wc, r, st, w.Corners, w.Color)
		rd.ClipPop()
	}
}

func (rd *Renderer) wdTab(w *WidgetSpec, r Rect) Rect {
	active := w.State&WsSelected != 0
	tw := rd.Theme.Tab
	if !active && w.State&WsHover != 0 {
		WidgetActiveColor(&tw)
	}

	bg, tc := tw.Inner, tw.Text
	if active {
		bg, tc = tw.InnerSel, tw.TextSel
	}
	rd.RoundBox(float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H()),
		rd.WidgetRadius(&rd.Theme.Tab), w.Corners, RGBA(bg))

	tc = w.textColor(tc)
	if w.TextRect[2] > 0 {
		tr := wdRect(w.TextRect)
		rd.TextInPad(tr, w.Text, tc, w.textAlign(AlignCenter), false, 0)

		return tr
	}
	rd.TextIn(r, w.Text, tc, AlignCenter, false)

	return r
}

func (rd *Renderer) wdPanelHeader(w *WidgetSpec, r Rect, st int) Rect {
	hh := r.H()
	uu := float32(rd.Unit())
	rad := rd.Theme.PanelRoundness * 0.5 * uu
	hc := rd.Theme.Regular
	hc.Inner = rd.Theme.PanelHeader
	if st&STHover != 0 {
		WidgetActiveColor(&hc)
	}
	rd.RoundBox(float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(hh), rad, w.Corners,
		RGBA(hc.Inner))
	if w.State&WsFlat == 0 {
		rd.wdPanelArrow(w, r)
	}

	tr := Rect{r.Xmin + int(1.1*uu) - rd.Pad(), r.Ymin, r.Xmax, r.Ymax + 2}
	if w.TextRect[2] > 0 {
		tr.Xmax = IRound(w.TextRect[0] + w.TextRect[2])
	}
	style := rd.Shadow
	rd.Shadow = 3 // the C swaps only the style, not the on switch
	rd.TextIn(tr, w.Text, w.textColor(rd.Theme.Text), AlignLeft, false)
	rd.Shadow = style

	c := RGBA(rd.Theme.PanelOutline)
	if c[3] > 0 {
		rd.R.WidgetBase(&gpu.WidgetBase{
			Rect:      [4]float32{float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(hh)},
			Rad:       rad,
			Radi:      rad - 1,
			Corners:   w.Corners,
			Outline:   c,
			Pixelsize: 1,
		})
	}

	return tr
}

func (rd *Renderer) wdPanelArrow(w *WidgetSpec, r Rect) {
	hh := float32(r.H())
	isz := float32(rd.IconSize())
	name := "RIGHTARROW"
	offset := float32(0.17)
	if w.State&WsOpen != 0 {
		name = "DOWNARROW_HLT"
		offset = 0.14
	}

	alpha := float32(0.8)
	if w.State&WsDisabled != 0 {
		alpha = 0.4
	}
	icy := float32(r.Ymin) + hh - hh*offset - isz*0.5
	rd.Icon(IconsLookup(name), float32(r.Xmin)+hh*0.2+isz*0.5, icy, &rd.Theme.Text, alpha, 0)
}

func (rd *Renderer) wdSeparator(r Rect, st int) {
	f := float32(1)
	if st&STDisabled != 0 {
		f = 0.5
	}
	c := RGBAAlpha(rd.Theme.Text, 0.15*f)
	if r.H() > r.W() {
		rd.FillF(float32(r.Xmin+r.W()/2), float32(r.Ymin), 1, float32(r.H()), c)
	} else {
		rd.FillF(float32(r.Xmin), float32(r.Ymin+r.H()/2), float32(r.W()), 1, c)
	}
}

func (rd *Renderer) wdLabel(w *WidgetSpec, r Rect) Rect {
	tc := w.textColor(rd.Theme.Text)
	if w.Color[3] >= 0 {
		for k := range 4 {
			tc[k] = uint8(ClampF(w.Color[k]*255+0.5, 0, 255))
		}
	}
	rd.wdTextAt(w, r, w.Text, tc, w.Align)

	return wdOwnTextRect(w, r)
}
