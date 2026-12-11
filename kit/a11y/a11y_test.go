// Tests for the accessibility tree: roles, names, values, states, bounds,
// item enumeration, action dispatch and host subtrees.
// SPDX-License-Identifier: GPL-3.0-or-later
package a11y

import (
	"math"
	"testing"

	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func a11yRig() (*kit.Context, *kit.Node) {
	kit.SetScale(1)
	kit.MeasureReset()
	root := kit.NewNode("column")
	ctx := kit.NewContext(root)
	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = kit.HostFuncs{RequestFunc: func() {}}
	return ctx, root
}

func a11yByID(t *testing.T, nodes []kit.A11yNode, id uint64) kit.A11yNode {
	t.Helper()
	for _, n := range nodes {
		if n.ID == id {
			return n
		}
	}
	t.Fatalf("no accessibility node with id %#x", id)
	return kit.A11yNode{}
}

func a11yByName(t *testing.T, nodes []kit.A11yNode, name string) kit.A11yNode {
	t.Helper()
	for _, n := range nodes {
		if n.Name == name {
			return n
		}
	}
	t.Fatalf("no accessibility node named %q", name)
	return kit.A11yNode{}
}

func strPtr(s string) *string { return &s }

func TestA11ySupportedAndWanted(t *testing.T) {
	ctx, root := a11yRig()
	require.True(t, Supported())
	require.False(t, Wanted(root))

	trees := 0
	root.On = func(e kit.Event) {
		if e.EventKind() == kit.EvA11yTree {
			trees++
		}
	}
	nodes, focus := Tree(ctx, "Window")
	require.NotEmpty(t, nodes)
	require.True(t, Wanted(root))
	require.Equal(t, 1, trees) // the reader attached once
	require.Equal(t, a11yRootID, nodes[0].ID)
	require.Equal(t, nodes[0].ID, focus)
	require.Equal(t, uint16(kit.RoleWindow), nodes[0].Role)
	require.Equal(t, "Window", nodes[0].Name)
	require.Equal(t, float32(400), nodes[0].W)
	require.Equal(t, float32(300), nodes[0].H)
	require.Equal(t, int32(-1), nodes[0].Parent)
	require.Equal(t, 1, trees) // a second build does not attach again

	// the stored title names the root when Tree gets none
	SetTitle(ctx, "Stored")
	nodes, _ = Tree(ctx, "")
	require.Equal(t, "Stored", nodes[0].Name)
	nodes, _ = Tree(ctx, "Given")
	require.Equal(t, "Given", nodes[0].Name)

	// a host that says no reader reads gets no tree
	SetWanted(ctx, false)
	require.False(t, Wanted(root))
	nodes, focus = Tree(ctx, "Window")
	require.Empty(t, nodes)
	require.Zero(t, focus)

	// and can turn it back on
	SetWanted(ctx, true)
	require.True(t, Wanted(root))
	nodes, _ = Tree(ctx, "Window")
	require.NotEmpty(t, nodes)
}

func TestA11yRolesNamesValuesStatesBounds(t *testing.T) {
	ctx, root := a11yRig()

	button := kit.NewNode("button")
	button.Label = "OK"
	button.X, button.Y, button.W, button.H = 10, 20, 80, 20
	button.Flags |= kit.NFActiveDefault
	root.Add(button)

	checkbox := kit.NewNode("checkbox")
	checkbox.Text = "Toggle"
	checkbox.Value = 1
	root.Add(checkbox)

	number := kit.NewNode("number")
	number.Label = "Count"
	number.Value, number.Vmin, number.Vmax, number.Step = 3, 0, 10, 0.5
	number.Flags |= kit.NFHasMin | kit.NFHasMax
	root.Add(number)

	slider := kit.NewNode("slider")
	slider.Value = 0.5
	root.Add(slider)

	meter := kit.NewNode("meter")
	meter.Value, meter.Vmin, meter.Vmax = 0.4, 0, 1
	root.Add(meter)

	text := kit.NewNode("text")
	text.Placeholder = "Type here"
	text.Text = "hello"
	root.Add(text)

	pass := kit.NewNode("text")
	pass.Placeholder = "Password"
	pass.Text = "secret"
	pass.Mask = '*'
	root.Add(pass)

	label := kit.NewNode("label")
	label.Text = "Static"
	root.Add(label)

	disabled := kit.NewNode("button")
	disabled.Text = "Off"
	disabled.Flags &^= kit.NFEnabled
	root.Add(disabled)

	nodes, _ := Tree(ctx, "")
	require.NotEmpty(t, nodes)

	btn := a11yByID(t, nodes, a11yKitID(button))
	require.Equal(t, uint16(kit.RoleButton), btn.Role)
	require.Equal(t, "OK", btn.Name)
	require.Equal(t, int32(0), btn.Parent)
	require.Equal(t, [4]float32{10, 20, 80, 20}, [4]float32{btn.X, btn.Y, btn.W, btn.H})
	require.NotZero(t, btn.Flags&kit.A11yFocusable)
	require.NotZero(t, btn.Flags&kit.A11yClickable)
	require.NotZero(t, btn.Flags&kit.A11yDefault)

	cb := a11yByID(t, nodes, a11yKitID(checkbox))
	require.Equal(t, uint16(kit.RoleCheckbox), cb.Role)
	require.Equal(t, "Toggle", cb.Name)
	require.NotZero(t, cb.Flags&kit.A11yCheckable)
	require.NotZero(t, cb.Flags&kit.A11yChecked)

	num := a11yByID(t, nodes, a11yKitID(number))
	require.Equal(t, uint16(kit.RoleSpinButton), num.Role)
	require.Equal(t, "Count", num.Name)
	numDisp, ok := number.Class.GetStr(number, "display")
	require.True(t, ok)
	require.Equal(t, numDisp, num.Value)
	require.NotZero(t, num.Flags&kit.A11yNumeric)
	require.Zero(t, num.Flags&kit.A11yReadonly)
	require.Equal(t, 3.0, num.Num)
	require.Equal(t, 0.0, num.Min)
	require.Equal(t, 10.0, num.Max)
	require.Equal(t, 0.5, num.Step)

	sl := a11yByID(t, nodes, a11yKitID(slider))
	require.Equal(t, uint16(kit.RoleSlider), sl.Role)
	slDisp, ok := slider.Class.GetStr(slider, "display")
	require.True(t, ok)
	require.Equal(t, slDisp, sl.Value)
	require.Equal(t, 0.0, sl.Min) // sliders are always ranged
	require.Equal(t, 1.0, sl.Max)

	mt := a11yByID(t, nodes, a11yKitID(meter))
	require.Equal(t, uint16(kit.RoleMeter), mt.Role)
	require.NotZero(t, mt.Flags&kit.A11yNumeric)
	require.NotZero(t, mt.Flags&kit.A11yReadonly)

	tx := a11yByID(t, nodes, a11yKitID(text))
	require.Equal(t, uint16(kit.RoleTextInput), tx.Role)
	require.Equal(t, "Type here", tx.Name) // a text field is named by its placeholder
	require.Equal(t, "hello", tx.Value)
	require.NotZero(t, tx.Flags&kit.A11yEditable)

	pw := a11yByID(t, nodes, a11yKitID(pass))
	require.Equal(t, "******", pw.Value)

	lb := a11yByID(t, nodes, a11yKitID(label))
	require.Equal(t, uint16(kit.RoleLabel), lb.Role)
	require.Equal(t, "Static", lb.Name)

	off := a11yByID(t, nodes, a11yKitID(disabled))
	require.NotZero(t, off.Flags&kit.A11yDisabled)
	require.Equal(t, "Off", off.Name)
}

func TestA11ySubtreeAttachActAndDetach(t *testing.T) {
	ctx, root := a11yRig()
	holder := kit.NewNode("box")
	root.Add(holder)
	own := kit.NewNode("label")
	own.Text = "Own"
	holder.Add(own)
	widget := kit.NewNode("button")
	widget.Text = "Real"
	root.Add(widget)

	sub := []kit.A11yNode{
		{ID: 7, Parent: -1, Role: kit.RoleGroup, Name: "Host"},
		{ID: 8, Parent: 0, Role: kit.RoleButton, Name: "Press", Value: "v"},
		{ID: 9, Parent: 0, Role: kit.RoleButton, Name: "Named", Widget: widget},
	}
	require.True(t, SetSubtree(holder, sub))
	require.Equal(t, holder, widget.A11yHolder)

	nodes, _ := Tree(ctx, "")
	host := a11yByName(t, nodes, "Host")
	require.Equal(t, uint16(kit.RoleGroup), host.Role)
	require.Equal(t, int32(0), host.Parent) // the holder's children replace it

	press := a11yByName(t, nodes, "Press")
	require.NotZero(t, press.ID&a11yHostBit)
	require.Equal(t, int32(a11yIndex(nodes, host.ID)), press.Parent)
	require.Equal(t, "v", press.Value)

	named := a11yByName(t, nodes, "Named")
	require.Equal(t, a11yKitID(widget), named.ID)
	require.Equal(t, uint16(kit.RoleButton), named.Role)
	require.Equal(t, "Named", named.Name) // the host's name replaces the widget's

	require.Equal(t, -1, a11yIndexOfName(nodes, "Own")) // the subtree replaces the holder's children
	require.Equal(t, 1, a11yCountID(nodes, a11yKitID(widget)))

	// the host hears a request on its own node
	var got *kit.A11yRequest
	ctx.Tap = func(e kit.Event) {
		if r, ok := e.(kit.RawEvent); ok && r.Kind == kit.EvA11yAction {
			got = r.Ref.(*kit.A11yRequest)
		}
	}
	require.True(t, Action(ctx, &kit.A11yRequest{ID: press.ID, Action: kit.A11yClick}))
	require.NotNil(t, got)
	require.Equal(t, uint64(8), got.ID)
	require.Equal(t, kit.A11yClick, got.Action)

	// a bad subtree is refused, the previous one stays
	before := holder.A11ySub
	require.False(t, SetSubtree(holder, []kit.A11yNode{
		{ID: 1, Parent: -1, Role: kit.RoleButton}, {ID: 1, Parent: 0, Role: kit.RoleButton},
	}))
	require.Same(t, before, holder.A11ySub)

	// detaching shows the holder's own content again
	require.True(t, SetSubtree(holder, nil))
	require.Nil(t, widget.A11yHolder)
	require.Nil(t, holder.A11ySub)
	nodes, _ = Tree(ctx, "")
	require.NotZero(t, a11yIndexOfName(nodes, "Own"))
	require.NotZero(t, a11yIndexOfName(nodes, "Real"))
	require.Equal(t, -1, a11yIndexOfName(nodes, "Host"))
}

func TestA11yContextFreeClearsHoldersWithoutTree(t *testing.T) {
	root := kit.NewNode("column")
	ctx := kit.NewContext(root)
	holder := kit.NewNode("column")
	root.Add(holder)
	widget := kit.NewNode("button")
	widget.Text = "Real"
	root.Add(widget)
	require.True(t, SetSubtree(holder, []kit.A11yNode{
		{ID: 1, Parent: -1, Role: kit.RoleButton, Widget: widget},
	}))
	require.Equal(t, holder, widget.A11yHolder)
	ctx.Free() // no A11yTree: the holder cleanup must not need it
	require.Nil(t, widget.A11yHolder)
	require.Nil(t, holder.A11ySub)

	root2 := kit.NewNode("column")
	ctx2 := kit.NewContext(root2)
	defer ctx2.Free()
	root2.Add(widget) // the host may move the widget to a new tree
	holder2 := kit.NewNode("column")
	root2.Add(holder2)
	require.True(t, SetSubtree(holder2, []kit.A11yNode{
		{ID: 1, Parent: -1, Role: kit.RoleButton, Widget: widget},
	}), "a freed context leaves no holder that blocks reuse")
}

func TestFreeClearsMatchingContextField(t *testing.T) {
	kit.SetScale(1)
	kit.MeasureReset()
	root := kit.NewNode("column")
	ctx := kit.NewContext(root)
	defer ctx.Free()
	ctx.WinW, ctx.WinH = 100, 100
	header := kit.NewNode("row")
	header.Add(kit.NewNode("button"))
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
	rootA := kit.NewNode("column")
	ctxA := kit.NewContext(rootA)
	defer ctxA.Free()
	n := kit.NewNode("custom")
	rootA.Add(n)

	rb := gpu.NewRaster(40, 40)
	rootB := kit.NewNode("column")
	ctxB := kit.NewContext(rootB)
	defer ctxB.Free()
	b := kit.NewNode("button")
	b.Text = "B"
	rootB.Add(b)

	cls := kit.CustomClass{NaturalW: 20, NaturalH: 20}
	done := false
	cls.Frame = func(_ any, _ *kit.Node) {
		if done {
			return
		}
		done = true
		ctxB.Render(rb, 40, 40, true) // a modal window pumped mid-frame
		require.Same(t, ra, ctxA.RD.R, "the outer draw state is restored")
	}
	require.True(t, kit.CustomSet(n, &cls, nil))
	defer n.Free()
	n.X, n.Y, n.W, n.H = 0, 0, 20, 20

	ctxA.Configure(60, 60)
	ctxA.Render(ra, 60, 60, true)
	require.True(t, done)
}

func TestA11yFocusForgetsRemovedNode(t *testing.T) {
	ctx, root := a11yRig()
	button := kit.NewNode("button")
	root.Add(button)

	nodes, _ := Tree(ctx, "")
	require.NotZero(t, a11yIndex(nodes, a11yKitID(button)))
	require.True(t, Action(ctx, &kit.A11yRequest{ID: a11yKitID(button), Action: kit.A11yFocus}))
	_, focus := Tree(ctx, "")
	require.Equal(t, a11yKitID(button), focus)

	root.Remove(button) // the context forgets a leaving subtree
	_, focus = Tree(ctx, "")
	require.Equal(t, a11yRootID, focus)
}

func TestA11ySubtreeValidation(t *testing.T) {
	_, root := a11yRig()
	holder := kit.NewNode("box")
	root.Add(holder)
	kid := kit.NewNode("button")
	holder.Add(kid)
	other := kit.NewNode("button")
	root.Add(other)

	ok := []kit.A11yNode{
		{ID: 1, Parent: -1, Role: kit.RoleGroup},
		{ID: 2, Parent: 0, Role: kit.RoleButton, Flags: kit.A11yCheckable | kit.A11yChecked},
	}
	require.True(t, SetSubtree(holder, ok))
	require.True(t, SetSubtree(holder, nil))

	for name, nodes := range map[string][]kit.A11yNode{
		"zero id":               {{ID: 0, Parent: -1, Role: kit.RoleButton}},
		"duplicate id":          {{ID: 1, Parent: -1}, {ID: 1, Parent: 0}},
		"parent not earlier":    {{ID: 1, Parent: -1}, {ID: 2, Parent: 2}},
		"bad role":              {{ID: 1, Parent: -1, Role: uint16(kit.RoleCount)}},
		"bad flags":             {{ID: 1, Parent: -1, Flags: 1 << 30}},
		"state without ability": {{ID: 1, Parent: -1, Flags: kit.A11yChecked}},
		"both live":             {{ID: 1, Parent: -1, Role: kit.RoleAlert, Flags: kit.A11yLivePolite | kit.A11yLiveAssertive}},
	} {
		require.False(t, SetSubtree(holder, nodes), name)
	}

	// a widget must be in the same tree, not the holder or around it
	far := kit.NewNode("button")
	otherRoot := kit.NewNode("column")
	kit.NewContext(otherRoot)
	otherRoot.Add(far)
	require.False(t, SetSubtree(holder, []kit.A11yNode{{ID: 1, Parent: -1, Widget: holder}}))
	require.False(t, SetSubtree(holder, []kit.A11yNode{{ID: 1, Parent: -1, Widget: far}}))
	// a widget of another subtree is taken already
	require.True(t, SetSubtree(other, []kit.A11yNode{{ID: 1, Parent: -1, Widget: kid}}))
	require.False(t, SetSubtree(holder, []kit.A11yNode{{ID: 1, Parent: -1, Widget: kid}}))
}

func TestA11yTreeDeterministic(t *testing.T) {
	ctx, root := a11yRig()
	l := kit.NewNode("label")
	l.Text = "Repeat"
	root.Add(l)

	first, focus1 := Tree(ctx, "T")
	first = append([]kit.A11yNode(nil), first...)
	second, focus2 := Tree(ctx, "T")
	require.Equal(t, a11yNoNaN(first), a11yNoNaN(second))
	require.Equal(t, focus1, focus2)
}

// a11yNoNaN makes the unbounded range comparable (NaN != NaN).
func a11yNoNaN(nodes []kit.A11yNode) []kit.A11yNode {
	out := append([]kit.A11yNode(nil), nodes...)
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

func a11yIndex(nodes []kit.A11yNode, id uint64) int {
	for i := range nodes {
		if nodes[i].ID == id {
			return i
		}
	}
	return -1
}

func a11yIndexOfName(nodes []kit.A11yNode, name string) int {
	for i := range nodes {
		if nodes[i].Name == name {
			return i
		}
	}
	return -1
}

func a11yCountID(nodes []kit.A11yNode, id uint64) int {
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
	out := kit.NewNode("label")
	out.Text = "Out"
	out.X, out.Y, out.W, out.H = -20, 310, 50, 30
	root.Add(out)
	hidden := kit.NewNode("label")
	hidden.Text = "Hidden"
	hidden.Flags &^= kit.NFVisible
	root.Add(hidden)

	nodes, _ := Tree(ctx, "")
	o := a11yByID(t, nodes, a11yKitID(out))
	require.Equal(t, float32(-20), o.X)
	require.Equal(t, float32(310), o.Y)
	require.Equal(t, float32(50), o.W)
	require.Equal(t, float32(30), o.H)
	require.Equal(t, -1, a11yIndexOfName(nodes, "Hidden"))
}

func TestA11yNumericActions(t *testing.T) {
	ctx, root := a11yRig()
	num := kit.NewNode("number")
	num.Value = 1
	num.Step = 1
	root.Add(num)

	nodes, _ := Tree(ctx, "")
	id := a11yKitID(num)
	require.NotZero(t, a11yIndex(nodes, id))
	require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11yIncrement}))
	require.Equal(t, 2.0, num.Value)
	require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11yDecrement}))
	require.Equal(t, 1.0, num.Value)

	// SET_VALUE with a number
	require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11ySetValue, Num: 7}))
	require.Equal(t, 7.0, num.Value)
	require.False(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11ySetValue, Num: math.NaN()}))
}

func TestA11yTextActions(t *testing.T) {
	ctx, root := a11yRig()
	ta := kit.NewNode("textarea")
	ta.Text = "start"
	root.Add(ta)

	nodes, _ := Tree(ctx, "")
	id := a11yKitID(ta)
	require.NotZero(t, a11yIndex(nodes, id))
	require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11yFocus}))
	require.Equal(t, ta, ctx.Focus)
	require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11ySetValue, Text: strPtr("next")}))
	require.Equal(t, "next", ta.TextValue())

	text := kit.NewNode("text")
	text.Text = "before"
	root.Add(text)
	nodes, _ = Tree(ctx, "")
	require.True(t, Action(ctx, &kit.A11yRequest{ID: a11yKitID(text), Action: kit.A11ySetValue, Text: strPtr("after")}))
	require.Equal(t, "after", text.Text)
}
