// Tests for the kit node foundation, against the C behavior.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// the real classes registered by the package carry the tests

func TestNewNodeDefaults(t *testing.T) {
	n := NewNode("column")
	require.NotNil(t, n)
	require.Equal(t, "column", n.Type())
	require.True(t, n.Visible())
	require.True(t, n.Enabled())
	require.True(t, n.Flags&NFEmboss != 0)
	require.True(t, n.Flags&NFArrange != 0)
	require.InDelta(t, 1.0, n.Weight, 0)
	require.Equal(t, CnrAll, n.Corners)
	require.InDelta(t, 0.1, n.Step, 0)
	require.InDelta(t, 0.0, n.Vmin, 0)
	require.InDelta(t, 1.0, n.Vmax, 0)
	require.Equal(t, -1, n.Hot)
	require.Equal(t, -1, n.RenameRow)
	require.Equal(t, -1, n.Spacing)
	require.Nil(t, NewNode("no-such-class"))
}

func TestTreeAddMoveRemove(t *testing.T) {
	root := NewNode("column")
	a, b, c := NewNode("column"), NewNode("row"), NewNode("column")

	require.True(t, root.Add(a))
	require.True(t, root.AddAt(b, 0)) // front
	require.Equal(t, 2, root.ChildCount())
	require.Equal(t, b, root.Child(0))
	require.Equal(t, a, root.Child(1))

	// a cycle is refused
	require.False(t, a.Add(root))
	require.False(t, root.Add(root))

	// move inside one parent: never detaches
	require.True(t, root.Move(b, 1))
	require.Equal(t, a, root.Child(0))
	require.Equal(t, b, root.Child(1))
	require.False(t, root.Move(c, 0)) // not a child

	// reparent: the child moves without being freed
	require.True(t, b.Add(c))
	require.True(t, root.Add(c))
	require.Equal(t, root, c.Parent)
	require.Zero(t, b.ChildCount())

	root.Remove(c)
	require.Nil(t, c.Parent)
	require.Equal(t, 2, root.ChildCount())
}

func TestAcceptHook(t *testing.T) {
	picky := NewClassFromFuncs(&Funcs{
		Name:   "picky",
		Accept: func(n, child *Node) bool { return child.Type() == "row" },
	})
	RegisterClass(picky)
	root := NewNode("picky")
	require.False(t, root.Add(NewNode("column")))
	require.True(t, root.Add(NewNode("row")))
}

func TestDetachHooks(t *testing.T) {
	var detached *Node
	hooked := NewClassFromFuncs(&Funcs{
		Name:     "hooked",
		Detach:   func(p, c *Node) { require.Equal(t, p, c.Parent) },
		Detached: func(p, c *Node) { detached = c },
	})
	RegisterClass(hooked)
	root := NewNode("hooked")
	child := NewNode("column")
	root.Add(child)
	root.Remove(child)
	require.Equal(t, child, detached)
	require.Nil(t, child.Parent)
}

func TestContext(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	require.Equal(t, ctx, root.Ctx())
	child := NewNode("column")
	root.Add(child)
	require.Equal(t, ctx, child.Ctx())

	// forget clears the interaction state of a leaving subtree
	ctx.Hover = child
	ctx.forget(root)
	require.Nil(t, ctx.Hover)
}

func TestHitTest(t *testing.T) {
	interactive := NewClassFromFuncs(&Funcs{Name: "hot", Flags: ClsInteractive})
	RegisterClass(interactive)

	root := NewNode("column")
	root.X, root.Y, root.W, root.H = 0, 0, 100, 100
	btn := NewNode("hot")
	btn.X, btn.Y, btn.W, btn.H = 10, 10, 20, 10
	root.Add(btn)

	require.Equal(t, btn, Hit(root, 15, 15))
	require.Nil(t, Hit(root, 50, 50))  // a plain container is not interactive
	require.Nil(t, Hit(root, 150, 15)) // outside

	// an invisible child is not hit
	btn.Flags &^= NFVisible
	require.Nil(t, Hit(root, 15, 15))
}

