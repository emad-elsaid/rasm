// Multi-line text areas: a UTF-8 buffer with caret, selection, colored
// spans (tags), wrapping, vertical scrolling and editing keys.
// Faithful port of upstream kit/intern/kit_textarea.c's TAData, line
// breaking, input, drawing and the BK_textarea_* helpers.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package textarea

import (
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
)

// TextSpan is BKTextSpan: a styled byte range (Tk text tags).
type TextSpan struct {
	Start, End int
	Fg, Bg     [4]float32
	HasFg      bool
	HasBg      bool
}

// textareaData is TAData.
type textareaData struct {
	text      string
	len       int
	caret     int
	anchor    int // < 0: no selection
	wantX     float32
	scroll    int // first visible line
	lines     []int
	soft      []bool // soft[i]: line i continues line i-1 (wrapped)
	nlines    int
	grow      bool // wraps at the width, sized by its lines (field-sizing: content)
	nowrap    bool // "wrap" 0: the browser look's wrap="off"
	wrappedPx int
	wrappedH  int
	barDrag   bool
	pad       [4]float32 // CSS padding (top, right, bottom, left) of a growing field
	maxH      float32    // CSS max-height of a growing field (0: none)
	measureW  int        // a width to measure the natural height at (0: the node's own)
	spans     []TextSpan
	rowsSet   bool        // "rows" was given (the browser look defaults to 2)
	ime       kit.ImeComp // the IME composition at the caret
}

// taData is TAR(n).
func taData(n *kit.Node) *textareaData {
	t, _ := n.Ext.(*textareaData)
	return t
}

// taInit is ta_init.
func (textareaBehaviour) Init(n *kit.Node) {
	t := &textareaData{anchor: -1}
	n.Ext = t
	taReindex(kit.RendererOf(n), n)
	n.Rows = 8
}

// taFree is ta_free.
func (textareaBehaviour) Free(n *kit.Node) { n.Ext = nil }

// The textarea class (bk_cls_textarea).
type textareaBehaviour struct{}

func (textareaBehaviour) ClassName() string { return "textarea" }

func (textareaBehaviour) GetStr(n *kit.Node, key string) (string, bool) {
	if key != "value" {
		return "", false
	}
	return TextareaText(n), true
}

func (textareaBehaviour) SetStr(n *kit.Node, key, v string) bool {
	if key != "value" {
		return false
	}
	return TextareaSetText(n, v)
}

func (textareaBehaviour) Ime(n *kit.Node) *kit.ImeComp {
	if t := taData(n); t != nil {
		return &t.ime
	}
	return nil
}

func (textareaBehaviour) DeleteSelection(n *kit.Node) bool { return TextareaDeleteSelection(n) }

func (textareaBehaviour) DeleteSurrounding(n *kit.Node, before, after int) bool {
	return TextareaDeleteSurrounding(n, before, after)
}

var textareaClass = kit.NewClass(textareaBehaviour{}, kit.ClassMeta{
	A11yRole: kit.RoleMultilineTextInput, Flags: kit.ClsInteractive | kit.ClsDrags,
	Caps: kit.CapMultilineInput, Cursor: kit.CursorText,
})

func init() {
	kit.RegisterClass(textareaClass)
}

// taSetNum is ta_set_num.
func (textareaBehaviour) SetNum(n *kit.Node, key string, v float64) bool {
	rd := kit.RendererOf(n)
	t := taSync(rd, n)
	switch {
	case key == "rows":
		n.Rows = int(v)
		t.rowsSet = true
		n.Relayout()
		return true
	case strings.HasPrefix(key, "pad_") && len(key) == 5 && strings.IndexByte("trbl", key[4]) >= 0:
		// CSS padding, in CSS px
		t.pad[strings.IndexByte("trbl", key[4])] = float32(v)
		n.NatGen = 0
		taReindex(rd, n)
		n.Relayout()
		kit.Invalidate(n)
		return true
	case key == "max_h": // CSS px
		t.maxH = float32(v)
		n.NatGen = 0
		n.Relayout()
		return true
	case key == "measure_w": // the width a following natural size is asked for
		t.measureW = int(v)
		n.Stale()
		return true
	case key == "wrap": // 0: the browser look's wrap="off"
		nowrap := v == 0
		if t.nowrap != nowrap {
			t.nowrap = nowrap
			taReindex(rd, n)
			kit.Invalidate(n)
		}
		return true
	case key == "grow": // field-sizing: content
		grow := v != 0
		if t.grow != grow {
			t.grow = grow
			taReindex(rd, n)
			n.Relayout()
		}
		return true
	}
	return false
}
