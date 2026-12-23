// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func textareaRig(t *testing.T, w, h int) *Textarea {
	t.Helper()

	ta := New("", Opt{})
	require.NotNil(t, ta)

	ctx := rasm.NewContext(ta)

	ctx.WinW, ctx.WinH = w, h
	ctx.Layout()

	return ta
}

func TestTextarea_SetRows(t *testing.T) {
	rd := rasm.NewRenderer()

	ta := textareaRig(t, 240, 200)
	w, h := rasm.Natural(ta, rd)
	require.InDelta(t, 12*rd.LayoutUnit(), w, 0)
	require.InDelta(t, 112.4, h, 0.001, "eight default lines")

	ta.SetRows(4)

	_, h = rasm.Natural(ta, rd)
	require.InDelta(t, 59.6, h, 0.001)
	require.Equal(t, 4, ta.Rows)
}

func TestTextarea_TextValue(t *testing.T) {
	t.Run("ContinuousEditing", func(t *testing.T) {
		ta := textareaRig(t, 240, 120)
		ctx := ta.Ctx()

		defer ctx.Free()

		ctx.History.Limit = 64

		ctx.Focus = &ta.Base
		for range 5000 {
			ctx.Key("é", "e", 0)
			ctx.Key("", "BackSpace", 0)
		}

		ctx.Key("x", "x", 0)
		require.Equal(t, "x", ta.TextValue())

		undo, redo := ctx.History.Depth()
		require.Equal(t, ctx.History.Limit, undo)
		require.Zero(t, redo)
		require.True(t, ctx.History.Undo())
		require.True(t, ctx.History.Redo())
		require.Equal(t, "x", ta.TextValue())
	})

	ta := textareaRig(t, 200, 100)
	ta.SetTextValue("one\ntwo")
	require.Equal(t, "one\ntwo", Text(ta))
	require.Equal(t, "one\ntwo", ta.TextValue())

	Insert(ta, 3, "!")
	require.Equal(t, "one!\ntwo", ta.TextValue())
	Delete(ta, 3, 4)
	require.Equal(t, "one\ntwo", Text(ta))
}

func TestTextarea_SetValueString(t *testing.T) {
	var changes []string

	ta := New("", Opt{OnChange: func(value string) {
		changes = append(changes, value)
	}})
	ctx := rasm.NewContext(ta)
	ta.SetTextValue("first")
	ta.SetValueString("first")
	require.Empty(t, changes)

	ctx.Bind("ctrl+k", "replace")

	ctx.On = func(e rasm.Event) {
		if _, ok := e.(rasm.CallEvent); ok {
			ta.SetValueString("two\nlines")
		}
	}
	ctx.Key("", "k", input.Ctrl)

	require.Equal(t, "two\nlines", Text(ta))
	require.Equal(t, []string{"two\nlines"}, changes)

	undo, _ := ctx.History.Depth()
	require.Equal(t, 1, undo)
	require.True(t, ctx.History.Undo())
	require.Equal(t, "first", ta.TextValue())
}

func TestTextarea_SetGrow(t *testing.T) {
	t.Run("Column resize", func(t *testing.T) {
		ta := New(strings.Repeat("word ", 30), Opt{})
		ta.SetGrow(true)

		ctx := rasm.NewContext(column.New(column.Opt{}, ta))
		defer ctx.Free()

		ctx.Configure(240, 600)

		wide := ta.H

		ctx.Configure(100, 600)
		require.Greater(t, ta.H, wide)
		ctx.Configure(240, 600)
		require.Equal(t, wide, ta.H)
	})

	t.Run("EditAfterLayout", func(t *testing.T) {
		ta := textareaRig(t, 200, 100)
		ta.SetGrow(true)
		ta.Ctx().Layout()

		rd := rasm.RendererOf(ta)
		_, initial := rasm.Natural(ta, rd)
		Insert(ta, 0, "one\ntwo")

		_, taller := rasm.Natural(ta, rd)
		require.Greater(t, taller, initial)
		require.True(t, ta.Ctx().LayoutDirty)
		SetText(ta, "one")

		_, restored := rasm.Natural(ta, rd)
		require.InDelta(t, initial, restored, 0.001)
	})

	ta := textareaRig(t, 100, 100)
	ta.SetGrow(true)
	SetText(ta, strings.Repeat("word ", 30))

	ctx := ta.Ctx()
	ctx.Layout()

	require.Greater(t, ta.nlines, 1)
	require.True(t, ta.soft[1], "a wrapped line continues the one before")

	for i := 1; i < len(ta.lines); i++ {
		require.Greater(t, ta.lines[i], ta.lines[i-1])
	}

	_, _, total := ta.View(0)
	require.Equal(t, ta.nlines, total)

	ta.SetGrow(false)
	ta.SetHTML(true)
	require.True(t, ta.HTMLMode())

	_, _, wrapped := ta.View(0)
	require.Equal(t, total, wrapped)
	ta.SetHTML(false)

	_, _, unwrapped := ta.View(0)
	require.Equal(t, 1, unwrapped)
}

