// Tests for the shared value shortcuts.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"strconv"

	"testing"

	"github.com/stretchr/testify/require"
)

func valueNode() *Node {
	n := NewNode("column")
	c := NewClassFromFuncs(&Funcs{
		Name:  "test-value",
		Flags: ClsValue,
		ToText: func(n *Node) (string, bool) {
			return "v=" + strconv.Itoa(int(n.Value)), true
		},
		FromText: func(n *Node, s string) bool {
			n.SetValue(42)
			return true
		},
		Reset:  func(n *Node) { n.SetValue(7) },
		Negate: func(n *Node) { n.SetValue(-n.Value) },
		Step: func(n *Node, dir int) {
			n.SetValue(n.Value + float64(dir))
		},
		Activate: func(n *Node) { n.SetValue(n.Value + 100) },
	})
	RegisterClass(c)
	n.Class = c
	return n
}

func TestValueKeyShortcuts(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	n := valueNode()
	root.Add(n)
	n.SetValue(5)

	require.True(t, NodeKey(n, &InputEvent{Keysym: "c", Mods: Ctrl}))
	require.Equal(t, "v=5", ctx.ClipboardGet())

	ctx.ClipboardSet("  pasted  ")
	require.True(t, NodeKey(n, &InputEvent{Keysym: "v", Mods: Ctrl}))
	require.InDelta(t, 42.0, n.Value, 0)

	require.True(t, NodeKey(n, &InputEvent{Keysym: "BackSpace"}))
	require.InDelta(t, 7.0, n.Value, 0)

	require.True(t, NodeKey(n, &InputEvent{Keysym: "minus"}))
	require.InDelta(t, -7.0, n.Value, 0)

	require.True(t, NodeKey(n, &InputEvent{Keysym: "Return"}))
	require.InDelta(t, 93.0, n.Value, 0)

	// Ctrl+Alt is the vector's, not the value's
	require.False(t, ValueKey(n, &InputEvent{Keysym: "c", Mods: Ctrl | Alt}))
}

func TestValueWheelSteps(t *testing.T) {
	n := valueNode()
	n.SetValue(10)
	require.Equal(t, 1, ValueWheel(n, &InputEvent{Mods: Ctrl, Delta: 1}))
	require.InDelta(t, 11.0, n.Value, 0)
	require.Equal(t, 1, ValueWheel(n, &InputEvent{Mods: Ctrl, Delta: -1}))
	require.InDelta(t, 10.0, n.Value, 0)
	require.Zero(t, ValueWheel(n, &InputEvent{Delta: 1})) // no Ctrl: the wheel scrolls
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
func pasteInto(n *Node) string {
	var got string
	n.Class = NewClassFromFuncs(&Funcs{Name: "paste-test", FromText: func(_ *Node, s string) bool {
		got = s
		return true
	}})
	valuePaste(n)
	return got
}
