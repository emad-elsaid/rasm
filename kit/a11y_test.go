// Tests for the accessibility tree: roles, names, values, states, bounds,
// item enumeration, action dispatch and host subtrees.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"math"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func a11yRig() (*Context, *Node) {
	SetScale(1)
	MeasureReset()
	root := NewNode("column")
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = HostFuncs{RequestFunc: func() {}}
	return ctx, root
}

func a11yByID(t *testing.T, nodes []A11yNode, id uint64) A11yNode {
	t.Helper()
	for _, n := range nodes {
		if n.ID == id {
			return n
		}
	}
	t.Fatalf("no accessibility node with id %#x", id)
	return A11yNode{}
}

func a11yByName(t *testing.T, nodes []A11yNode, name string) A11yNode {
	t.Helper()
	for _, n := range nodes {
		if n.Name == name {
			return n
		}
	}
	t.Fatalf("no accessibility node named %q", name)
	return A11yNode{}
}

func strPtr(s string) *string { return &s }

func TestA11ySupportedAndWanted(t *testing.T) {
	ctx, root := a11yRig()
	require.True(t, A11ySupported())
	require.False(t, A11yWanted(root))

	trees := 0
	root.On = func(e Event) {
		if e.EventKind() == EvA11yTree {
			trees++
		}
	}
	nodes, focus := A11yTree(ctx, "Window")
	require.NotEmpty(t, nodes)
	require.True(t, A11yWanted(root))
	require.Equal(t, 1, trees) // the reader attached once
	require.Equal(t, a11yRootID, nodes[0].ID)
	require.Equal(t, nodes[0].ID, focus)
	require.Equal(t, uint16(RoleWindow), nodes[0].Role)
	require.Equal(t, "Window", nodes[0].Name)
	require.Equal(t, float32(400), nodes[0].W)
	require.Equal(t, float32(300), nodes[0].H)
	require.Equal(t, int32(-1), nodes[0].Parent)
	require.Equal(t, 1, trees) // a second build does not attach again

	// the stored title names the root when Tree gets none
	A11ySetTitle(ctx, "Stored")
	nodes, _ = A11yTree(ctx, "")
	require.Equal(t, "Stored", nodes[0].Name)
	nodes, _ = A11yTree(ctx, "Given")
	require.Equal(t, "Given", nodes[0].Name)

	// a host that says no reader reads gets no tree
	A11ySetWanted(ctx, false)
	require.False(t, A11yWanted(root))
	nodes, focus = A11yTree(ctx, "Window")
	require.Empty(t, nodes)
	require.Zero(t, focus)

	// and can turn it back on
	A11ySetWanted(ctx, true)
	require.True(t, A11yWanted(root))
	nodes, _ = A11yTree(ctx, "Window")
	require.NotEmpty(t, nodes)
}