func TestTextarea_SetMaxHeight(t *testing.T) {
	ta := textareaRig(t, 200, 100)
	ta.SetGrow(true)
	SetText(ta, strings.Repeat("word ", 30))

	rd := rasm.RendererOf(ta)
	_, wide := rasm.Natural(ta, rd)

	rasm.Arrange(ta, 0, 0, 70, 100, rd)

	_, resized := rasm.Natural(ta, rd)
	require.Greater(t, resized, wide)
	rasm.Arrange(ta, 0, 0, 200, 100, rd)
	ta.SetMeasureWidth(70)

	_, narrow := rasm.Natural(ta, rd)
	require.Greater(t, narrow, wide)

	ta.SetMaxHeight(48.5)

	_, limited := rasm.Natural(ta, rd)
	require.InDelta(t, 48.5*rd.Scale(), limited, 0.001)

	ta.SetMaxHeight(0)

	_, restored := rasm.Natural(ta, rd)
	require.InDelta(t, narrow, restored, 0.001)
}

// blendBytes is the raster's blend(s, d, 256 * alpha).
func blendBytes(d, s [4]uint8) [4]uint8 {
	f := int(float32(s[3])/255*256 + 0.5)
	nf := 256 - f

	var o [4]uint8

	for i := range 3 {
		o[i] = uint8((int(s[i])*f + int(d[i])*nf + 128) >> 8 & 0xff)
	}

	o[3] = 255

	return o
}

func TestTextarea_Ime(t *testing.T) {
	t.Run("ImeTextareaComposition", func(t *testing.T) {
		ctx, n, r := imeRig(t, "hello")
		ctx.FocusNode(n)
		require.Same(t, &n.Base, ctx.Focus)
		SetCaret(n, 5)

		require.Equal(t, 1, ctx.IME.Event(rasm.ImeCompositionStart, nil))
		require.True(t, ctx.IME.Composing())
		require.Equal(t, 1, ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{
			Composite: "かな", CursorPos: 6, SelStart: 0, SelEnd: 6,
		}))
		require.Equal(t, "かな", n.ime.Text)

		_, drawErr := ctx.Render(r, 300, 200, true)
		require.NoError(t, drawErr)
		require.True(t, n.ime.CandValid)
		require.True(t, n.ime.CaretValid)
		require.GreaterOrEqual(t, n.ime.CaretX, n.X)
		require.Equal(t, taLineH(n), n.ime.CaretH)

		require.Equal(t, 1, ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{
			Result: "世界", CursorPos: -1, SelStart: -1, SelEnd: -1,
		}))
		require.Equal(t, "hello世界", Text(n))

		require.Equal(t, 1, ctx.IME.Event(rasm.ImeCompositionEnd, nil))
		require.False(t, ctx.IME.Composing())
		require.Empty(t, n.ime.Text)
	})

	t.Run("ImeTextareaCommitOnEndEdit", func(t *testing.T) {
		ctx, n, _ := imeRig(t, "hi")
		ctx.FocusNode(n)
		SetCaret(n, 2)
		ctx.IME.Event(rasm.ImeCompositionStart, nil)
		ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "あ", CursorPos: 3, SelStart: -1, SelEnd: -1})
		ctx.FocusNode(nil)
		require.Nil(t, ctx.Focus)
		require.Equal(t, "hiあ", Text(n))
	})
}

func TestDeleteSurrounding(t *testing.T) {
	t.Run("ImeTextareaDeleteSurrounding", func(t *testing.T) {
		ctx, n, _ := imeRig(t, "abcdef")
		ctx.FocusNode(n)
		SetCaret(n, 4)
		require.True(t, ctx.IME.DeleteSurrounding(2, 1))
		require.Equal(t, "abf", Text(n))
		require.Equal(t, 2, Caret(n))
	})

	t.Run("ImeTextareaDeleteSurroundingIgnoresSelection", func(t *testing.T) {
		ctx, n, _ := imeRig(t, "abcdef")
		ctx.FocusNode(n)
		SetCaret(n, 3)

		n.anchor = 1 // selects "bc"

		require.True(t, ctx.IME.DeleteSurrounding(2, 1))
		require.Equal(t, "aef", Text(n))
		require.Equal(t, 1, Caret(n))
		require.Equal(t, -1, n.anchor)
	})
}