func TestProperties(t *testing.T) {
	n := NewNode("column")

	// the first value is the default
	require.True(t, SetPropNum(n, "value", 0.5))
	require.Equal(t, 0.5, GetPropNum(n, "value"))
	require.InDelta(t, 0.5, GetPropNum(n, "default"), 0)
	require.True(t, n.Flags&NFDefaultSet != 0)

	// value clamps only through the flags
	SetPropNum(n, "min", 0)
	SetPropNum(n, "max", 1)
	SetPropNum(n, "value", 2)
	require.InDelta(t, 1.0, GetPropNum(n, "value"), 0)

	// set_value notifies
	require.True(t, SetPropNum(n, "set_value", 0.25))
	require.InDelta(t, 0.25, GetPropNum(n, "value"), 0)

	// flag properties round-trip
	require.True(t, SetPropNum(n, "collapsed", 1))
	require.Equal(t, 1.0, GetPropNum(n, "collapsed"))
	require.True(t, n.Flags&NFCollapsed != 0)
	require.True(t, SetPropNum(n, "collapsed", 0))
	require.Equal(t, 0.0, GetPropNum(n, "collapsed"))

	// string properties
	require.True(t, SetPropStr(n, "text", "hello"))
	text, ok := GetPropStr(n, "text")
	require.True(t, ok)
	require.Equal(t, "hello", text)
	require.True(t, SetPropStr(n, "label", "X"))
	require.True(t, SetPropStr(n, "description", "tooltip"))

	// colors and string lists
	require.True(t, SetPropColor(n, "color", [4]float32{1, 0, 0, 1}))
	c, ok := GetPropColor(n, "color")
	require.True(t, ok)
	require.Equal(t, [4]float32{1, 0, 0, 1}, c)
	// BK_set_color clamps "color"/"value"; "bg" stores the raw value
	require.True(t, SetPropColor(n, "color", [4]float32{1.5, -0.5, 0.25, 2}))
	c, _ = GetPropColor(n, "color")
	require.Equal(t, [4]float32{1, 0, 0.25, 1}, c)
	require.True(t, SetPropColor(n, "bg", [4]float32{2, 0, 0, 1}))
	c, _ = GetPropColor(n, "bg")
	require.Equal(t, [4]float32{2, 0, 0, 1}, c)
	require.True(t, SetPropStrs(n, "items", []string{"a", "b", "c"}))
	require.Equal(t, 3, PropStrsCount(n, "items"))
	s, ok := PropStrsAt(n, "items", 1)
	require.True(t, ok)
	require.Equal(t, "b", s)

	// unknown keys
	require.False(t, SetPropNum(n, "no-such-key", 1))
	require.False(t, SetPropStr(n, "no-such-key", "x"))
}

func TestSetStrsStalesEvenUnhandled(t *testing.T) {
	root := NewNode("column")
	n := NewNode("column")
	root.Add(n)
	n.NatGen, root.NatGen = 7, 7
	n.Flags &^= NFArrange
	root.Flags &^= NFArrange

	require.False(t, SetPropStrs(n, "no-such-key", []string{"x"}))
	require.Zero(t, n.NatGen)
	require.Zero(t, root.NatGen)
	require.NotZero(t, n.Flags&NFArrange)
	require.NotZero(t, root.Flags&NFArrange)
}

func TestStrsAt(t *testing.T) {
	n := NewNode("column")
	require.True(t, SetPropStrs(n, "items", []string{"a", "b"}))
	require.True(t, SetPropStrs(n, "icons", []string{"CHECKMARK", "HIDE_OFF"}))
	require.True(t, SetPropStrs(n, "shortcuts", []string{"ctrl+s"}))

	cases := []struct {
		key   string
		index int
		want  string
		ok    bool
	}{
		{"items", 0, "a", true},
		{"items", 1, "b", true},
		{"items", 2, "", false},
		{"items", -1, "", false},
		{"icons", 1, "HIDE_OFF", true},
		{"shortcuts", 0, "ctrl+s", true},
		{"no-such-key", 0, "", false},
	}
	for _, c := range cases {
		got, ok := PropStrsAt(n, c.key, c.index)
		require.Equal(t, c.want, got, c.key)
		require.Equal(t, c.ok, ok, c.key)
	}

	// headers and groups share Shortcuts, as set_strs stores them
	require.True(t, SetPropStrs(n, "headers", []string{"Name", "Size"}))
	for _, key := range []string{"headers", "groups", "shortcuts"} {
		got, ok := PropStrsAt(n, key, 0)
		require.True(t, ok, key)
		require.Equal(t, "Name", got, key)
	}

	// a class's own list wins
	hooked := NewNode("column")
	hooked.Class = NewClassFromFuncs(&Funcs{
		Name: "strs-hooks",
		GetStrs: func(*Node, string) ([]string, bool) {
			return []string{"x", "y"}, true
		},
	})
	got, ok := PropStrsAt(hooked, "result", 1)
	require.True(t, ok)
	require.Equal(t, "y", got)
	_, ok = PropStrsAt(hooked, "result", 2)
	require.False(t, ok)
}

