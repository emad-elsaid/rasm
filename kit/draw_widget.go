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

// Widget kinds (BK_WIDGET_*).
type WidgetKind int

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

// DrawWidget is BK_draw_widget. textRect, when not nil, receives the
// rect the widget gave its text: the trimmed widget rect for NUMBER,
// SLIDER, CHECKBOX, RADIO and MENU, the converted text rect for the
// kinds that take one, the whole rect otherwise.
func DrawWidget(r *gpu.Raster, spec *WidgetSpec, textRect *Rect) {
	if r == nil || spec == nil {
		return
	}
	saved := Active
	own := Active.R != r
	if own { // outside a render: the whole raster
		Active.R = r
		ClipReset(r.Width(), r.Height())
	}
	clip := spec.Clip[2] > spec.Clip[0]
	if clip {
		x0 := int(floorf(spec.Clip[0]))
		y0 := int(floorf(spec.Clip[1]))
		ClipPush(x0, y0, int(math.Ceil(float64(spec.Clip[2])))-x0, int(math.Ceil(float64(spec.Clip[3])))-y0)
	}
	if Active.Clip[2] > Active.Clip[0] && Active.Clip[3] > Active.Clip[1] {
		wdDraw(spec, textRect)
	}
	if clip {
		ClipPop()
	}
	if own {
		Active = saved
		if Active.R != nil {
			clipApply()
		}
	}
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
	x0 := iround(f[0])
	y0 := iround(f[1])
	return Rect{x0, y0, iround(f[0] + f[2]), iround(f[1] + f[3])}
}

// wdTextIn is wd_text_in: bk_text_in with the margin narrowed when the
// caller sized the widget tighter than Blender's padding.
func wdTextIn(r Rect, s string, color [4]uint8, align int) {
	if s == "" {
		return
	}
	tw := TextWidth(s, false)
	pad := Pad()
	if tw+2*float32(pad) > float32(r.W()) {
		pad = maxi(0, int(floorf((float32(r.W())-tw)*0.5)))
	}
	TextInPad(r, s, color, align, false, pad)
}

// wdNumberTexts is wd_number_texts: label left and value right, or the
// value (else the label) centered.
func wdNumberTexts(r Rect, label, val string, color [4]uint8) {
	if label != "" && val != "" {
		vw := TextWidth(val, false)
		lr := r
		lr.Xmax = int(float32(r.Xmax) - vw - float32(Pad()))
		TextIn(lr, label, color, AlignLeft, false)
		TextIn(r, val, color, AlignRight, false)
		return
	}
	if val == "" {
		val = label
	}
	TextIn(r, val, color, AlignCenter, false)
}

// wdTextAt is wd_text_at: text placed at text_rect from its x, vertically
// centered, or the widget's own placement when text_rect has no width.
func wdTextAt(w *WidgetSpec, fallback Rect, s string, color [4]uint8, align int) {
	if s == "" {
		return
	}
	if w.TextRect[2] <= 0 {
		a := align
		if a < 0 {
			a = AlignLeft
		}
		TextIn(fallback, s, color, a, false)
		return
	}
	tr := wdRect(w.TextRect)
	tw := TextWidth(s, false)
	x := w.TextRect[0]
	if align == AlignCenter {
		x += (w.TextRect[2] - tw) * 0.5
	} else if align == AlignRight {
		x += w.TextRect[2] - tw
	}
	TextOut(x, TextBaseline(tr), s, color, false)
}

// wdOwnTextRect is the rect wd_text_at places text in.
func wdOwnTextRect(w *WidgetSpec, fallback Rect) Rect {
	if w.TextRect[2] > 0 {
		return wdRect(w.TextRect)
	}
	return fallback
}