func TestSetCaret(t *testing.T) {
	ta := textareaRig(t, 200, 100)
	ctx := ta.Ctx()

	var b strings.Builder

	for i := range 40 {
		fmt.Fprintf(&b, "line %d\n", i)
	}

	b.WriteString("last")
	SetText(ta, b.String())
	ta.SetRows(4)

	ctx.Layout()

	vis := visibleLines(ta)
	require.Less(t, vis, 8)
	SetCaret(ta, 0)
	See(ta, 0)
	require.Equal(t, 0, ta.scroll)

	SetCaret(ta, len(Text(ta)))
	See(ta, Caret(ta))
	require.Equal(t, ta.nlines-vis, ta.scroll)

	first, visible, total := ta.View(0)
	require.Equal(t, ta.nlines-vis, first)
	require.Equal(t, vis, visible)
	require.Equal(t, ta.nlines, total)

	// typing at the end keeps the last line in view
	ctx.FocusNode(ta)
	ctx.Key("!", "!", 0)
	require.Equal(t, ta.nlines-vis, ta.scroll)
}

func TestSetSpans(t *testing.T) {
	rd := rasm.NewRenderer()

	coretest.Frame(rd, 200, 100)

	ta := textareaRig(t, 200, 100)
	SetText(ta, "abc")
	SetSpans(ta, []TextSpan{{Start: 1, End: 2}})
	Insert(ta, 0, "X")

	sp := ta.spans
	require.Equal(t, 2, sp[0].Start, "a span follows text inserted before it")
	require.Equal(t, 3, sp[0].End)
	Delete(ta, 0, 1)

	require.Equal(t, 1, sp[0].Start, "and text deleted before it")
	require.Equal(t, 2, sp[0].End)

	// a background span paints an opaque block behind the text
	SetText(ta, "   ")
	SetSpans(ta, []TextSpan{{
		Start: 0, End: 3, Bg: [4]float32{1, 0, 0, 1}, HasBg: true,
	}})

	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	ctx.Layout()
	rasm.DrawTree(ta, rd)

	sx := ta.X + rd.Pad() + 2
	sy := ta.Y + rd.Pad()/2 + taLineH(ta)/2
	require.Equal(t, uint32(0xFF0000), coretest.Pixel(rd.R, sx, sy)&0xFFFFFF)
}

func TestCaret(t *testing.T) {
	del := []struct {
		name        string
		caret, a, b int
		text        string
		wantCaret   int
	}{
		{"negative start", 6, -5, 2, "cdef", 4},
		{"reversed range", 5, 4, 1, "abcdef", 5},
		{"oversized end", 5, 3, 100, "abc", 3},
		{"both outside", 3, 50, 100, "abcdef", 3},
		{"caret before range", 1, 2, 4, "abef", 1},
	}
	for _, c := range del {
		t.Run("delete "+c.name, func(t *testing.T) {
			ta := textareaRig(t, 200, 100)
			SetText(ta, "abcdef")
			SetCaret(ta, c.caret)
			Delete(ta, c.a, c.b)
			require.Equal(t, c.text, Text(ta))
			require.Equal(t, c.wantCaret, Caret(ta))
		})
	}

	ins := []struct {
		name       string
		caret, off int
		text       string
		wantCaret  int
	}{
		{"past the end", 6, 100, "abcdefXY", 8},
		{"negative offset", 2, -3, "XYabcdef", 4},
		{"after the caret", 2, 4, "abcdXYef", 2},
	}
	for _, c := range ins {
		t.Run("insert "+c.name, func(t *testing.T) {
			ta := textareaRig(t, 200, 100)
			SetText(ta, "abcdef")
			SetCaret(ta, c.caret)
			Insert(ta, c.off, "XY")
			require.Equal(t, c.text, Text(ta))
			require.Equal(t, c.wantCaret, Caret(ta))
		})
	}
}