func TestClassPropertyHooks(t *testing.T) {
	custom := NewClassFromFuncs(&Funcs{
		Name: "custom-props",
		SetNum: func(n *Node, key string, v float64) bool {
			if key == "special" {
				n.Ext = v
				return true
			}
			return false
		},
		GetNum: func(n *Node, key string) (float64, bool) {
			if key == "special" {
				return n.Ext.(float64), true
			}
			return 0, false
		},
	})
	RegisterClass(custom)
	n := NewNode("custom-props")
	require.True(t, SetPropNum(n, "special", 7))
	require.InDelta(t, 7.0, GetPropNum(n, "special"), 0)
	// the generic keys still work
	require.True(t, SetPropNum(n, "value", 1))
}

func TestMeasureEpoch(t *testing.T) {
	n := NewNode("column")
	require.Zero(t, n.NatGen) // starts stale
	MeasureReset()
	stale(n)
	require.Zero(t, n.NatGen)
	require.True(t, n.Flags&NFArrange != 0)
}

func TestScrollTake(t *testing.T) {
	var rem float32
	require.Equal(t, 0, ScrollTake(&rem, 0.4)) // below a pixel carries
	require.Equal(t, 1, ScrollTake(&rem, 0.7)) // 1.1 -> 1, rem .1
	require.InDelta(t, 0.1, rem, 0.01)

	require.True(t, ScrollAtEnd(0, 10, 1))
	require.False(t, ScrollAtEnd(5, 10, -1))
}

func TestNoChangeSetValueIsSilent(t *testing.T) {
	n := NewNode("column")
	n.OnChange = func(*Node) { t.Error("no-change set must not notify") }
	SetPropNum(n, "value", 1)
	SetPropNum(n, "set_value", 1) // same value: no event
	n.SetValueSilent(1)           // same value: silent
}

func TestIntegerValueRounds(t *testing.T) {
	n := NewNode("column")
	SetPropNum(n, "integer", 1)
	SetPropNum(n, "value", 1.6)
	require.InDelta(t, 2.0, GetPropNum(n, "value"), 0)
	SetPropNum(n, "value", 1.4)
	require.InDelta(t, 1.0, GetPropNum(n, "value"), 0)
}

func TestSetNumDispatchQuirks(t *testing.T) {
	n := NewNode("column")
	// fill is a bool in the C: 0.5 stores 1
	SetPropNum(n, "fill", 0.5)
	require.Equal(t, 1.0, GetPropNum(n, "fill"))
	SetPropNum(n, "fill", 5)
	require.Equal(t, 1.0, GetPropNum(n, "fill"))
	// precision has no clamp; the C's get_num does not carry it
	SetPropNum(n, "precision", 99)
	require.Equal(t, 0.0, GetPropNum(n, "precision"))
	// cursor < -1 resets to the class cursor
	SetPropNum(n, "cursor", -3)
	require.Equal(t, 0.0, GetPropNum(n, "cursor"))
	// icon_on is a str key in the C, not a num key
	require.False(t, SetPropNum(n, "icon_on", 3))
}

func TestSetStrQuirks(t *testing.T) {
	n := NewNode("column")
	// same text still relayouts (the C does not guard)
	ctx := NewContext(n)
	SetPropStr(n, "text", "x")
	require.Len(t, ctx.Dirty, 0) // no damage yet, but LayoutDirty is on
	require.True(t, ctx.LayoutDirty)
	// mask zeroes the buffer, keeping at most 7 bytes
	SetPropStr(n, "mask", "abcd")
	SetPropStr(n, "mask", "x")
	require.Equal(t, 'x', n.Mask)
}

func TestGetStrKeySet(t *testing.T) {
	n := NewNode("column")
	SetPropStr(n, "placeholder", "hint")
	_, ok := GetPropStr(n, "placeholder") // settable, not gettable, as the C
	require.False(t, ok)
	typ, ok := GetPropStr(n, "type")
	require.True(t, ok)
	require.Equal(t, "column", typ)
}

