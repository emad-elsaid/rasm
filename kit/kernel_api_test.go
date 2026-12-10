// Tests for the kernel capabilities and the exported kernel API.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCapabilitiesOnBuiltInClasses(t *testing.T) {
	cases := []struct {
		name string
		cls  *Class
		want Capability
	}{
		{"text", textClass, CapTextInput},
		{"search", searchClass, CapTextInput},
		{"textarea", textareaClass, CapMultilineInput},
		{"number", numberClass, CapNumberInput},
		{"slider", sliderClass, CapSliderInput},
		{"hotkey", hotkeyClass, CapHotkeyInput},
		{"dropdown", pickerDropdownClass, CapPopupOwner | CapPopupIndex},
		{"enum", pickerEnumClass, CapPopupOwner | CapPopupIndex},
		{"menubutton", pickerMenubuttonClass, CapPopupOwner},
		{"popover", pickerPopoverClass, CapPopupOwner},
		{"popover_panel", pickerPopoverPanelClass, CapBorrowedBody},
		{"tree", treeClass, CapTree},
		{"canvas", canvasClass, CapCanvas},
		{"screen", screenClass, CapScreen},
		{"area", areaClass, CapArea},
		{"areaheader", areaheaderClass, CapAreaHeader},
		{"sidebar", sidebarClass, CapSidebar},
		{"panel", panelClass, CapPanel},
		{"split", splitClass, CapSplit},
		{"separator", separatorClass, CapSeparator},
		{"column", columnClass, CapColumn},
		{"normal", normalClass, CapSignedColor},
		{"image", imageClass, CapImageSource},
		{"video", videoClass, CapMediaSource},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.NotNil(t, c.cls)
			require.True(t, c.cls.Has(c.want), "%s: want %#x, have %#x", c.name, c.want, c.cls.Caps)
		})
	}
}

func TestCapabilityQueriesAreNilSafe(t *testing.T) {
	var n *Node
	var c *Class
	require.False(t, n.Has(CapTextInput))
	require.False(t, c.Has(CapTextInput))
	require.False(t, n.Has(CapPopupOwner))
	require.False(t, NewNode("label").Has(CapPopupOwner))
}

func TestFuncsCarryCapabilities(t *testing.T) {
	c := NewClassFromFuncs(&Funcs{Name: "caps-funcs", Caps: CapPopupOwner | CapTree})
	require.True(t, c.Has(CapPopupOwner))
	require.True(t, c.Has(CapTree))
	require.False(t, c.Has(CapTextInput))
}

func TestInputCapsDriveFocusAndIME(t *testing.T) {
	ctx, root := a11yRig()

	text := NewNode("text")
	text.Text = "abc"
	root.Add(text)
	ctx.FocusNode(text)
	require.Same(t, text, ctx.Focus) // a single-line field opens its edit
	ctx.EndEdit(true)

	num := NewNode("number")
	root.Add(num)
	ctx.FocusNode(num)
	require.Same(t, num, ctx.Focus) // a number field opens its edit
	ctx.EndEdit(true)

	sl := NewNode("slider")
	root.Add(sl)
	ctx.FocusNode(sl)
	require.Nil(t, ctx.Focus) // a slider does not activate on focus

	ta := NewNode("textarea")
	root.Add(ta)
	ctx.FocusNode(ta)
	require.Same(t, ta, ctx.Focus) // a text area takes the focus
	ctx.EndEdit(true)

	text.Edit = NewTextEdit(text.Text, false)
	require.NotNil(t, imeComp(text))
	num.Edit = NewTextEdit("1", false)
	require.Nil(t, imeComp(num))
	sl.Edit = NewTextEdit("0", false)
	require.Nil(t, imeComp(sl))
	hot := NewNode("hotkey")
	hot.Edit = NewTextEdit("A", false)
	require.Nil(t, imeComp(hot))
	require.NotNil(t, imeComp(ta)) // the textarea's own composition
}

func TestIconsChangedHookRebuildsTreeColumns(t *testing.T) {
	SetScale(1)
	MeasureReset()
	tr := NewNode("tree")
	require.True(t, tr.Class.CanIconsChanged())

	require.True(t, SetPropStrs(tr, "icons", []string{"A", "A", "B", "B"}))
	require.Equal(t, 2, treeOf(tr).ncolumns)
	require.Equal(t, IconsLookup("A"), treeOf(tr).columns[0])
	require.Equal(t, IconsLookup("B"), treeOf(tr).columns[2])

	// a class without the hook keeps the plain item icons
	label := NewNode("label")
	require.True(t, SetPropStrs(label, "icons", []string{"A", "A"}))
	require.Len(t, label.ItemIcons, 2)
}

func TestKernelRectAndDamageAPI(t *testing.T) {
	ctx, root := a11yRig()
	n := NewNode("label")
	n.X, n.Y, n.W, n.H = 10, 20, 30, 40
	root.Add(n)

	require.Equal(t, R(10, 20, 30, 40), NodeRect(n))
	require.True(t, n.Contains(10, 20))
	require.True(t, n.Contains(39, 59))
	require.False(t, n.Contains(40, 59))
	require.False(t, n.Contains(39, 60))

	ctx.FullDirty = false
	ctx.DirtyRect(R(1, 2, 3, 4))
	require.Len(t, ctx.Dirty, 1)
	require.Equal(t, R(1, 2, 3, 4), ctx.Dirty[0])
}

func TestBeginEditAndEditKey(t *testing.T) {
	ctx, root := a11yRig()
	a := NewNode("text")
	a.Text = "one"
	root.Add(a)
	b := NewNode("text")
	b.Text = "two"
	root.Add(b)

	BeginEdit(a, a.Text, true)
	require.Same(t, a, ctx.Focus)
	require.NotNil(t, a.Edit)

	EditNext(a, 1) // Tab: the next editable field activates
	require.Same(t, b, ctx.Focus)
	require.NotNil(t, b.Edit)

	require.Equal(t, 1, EditKey(b, &InputEvent{Keysym: "Return"}))
	require.Nil(t, ctx.Focus)
	require.Nil(t, b.Edit)
}

func TestMenuSpecCopyAndNewMenu(t *testing.T) {
	items := []MenuItem{{
		Text: "A",
		Fn:   func(any) {},
		Sub:  []MenuItem{{Text: "B"}},
	}}
	cp := MenuSpecCopy(items)
	require.Equal(t, items[0].Text, cp[0].Text)
	require.Len(t, cp[0].Sub, 1)
	cp[0].Sub[0].Text = "changed"
	require.Equal(t, "B", items[0].Sub[0].Text) // a deep copy

	menu := NewMenu(items, "", "")
	require.NotNil(t, menu)
	require.Equal(t, 1, MenuRowCount(menu))
	require.Equal(t, "A", MenuRowText(menu, 0))
	items[0].Text = "changed"
	require.Equal(t, "A", MenuRowText(menu, 0)) // the menu owns its copy
}