func TestA11yRolesNamesValuesStatesBounds(t *testing.T) {
	ctx, root := a11yRig()

	button := NewNode("button")
	button.Label = "OK"
	button.X, button.Y, button.W, button.H = 10, 20, 80, 20
	button.Flags |= NFActiveDefault
	root.Add(button)

	checkbox := NewNode("checkbox")
	checkbox.Text = "Toggle"
	checkbox.Value = 1
	root.Add(checkbox)

	number := NewNode("number")
	number.Label = "Count"
	number.Value, number.Vmin, number.Vmax, number.Step = 3, 0, 10, 0.5
	number.Flags |= NFHasMin | NFHasMax
	root.Add(number)

	slider := NewNode("slider")
	slider.Value = 0.5
	root.Add(slider)

	meter := NewNode("meter")
	meter.Value, meter.Vmin, meter.Vmax = 0.4, 0, 1
	root.Add(meter)

	text := NewNode("text")
	text.Placeholder = "Type here"
	text.Text = "hello"
	root.Add(text)

	pass := NewNode("text")
	pass.Placeholder = "Password"
	pass.Text = "secret"
	pass.Mask = '*'
	root.Add(pass)

	label := NewNode("label")
	label.Text = "Static"
	root.Add(label)

	disabled := NewNode("button")
	disabled.Text = "Off"
	disabled.Flags &^= NFEnabled
	root.Add(disabled)

	nodes, _ := A11yTree(ctx, "")
	require.NotEmpty(t, nodes)

	btn := a11yByID(t, nodes, a11yKitID(button))
	require.Equal(t, uint16(RoleButton), btn.Role)
	require.Equal(t, "OK", btn.Name)
	require.Equal(t, int32(0), btn.Parent)
	require.Equal(t, [4]float32{10, 20, 80, 20}, [4]float32{btn.X, btn.Y, btn.W, btn.H})
	require.NotZero(t, btn.Flags&A11yFocusable)
	require.NotZero(t, btn.Flags&A11yClickable)
	require.NotZero(t, btn.Flags&A11yDefault)

	cb := a11yByID(t, nodes, a11yKitID(checkbox))
	require.Equal(t, uint16(RoleCheckbox), cb.Role)
	require.Equal(t, "Toggle", cb.Name)
	require.NotZero(t, cb.Flags&A11yCheckable)
	require.NotZero(t, cb.Flags&A11yChecked)

	num := a11yByID(t, nodes, a11yKitID(number))
	require.Equal(t, uint16(RoleSpinButton), num.Role)
	require.Equal(t, "Count", num.Name)
	numDisp, ok := number.Class.GetStr(number, "display")
	require.True(t, ok)
	require.Equal(t, numDisp, num.Value)
	require.NotZero(t, num.Flags&A11yNumeric)
	require.Zero(t, num.Flags&A11yReadonly)
	require.Equal(t, 3.0, num.Num)
	require.Equal(t, 0.0, num.Min)
	require.Equal(t, 10.0, num.Max)
	require.Equal(t, 0.5, num.Step)

	sl := a11yByID(t, nodes, a11yKitID(slider))
	require.Equal(t, uint16(RoleSlider), sl.Role)
	slDisp, ok := slider.Class.GetStr(slider, "display")
	require.True(t, ok)
	require.Equal(t, slDisp, sl.Value)
	require.Equal(t, 0.0, sl.Min) // sliders are always ranged
	require.Equal(t, 1.0, sl.Max)

	mt := a11yByID(t, nodes, a11yKitID(meter))
	require.Equal(t, uint16(RoleMeter), mt.Role)
	require.NotZero(t, mt.Flags&A11yNumeric)
	require.NotZero(t, mt.Flags&A11yReadonly)

	tx := a11yByID(t, nodes, a11yKitID(text))
	require.Equal(t, uint16(RoleTextInput), tx.Role)
	require.Equal(t, "Type here", tx.Name) // a text field is named by its placeholder
	require.Equal(t, "hello", tx.Value)
	require.NotZero(t, tx.Flags&A11yEditable)

	pw := a11yByID(t, nodes, a11yKitID(pass))
	require.Equal(t, "******", pw.Value)

	lb := a11yByID(t, nodes, a11yKitID(label))
	require.Equal(t, uint16(RoleLabel), lb.Role)
	require.Equal(t, "Static", lb.Name)

	off := a11yByID(t, nodes, a11yKitID(disabled))
	require.NotZero(t, off.Flags&A11yDisabled)
	require.Equal(t, "Off", off.Name)
}