func wdDraw(w *WidgetSpec, textRect *Rect) {
	r := wdRect(w.Rect)
	ws := w.State
	st := wsState(ws)
	corners := w.Corners
	enabled := ws&WsDisabled == 0
	out := r
	var wc WCol
	switch w.Kind {
	case WidgetKindButton, WidgetKindToggle, WidgetKindArrow: // button_draw, toggle_draw
		theme := &activeTheme.Regular
		if w.Kind == WidgetKindToggle {
			theme = &activeTheme.Toggle
		}
		WidgetState(&wc, theme, st)
		WidgetBut(&wc, r, st, corners) // flat: nothing unless hovered
		tc := wc.Text
		if st&STNoEmboss != 0 {
			tc = activeTheme.Text
		}
		if w.Kind == WidgetKindArrow {
			dir := int(w.Value) // 0 right, 1 down, 2 left, 3 up
			d := byte('h')
			if dir >= 1 && dir <= 3 {
				d = "hvlt"[dir]
			}
			size := 0.2*fminf(float32(r.W()), float32(r.H())) + 0.5
			Tria(float32(r.Xmin)+float32(r.W())*0.5, float32(r.Ymin)+float32(r.H())*0.5,
				d, RGBA(tc), size)
		} else {
			align := w.Align
			if align < 0 {
				align = AlignCenter
			}
			wdTextIn(r, w.Text, tc, align)
		}
	case WidgetKindCheckbox: // checkbox_draw
		WidgetState(&wc, &activeTheme.Option, st)
		WidgetOptionbut(&wc, &r, st)
		tc := wc.Text
		if !enabled {
			tc[3] /= 2
		}
		TextInPad(r, w.Text, tc, AlignLeft, false, 0)
		out = r
	case WidgetKindRadio: // widget_optionbut, with a round box and a dot
		WidgetState(&wc, &activeTheme.Option, st)
		rt := r
		rt.Xmax = rt.Xmin + rt.H()
		delta := int((float32(rt.H()) - 2*Px()) / 6)
		rt.Ymin += delta
		rt.Ymax -= delta
		rt.Xmax -= 2 * delta
		var wtb widgetBase
		widgetInit(&wtb)
		roundBoxEdges(&wtb, CnrAll, rt, 0.5*float32(rt.H()))
		widgetbaseDraw(&wtb, &wc)
		if st&STSelect != 0 {
			Active.R.Circle(
				float32(rt.Xmin)+float32(rt.W())*0.5,
				float32(rt.Ymin)+float32(rt.H())*0.5,
				float32(rt.H())*0.2, 0, RGBA(wc.Item))
		}
		r.Xmin = rt.Xmax + int(float32(delta)*0.9)
		tc := wc.Text
		if !enabled {
			tc[3] /= 2
		}
		TextInPad(r, w.Text, tc, AlignLeft, false, 0)
		out = r
	case WidgetKindNumber, WidgetKindSlider:
		if ws&WsEditing != 0 { // draw_editing: the caller draws the text
			WidgetState(&wc, &activeTheme.Textfield, STSelect|STTextInput)
			WidgetTextbut(&wc, r, STSelect, corners)
			break
		}
		if w.Kind == WidgetKindNumber { // number_draw
			WidgetState(&wc, &activeTheme.Num, st)
			WidgetNumbut(&wc, &r, st, corners)
		} else { // slider_draw
			WidgetState(&wc, &activeTheme.Numslider, st)
			WidgetNumslider(&wc, &r, st, corners, w.Value)
		}
		wdNumberTexts(r, w.Text, w.Text2, wc.Text)
		out = r
	case WidgetKindText: // text_draw
		if ws&WsEditing != 0 {
			st = STSelect | STTextInput
		}
		WidgetState(&wc, &activeTheme.Textfield, st)
		WidgetTextbut(&wc, r, st, corners)
		TextIn(r, w.Text, wc.Text, AlignLeft, false)
	case WidgetKindMenu: // dropdown_draw
		WidgetState(&wc, &activeTheme.Menu, st)
		WidgetMenubut(&wc, &r, st, corners)
		align := w.Align
		if align < 0 {
			align = AlignLeft
		}
		wdTextIn(r, w.Text, wc.Text, align)
		out = r
	case WidgetKindPulldown:
		WidgetState(&wc, &activeTheme.Pulldown, st&^STSelect)
		pst := st
		if st&STSelect != 0 {
			pst = STHover
		}
		WidgetPulldownbut(&wc, r, pst, corners)
		align := w.Align
		if align < 0 {
			align = AlignCenter
		}
		wdTextAt(w, r, w.Text, wc.Text, align)
		out = wdOwnTextRect(w, r)
	case WidgetKindMenuItem: // menu_draw, one row
		mi := &activeTheme.MenuItem
		mst := 0
		if !enabled {
			mst = STDisabled
		}
		if ws&WsHover != 0 {
			mst |= STHover
		}
		if ws&(WsSelected|WsPressed) != 0 {
			mst |= STActiveDefault
		}
		WidgetStateMenuItem(&wc, mi, mst)
		wr := r
		if mst&(STHover|STActiveDefault) != 0 {
			WidgetMenuItemBut(&wc, &wr)
		}
		check := int(w.Value)
		if check == 1 || check == 2 { // menu_check_icon
			s := iround(0.6 * float32(Unit()))
			cr := R(int(w.Aux[0]-float32(s)*0.5), int(w.Aux[1]-float32(s)*0.5), s, s)
			var oc WCol
			cst := 0
			if check == 2 {
				cst = STSelect
			}
			WidgetState(&oc, &activeTheme.Option, cst)
			WidgetOptionbut(&oc, &cr, cst)
		}
		ClipPush(r.Xmin, r.Ymin, r.W(), r.H())
		wdTextAt(w, r, w.Text, wc.Text, AlignLeft)
		if w.Text2 != "" {
			sc := wc.Text
			sc[3] = uint8(float32(sc[3]) * 0.55)
			sw := TextWidth(w.Text2, false)
			right := float32(r.Xmax - Pad())
			if w.TextRect[2] > 0 {
				right = w.TextRect[0] + w.TextRect[2]
			}
			TextOut(right-sw, TextBaseline(r), w.Text2, sc, false)
		}
		ClipPop()
		if check == 3 {
			ac := wc.Text
			ac[3] = uint8(float32(ac[3]) * 0.8)
			Icon(IconsLookup("RIGHTARROW"), float32(r.Xmax)-0.5*float32(Unit()),
				float32(r.Ymin)+float32(r.H())*0.5, &ac, 1.0, 0.6*float32(Unit()))
		}
		out = wdOwnTextRect(w, r)
	case WidgetKindListItem: // list rows (kit_views.c)
		WidgetState(&wc, &activeTheme.ListItem, st&STSelect)
		wr := r
		WidgetListItemBut(&wc, wr, st&(STSelect|STHover))
		tc := activeTheme.ListItem.Text
		if st&STSelect != 0 {
			tc = activeTheme.ListItem.TextSel
		}
		if !enabled {
			tc[3] /= 2
		}
		wdTextAt(w, r, w.Text, tc, w.Align)
		out = wdOwnTextRect(w, r)
	case WidgetKindDisclosure: // tree_draw_row
		if st&(STHover|STSelect) != 0 {
			WidgetState(&wc, &activeTheme.ListItem, st&STSelect)
			wr := r
			WidgetListItemBut(&wc, wr, st&(STSelect|STHover))
		}
		tc := activeTheme.Text
		if st&STSelect != 0 {
			tc = activeTheme.ListItem.TextSel
		}
		if !enabled {
			tc[3] /= 2
		}
		if w.Aux[0] > 0 {
			name := "DISCLOSURE_TRI_RIGHT"
			if ws&WsOpen != 0 {
				name = "DISCLOSURE_TRI_DOWN"
			}
			Icon(IconsLookup(name), w.Aux[0], float32(r.Ymin)+float32(r.H())*0.5, &tc, 0.8, 0)
		}
		wdTextAt(w, r, w.Text, tc, AlignLeft)
		out = wdOwnTextRect(w, r)
	case WidgetKindSwatch: // swatch_draw
		WidgetState(&wc, &activeTheme.Regular, st&^STSelect)
		opaque := [4]float32{w.Color[0], w.Color[1], w.Color[2], 1}
		rr := r
		WidgetSwatch(&wc, rr, st&^STSelect, corners, opaque)
		if w.Color[3] < 1 {
			rr = r
			ClipPush(r.Xmin+r.W()/2, r.Ymin-2, r.W(), r.H()+4)
			WidgetSwatch(&wc, rr, st&^STSelect, corners, w.Color)
			ClipPop()
		}
	case WidgetKindProgress: // progress_draw
		pst := 0
		if !enabled {
			pst = STDisabled
		}
		WidgetState(&wc, &activeTheme.Progress, pst)
		WidgetProgress(&wc, r, corners, w.Value)
		TextIn(r, w.Text, wc.Text, AlignCenter, false)
	case WidgetKindTab: // tabs_draw, one tab
		active := ws&WsSelected != 0
		tw := activeTheme.Tab
		if !active && ws&WsHover != 0 {
			WidgetActiveColor(&tw)
		}
		c := RGBA(tw.Inner)
		if active {
			c = RGBA(tw.InnerSel)
		}
		RoundBox(float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H()),
			WidgetRadius(&activeTheme.Tab), corners, c)
		tc := tw.Text
		if active {
			tc = tw.TextSel
		}
		if !enabled {
			tc[3] /= 2
		}
		if w.TextRect[2] > 0 {
			tr := wdRect(w.TextRect)
			align := w.Align
			if align < 0 {
				align = AlignCenter
			}
			TextInPad(tr, w.Text, tc, align, false, 0)
			out = tr
		} else {
			TextIn(r, w.Text, tc, AlignCenter, false)
		}
	case WidgetKindPanelHeader: // panel_draw: the header of a top-level panel
		hh := r.H()
		uu := float32(Unit())
		open := ws&WsOpen != 0
		rad := activeTheme.PanelRoundness * 0.5 * uu
		hc := activeTheme.Regular
		hc.Inner = activeTheme.PanelHeader
		if st&STHover != 0 {
			WidgetActiveColor(&hc)
		}
		RoundBox(float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(hh), rad, corners,
			RGBA(hc.Inner))
		isz := float32(IconSize())
		icy := float32(r.Ymin) + float32(hh) - float32(hh)*float32(0.17) - isz*0.5
		if open {
			icy = float32(r.Ymin) + float32(hh) - float32(hh)*float32(0.14) - isz*0.5
		}
		if ws&WsFlat == 0 { // flat: no arrow (a leaf)
			name := "RIGHTARROW"
			if open {
				name = "DOWNARROW_HLT"
			}
			alpha := float32(0.8)
			if !enabled {
				alpha = 0.4
			}
			Icon(IconsLookup(name), float32(r.Xmin)+float32(hh)*0.2+isz*0.5, icy,
				&activeTheme.Text, alpha, 0)
		}
		tr := Rect{r.Xmin + int(1.1*uu) - Pad(), r.Ymin, r.Xmax, r.Ymax + 2}
		if w.TextRect[2] > 0 {
			tr.Xmax = iround(w.TextRect[0] + w.TextRect[2])
		}
		shadow, style := textShadowOn, textShadowStyle
		textShadowOn, textShadowStyle = true, 3
		tc := activeTheme.Text
		if !enabled {
			tc[3] /= 2
		}
		TextIn(tr, w.Text, tc, AlignLeft, false)
		textShadowOn, textShadowStyle = shadow, style
		c := RGBA(activeTheme.PanelOutline)
		if c[3] > 0 {
			Active.R.WidgetBase(&gpu.WidgetBase{
				Rect:      [4]float32{float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(hh)},
				Rad:       rad,
				Radi:      rad - 1,
				Corners:   corners,
				Outline:   c,
				Pixelsize: 1,
			})
		}
		out = tr
	case WidgetKindMenuBack:
		WidgetMenuBack(r, corners)
	case WidgetKindTooltipBack:
		WidgetTooltipBack(r)
	case WidgetKindBox:
		WidgetBox(&activeTheme.Box, r, corners, nil)
	case WidgetKindSeparator:
		f := float32(1)
		if !enabled {
			f = 0.5
		}
		c := RGBAAlpha(activeTheme.Text, 0.15*f)
		if r.H() > r.W() {
			FillF(float32(r.Xmin+r.W()/2), float32(r.Ymin), 1, float32(r.H()), c)
		} else {
			FillF(float32(r.Xmin), float32(r.Ymin+r.H()/2), float32(r.W()), 1, c)
		}
	case WidgetKindLabel:
		tc := activeTheme.Text
		if w.Color[3] >= 0 {
			for k := 0; k < 4; k++ {
				tc[k] = uint8(clampf(w.Color[k]*255+0.5, 0, 255))
			}
		} else if !enabled {
			tc[3] /= 2
		}
		wdTextAt(w, r, w.Text, tc, w.Align)
		out = wdOwnTextRect(w, r)
	}
	if textRect != nil {
		*textRect = out
	}
}
