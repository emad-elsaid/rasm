//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// text-input-v3 mapping: pending events, done ordering, caret rectangle and
// the enable/disable transitions, with real Rasm fields and a fake protocol.

package wayland

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
)

type imeCall struct {
	kind string
	ev   rasm.ImeEvent
	n    int
}

type imeRecorder struct{ calls []imeCall }

type fakeImeRequests struct {
	kind  []string
	rects [][4]int32
}

func (r *imeRecorder) Start() {
	r.calls = append(r.calls, imeCall{kind: "start"})
}

func (r *imeRecorder) Update(e rasm.ImeEvent) {
	r.calls = append(r.calls, imeCall{kind: "update", ev: e})
}

func (r *imeRecorder) End() {
	r.calls = append(r.calls, imeCall{kind: "end"})
}

func (r *imeRecorder) DeleteBefore(n int) {
	r.calls = append(r.calls, imeCall{kind: "before", n: n})
}

func (r *imeRecorder) DeleteAfter(n int) {
	r.calls = append(r.calls, imeCall{kind: "after", n: n})
}

func (r *imeRecorder) kinds() []string {
	out := make([]string, len(r.calls))
	for i, c := range r.calls {
		out[i] = c.kind
	}

	return out
}

func TestImeProtocol_PreeditString(t *testing.T) {
	t.Run("ImeProtocolPreeditUpdates", func(t *testing.T) {
		p := &imeProtocol{}
		r := &imeRecorder{}

		p.preeditString("にほ", 6, 6)
		require.Empty(t, r.calls, "events wait for done")
		p.apply(r)
		require.Equal(t, []string{"start", "update"}, r.kinds())
		require.Equal(t, rasm.ImeEvent{Composite: "にほ", CursorPos: 6, SelStart: -1, SelEnd: -1}, r.calls[1].ev)

		// a longer preedit replaces the old one in place
		p.preeditString("にほん", 9, 9)
		p.apply(r)
		require.Equal(t, []string{"start", "update", "update"}, r.kinds())

		// an empty preedit ends the composition
		p.preeditString("", 0, 0)
		p.apply(r)
		require.Equal(t, []string{"start", "update", "update", "end"}, r.kinds())
		require.False(t, p.composing)
	})

	t.Run("ImeProtocolClauseIsTheHighlight", func(t *testing.T) {
		p := &imeProtocol{}
		r := &imeRecorder{}

		p.preeditString("かな", 0, 6) // cursor_begin != cursor_end: the clause
		p.apply(r)
		require.Equal(t, rasm.ImeEvent{Composite: "かな", CursorPos: 6, SelStart: 0, SelEnd: 6}, r.calls[1].ev)
	})
}

func TestImeProtocol_Apply(t *testing.T) {
	t.Run("ImeProtocolCommitThenNewPreedit", func(t *testing.T) {
		p := &imeProtocol{}
		r := &imeRecorder{}

		p.preeditString("a", 1, 1)
		p.apply(r)

		p.preeditString("b", 1, 1)
		p.commitString("日本")
		p.apply(r)
		require.Equal(t, []string{"start", "update", "end", "update", "start", "update"}, r.kinds())
		require.Equal(t, "日本", r.calls[3].ev.Result)
		require.Equal(t, "b", r.calls[5].ev.Composite)
		require.True(t, p.composing)
	})

	t.Run("ImeProtocolDeleteBeforeCommit", func(t *testing.T) {
		p := &imeProtocol{}
		r := &imeRecorder{}

		p.deleteSurrounding(2, 1)
		p.commitString("x")
		p.apply(r)
		require.Equal(t, []string{"before", "after", "update"}, r.kinds())
		require.Equal(t, 2, r.calls[0].n)
		require.Equal(t, 1, r.calls[1].n)
		require.Equal(t, "x", r.calls[2].ev.Result)
	})
}

func TestImeProtocol_Cancel(t *testing.T) {
	p := &imeProtocol{}
	r := &imeRecorder{}

	p.preeditString("a", 1, 1)
	p.apply(r)
	p.preeditString("b", 1, 1)
	p.cancel(r)
	p.cancel(r)
	require.Equal(t, []string{"start", "update", "end"}, r.kinds())
	require.False(t, p.composing)
	require.Empty(t, p.preedit)
}