func TestTextarea_CaretRect(t *testing.T) {
	w := New("one\ntwo\n三", Opt{Rows: 2})
	s := coretest.New(w, 160, 40)

	defer s.Close()

	s.Ctx.FocusNode(w)
	s.Frame()

	first := w.CaretRect()

	s.Key("", "End", input.Ctrl)

	last := w.CaretRect()
	require.Positive(t, w.scroll)
	require.Greater(t, last.Min.X, first.Min.X)
	require.Less(t, last.Min.Y, first.Min.Y+2*first.Dy())

	w.ime.Text, w.ime.Cursor = "ab", 1

	composing := w.CaretRect()
	require.Greater(t, composing.Min.X, last.Min.X)
	s.Frame()
	require.Equal(t, composing, rasm.Pixels(w.ime.CaretX, w.ime.CaretY, w.ime.CaretW, w.ime.CaretH))
}

func TestTextarea_Draw(t *testing.T) {
	rd := rasm.NewRenderer()

	coretest.Frame(rd, 240, 140)

	ta := textareaRig(t, 240, 140)
	ctx := ta.Ctx()
	ctx.FocusNode(ta)
	ctx.Layout()

	ta.scroll = 0

	rasm.DrawTree(ta, rd)

	bg := coretest.Pixel(rd.R, 200, 100)
	require.Equal(t, uint32(0x181818), bg, "focused text field background (inner_sel)")

	cx := ta.X + rd.Pad()
	cy := ta.Y + rd.Pad()/2 + 1
	caret := coretest.Pixel(rd.R, cx, cy)
	require.Equal(t, uint32(0x71A8FF), caret, "the caret paints the cursor color")

	// a selection behind spaces: no glyph ink over it
	SetText(ta, "    \nzz")
	SetSelection(ta, 0, 4)
	ctx.Layout()
	rasm.DrawTree(ta, rd)

	sx := ta.X + rd.Pad() + int(rd.TextWidth("  ", false))
	sy := ta.Y + rd.Pad()/2 + taLineH(ta)/2
	sel := coretest.Pixel(rd.R, sx, sy)
	want := blendBytes([4]uint8{24, 24, 24}, rd.ThemeSnapshot().Selection)

	require.InDelta(t, int(want[0]), sel>>16&0xff, 1)
	require.InDelta(t, int(want[1]), sel>>8&0xff, 1)
	require.InDelta(t, int(want[2]), sel&0xff, 1)

	// text ink is brighter than the field it sits on
	SetSelection(ta, 0, 0)
	SetText(ta, "MMMM")
	ctx.Layout()
	rasm.DrawTree(ta, rd)

	bright := 0

	for y := ta.Y + rd.Pad()/2; y < ta.Y+rd.Pad()/2+taLineH(ta); y++ {
		for x := ta.X + rd.Pad(); x < ta.X+rd.Pad()+int(rd.TextWidth("MMMM", false)); x++ {
			if coretest.Pixel(rd.R, x, y)&0xFF > 200 {
				bright++
			}
		}
	}

	require.Positive(t, bright, "the text draws bright pixels")
}

func imeRig(t *testing.T, text string) (*rasm.Context, *Textarea, *gpu.Raster) {
	t.Helper()

	r := gpu.NewRaster(300, 200)

	root := column.New(column.Opt{}).BaseWidget()
	ctx := rasm.NewContext(root)

	root.X, root.Y, root.W, root.H = 0, 0, 300, 200

	n := New("", Opt{})
	SetText(n, text)
	root.Add(n)
	ctx.Configure(300, 200)
	t.Cleanup(n.Free)

	return ctx, n, r
}

func TestTextarea_Wheel(t *testing.T) {
	w := New("1\n2\n3\n4\n5\n6", Opt{Rows: 2})
	s := coretest.New(w, 200, 40)

	defer s.Close()

	s.Frame()
	s.ScrollPx(10, 10, -1, -5, 0)
	require.Positive(t, w.scroll)
}