func TestA11yTabItemsAndSelection(t *testing.T) {
	ctx, root := a11yRig()
	tabs := NewNode("tabs")
	tabs.Items.V = []string{"One", "Two"}
	tabs.X, tabs.Y, tabs.W, tabs.H = 10, 10, 200, 100
	page1, page2 := NewNode("column"), NewNode("column")
	l1, l2 := NewNode("label"), NewNode("label")
	l1.Text, l2.Text = "Page1", "Page2"
	page1.Add(l1)
	page2.Add(l2)
	page2.Flags &^= NFVisible // tabs_arrange shows only the current page
	tabs.Add(page1)
	tabs.Add(page2)
	root.Add(tabs)

	nodes, _ := A11yTree(ctx, "")
	tl := a11yByID(t, nodes, a11yKitID(tabs))
	require.Equal(t, uint16(RoleTabList), tl.Role)

	for i, name := range tabs.Items.V {
		tx, tw := testRD.tabGeom(tabs, i)
		item := a11yByName(t, nodes, name)
		require.Equal(t, uint16(RoleTab), item.Role)
		require.NotZero(t, item.Flags&A11ySelectable)
		require.Equal(t, int32(a11yIndex(nodes, tl.ID)), item.Parent)
		require.Equal(t, float32(tx), item.X)
		require.Equal(t, float32(tabs.Y), item.Y)
		require.Equal(t, float32(tw), item.W)
		require.Equal(t, float32(tabH()), item.H)
		if i == tabs.Current {
			require.NotZero(t, item.Flags&A11ySelected)
		} else {
			require.Zero(t, item.Flags&A11ySelected)
		}
	}

	// only the current page is in the tree
	a11yByName(t, nodes, "Page1")
	require.Equal(t, -1, a11yIndexOfName(nodes, "Page2"))

	// a reader picks the second tab
	two := a11yByName(t, nodes, "Two")
	require.True(t, A11yAction(ctx, &A11yRequest{ID: two.ID, Action: A11yClick}))
	require.Equal(t, 1, tabs.Current)
}

func TestA11yEnumSegmentsAndSelection(t *testing.T) {
	ctx, root := a11yRig()
	enum := NewNode("enum")
	enum.Items.V = []string{"Low", "Mid", "High"}
	enum.Value = 1
	enum.X, enum.Y, enum.W, enum.H = 5, 6, 150, 20
	root.Add(enum)

	nodes, _ := A11yTree(ctx, "")
	group := a11yByID(t, nodes, a11yKitID(enum))
	require.Equal(t, uint16(RoleRadioGroup), group.Role)

	for i, name := range enum.Items.V {
		s := testRD.pickerEnumSegment(enum, i)
		item := a11yByName(t, nodes, name)
		require.Equal(t, uint16(RoleRadio), item.Role)
		require.Equal(t, float32(s.Xmin), item.X)
		require.Equal(t, float32(s.Ymin), item.Y)
		require.Equal(t, float32(s.W()), item.W)
		require.Equal(t, float32(s.H()), item.H)
		require.NotZero(t, item.Flags&A11yCheckable)
		if i == int(enum.Value) {
			require.NotZero(t, item.Flags&A11yChecked)
		}
	}

	high := a11yByName(t, nodes, "High")
	require.Equal(t, a11yKitID(enum)|3, high.ID)
	require.True(t, A11yAction(ctx, &A11yRequest{ID: high.ID, Action: A11yClick}))
	require.Equal(t, 2.0, enum.Value)
}