func TestTextInputDriver_CursorRect(t *testing.T) {
	win := &Window{rscale: 1, ctx: rasm.NewContext(rasm.Init(&column.Column{}))}
	d := &textInputDriver{}
	st := rasm.ImeState{CaretX: 10, CaretY: 8, CaretW: 2, CaretH: 16}
	require.Equal(t, [4]int32{10, 8, 2, 16}, d.cursorRect(win, st))

	win.rscale = 2
	require.Equal(t, [4]int32{5, 4, 1, 8}, d.cursorRect(win, st))

	win.rscale = 1.25
	require.Equal(t, [4]int32{8, 6, 2, 13}, d.cursorRect(win, st))
}

func (f *fakeImeRequests) Enable() error {
	f.kind = append(f.kind, "enable")

	return nil
}

func (f *fakeImeRequests) Disable() error {
	f.kind = append(f.kind, "disable")

	return nil
}

func (f *fakeImeRequests) Commit() error {
	f.kind = append(f.kind, "commit")

	return nil
}

func (f *fakeImeRequests) SetContentType(uint32, uint32) error {
	f.kind = append(f.kind, "content")

	return nil
}

func (f *fakeImeRequests) SetCursorRectangle(x, y, w, h int32) error {
	f.kind = append(f.kind, "rect")
	f.rects = append(f.rects, [4]int32{x, y, w, h})

	return nil
}

func TestTextInputDriver_Sync(t *testing.T) {
	win, n := imeTestWindow(t, "hello")
	req := &fakeImeRequests{}
	d := &textInputDriver{ti: req, active: true, win: win}
	win.ctx.FocusNode(n)

	n.Edit.Anchor = -1
	n.Edit.Caret = len(n.Edit.Text)

	d.sync(win)
	require.Equal(t, []string{"enable", "content", "rect", "commit"}, req.kind)
	require.True(t, d.enabled)
	d.sync(win)
	require.Len(t, req.kind, 4, "an unchanged field sends nothing")

	other := rasm.Init(&textfield.TextField{})

	other.Text = "x"
	rasm.As[*column.Column](win.ctx.Root).Add(other)
	win.ctx.Configure(200, 100)
	win.ctx.FocusNode(other)
	d.sync(win)
	require.Equal(t, []string{"enable", "content", "rect", "commit", "content", "rect", "commit"}, req.kind,
		"a restart resends the state without enabling again")

	win.ctx.FocusNode(nil)
	d.sync(win)
	require.Equal(t, "disable", req.kind[len(req.kind)-2])
	require.Equal(t, "commit", req.kind[len(req.kind)-1])
	require.False(t, d.enabled)
}

func TestTextInputDriver_Leave(t *testing.T) {
	for _, first := range []string{"leave", "close"} {
		t.Run(first, func(t *testing.T) {
			win, n := imeTestWindow(t, "hello")
			win.ctx.FocusNode(n)

			req := &fakeImeRequests{}
			d := &textInputDriver{ti: req}
			h := &hostState{textInput: d, openCount: 1}
			d.enter(win)
			d.proto.preeditString("あ", 3, 3)
			d.done()
			require.True(t, win.ctx.IME.Composing())

			req.kind = nil

			if first == "leave" {
				d.leave(win)
			} else {
				h.closeWindow(win)
			}

			require.False(t, win.ctx.IME.Composing())
			require.False(t, d.proto.composing)
			require.Nil(t, d.win)

			d.leave(win)
			h.closeWindow(win)
			d.done()
			require.Empty(t, req.kind)
		})
	}
}

func TestTextInputDriver_KeyboardFocus(t *testing.T) {
	win, n := imeTestWindow(t, "hello")
	req := &fakeImeRequests{}
	d := &textInputDriver{ti: req, active: true, win: win, enabled: true}
	win.ctx.FocusNode(n)

	d.proto.composing = true

	win.ctx.IME.Event(rasm.ImeCompositionStart, nil)
	win.ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "あ", CursorPos: 3, SelStart: -1, SelEnd: -1})

	d.keyboardFocus(win, false)
	require.Equal(t, []string{"disable", "commit"}, req.kind)
	require.True(t, d.active)
	require.Same(t, win, d.win)
	require.False(t, d.enabled)
	require.False(t, d.proto.composing)
	require.False(t, win.ctx.IME.Composing())
}

