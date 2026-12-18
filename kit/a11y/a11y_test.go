// Tests for the accessibility tree: roles, names, values, states, bounds,
// item enumeration, action dispatch and host subtrees.
// SPDX-License-Identifier: GPL-3.0-or-later
package a11y

import (
	"math"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/box"
	buttonw "github.com/emad-elsaid/bui-go/kit/widgets/button"
	checkboxw "github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/custom"
	labelw "github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	sliderw "github.com/emad-elsaid/bui-go/kit/widgets/slider"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/stretchr/testify/require"
)

func a11yRig() (*kit.Context, *kit.Base) {
	kit.SetScale(1)
	kit.MeasureReset()
	root := column.New(column.Opt{}).BaseWidget()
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

func init() {
	Install()
}

func TestWanted(t *testing.T) {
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

type sparseRows struct{ kit.Base }

func (*sparseRows) A11yItem(i int, r *kit.A11yNode) bool {
	if i%65536 == 0 {
		r.Role = kit.RoleButton
		r.Name = "row"
	}

	return i <= 65536
}

func TestTree(t *testing.T) {
	t.Run("LargeRowIndices", func(t *testing.T) {
		ctx, root := a11yRig()
		defer ctx.Free()
		rows := kit.InitBase(&sparseRows{})
		rows.Meta.A11yRole = kit.RoleButton
		root.Add(rows)
		nodes, _ := Tree(ctx, "")
		var ids []uint64

		for _, n := range nodes {
			if n.Name == "row" {
				ids = append(ids, n.ID)
			}
		}
		require.Len(t, ids, 2)
		require.NotEqual(t, ids[0], ids[1])
		nodes, _ = Tree(ctx, "")
		require.Equal(t, 1, a11yCountID(nodes, ids[1]))
	})

	t.Run("A11yControls", func(t *testing.T) {
		ctx, root := a11yRig()
		button := buttonw.New("Confirm", buttonw.Opt{})
		button.SetLabel("OK")
		button.X, button.Y, button.W, button.H = 10, 20, 80, 20
		button.SetActiveDefault(true)
		root.Add(button)

		checkbox := checkboxw.New("Toggle", true, checkboxw.Opt{})
		root.Add(checkbox)

		nodes, _ := Tree(ctx, "")
		require.NotEmpty(t, nodes)
		btn := a11yByID(t, nodes, a11yKitID(button.BaseWidget()))
		require.Equal(t, uint16(kit.RoleButton), btn.Role)
		require.Equal(t, "OK", btn.Name)
		require.Equal(t, int32(0), btn.Parent)
		require.Equal(t, [4]float32{10, 20, 80, 20}, [4]float32{btn.X, btn.Y, btn.W, btn.H})
		require.NotZero(t, btn.Flags&kit.A11yFocusable)
		require.NotZero(t, btn.Flags&kit.A11yClickable)
		require.NotZero(t, btn.Flags&kit.A11yDefault)

		cb := a11yByID(t, nodes, a11yKitID(checkbox.BaseWidget()))
		require.Equal(t, uint16(kit.RoleCheckbox), cb.Role)
		require.Equal(t, "Toggle", cb.Name)
		require.NotZero(t, cb.Flags&kit.A11yCheckable)
		require.NotZero(t, cb.Flags&kit.A11yChecked)
	})

	t.Run("A11yNumeric", func(t *testing.T) {
		ctx, root := a11yRig()
		numw := number.New("", 0, number.Opt{})
		numw.SetLabel("Count")
		numw.SetRange(0, 10)
		numw.Value, numw.Step = 3, 0.5
		root.Add(numw)

		slider := sliderw.New("", 0, sliderw.Opt{})
		slider.Value = 0.5
		root.Add(slider)

		mtr := meter.New(0.4, meter.Opt{})
		root.Add(mtr)

		nodes, _ := Tree(ctx, "")
		require.NotEmpty(t, nodes)
		num := a11yByID(t, nodes, a11yKitID(numw.BaseWidget()))
		require.Equal(t, uint16(kit.RoleSpinButton), num.Role)
		require.Equal(t, "Count", num.Name)

		require.Equal(t, numw.Display(), num.Value)
		require.NotZero(t, num.Flags&kit.A11yNumeric)
		require.Zero(t, num.Flags&kit.A11yReadonly)

		require.Equal(t, 3.0, num.Num)
		require.Equal(t, 0.0, num.Min)
		require.Equal(t, 10.0, num.Max)
		require.Equal(t, 0.5, num.Step)

		sl := a11yByID(t, nodes, a11yKitID(slider.BaseWidget()))
		require.Equal(t, uint16(kit.RoleSlider), sl.Role)
		require.Equal(t, slider.Display(), sl.Value)
		require.Equal(t, 0.0, sl.Min) // sliders are always ranged
		require.Equal(t, 1.0, sl.Max)

		mt := a11yByID(t, nodes, a11yKitID(mtr.BaseWidget()))
		require.Equal(t, uint16(kit.RoleMeter), mt.Role)
		require.NotZero(t, mt.Flags&kit.A11yNumeric)
		require.NotZero(t, mt.Flags&kit.A11yReadonly)
	})

	t.Run("A11yText", func(t *testing.T) {
		ctx, root := a11yRig()
		txt := text.New("", "", text.Opt{})
		txt.Placeholder = "Type here"
		txt.Text = "hello"
		root.Add(txt)

		pass := text.New("", "", text.Opt{})
		pass.Placeholder = "Password"
		pass.Text = "secret"
		pass.Mask = '*'
		root.Add(pass)

		label := labelw.New("Static", labelw.Opt{}).BaseWidget()
		root.Add(label)

		disabled := buttonw.New("Off", buttonw.Opt{}).BaseWidget()
		disabled.SetEnabled(false)
		root.Add(disabled)

		nodes, _ := Tree(ctx, "")
		require.NotEmpty(t, nodes)
		tx := a11yByID(t, nodes, a11yKitID(txt.BaseWidget()))
		require.Equal(t, uint16(kit.RoleTextInput), tx.Role)
		require.Equal(t, "Type here", tx.Name) // a text field is named by its placeholder
		require.Equal(t, "hello", tx.Value)
		require.NotZero(t, tx.Flags&kit.A11yEditable)

		pw := a11yByID(t, nodes, a11yKitID(pass.BaseWidget()))
		require.Equal(t, "Password", pw.Name)
		require.Equal(t, "******", pw.Value)

		lb := a11yByID(t, nodes, a11yKitID(label))
		require.Equal(t, uint16(kit.RoleLabel), lb.Role)
		require.Equal(t, "Static", lb.Name)

		off := a11yByID(t, nodes, a11yKitID(disabled))
		require.NotZero(t, off.Flags&kit.A11yDisabled)
		require.Equal(t, "Off", off.Name)

		pass.Edit = &kit.TextEdit{Text: "draft"}
		nodes, _ = Tree(ctx, "")
		require.Equal(t, "*****", a11yByID(t, nodes, pw.ID).Value)
	})

	t.Run("A11yFocusForgetsRemovedNode", func(t *testing.T) {
		ctx, root := a11yRig()
		button := buttonw.New("", buttonw.Opt{}).BaseWidget()
		root.Add(button)

		nodes, _ := Tree(ctx, "")
		require.NotZero(t, a11yIndex(nodes, a11yKitID(button)))
		require.True(t, Action(ctx, &kit.A11yRequest{ID: a11yKitID(button), Action: kit.A11yFocus}))
		_, focus := Tree(ctx, "")
		require.Equal(t, a11yKitID(button), focus)

		root.Remove(button) // the context forgets a leaving subtree
		_, focus = Tree(ctx, "")
		require.Equal(t, a11yRootID, focus)
	})

	t.Run("A11yTreeDeterministic", func(t *testing.T) {
		ctx, root := a11yRig()
		root.Add(labelw.New("Repeat", labelw.Opt{}))

		first, focus1 := Tree(ctx, "T")
		first = append([]kit.A11yNode(nil), first...)
		second, focus2 := Tree(ctx, "T")
		require.Equal(t, a11yNoNaN(first), a11yNoNaN(second))
		require.Equal(t, focus1, focus2)
	})

	t.Run("A11yBoundsAndVisibility", func(t *testing.T) {
		ctx, root := a11yRig()
		// a node outside the window keeps its laid-out bounds: the tree does not clip them
		out := labelw.New("Out", labelw.Opt{}).BaseWidget()
		out.X, out.Y, out.W, out.H = -20, 310, 50, 30
		root.Add(out)
		hidden := labelw.New("Hidden", labelw.Opt{})
		hidden.SetVisible(false)
		root.Add(hidden)

		nodes, _ := Tree(ctx, "")
		o := a11yByID(t, nodes, a11yKitID(out))
		require.Equal(t, float32(-20), o.X)
		require.Equal(t, float32(310), o.Y)
		require.Equal(t, float32(50), o.W)
		require.Equal(t, float32(30), o.H)
		require.Equal(t, -1, a11yIndexOfName(nodes, "Hidden"))
	})
}

func TestSetSubtree(t *testing.T) {
	t.Run("A11ySubtreeAttachActAndDetach", func(t *testing.T) {
		ctx, root := a11yRig()
		holder := box.New(box.Opt{}).BaseWidget()
		root.Add(holder)
		holder.Add(labelw.New("Own", labelw.Opt{}))
		widget := buttonw.New("Real", buttonw.Opt{}).BaseWidget()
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

		checkHostAction(t, ctx, press.ID)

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
	})

	t.Run("A11ySubtreeValidation", func(t *testing.T) {
		_, root := a11yRig()
		holder := box.New(box.Opt{}).BaseWidget()
		root.Add(holder)
		kid := buttonw.New("", buttonw.Opt{}).BaseWidget()
		holder.Add(kid)
		other := buttonw.New("", buttonw.Opt{}).BaseWidget()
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
		far := buttonw.New("", buttonw.Opt{}).BaseWidget()
		otherRoot := column.New(column.Opt{}).BaseWidget()
		kit.NewContext(otherRoot)
		otherRoot.Add(far)
		require.False(t, SetSubtree(holder, []kit.A11yNode{{ID: 1, Parent: -1, Widget: holder}}))
		require.False(t, SetSubtree(holder, []kit.A11yNode{{ID: 1, Parent: -1, Widget: far}}))
		// a widget of another subtree is taken already
		require.True(t, SetSubtree(other, []kit.A11yNode{{ID: 1, Parent: -1, Widget: kid}}))
		require.False(t, SetSubtree(holder, []kit.A11yNode{{ID: 1, Parent: -1, Widget: kid}}))
	})
}

func TestA11yCtxFree(t *testing.T) {
	t.Run("FreeReleasesOnlyItsOwnTree", func(t *testing.T) {
		a, _ := a11yRig()
		b, _ := a11yRig()
		defer b.Free()
		SetTitle(a, "First")
		SetTitle(b, "Second")
		require.NotNil(t, peek(a))
		a.Free()
		require.Nil(t, peek(a))
		require.Equal(t, "Second", peek(b).title)
	})

	t.Run("A11yContextFreeClearsHoldersWithoutTree", func(t *testing.T) {
		root := column.New(column.Opt{}).BaseWidget()
		ctx := kit.NewContext(root)
		holder := column.New(column.Opt{}).BaseWidget()
		root.Add(holder)
		widget := buttonw.New("Real", buttonw.Opt{}).BaseWidget()
		root.Add(widget)
		require.True(t, SetSubtree(holder, []kit.A11yNode{
			{ID: 1, Parent: -1, Role: kit.RoleButton, Widget: widget},
		}))
		require.Equal(t, holder, widget.A11yHolder)
		ctx.Free() // no A11yTree: the holder cleanup must not need it
		require.Nil(t, widget.A11yHolder)
		require.Nil(t, holder.A11ySub)

		root2 := column.New(column.Opt{}).BaseWidget()
		ctx2 := kit.NewContext(root2)
		defer ctx2.Free()
		root2.Add(widget) // the host may move the widget to a new tree
		holder2 := column.New(column.Opt{}).BaseWidget()
		root2.Add(holder2)
		require.True(t, SetSubtree(holder2, []kit.A11yNode{
			{ID: 1, Parent: -1, Role: kit.RoleButton, Widget: widget},
		}), "a freed context leaves no holder that blocks reuse")
	})

	t.Run("FreeClearsMatchingContextField", func(t *testing.T) {
		kit.SetScale(1)
		kit.MeasureReset()
		root := column.New(column.Opt{}).BaseWidget()
		ctx := kit.NewContext(root)
		defer ctx.Free()
		ctx.WinW, ctx.WinH = 100, 100

		header := row.New(row.Opt{}).BaseWidget()
		header.Add(buttonw.New("", buttonw.Opt{}))
		ctx.SetHeader(header)
		ctx.Layout()
		require.NotZero(t, ctx.HeaderHeight())

		header.Free()
		require.Nil(t, ctx.Header())
		require.Same(t, root, ctx.Root, "freeing the header leaves the body")
		require.True(t, ctx.LayoutDirty, "the header's band must relayout")
		ctx.Layout()
		require.Zero(t, ctx.HeaderHeight())

		ctx.LayoutDirty = false
		root.Free()
		require.Nil(t, ctx.Root)
		require.True(t, ctx.LayoutDirty)
	})
}

type nestedFrame func()

func (nestedFrame) NaturalSize() (int, int) {
	return 20, 20
}

func (f nestedFrame) Frame(*custom.Custom) {
	f()
}

func TestPublish(t *testing.T) {
	t.Run("RenderReentrantFromFrameCallback", func(t *testing.T) {
		ra := gpu.NewRaster(60, 60)
		rootA := column.New(column.Opt{}).BaseWidget()
		ctxA := kit.NewContext(rootA)
		defer ctxA.Free()
		rdA := ctxA.RD
		n := custom.New()
		rootA.Add(n)

		rb := gpu.NewRaster(40, 40)
		rootB := column.New(column.Opt{}).BaseWidget()
		ctxB := kit.NewContext(rootB)
		defer ctxB.Free()
		b := custom.New()
		rootB.Add(b)
		sawNestedRaster := false
		require.True(t, b.SetContent(nestedFrame(func() {
			sawNestedRaster = true
			require.Same(t, rb, kit.RendererOf(b).R, "the nested callback uses its own frame")
		})))
		defer b.Free()

		done := false
		cls := nestedFrame(func() {
			if done {
				return
			}
			done = true
			require.Same(t, ra, kit.RendererOf(n).R, "the outer callback uses its frame")
			ctxB.Render(rb, 40, 40, true) // a modal window pumped mid-frame
			require.Same(t, ra, kit.RendererOf(n).R, "the outer frame is restored after nesting")
		})
		require.True(t, n.SetContent(cls))
		defer n.Free()
		n.X, n.Y, n.W, n.H = 0, 0, 20, 20

		ctxA.Configure(60, 60)
		ctxA.Render(ra, 60, 60, true)
		require.True(t, done)
		require.True(t, sawNestedRaster)
		require.Same(t, rdA, ctxA.RD, "rendering preserves the context renderer")
		require.Nil(t, ctxA.RD.R, "the context renderer remains measurement-only")
		px, ok := ctxB.RD.Sample(0, 0)
		require.True(t, ok)
		require.Equal(t, rb.Pixels()[0], px)
	})

	t.Run("A11yPublishesOnRender", func(t *testing.T) {
		root := column.New(column.Opt{}).BaseWidget()
		root.Add(labelw.New("live", labelw.Opt{}))
		ctx := kit.NewContext(root)
		defer ctx.Free()
		calls := 0
		ctx.A11y = func(nodes []kit.A11yNode, focus uint64) {
			calls++
			require.NotEmpty(t, nodes)
			require.Equal(t, "My Window", nodes[0].Name)
		}
		SetTitle(ctx, "My Window")
		r := gpu.NewRaster(80, 40)
		ctx.Render(r, 80, 40, true)
		ctx.Render(r, 80, 40, true)
		require.GreaterOrEqual(t, calls, 2)
		require.Empty(t, ctx.Dirty, "publishing does not damage")

		SetWanted(ctx, false)
		before := calls
		ctx.Render(r, 80, 40, true)
		require.Equal(t, before, calls, "a disabled reader does not publish")
	})

	t.Run("A11yPublishesFocus", func(t *testing.T) {
		root := column.New(column.Opt{}).BaseWidget()
		root.Add(labelw.New("hello", labelw.Opt{}))
		ctx := kit.NewContext(root)
		defer ctx.Free()

		var got []kit.A11yNode
		ctx.A11y = func(nodes []kit.A11yNode, focus uint64) {
			got = nodes
			require.NotZero(t, focus)
		}
		Publish(ctx, "Window")
		require.NotEmpty(t, got)
	})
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

func TestAction(t *testing.T) {
	t.Run("A11yNumericActions", func(t *testing.T) {
		ctx, root := a11yRig()
		num := number.New("", 0, number.Opt{})
		num.Value, num.Step = 1, 1
		root.Add(num)

		nodes, _ := Tree(ctx, "")
		id := a11yKitID(num.BaseWidget())
		require.NotZero(t, a11yIndex(nodes, id))
		require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11yIncrement}))
		require.Equal(t, 2.0, num.Value)
		require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11yDecrement}))
		require.Equal(t, 1.0, num.Value)

		// Set a numeric value.
		require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11ySetValue, Num: 7}))
		require.Equal(t, 7.0, num.Value)
		require.False(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11ySetValue, Num: math.NaN()}))
	})

	t.Run("A11yTextActions", func(t *testing.T) {
		ctx, root := a11yRig()
		ta := textarea.New("", textarea.Opt{})
		ta.SetTextValue("start")
		root.Add(ta)

		nodes, _ := Tree(ctx, "")
		id := a11yKitID(ta.BaseWidget())
		require.NotZero(t, a11yIndex(nodes, id))
		require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11yFocus}))
		require.Equal(t, ta.BaseWidget(), ctx.Focus)
		require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11ySetValue, Text: new("next")}))
		require.Equal(t, "next", ta.TextValue())

		txt := text.New("", "", text.Opt{})
		txt.Text = "before"
		root.Add(txt)
		Tree(ctx, "")
		id = a11yKitID(txt.BaseWidget())
		require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11ySetValue, Text: new("after")}))
		require.Equal(t, "after", txt.Text)
		require.False(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11ySetValue, Num: 7}))
		require.Equal(t, "after", txt.Text)
	})

	t.Run("A11yActionRespectsDisabledAndOff", func(t *testing.T) {
		ctx, root := a11yRig()
		holder := box.New(box.Opt{}).BaseWidget()
		root.Add(holder)
		require.True(t, SetSubtree(holder, []kit.A11yNode{
			{ID: 7, Parent: -1, Role: kit.RoleButton, Name: "Off", Flags: kit.A11yDisabled},
			{ID: 8, Parent: -1, Role: kit.RoleButton, Name: "On"},
		}))
		nodes, _ := Tree(ctx, "")
		off := a11yByName(t, nodes, "Off")
		on := a11yByName(t, nodes, "On")

		heard := 0
		ctx.Tap = func(e kit.Event) {
			if r, ok := e.(kit.RawEvent); ok && r.Kind == kit.EvA11yAction {
				heard++
			}
		}
		require.False(t, Action(ctx, &kit.A11yRequest{ID: off.ID, Action: kit.A11yClick}))
		require.Zero(t, heard, "a disabled host node hears no action")
		require.True(t, Action(ctx, &kit.A11yRequest{ID: off.ID, Action: kit.A11yFocus}))
		require.True(t, Action(ctx, &kit.A11yRequest{ID: on.ID, Action: kit.A11yClick}))

		SetWanted(ctx, false)
		require.False(
			t,
			Action(ctx, &kit.A11yRequest{ID: on.ID, Action: kit.A11yClick}),
			"reader off: nothing to act on",
		)
	})
}

func checkHostAction(t *testing.T, ctx *kit.Context, id uint64) {
	t.Helper()
	// the host hears a request on its own node
	var got *kit.A11yRequest
	ctx.Tap = func(e kit.Event) {
		if r, ok := e.(kit.RawEvent); ok && r.Kind == kit.EvA11yAction {
			got = r.Ref.(*kit.A11yRequest)
		}
	}
	require.True(t, Action(ctx, &kit.A11yRequest{ID: id, Action: kit.A11yClick}))
	require.NotNil(t, got)
	require.Equal(t, uint64(8), got.ID)
	require.Equal(t, kit.A11yClick, got.Action)
}

func TestInstall(t *testing.T) {
	Install()
	Install()
	ctx := kit.NewContext(column.New(column.Opt{}))
	defer ctx.Free()
	calls := 0
	ctx.A11y = func([]kit.A11yNode, uint64) { calls++ }
	ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
	require.Equal(t, 1, calls)
}