func TestA11yListAndTreeItems(t *testing.T) {
	ctx, root := a11yRig()

	list := NewNode("list")
	list.X, list.Y, list.W = 20, 30, 120
	list.H = 2*rvPad() + 2*rvRowH(list) // exactly two rows in view
	list.Items.V = []string{"Alpha", "Beta", "Gamma"}
	list.Value = 1
	root.Add(list)

	nodes, _ := A11yTree(ctx, "")
	require.Equal(t, uint16(RoleListBox), a11yByID(t, nodes, a11yKitID(list)).Role)

	// only the rows in view, with their row geometry
	var rows []A11yNode
	for _, n := range nodes {
		if n.Role == RoleListBoxOption {
			rows = append(rows, n)
		}
	}
	require.Len(t, rows, 2)
	for i, name := range []string{"Alpha", "Beta"} {
		item := a11yByName(t, nodes, name)
		require.Equal(t, uint16(RoleListBoxOption), item.Role)
		require.Equal(t, float32(list.X), item.X)
		require.Equal(t, float32(rvRowY(list, i)), item.Y)
		require.Equal(t, float32(list.W-rvBarW(list)), item.W)
		require.Equal(t, float32(rvRowH(list)), item.H)
		require.NotZero(t, item.Flags&A11ySelectable)
		if i == 1 {
			require.NotZero(t, item.Flags&A11ySelected)
		}
	}
	require.Equal(t, -1, a11yIndexOfName(nodes, "Gamma")) // out of view

	alpha := a11yByName(t, nodes, "Alpha")
	require.True(t, A11yAction(ctx, &A11yRequest{ID: alpha.ID, Action: A11yClick}))
	require.Equal(t, 0.0, list.Value)

	// the tree's rows are tree items
	tree := NewNode("tree")
	tree.X, tree.Y, tree.W = 20, 140, 150
	tree.H = 4*rvPad() + 4*rvRowH(tree)
	r := NewTreeItem("Scene", 0)
	cam := NewTreeItem("Camera", 0)
	mesh := NewTreeItem("Mesh", 0)
	r.Add(cam)
	r.Add(mesh)
	TreeSetRoots(tree, []*TreeItem{r})
	root.Add(tree)

	nodes, _ = A11yTree(ctx, "")
	require.Equal(t, uint16(RoleTree), a11yByID(t, nodes, a11yKitID(tree)).Role)
	camItem := a11yByName(t, nodes, "Camera")
	require.Equal(t, uint16(RoleTreeItem), camItem.Role)
	require.True(t, A11yAction(ctx, &A11yRequest{ID: camItem.ID, Action: A11yClick}))
	require.Equal(t, cam, TreeSelected(tree))
}

func TestA11yMenuItemsAndPick(t *testing.T) {
	ctx, root := a11yRig()
	picked := 0
	items := []MenuItem{
		{Text: "Alpha", Shortcut: "Ctrl+A", Checked: -1, Enabled: 1, Fn: func(any) { picked = 1 }},
		{Text: "-"},
		{Text: "Beta", Checked: 1, Enabled: 1},
		{Text: "Gamma", Enabled: 0},
	}
	menu := OpenMenu(ctx, root, items, "", "", 20, 20)
	w, h := Natural(menu, testRD)
	Arrange(menu, menu.X, menu.Y, w, h, testRD)

	nodes, _ := A11yTree(ctx, "")
	require.Equal(t, uint16(RoleMenu), a11yByID(t, nodes, a11yKitID(menu)).Role)

	alpha := a11yByName(t, nodes, "Alpha")
	require.Equal(t, uint16(RoleMenuItem), alpha.Role)
	require.Equal(t, "Ctrl+A", alpha.Description)
	require.NotZero(t, alpha.Flags&A11yClickable)
	require.NotZero(t, alpha.Flags&A11yFocusable)
	r := MenuRowRect(menu, 0)
	require.Equal(t, [4]float32{float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H())},
		[4]float32{alpha.X, alpha.Y, alpha.W, alpha.H})

	beta := a11yByName(t, nodes, "Beta")
	require.Equal(t, uint16(RoleMenuItemCheckbox), beta.Role)
	require.NotZero(t, beta.Flags&A11yCheckable)
	require.NotZero(t, beta.Flags&A11yChecked)

	gamma := a11yByName(t, nodes, "Gamma")
	require.NotZero(t, gamma.Flags&A11yDisabled)
	require.Equal(t, -1, a11yIndexOfName(nodes, "-")) // separators are looked through

	// a reader focuses and then clicks a row
	require.True(t, A11yAction(ctx, &A11yRequest{ID: alpha.ID, Action: A11yFocus}))
	require.Equal(t, 0, menu.Hot)
	require.True(t, A11yAction(ctx, &A11yRequest{ID: alpha.ID, Action: A11yClick}))
	require.Equal(t, 1, picked)
	require.Zero(t, ctx.PopupCount())
}

