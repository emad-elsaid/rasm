//go:build linux && !js

// text-input-v3 mapping: pending events, done ordering, caret rectangle and
// the enable/disable transitions, with real kit fields and a fake protocol.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
)

type imeCall struct {
	kind string
	ev   kit.ImeEvent
	n    int
}

type imeRecorder struct{ calls []imeCall }

func (r *imeRecorder) Start() {
	r.calls = append(r.calls, imeCall{kind: "start"})
}

func (r *imeRecorder) Update(e kit.ImeEvent) {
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
		require.Equal(t, kit.ImeEvent{Composite: "にほ", CursorPos: 6, SelStart: -1, SelEnd: -1}, r.calls[1].ev)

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
		require.Equal(t, kit.ImeEvent{Composite: "かな", CursorPos: 6, SelStart: 0, SelEnd: 6}, r.calls[1].ev)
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
	require.Equal(t, []string{"start", "update", "end"}, r.kinds())
	require.False(t, p.composing)
	require.Empty(t, p.preedit)
}

func TestTextInputDriver_CursorRect(t *testing.T) {
	win := &Window{rscale: 1, ctx: kit.NewContext(column.New(column.Opt{}))}
	d := &textInputDriver{}
	st := kit.ImeState{CaretX: 10, CaretY: 8, CaretW: 2, CaretH: 16}
	require.Equal(t, [4]int32{10, 8, 2, 16}, d.cursorRect(win, st))

	win.rscale = 2
	require.Equal(t, [4]int32{5, 4, 1, 8}, d.cursorRect(win, st))

	win.rscale = 1.25
	require.Equal(t, [4]int32{8, 6, 2, 13}, d.cursorRect(win, st))
}

type fakeImeRequests struct {
	kind  []string
	rects [][4]int32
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

func imeTestWindow(t *testing.T, content string) (*Window, *text.Text) {
	t.Helper()
	root := column.New(column.Opt{}).BaseWidget()
	ctx := kit.NewContext(root)
	root.X, root.Y, root.W, root.H = 0, 0, 200, 100

	n := text.New("", "", text.Opt{})
	n.Text = content
	root.Add(n)
	n.X, n.Y, n.W, n.H = 0, 0, 200, 20

	ctx.Configure(200, 100)
	t.Cleanup(n.Free)

	return &Window{ctx: ctx, open: true, rscale: 1, w: 200, h: 100}, n
}

func TestTextInputDriver_Sync(t *testing.T) {
	win, n := imeTestWindow(t, "hello")
	req := &fakeImeRequests{}
	d := &textInputDriver{ti: req, active: true, win: win}
	win.ctx.FocusNode(n)
	n.Edit.Anchor = -1
	n.Edit.Caret = n.Edit.Len

	d.sync(win)
	require.Equal(t, []string{"enable", "content", "rect", "commit"}, req.kind)
	require.True(t, d.enabled)
	d.sync(win)
	require.Len(t, req.kind, 4, "an unchanged field sends nothing")

	other := text.New("", "", text.Opt{})
	other.Text = "x"
	win.ctx.Root.Add(other)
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

func TestTextInputDriver_KeyboardFocus(t *testing.T) {
	win, n := imeTestWindow(t, "hello")
	req := &fakeImeRequests{}
	d := &textInputDriver{ti: req, active: true, win: win, enabled: true}
	win.ctx.FocusNode(n)
	d.proto.composing = true
	win.ctx.ImeEvent(kit.ImeCompositionStart, nil)
	win.ctx.ImeEvent(kit.ImeComposition, &kit.ImeEvent{Composite: "あ", CursorPos: 3, SelStart: -1, SelEnd: -1})

	d.keyboardFocus(win, false)
	require.False(t, d.enabled)
	require.False(t, d.proto.composing)
	require.False(t, win.ctx.ImeComposing())
}

// TestHostState_SetupTextInput binds the seat's text input on the running
// compositor; no input method has to be running for the object to exist.
func TestHostState_SetupTextInput(t *testing.T) {
	liveHost(t)
	t.Setenv("BUI_UI_SCALE", "1")
	ctx := kit.NewContext(column.New(column.Opt{}))
	win, err := NewWindow("bui-go ime test", ctx, 64, 64)
	require.NoError(t, err)
	defer win.Free()
	h := win.host
	if h.textInputManager == nil {
		t.Skip("the compositor has no zwp_text_input_manager_v3")
	}
	require.NotNil(t, h.textInput, "a text input object for the seat")
	if h.primaryManager != nil {
		require.NotNil(t, h.primaryDevice, "a primary selection device for the seat")
	}
}

func TestKitImeApplier_Update(t *testing.T) {
	win, n := imeTestWindow(t, "ab")
	win.ctx.FocusNode(n)
	n.Edit.Anchor = -1
	n.Edit.Caret = n.Edit.Len

	a := kitImeApplier{ctx: win.ctx}
	a.Start()
	a.Update(kit.ImeEvent{Composite: "か", CursorPos: 3, SelStart: -1, SelEnd: -1})
	require.Equal(t, "か", n.Edit.Ime.Text)

	a.End()
	require.False(t, win.ctx.ImeComposing())
	a.Update(kit.ImeEvent{Result: "日本", CursorPos: -1, SelStart: -1, SelEnd: -1})
	require.Equal(t, "ab日本", n.Edit.Text)
}

func u32(v uint32) []byte {
	b := make([]byte, 4)
	wl.PutUint32(b, v)

	return b
}

func tiPreedit(text string, begin, end int32) []byte {
	strLen := len(text) + 1
	pad := (strLen + 3) &^ 3
	buf := make([]byte, 4+pad+8)
	wl.PutUint32(buf[0:], uint32(strLen))
	copy(buf[4:], text)
	wl.PutUint32(buf[4+pad:], uint32(begin))
	wl.PutUint32(buf[8+pad:], uint32(end))

	return buf
}

func tiCommit(text string) []byte {
	strLen := len(text) + 1
	pad := (strLen + 3) &^ 3
	buf := make([]byte, 4+pad)
	wl.PutUint32(buf[0:], uint32(strLen))
	copy(buf[4:], text)

	return buf
}

func tiDelete(before, after uint32) []byte {
	buf := make([]byte, 8)
	wl.PutUint32(buf[0:], before)
	wl.PutUint32(buf[4:], after)

	return buf
}

// TestTextInputProxy_Dispatch routes the hand-written protocol events, including
// a stale enter for a surface that is already gone (the generated client
// type-asserted it and panicked).
func TestTextInputProxy_Dispatch(t *testing.T) {
	h := &hostState{syncMode: true}
	win := &Window{ctx: kit.NewContext(column.New(column.Opt{})), open: true, surface: &wl.Surface{}}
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