func TestTextarea_Press(t *testing.T) {
	t.Run("extend across lines and cut from the touch menu", func(t *testing.T) {
		w := New("first\nsecond", Opt{Rows: 4})
		s := coretest.New(column.New(column.Opt{Padding: 60}, w), 400, 260)

		defer s.Close()

		s.Frame()

		x := float32(w.X + taIns(w, 3))
		y := float32(w.Y + taIns(w, 0))
		h := float32(taLineH(w))
		s.Touch(1, input.TouchDown, x+10, y+h/2, 0)
		s.Advance(600 * time.Millisecond)
		s.Frame()
		s.Touch(1, input.TouchUp, x+10, y+h/2, 0)
		s.Frame()

		require.Equal(t, 5, w.caret)

		right := x + s.Ctx.RD.TextWidth("first", false) + 9
		s.Touch(1, input.TouchDown, right, y+h+9, 0)
		s.Touch(1, input.TouchMove, right+80, y+2*h+9, 0)
		s.Touch(1, input.TouchUp, right+80, y+2*h+9, 0)
		s.Frame()
		require.Equal(t, len("first\nsecond"), w.caret)

		s.Touch(1, input.TouchDown, 20, y-30, 0)
		w.Invalidate()
		s.Frame()
		s.Touch(1, input.TouchUp, 20, y-30, 0)
		s.Frame()
		require.Empty(t, w.TextValue())
		require.Equal(t, "first\nsecond", s.Ctx.Clipboard.Get())
	})

	ta := textareaRig(t, 240, 160)
	ctx := ta.Ctx()
	require.NotSame(t, ctx.Focus, ta.BaseWidget())

	SetText(ta, "abc\ndef")

	// a click on the second line starts editing there
	lineH := taLineH(ta)
	ctx.Press(ctx.Pad(), ctx.Pad()/2+lineH+lineH/2, 0)
	require.Same(t, ta.BaseWidget(), ctx.Focus)
	require.Equal(t, 4, Caret(ta), "the offset at the start of line 2")

	ctx.Key("X", "X", 0)
	require.Equal(t, "abc\nXdef", Text(ta))
	ctx.Key("", "Return", 0)
	require.Equal(t, "abc\nX\ndef", Text(ta), "Return inserts a newline")
	require.Same(t, ta.BaseWidget(), ctx.Focus, "Return keeps the text area focused")
	ctx.Key("\t", "Tab", 0)
	require.Equal(t, "abc\nX\n    def", Text(ta), "Tab inserts four spaces")
	require.Equal(t, "abc\nX\n    def", Text(ta))
}