func TestA11yPanelExpandCollapse(t *testing.T) {
	ctx, root := a11yRig()
	panel := NewNode("panel")
	root.Add(panel)

	nodes, _ := A11yTree(ctx, "")
	p := a11yByID(t, nodes, a11yKitID(panel))
	require.Equal(t, uint16(RoleGroup), p.Role)
	require.NotZero(t, p.Flags&A11yExpandable)
	require.NotZero(t, p.Flags&A11yExpanded)

	require.True(t, A11yAction(ctx, &A11yRequest{ID: p.ID, Action: A11yCollapse}))
	nodes, _ = A11yTree(ctx, "")
	p = a11yByID(t, nodes, a11yKitID(panel))
	require.NotZero(t, panel.Flags&NFCollapsed)
	require.Zero(t, p.Flags&A11yExpanded)

	require.True(t, A11yAction(ctx, &A11yRequest{ID: p.ID, Action: A11yExpand}))
	require.Zero(t, panel.Flags&NFCollapsed)
}

func TestA11ySubtreeAttachActAndDetach(t *testing.T) {
	ctx, root := a11yRig()
	holder := NewNode("box")
	root.Add(holder)
	own := NewNode("label")
	own.Text = "Own"
	holder.Add(own)
	widget := NewNode("button")
	widget.Text = "Real"
	root.Add(widget)

	sub := []A11yNode{
		{ID: 7, Parent: -1, Role: RoleGroup, Name: "Host"},
		{ID: 8, Parent: 0, Role: RoleButton, Name: "Press", Value: "v"},
		{ID: 9, Parent: 0, Role: RoleButton, Name: "Named", Widget: widget},
	}
	require.True(t, A11ySetSubtree(holder, sub))
	require.Equal(t, holder, widget.a11yHolder)

	nodes, _ := A11yTree(ctx, "")
	host := a11yByName(t, nodes, "Host")
	require.Equal(t, uint16(RoleGroup), host.Role)
	require.Equal(t, int32(0), host.Parent) // the holder's children replace it

	press := a11yByName(t, nodes, "Press")
	require.NotZero(t, press.ID&a11yHostBit)
	require.Equal(t, int32(a11yIndex(nodes, host.ID)), press.Parent)
	require.Equal(t, "v", press.Value)

	named := a11yByName(t, nodes, "Named")
	require.Equal(t, a11yKitID(widget), named.ID)
	require.Equal(t, uint16(RoleButton), named.Role)
	require.Equal(t, "Named", named.Name) // the host's name replaces the widget's

	require.Equal(t, -1, a11yIndexOfName(nodes, "Own")) // the subtree replaces the holder's children
	require.Equal(t, 1, a11yCountID(nodes, a11yKitID(widget)))

	// the host hears a request on its own node
	var got *A11yRequest
	ctx.Tap = func(e Event) {
		if r, ok := e.(RawEvent); ok && r.Kind == EvA11yAction {
			got = r.Ref.(*A11yRequest)
		}
	}
	require.True(t, A11yAction(ctx, &A11yRequest{ID: press.ID, Action: A11yClick}))
	require.NotNil(t, got)
	require.Equal(t, uint64(8), got.ID)
	require.Equal(t, A11yClick, got.Action)

	// a bad subtree is refused, the previous one stays
	before := holder.a11ySub
	require.False(t, A11ySetSubtree(holder, []A11yNode{
		{ID: 1, Parent: -1, Role: RoleButton}, {ID: 1, Parent: 0, Role: RoleButton},
	}))
	require.Same(t, before, holder.a11ySub)

	// detaching shows the holder's own content again
	require.True(t, A11ySetSubtree(holder, nil))
	require.Nil(t, widget.a11yHolder)
	require.Nil(t, holder.a11ySub)
	nodes, _ = A11yTree(ctx, "")
	require.NotZero(t, a11yIndexOfName(nodes, "Own"))
	require.NotZero(t, a11yIndexOfName(nodes, "Real"))
	require.Equal(t, -1, a11yIndexOfName(nodes, "Host"))
}