// TestHostState_SetupTextInput binds the seat's text input on the running
// compositor; no input method has to be running for the object to exist.

func TestContextImeApplier_Update(t *testing.T) {
	win, n := imeTestWindow(t, "ab")
	win.ctx.FocusNode(n)

	n.Edit.Anchor = -1
	n.Edit.Caret = len(n.Edit.Text)

	a := contextImeApplier{ctx: win.ctx}
	a.Start()
	a.Update(rasm.ImeEvent{Composite: "か", CursorPos: 3, SelStart: -1, SelEnd: -1})
	require.Equal(t, "か", n.Edit.Ime.Text)

	a.End()
	require.False(t, win.ctx.IME.Composing())
	a.Update(rasm.ImeEvent{Result: "日本", CursorPos: -1, SelStart: -1, SelEnd: -1})
	require.Equal(t, "ab日本", n.Edit.Text)
}

// TestTextInputProxy_Dispatch routes the hand-written protocol events, including
// a stale enter for a surface that is already gone (the generated client
// type-asserted it and panicked).
func TestTextInputProxy_Dispatch(t *testing.T) {
	h := &hostState{syncMode: true}
	win := &Window{ctx: rasm.NewContext(rasm.Init(&column.Column{})), open: true, surface: &client.Surface{}}
	win.surface.SetID(5)

	h.windows = []*Window{win}

	d := &textInputDriver{ti: &textInputProxy{h: h}}

	h.textInput = d

	tp := &textInputProxy{h: h}

	require.NotPanics(t, func() { tp.Dispatch(0, -1, u32(999)) })
	require.False(t, d.active, "an unknown surface is not focus")

	tp.Dispatch(0, -1, u32(5))
	require.True(t, d.active)
	require.Same(t, win, d.win)

	tp.Dispatch(2, -1, tiPreedit("ab", 0, 1))
	require.Equal(t, "ab", d.proto.preedit)
	require.Equal(t, int32(0), d.proto.cursorBegin)
	require.Equal(t, int32(1), d.proto.cursorEnd)

	tp.Dispatch(3, -1, tiCommit("x"))
	require.Equal(t, "x", d.proto.commitText)

	tp.Dispatch(4, -1, tiDelete(2, 1))
	require.Equal(t, uint32(2), d.proto.delBefore)
	require.Equal(t, uint32(1), d.proto.delAfter)

	tp.Dispatch(5, -1, nil)
	require.Empty(t, d.proto.preedit, "done clears the double buffer")

	tp.Dispatch(1, -1, u32(999))
	require.True(t, d.active, "a stale leave for a gone surface is ignored")
	require.Same(t, win, d.win)

	tp.Dispatch(1, -1, u32(5))
	require.False(t, d.active)
	require.Nil(t, d.win)
}

func imeTestWindow(t *testing.T, content string) (*Window, *textfield.TextField) {
	t.Helper()

	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)

	rasm.Layout(root, ctx.RD, rasm.Tight(200, 100)).At(ctx.RD, 0, 0)

	n := rasm.Init(&textfield.TextField{})

	n.Text = content
	root.Add(n)

	rasm.Layout(n, ctx.RD, rasm.Tight(200, 20)).At(ctx.RD, 0, 0)

	ctx.Configure(200, 100)
	t.Cleanup(n.Free)

	return &Window{ctx: ctx, open: true, rscale: 1, w: 200, h: 100}, n
}

func u32(v uint32) []byte {
	b := make([]byte, 4)
	client.PutUint32(b, v)

	return b
}

func tiPreedit(text string, begin, end int32) []byte {
	return encode(0, 0, text, begin, end)[8:]
}

func tiCommit(text string) []byte {
	return encodeString(0, 0, text)[8:]
}

func tiDelete(before, after uint32) []byte {
	buf := make([]byte, 8)
	client.PutUint32(buf[0:], before)
	client.PutUint32(buf[4:], after)

	return buf
}