func TestFlagForgetOnHide(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	child := NewNode("column")
	root.Add(child)
	ctx.Hover = child
	ctx.Grab = child
	SetPropNum(root, "visible", 0) // the root hides: its subtree is forgotten
	require.Nil(t, ctx.Hover)
	require.Nil(t, ctx.Grab)
}

func TestNodeInPopupWalksClassFlags(t *testing.T) {
	popupClass := NewClassFromFuncs(&Funcs{Name: "test_popup", Flags: ClsPopup})
	RegisterClass(popupClass)
	menu := NewNodeOfClass(popupClass)
	item := NewNode("column")
	menu.Add(item)
	require.True(t, nodeInPopup(item)) // an item inside the popup
	require.True(t, nodeInPopup(menu)) // the popup itself
	require.False(t, nodeInPopup(NewNode("column")))
}

func TestChangedPayloadCarriesValue(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	var got float64
	ctx.Tap = func(e Event) {
		n, kind, ref, a, b := rawOf(e)
		_ = n
		_ = kind
		_ = ref
		_ = a
		_ = b
		if kind == EvChange {
			got = a
		}
	}
	n := NewNode("column")
	root.Add(n)
	SetPropNum(n, "set_value", 3.5)
	require.InDelta(t, 3.5, got, 0)
}

func TestFreeRecursesIntoRefLessChildren(t *testing.T) {
	freed := 0
	cls := NewClassFromFuncs(&Funcs{Name: "free-child", Free: func(n *Node) { freed++ }})
	RegisterClass(cls)
	parent := NewNode("column")
	child := NewNode("free-child")
	parent.Add(child)
	parent.Free()
	require.Equal(t, 1, freed)

	// host-owned children are detached, not freed
	freed = 0
	parent2 := NewNode("column")
	child2 := NewNode("free-child")
	child2.Ref = "host"
	parent2.Add(child2)
	parent2.Free()
	require.Zero(t, freed)
	require.Nil(t, child2.Parent)
}

func TestHitAtAndLinkFields(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 100
	root.X, root.Y, root.W, root.H = 0, 0, 200, 100
	b := NewNode("button")
	b.Text = "B"
	b.X, b.Y, b.W, b.H = 10, 10, 50, 20
	root.Add(b)
	require.Equal(t, b, ctx.HitAt(20, 15))

	a, c := NewNode("number"), NewNode("number")
	row := NewNode("column")
	row.Add(a)
	row.Add(c)
	LinkFields([]*Node{a, c})
	require.NotZero(t, row.Flags&NFVector)
	require.Equal(t, []*Node{c}, a.Linked)
	require.Equal(t, []*Node{a}, c.Linked)
}

func TestPopupChildFreeRuns(t *testing.T) {
	ctx := NewContext(NewNode("column"))
	freed := 0
	pop := NewNode("column")
	custom := NewNode("custom")
	require.True(t, CustomSet(custom, &CustomClass{Free: func(any, *Node) { freed++ }}, nil))
	pop.Add(custom)
	ctx.OpenPopup(pop, ctx.Root, nil)
	require.Equal(t, 1, ctx.PopupCount())
	ctx.ClosePopups()
	require.Zero(t, ctx.PopupCount())
	require.Equal(t, 1, freed, "a popup's children are freed, not detached")
}

func TestFreeChildSkipsDetachHooks(t *testing.T) {
	detached, detachedAfter := 0, 0
	parentCls := NewClassFromFuncs(&Funcs{Name: "free-parent",
		Detach:   func(*Node, *Node) { detached++ },
		Detached: func(*Node, *Node) { detachedAfter++ }})
	RegisterClass(parentCls)
	parent := NewNode("free-parent")
	child := NewNode("column")
	parent.Add(child)
	parent.Free()
	require.Zero(t, detached, "C clears the child's parent before freeing")
	require.Zero(t, detachedAfter)
}

func TestVersionIntAndAtLeast(t *testing.T) {
	require.Equal(t, 600, VersionInt())
	require.True(t, VersionAtLeast(0, 6, 0))
	require.False(t, VersionAtLeast(0, 7, 0))
}

func TestGetColorValueAndBg(t *testing.T) {
	n := NewNode("column")
	n.Color = [4]float32{0.1, 0.2, 0.3, 0.4}
	for _, key := range []string{"color", "value", "bg"} {
		c, ok := GetPropColor(n, key)
		require.True(t, ok, key)
		require.Equal(t, n.Color, c)
	}
}
