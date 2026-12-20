// SPDX-License-Identifier: GPL-3.0-or-later

package textarea

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/internal/fieldtest"
	"github.com/stretchr/testify/require"
)

func imeRig(t *testing.T, text string) (*rasm.Context, *Textarea, *gpu.Raster) {
	t.Helper()
	r := gpu.NewRaster(300, 200)
	fieldtest.Renderer.BeginFrame(r, 300, 200)
	fieldtest.Renderer.ClipReset(300, 200)
	root := column.New(column.Opt{}).BaseWidget()
	ctx := rasm.NewContext(root)
	root.X, root.Y, root.W, root.H = 0, 0, 300, 200
	n := New("", Opt{})
	TextareaSetText(n, text)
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
		s.Touch(1, rasm.TouchDown, x+10, y+h/2, 0)
		s.Advance(600 * time.Millisecond)
		s.Frame()
		s.Touch(1, rasm.TouchUp, x+10, y+h/2, 0)
		s.Frame()
		require.Equal(t, 5, w.caret)

		right := x + s.Ctx.RD.TextWidth("first", false) + 9
		s.Touch(1, rasm.TouchDown, right, y+h+9, 0)
		s.Touch(1, rasm.TouchMove, right+80, y+2*h+9, 0)
		s.Touch(1, rasm.TouchUp, right+80, y+2*h+9, 0)
		s.Frame()
		require.Equal(t, len("first\nsecond"), w.caret)
		s.Touch(1, rasm.TouchDown, 20, y-30, 0)
		w.Invalidate()
		s.Frame()
		s.Touch(1, rasm.TouchUp, 20, y-30, 0)
		s.Frame()
		require.Empty(t, w.TextValue())
		require.Equal(t, "first\nsecond", s.Ctx.ClipboardGet())
	})

	ta := textareaRig(t, 240, 160)
	ctx := ta.Ctx()
	require.False(t, ctx.Focus == ta.BaseWidget())

	TextareaSetText(ta, "abc\ndef")
	// a click on the second line starts editing there
	lineH := taLineH(ta)
	ctx.Press(fieldtest.Renderer.Pad(), fieldtest.Renderer.Pad()/2+lineH+lineH/2, 0)
	require.Same(t, ta.BaseWidget(), ctx.Focus)
	require.Equal(t, 4, TextareaCaret(ta), "the offset at the start of line 2")

	ctx.Key("X", "X", 0)
	require.Equal(t, "abc\nXdef", TextareaText(ta))
	ctx.Key("", "Return", 0)
	require.Equal(t, "abc\nX\ndef", TextareaText(ta), "Return inserts a newline")
	require.Same(t, ta.BaseWidget(), ctx.Focus, "Return keeps the text area focused")
	ctx.Key("\t", "Tab", 0)
	require.Equal(t, "abc\nX\n    def", TextareaText(ta), "Tab inserts four spaces")
	require.Equal(t, "abc\nX\n    def", TextareaText(ta))
}

