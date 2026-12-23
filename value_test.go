// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the shared value shortcuts.

package rasm

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

type valueTestWidget struct {
	Base
	Scalar
}

func (w *valueTestWidget) ToText() (string, bool) {
	return "v=" + strconv.Itoa(int(w.Value)), true
}

func (w *valueTestWidget) FromText(_ string) bool {
	w.SetValue(42)

	return true
}

func (w *valueTestWidget) Reset() {
	w.SetValue(7)
}

func (w *valueTestWidget) Negate() {
	w.SetValue(-w.Value)
}

func (w *valueTestWidget) StepBy(dir int) {
	w.SetValue(w.Value + float64(dir))
}

func (w *valueTestWidget) Activate() {
	w.SetValue(w.Value + 100)
}

type pasteTestClass struct {
	Base
	got *string
}

func (c *pasteTestClass) FromText(s string) bool {
	*c.got = s

	return true
}

func valueNode() *valueTestWidget {
	w := &valueTestWidget{Meta: Metadata{Name: "test-value", Flags: ClsValue}}
	InitBase(w, &w.Scalar)

	return w
}

func TestValueKey(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := valueNode()
	root.Add(n)
	n.SetValue(5)

	require.True(t, NodeKey(n, &input.Event{Keysym: "c", Mods: input.Ctrl}))
	require.Equal(t, "v=5", ctx.Clipboard.Get())

	ctx.Clipboard.Set("  pasted  ")
	require.True(t, NodeKey(n, &input.Event{Keysym: "v", Mods: input.Ctrl}))
	require.InDelta(t, 42.0, n.Value, 0)

	require.True(t, NodeKey(n, &input.Event{Keysym: "BackSpace"}))
	require.InDelta(t, 7.0, n.Value, 0)

	require.True(t, NodeKey(n, &input.Event{Keysym: "minus"}))
	require.InDelta(t, -7.0, n.Value, 0)

	require.True(t, NodeKey(n, &input.Event{Keysym: "Return"}))
	require.InDelta(t, 93.0, n.Value, 0)

	// Ctrl+Alt is the vector's, not the value's
	require.False(t, ValueKey(n, &input.Event{Keysym: "c", Mods: input.Ctrl | input.Alt}))
}

func TestValueWheel(t *testing.T) {
	n := valueNode()
	n.SetValue(10)
	require.Equal(t, 1, ValueWheel(n, &input.Event{Mods: input.Ctrl, Delta: 1}))
	require.InDelta(t, 11.0, n.Value, 0)
	require.Equal(t, 1, ValueWheel(n, &input.Event{Mods: input.Ctrl, Delta: -1}))
	require.InDelta(t, 10.0, n.Value, 0)
	require.Zero(t, ValueWheel(n, &input.Event{Delta: 1})) // no Ctrl: the wheel scrolls
}

func TestValueContextItems(t *testing.T) {
	n := valueNode()
	items := ValueContextItems(n)
	require.Len(t, items, 4)
	require.Equal(t, "Copy Value", items[0].Text)
	require.Equal(t, "-", items[2].Text)
	require.NotNil(t, items[3].Fn)
	items[3].Fn(nil) // reset to default
	require.InDelta(t, 7.0, n.Value, 0)
}

// pasteInto runs the value paste path and returns the parsed text.
func pasteInto(n *Base) string {
	var got string

	ctx := n.Ctx()
	clipboard := ctx.Clipboard.Get()
	pasteNode := InitBase(&pasteTestClass{Meta: Metadata{Name: "paste-test"}, got: &got})
	pasteCtx := NewContext(pasteNode)

	defer pasteCtx.Free()

	pasteCtx.Clipboard.Set(clipboard)
	valuePaste(pasteNode)

	return got
}

func TestValuePaste(t *testing.T) {
	n := newTestStack().BaseWidget()
	ctx := NewContext(n)
	ctx.Clipboard.Set(" \t42 \t")
	require.Equal(t, "42", pasteInto(n), "ASCII whitespace trims")

	ctx.Clipboard.Set("\u00a042\u00a0")
	require.NotEqual(t, "42", pasteInto(n), "C isspace leaves NBSP")
}
