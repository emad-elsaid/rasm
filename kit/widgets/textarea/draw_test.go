// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/fieldtest"
	"github.com/stretchr/testify/require"
)

func TestTextarea_CaretRect(t *testing.T) {
	w := New("one\ntwo\n三", Opt{Rows: 2})
	s := coretest.New(w, 160, 40)
	defer s.Close()
	s.Ctx.FocusNode(w)
	s.Frame()
	first := w.CaretRect()
	s.Key("", "End", kit.Ctrl)
	last := w.CaretRect()
	require.Positive(t, w.scroll)
	require.Greater(t, last.Xmin, first.Xmin)
	require.Less(t, last.Ymin, first.Ymin+2*first.H())
	w.ime.Text, w.ime.Cursor = "ab", 1
	composing := w.CaretRect()
	require.Greater(t, composing.Xmin, last.Xmin)
	s.Frame()
	require.Equal(t, composing, kit.R(w.ime.CaretX, w.ime.CaretY, w.ime.CaretW, w.ime.CaretH))
}

func TestTextarea_Draw(t *testing.T) {
	require.NoError(t, kit.SetTheme("dark"))
	kit.SetScale(1)
	fieldtest.Frame(240, 140)
	ta := textareaRig(t, 240, 140)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	ctx.Layout()
	ta.scroll = 0

	kit.DrawTree(ta, fieldtest.Renderer)
	bg := fieldtest.Pixel(fieldtest.Renderer.R, 200, 100)
	require.Equal(t, uint32(0x181818), bg, "focused text field background (inner_sel)")

	cx := ta.X + fieldtest.Renderer.Pad()
	cy := ta.Y + fieldtest.Renderer.Pad()/2 + 1
	caret := fieldtest.Pixel(fieldtest.Renderer.R, cx, cy)
	require.Equal(t, uint32(0x71A8FF), caret, "the caret paints the cursor color")

	// a selection behind spaces: no glyph ink over it
	TextareaSetText(ta, "    \nzz")
	TextareaSetSelection(ta, 0, 4)
	ctx.Layout()
	kit.DrawTree(ta, fieldtest.Renderer)
	sx := ta.X + fieldtest.Renderer.Pad() + int(fieldtest.Renderer.TextWidth("  ", false))
	sy := ta.Y + fieldtest.Renderer.Pad()/2 + taLineH(ta)/2
	sel := fieldtest.Pixel(fieldtest.Renderer.R, sx, sy)
	want := blendBytes([4]uint8{24, 24, 24}, fieldtest.Renderer.ThemeSnapshot().Selection)
	require.InDelta(t, int(want[0]), int(byte(sel>>16)), 1)
	require.InDelta(t, int(want[1]), int(byte(sel>>8)), 1)
	require.InDelta(t, int(want[2]), int(byte(sel)), 1)

	// text ink is brighter than the field it sits on
	TextareaSetSelection(ta, 0, 0)
	TextareaSetText(ta, "MMMM")
	ctx.Layout()
	kit.DrawTree(ta, fieldtest.Renderer)
	bright := 0

	for y := ta.Y + fieldtest.Renderer.Pad()/2; y < ta.Y+fieldtest.Renderer.Pad()/2+taLineH(ta); y++ {
		for x := ta.X + fieldtest.Renderer.Pad(); x < ta.X+fieldtest.Renderer.Pad()+int(fieldtest.Renderer.TextWidth("MMMM", false)); x++ {
			if fieldtest.Pixel(fieldtest.Renderer.R, x, y)&0xFF > 200 {
				bright++
			}
		}
	}
	require.Greater(t, bright, 0, "the text draws bright pixels")
}