func TestA11yContextFreeClearsHoldersWithoutTree(t *testing.T) {
	root := NewNode("column")
	ctx := NewContext(root)
	holder := NewNode("column")
	root.Add(holder)
	widget := NewNode("button")
	widget.Text = "Real"
	root.Add(widget)
	require.True(t, A11ySetSubtree(holder, []A11yNode{
		{ID: 1, Parent: -1, Role: RoleButton, Widget: widget},
	}))
	require.Equal(t, holder, widget.a11yHolder)
	ctx.Free() // no A11yTree: the holder cleanup must not need it
	require.Nil(t, widget.a11yHolder)
	require.Nil(t, holder.a11ySub)

	root2 := NewNode("column")
	ctx2 := NewContext(root2)
	defer ctx2.Free()
	root2.Add(widget) // the host may move the widget to a new tree
	holder2 := NewNode("column")
	root2.Add(holder2)
	require.True(t, A11ySetSubtree(holder2, []A11yNode{
		{ID: 1, Parent: -1, Role: RoleButton, Widget: widget},
	}), "a freed context leaves no holder that blocks reuse")
}

func TestFreeClearsMatchingContextField(t *testing.T) {
	SetScale(1)
	MeasureReset()
	root := NewNode("column")
	ctx := NewContext(root)
	defer ctx.Free()
	ctx.WinW, ctx.WinH = 100, 100
	header := NewNode("row")
	header.Add(NewNode("button"))
	ctx.SetHeader(header)
	ctx.Layout()
	require.NotZero(t, ctx.HeaderH)

	header.Free()
	require.Nil(t, ctx.Header)
	require.Same(t, root, ctx.Root, "freeing the header leaves the body")
	require.True(t, ctx.LayoutDirty, "the header's band must relayout")
	ctx.Layout()
	require.Zero(t, ctx.HeaderH)

	ctx.LayoutDirty = false
	root.Free()
	require.Nil(t, ctx.Root)
	require.True(t, ctx.LayoutDirty)
}

func TestRenderReentrantFromFrameCallback(t *testing.T) {
	ra := gpu.NewRaster(60, 60)
	rootA := NewNode("column")
	ctxA := NewContext(rootA)
	defer ctxA.Free()
	n := NewNode("custom")
	rootA.Add(n)

	rb := gpu.NewRaster(40, 40)
	rootB := NewNode("column")
	ctxB := NewContext(rootB)
	defer ctxB.Free()
	b := NewNode("button")
	b.Text = "B"
	rootB.Add(b)

	cls := CustomClass{NaturalW: 20, NaturalH: 20}
	done := false
	cls.Frame = func(_ any, _ *Node) {
		if done {
			return
		}
		done = true
		ctxB.Render(rb, 40, 40, true) // a modal window pumped mid-frame
		require.Same(t, ra, ctxA.RD.R, "the outer draw state is restored")
	}
	require.True(t, CustomSet(n, &cls, nil))
	defer n.Free()
	n.X, n.Y, n.W, n.H = 0, 0, 20, 20

	ctxA.Configure(60, 60)
	ctxA.Render(ra, 60, 60, true)
	require.True(t, done)
}

func TestA11yFocusForgetsRemovedNode(t *testing.T) {
	ctx, root := a11yRig()
	button := NewNode("button")
	root.Add(button)

	nodes, _ := A11yTree(ctx, "")
	require.NotZero(t, a11yIndex(nodes, a11yKitID(button)))
	require.True(t, A11yAction(ctx, &A11yRequest{ID: a11yKitID(button), Action: A11yFocus}))
	_, focus := A11yTree(ctx, "")
	require.Equal(t, a11yKitID(button), focus)

	root.Remove(button) // the context forgets a leaving subtree
	_, focus = A11yTree(ctx, "")
	require.Equal(t, a11yRootID, focus)
}