func TestTextarea_Key(t *testing.T) {
	t.Run("submit modifiers", func(t *testing.T) {
		var submitted []string

		n := New("", Opt{SubmitMods: input.Ctrl, OnSubmit: func(s string) { submitted = append(submitted, s) }})
		s := coretest.New(n, 320, 180)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(n)
		s.Key("hello", "", 0)
		s.Key("", "Return", 0)
		s.Key("", "Return", input.Shift)
		s.Key("", "KP_Enter", input.Ctrl)
		require.Equal(t, []string{"hello\n\n"}, submitted)
		require.Equal(t, submitted[0], n.TextValue())
		require.Same(t, n.BaseWidget(), s.Ctx.Focus)
	})
	t.Run("image paste preserves selection and falls back to text", func(t *testing.T) {
		var image rasm.ClipboardImage

		n := New("hello", Opt{OnPasteImage: func(img rasm.ClipboardImage) { image = img }})
		s := coretest.New(n, 320, 180)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(n)
		s.Key("", "a", input.Ctrl)

		want := rasm.ClipboardImage{MIME: "image/png", Data: []byte{0, 255}}
		prev := s.Ctx.Host
		s.Ctx.SetHost(rasm.HostFuncs{ClipImageFunc: func() (rasm.ClipboardImage, bool) { return want, true }})
		s.Key("", "v", input.Ctrl)
		require.Equal(t, want, image)
		require.True(t, n.HasSelection())

		s.Ctx.SetHost(prev)
		s.SetClipboard("text")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "text", n.TextValue())
	})
	t.Run("image paste uses only current native data", func(t *testing.T) {
		var changes int

		n := New("keep", Opt{
			OnPasteImage: func(rasm.ClipboardImage) { t.Fatal("unexpected image") },
			OnChange:     func(string) { changes++ },
		})
		s := coretest.New(n, 320, 180)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(n)
		s.Key("", "a", input.Ctrl)

		host := rasm.HostFuncs{ClipImageFunc: func() (rasm.ClipboardImage, bool) {
			return rasm.ClipboardImage{}, false
		}}
		s.Ctx.SetHost(host)

		defer s.Ctx.Clipboard.Set(s.Ctx.Clipboard.Get())

		for _, cached := range []string{"stale", ""} {
			s.Ctx.Clipboard.Set(cached)
			require.Equal(t, 1, s.Key("", "v", input.Ctrl))
			require.Equal(t, "keep", n.TextValue())
			require.True(t, n.HasSelection())
			require.Zero(t, changes)

			undo, _ := s.Ctx.History.Depth()
			require.Zero(t, undo)
		}

		host.ClipGetFunc = func() (string, bool) { return "current", true }
		s.Ctx.SetHost(host)
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "current", n.TextValue())
		require.Equal(t, 1, changes)
	})
	t.Run("text-only hosts retain local paste with image callback", func(t *testing.T) {
		n := New("", Opt{OnPasteImage: func(rasm.ClipboardImage) { t.Fatal("unexpected image") }})
		s := coretest.New(n, 320, 180)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(n)
		s.Ctx.SetHost(rasm.NoHost{})

		defer s.Ctx.Clipboard.Set(s.Ctx.Clipboard.Get())

		s.Ctx.Clipboard.Set("local")

		for _, host := range []rasm.Host{rasm.NoHost{}, rasm.HostFuncs{}, &rasm.HostFuncs{}} {
			s.Ctx.SetHost(host)
			n.SetTextValue("replace")
			s.Key("", "a", input.Ctrl)
			s.Key("", "v", input.Ctrl)
			require.Equal(t, "local", n.TextValue())
			require.False(t, n.HasSelection())
		}
	})
	t.Run("TextareaColumnMemory", func(t *testing.T) {
		ta := textareaRig(t, 240, 200)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		SetText(ta, "abcdef\nxy\nabcdef")
		SetCaret(ta, 6)

		ctx.Key("", "End", 0)
		require.Equal(t, 6, Caret(ta))
		ctx.Key("", "Down", 0)
		require.Equal(t, 9, Caret(ta), "a short line clamps to its end")
		ctx.Key("", "Down", 0)
		require.Equal(t, 16, Caret(ta), "the remembered column returns")
		ctx.Key("", "Up", 0)
		require.Equal(t, 9, Caret(ta))
		ctx.Key("", "Up", 0)

		require.Equal(t, 6, Caret(ta))
	})

	t.Run("TextareaHomeEndAndPage", func(t *testing.T) {
		ta := textareaRig(t, 240, 200)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		SetText(ta, "abc\ndefgh\nij")

		SetCaret(ta, 6)
		ctx.Key("", "Home", 0)
		require.Equal(t, 4, Caret(ta))
		ctx.Key("", "End", 0)
		require.Equal(t, 9, Caret(ta))
		ctx.Key("", "Home", input.Ctrl)
		require.Equal(t, 0, Caret(ta))
		ctx.Key("", "End", input.Ctrl)
		require.Equal(t, 12, Caret(ta))
	})

	t.Run("TextareaSelectionClipboard", func(t *testing.T) {
		ta := textareaRig(t, 240, 100)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		ctx.Clipboard.Set("")
		SetText(ta, "hello world")

		SetSelection(ta, 0, 5)

		a, b, ok := Selection(ta)
		require.True(t, ok)
		require.Equal(t, 0, a)
		require.Equal(t, 5, b)

		ctx.Key("", "c", input.Ctrl)
		require.Equal(t, "hello", ctx.Clipboard.Get())

		SetCaret(ta, 11)
		ctx.Key("", "v", input.Ctrl)
		require.Equal(t, "hello worldhello", Text(ta))

		SetSelection(ta, 0, 5)
		ctx.Key("", "x", input.Ctrl)
		require.Equal(t, " worldhello", Text(ta))
		require.Equal(t, "hello", ctx.Clipboard.Get())

		require.False(t, DeleteSelection(ta), "the cut cleared the selection")
	})

	t.Run("TextareaEmptyPasteClearsSelection", func(t *testing.T) {
		ta := textareaRig(t, 240, 100)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		SetText(ta, "abc")
		ctx.Clipboard.Set("")
		SetSelection(ta, 0, 3)
		require.Equal(t, 1, ctx.Key("", "v", input.Ctrl))
		require.Empty(t, Text(ta), "an empty clipboard still deletes the selection")

		u, _ := ctx.History.Depth()

		require.Equal(t, 1, u, "the paste recorded undo")
		require.True(t, ctx.History.Undo())
		require.Equal(t, "abc", Text(ta))
	})

	t.Run("TextareaUndoRedo", func(t *testing.T) {
		ta := textareaRig(t, 240, 100)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		SetText(ta, "abc")
		SetCaret(ta, 3)

		ctx.Key("d", "d", 0)
		require.Equal(t, "abcd", Text(ta))
		ctx.Key("", "z", input.Ctrl)
		require.Equal(t, "abc", Text(ta))
		ctx.Key("", "y", input.Ctrl)
		require.Equal(t, "abcd", Text(ta))

		undo, redo := ctx.History.Depth()
		require.Equal(t, 1, undo)
		require.Equal(t, 0, redo)
	})
}