func TestTextarea_Key(t *testing.T) {
	t.Run("submit modifiers", func(t *testing.T) {
		var submitted []string
		n := New("", Opt{SubmitMods: rasm.Ctrl, OnSubmit: func(s string) { submitted = append(submitted, s) }})
		s := coretest.New(n, 320, 180)
		defer s.Close()
		s.Frame()
		s.Ctx.FocusNode(n)
		s.Key("hello", "", 0)
		s.Key("", "Return", 0)
		s.Key("", "Return", rasm.Shift)
		s.Key("", "KP_Enter", rasm.Ctrl)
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
		s.Key("", "a", rasm.Ctrl)
		want := rasm.ClipboardImage{MIME: "image/png", Data: []byte{0, 255}}
		prev := s.Ctx.Host
		s.Ctx.SetHost(rasm.HostFuncs{ClipImageFunc: func() (rasm.ClipboardImage, bool) { return want, true }})
		s.Key("", "v", rasm.Ctrl)
		require.Equal(t, want, image)
		require.True(t, n.HasSelection())
		s.Ctx.SetHost(prev)
		s.SetClipboard("text")
		s.Key("", "v", rasm.Ctrl)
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
		s.Key("", "a", rasm.Ctrl)
		host := rasm.HostFuncs{ClipImageFunc: func() (rasm.ClipboardImage, bool) {
			return rasm.ClipboardImage{}, false
		}}
		s.Ctx.SetHost(host)
		defer s.Ctx.ClipboardSet(s.Ctx.ClipboardGet())

		for _, cached := range []string{"stale", ""} {
			s.Ctx.ClipboardSet(cached)
			require.Equal(t, 1, s.Key("", "v", rasm.Ctrl))
			require.Equal(t, "keep", n.TextValue())
			require.True(t, n.HasSelection())
			require.Zero(t, changes)
			undo, _ := s.Ctx.UndoDepth()
			require.Zero(t, undo)
		}
		host.ClipGetFunc = func() (string, bool) { return "current", true }
		s.Ctx.SetHost(host)
		s.Key("", "v", rasm.Ctrl)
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
		defer s.Ctx.ClipboardSet(s.Ctx.ClipboardGet())
		s.Ctx.ClipboardSet("local")

		for _, host := range []rasm.Host{rasm.NoHost{}, rasm.HostFuncs{}, &rasm.HostFuncs{}} {
			s.Ctx.SetHost(host)
			n.SetTextValue("replace")
			s.Key("", "a", rasm.Ctrl)
			s.Key("", "v", rasm.Ctrl)
			require.Equal(t, "local", n.TextValue())
			require.False(t, n.HasSelection())
		}
	})
	t.Run("TextareaColumnMemory", func(t *testing.T) {
		ta := textareaRig(t, 240, 200)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		TextareaSetText(ta, "abcdef\nxy\nabcdef")
		TextareaSetCaret(ta, 6)

		ctx.Key("", "End", 0)
		require.Equal(t, 6, TextareaCaret(ta))
		ctx.Key("", "Down", 0)
		require.Equal(t, 9, TextareaCaret(ta), "a short line clamps to its end")
		ctx.Key("", "Down", 0)
		require.Equal(t, 16, TextareaCaret(ta), "the remembered column returns")
		ctx.Key("", "Up", 0)
		require.Equal(t, 9, TextareaCaret(ta))
		ctx.Key("", "Up", 0)
		require.Equal(t, 6, TextareaCaret(ta))
	})

	t.Run("TextareaHomeEndAndPage", func(t *testing.T) {
		ta := textareaRig(t, 240, 200)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		TextareaSetText(ta, "abc\ndefgh\nij")

		TextareaSetCaret(ta, 6)
		ctx.Key("", "Home", 0)
		require.Equal(t, 4, TextareaCaret(ta))
		ctx.Key("", "End", 0)
		require.Equal(t, 9, TextareaCaret(ta))
		ctx.Key("", "Home", rasm.Ctrl)
		require.Equal(t, 0, TextareaCaret(ta))
		ctx.Key("", "End", rasm.Ctrl)
		require.Equal(t, 12, TextareaCaret(ta))
	})

	t.Run("TextareaSelectionClipboard", func(t *testing.T) {
		ta := textareaRig(t, 240, 100)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		ctx.ClipboardSet("")
		TextareaSetText(ta, "hello world")

		TextareaSetSelection(ta, 0, 5)
		a, b, ok := TextareaSelection(ta)
		require.True(t, ok)
		require.Equal(t, 0, a)
		require.Equal(t, 5, b)

		ctx.Key("", "c", rasm.Ctrl)
		require.Equal(t, "hello", ctx.ClipboardGet())

		TextareaSetCaret(ta, 11)
		ctx.Key("", "v", rasm.Ctrl)
		require.Equal(t, "hello worldhello", TextareaText(ta))

		TextareaSetSelection(ta, 0, 5)
		ctx.Key("", "x", rasm.Ctrl)
		require.Equal(t, " worldhello", TextareaText(ta))
		require.Equal(t, "hello", ctx.ClipboardGet())

		require.False(t, TextareaDeleteSelection(ta), "the cut cleared the selection")
	})

	t.Run("TextareaEmptyPasteClearsSelection", func(t *testing.T) {
		ta := textareaRig(t, 240, 100)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		TextareaSetText(ta, "abc")
		ctx.ClipboardSet("")
		TextareaSetSelection(ta, 0, 3)
		require.Equal(t, 1, ctx.Key("", "v", rasm.Ctrl))
		require.Equal(t, "", TextareaText(ta), "an empty clipboard still deletes the selection")
		u, _ := ctx.UndoDepth()
		require.Equal(t, 1, u, "the paste recorded undo")
		require.True(t, ctx.UndoOnce())
		require.Equal(t, "abc", TextareaText(ta))
	})

	t.Run("TextareaUndoRedo", func(t *testing.T) {
		ta := textareaRig(t, 240, 100)
		ctx := ta.Ctx()
		ctx.FocusNode(ta)
		TextareaSetText(ta, "abc")
		TextareaSetCaret(ta, 3)

		ctx.Key("d", "d", 0)
		require.Equal(t, "abcd", TextareaText(ta))
		ctx.Key("", "z", rasm.Ctrl)
		require.Equal(t, "abc", TextareaText(ta))
		ctx.Key("", "y", rasm.Ctrl)
		require.Equal(t, "abcd", TextareaText(ta))

		undo, redo := ctx.UndoDepth()
		require.Equal(t, 1, undo)
		require.Equal(t, 0, redo)
	})
}