func TestA11ySubtreeValidation(t *testing.T) {
	_, root := a11yRig()
	holder := NewNode("box")
	root.Add(holder)
	kid := NewNode("button")
	holder.Add(kid)
	other := NewNode("button")
	root.Add(other)

	ok := []A11yNode{
		{ID: 1, Parent: -1, Role: RoleGroup},
		{ID: 2, Parent: 0, Role: RoleButton, Flags: A11yCheckable | A11yChecked},
	}
	require.True(t, A11ySetSubtree(holder, ok))
	require.True(t, A11ySetSubtree(holder, nil))

	for name, nodes := range map[string][]A11yNode{
		"zero id":               {{ID: 0, Parent: -1, Role: RoleButton}},
		"duplicate id":          {{ID: 1, Parent: -1}, {ID: 1, Parent: 0}},
		"parent not earlier":    {{ID: 1, Parent: -1}, {ID: 2, Parent: 2}},
		"bad role":              {{ID: 1, Parent: -1, Role: uint16(RoleCount)}},
		"bad flags":             {{ID: 1, Parent: -1, Flags: 1 << 30}},
		"state without ability": {{ID: 1, Parent: -1, Flags: A11yChecked}},
		"both live":             {{ID: 1, Parent: -1, Role: RoleAlert, Flags: A11yLivePolite | A11yLiveAssertive}},
	} {
		require.False(t, A11ySetSubtree(holder, nodes), name)
	}

	// a widget must be in the same tree, not the holder or around it
	far := NewNode("button")
	otherRoot := NewNode("column")
	NewContext(otherRoot)
	otherRoot.Add(far)
	require.False(t, A11ySetSubtree(holder, []A11yNode{{ID: 1, Parent: -1, Widget: holder}}))
	require.False(t, A11ySetSubtree(holder, []A11yNode{{ID: 1, Parent: -1, Widget: far}}))
	// a widget of another subtree is taken already
	require.True(t, A11ySetSubtree(other, []A11yNode{{ID: 1, Parent: -1, Widget: kid}}))
	require.False(t, A11ySetSubtree(holder, []A11yNode{{ID: 1, Parent: -1, Widget: kid}}))
}

func TestA11yTreeDeterministic(t *testing.T) {
	ctx, root := a11yRig()
	l := NewNode("label")
	l.Text = "Repeat"
	root.Add(l)

	first, focus1 := A11yTree(ctx, "T")
	first = append([]A11yNode(nil), first...)
	second, focus2 := A11yTree(ctx, "T")
	require.Equal(t, a11yNoNaN(first), a11yNoNaN(second))
	require.Equal(t, focus1, focus2)
}

// a11yNoNaN makes the unbounded range comparable (NaN != NaN).
func a11yNoNaN(nodes []A11yNode) []A11yNode {
	out := append([]A11yNode(nil), nodes...)
	for i := range out {
		if math.IsNaN(out[i].Min) {
			out[i].Min = 0
		}
		if math.IsNaN(out[i].Max) {
			out[i].Max = 0
		}
	}
	return out
}

func a11yIndex(nodes []A11yNode, id uint64) int {
	for i := range nodes {
		if nodes[i].ID == id {
			return i
		}
	}
	return -1
}

func a11yIndexOfName(nodes []A11yNode, name string) int {
	for i := range nodes {
		if nodes[i].Name == name {
			return i
		}
	}
	return -1
}

func a11yCountID(nodes []A11yNode, id uint64) int {
	count := 0
	for i := range nodes {
		if nodes[i].ID == id {
			count++
		}
	}
	return count
}

func TestA11yBoundsAndVisibility(t *testing.T) {
	ctx, root := a11yRig()
	// a node outside the window keeps its laid-out bounds: the tree does not clip them
	out := NewNode("label")
	out.Text = "Out"
	out.X, out.Y, out.W, out.H = -20, 310, 50, 30
	root.Add(out)
	hidden := NewNode("label")
	hidden.Text = "Hidden"
	hidden.Flags &^= NFVisible
	root.Add(hidden)

	// a scrolled list clips its items to the rows in view and the bar's width
	list := NewNode("list")
	list.X, list.Y, list.W = 0, 0, 100
	list.H = 2*rvPad() + 2*rvRowH(list)
	list.Scroll = 1
	list.Items.V = []string{"R0", "R1", "R2", "R3"}
	list.Value = 1
	root.Add(list)

	nodes, _ := A11yTree(ctx, "")
	o := a11yByID(t, nodes, a11yKitID(out))
	require.Equal(t, float32(-20), o.X)
	require.Equal(t, float32(310), o.Y)
	require.Equal(t, float32(50), o.W)
	require.Equal(t, float32(30), o.H)
	require.Equal(t, -1, a11yIndexOfName(nodes, "Hidden"))

	row1 := a11yByName(t, nodes, "R1")
	row2 := a11yByName(t, nodes, "R2")
	require.Equal(t, float32(rvRowY(list, 1)), row1.Y)
	require.Equal(t, float32(rvRowY(list, 2)), row2.Y)
	require.GreaterOrEqual(t, row1.Y, float32(list.Y))
	require.LessOrEqual(t, row2.Y+row2.H, float32(list.Y+list.H))
	require.Equal(t, float32(list.W-rvBarW(list)), row1.W)
	require.Equal(t, -1, a11yIndexOfName(nodes, "R0"))
	require.Equal(t, -1, a11yIndexOfName(nodes, "R3"))
}

func TestA11yNumericActions(t *testing.T) {
	ctx, root := a11yRig()
	num := NewNode("number")
	num.Value = 1
	num.Step = 1
	root.Add(num)

	nodes, _ := A11yTree(ctx, "")
	id := a11yKitID(num)
	require.NotZero(t, a11yIndex(nodes, id))
	require.True(t, A11yAction(ctx, &A11yRequest{ID: id, Action: A11yIncrement}))
	require.Equal(t, 2.0, num.Value)
	require.True(t, A11yAction(ctx, &A11yRequest{ID: id, Action: A11yDecrement}))
	require.Equal(t, 1.0, num.Value)

	// SET_VALUE with a number
	require.True(t, A11yAction(ctx, &A11yRequest{ID: id, Action: A11ySetValue, Num: 7}))
	require.Equal(t, 7.0, num.Value)
	require.False(t, A11yAction(ctx, &A11yRequest{ID: id, Action: A11ySetValue, Num: math.NaN()}))
}

func TestA11yTextActions(t *testing.T) {
	ctx, root := a11yRig()
	ta := NewNode("textarea")
	ta.Text = "start"
	root.Add(ta)

	nodes, _ := A11yTree(ctx, "")
	id := a11yKitID(ta)
	require.NotZero(t, a11yIndex(nodes, id))
	require.True(t, A11yAction(ctx, &A11yRequest{ID: id, Action: A11yFocus}))
	require.Equal(t, ta, ctx.Focus)
	require.True(t, A11yAction(ctx, &A11yRequest{ID: id, Action: A11ySetValue, Text: strPtr("next")}))
	require.Equal(t, "next", TextareaText(ta))

	text := NewNode("text")
	text.Text = "before"
	root.Add(text)
	nodes, _ = A11yTree(ctx, "")
	require.True(t, A11yAction(ctx, &A11yRequest{ID: a11yKitID(text), Action: A11ySetValue, Text: strPtr("after")}))
	require.Equal(t, "after", text.Text)
}
