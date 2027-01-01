// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the accessibility tree: roles, names, values, states, bounds,
// item enumeration, action dispatch and host subtrees.

package a11y_test

import (
	"math"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/emad-elsaid/rasm/widgets/tooltip"

	engine "github.com/emad-elsaid/rasm/text"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/gridview"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/meter"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/table"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/tree"
	"github.com/stretchr/testify/require"
)

type sparseRows struct{ rasm.Base }

type openingButton struct {
	rasm.Base

	open func()
}

type nestedFrame struct {
	rasm.Base

	run func()
}

func (b *openingButton) Init() {
	rasm.InitBase(b)
}

func (*openingButton) Metadata() rasm.Metadata {
	return rasm.Metadata{A11yRole: a11y.RoleButton}
}

func (b *openingButton) LabelValue() string {
	b.open()

	return "Opening"
}

func TestWanted(t *testing.T) {
	ctx, root := a11yRig(t)
	defer ctx.Free()

	require.True(t, a11y.Supported())
	require.False(t, a11y.Wanted(root))

	trees := 0

	root.On = func(e rasm.Event) {
		if e.EventKind() == rasm.BuiltinKind(rasm.EvA11yTree) {
			trees++
		}
	}

	nodes, focus := a11y.Tree(ctx, "Window")
	require.NotEmpty(t, nodes)
	require.True(t, a11y.Wanted(root))
	require.Equal(t, 1, trees) // the reader attached once
	require.NotZero(t, nodes[0].ID)

	rootFocused := nodes[0].ID == focus
	require.True(t, rootFocused)
	require.Equal(t, uint16(a11y.RoleWindow), nodes[0].Role)
	require.Equal(t, "Window", nodes[0].Name)
	require.InDelta(t, float32(400), nodes[0].W, 0)
	require.InDelta(t, float32(300), nodes[0].H, 0)
	require.Equal(t, int32(-1), nodes[0].Parent)
	require.Equal(t, 1, trees) // a second build does not attach again

	// the stored title names the root when Tree gets none
	a11y.SetTitle(ctx, "Stored")

	nodes, _ = a11y.Tree(ctx, "")
	require.Equal(t, "Stored", nodes[0].Name)

	nodes, _ = a11y.Tree(ctx, "Given")
	require.Equal(t, "Given", nodes[0].Name)

	// a host that says no reader reads gets no tree
	a11y.SetWanted(ctx, false)
	require.False(t, a11y.Wanted(root))

	nodes, focus = a11y.Tree(ctx, "Window")
	require.Empty(t, nodes)
	require.Zero(t, focus)

	// and can turn it back on
	a11y.SetWanted(ctx, true)
	require.True(t, a11y.Wanted(root))

	nodes, _ = a11y.Tree(ctx, "Window")
	require.NotEmpty(t, nodes)

	for _, mode := range []string{"tree", "publish", "action"} {
		t.Run("disable during independent layer "+mode, func(t *testing.T) {
			ctx, _ := a11yRig(t)
			defer ctx.Free()

			trigger := rasm.Init(&openingButton{})

			trigger.open = func() { a11y.SetWanted(ctx, false) }
			require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: trigger, Position: rasm.AfterRoot}))

			published := false

			ctx.A11y.Publisher = func([]a11y.Node, a11y.ID) { published = true }

			switch mode {
			case "tree":
				nodes, focus := a11y.Tree(ctx, "")
				require.Nil(t, nodes)
				require.Zero(t, focus)
			case "publish":
				a11y.Publish(ctx, "")
				require.False(t, published)
			case "action":
				require.False(t, a11y.Action(ctx, &a11y.Request{ID: trigger.Accessibility.ID(-1), Action: a11y.Focus}))
			}
		})
	}
}

func TestTree(t *testing.T) {
	t.Run("disable during nested build", func(t *testing.T) {
		ctx, _ := a11yRig(t)
		defer ctx.Free()

		trigger := rasm.Init(&openingButton{})

		trigger.open = func() {
			trigger.open = func() { a11y.SetWanted(ctx, false) }

			nodes, focus := a11y.Tree(ctx, "nested")
			require.Nil(t, nodes)
			require.Zero(t, focus)
		}
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: trigger, Position: rasm.AfterRoot}))

		nodes, focus := a11y.Tree(ctx, "outer")
		require.Nil(t, nodes)
		require.Zero(t, focus)
	})

	t.Run("borrowed body returned during traversal", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		body := rasm.Init(&button.Button{String: "Body"})
		owner := rasm.Init(&column.Column{Content: []rasm.Widget{body}})
		trigger := rasm.Init(&openingButton{})

		trigger.open = func() {
			trigger.open = func() {}

			ctx.Popups.CloseAll()
		}
		root.Add(trigger)
		root.Add(owner)

		popup := rasm.Init(&popoverpanel.PopoverPanel{Owner: &owner.Base, Body: &body.Base})
		ctx.Popups.Open(popup, owner, nil)
		require.Equal(t, 1, ctx.Popups.Len())
		require.True(t, ctx.Layers.SetPosition(popup, rasm.BeforeRoot))

		nodes, _ := a11y.Tree(ctx, "")
		require.Zero(t, ctx.Popups.Len())
		require.Equal(t, 1, a11yCountID(nodes, body.Accessibility.ID(-1)))

		nodes, _ = a11y.Tree(ctx, "")
		require.Equal(t, 1, a11yCountID(nodes, body.Accessibility.ID(-1)))
		require.Equal(t, int32(0), a11yByID(t, nodes, body.Accessibility.ID(-1)).Parent)
	})

	t.Run("layers follow paint order without duplicates", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		body := rasm.Init(&button.Button{String: "Body"})
		before := rasm.Init(&button.Button{String: "Before"})
		after := rasm.Init(&button.Button{String: "After"})
		popup := rasm.Init(&button.Button{String: "Popup"})

		root.Add(body)
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: before, Position: rasm.BeforeRoot}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: after, Position: rasm.AfterPopups}))
		ctx.Popups.Open(popup, body, nil)

		require.True(t, ctx.Layers.SetPosition(popup, rasm.AfterTouch))

		nodes, focus := a11y.Tree(ctx, "")
		previous := -1

		for _, widget := range []*button.Button{before, body, popup, after} {
			id := widget.Accessibility.ID(-1)
			index := a11yIndex(nodes, id)
			require.Equal(t, 1, a11yCountID(nodes, id))
			require.Greater(t, index, previous)

			previous = index
		}

		require.Equal(t, popup.Accessibility.ID(-1), focus)
		ctx.Popups.CloseAll()
		require.True(t, ctx.TakeFocus(after))

		_, focus = a11y.Tree(ctx, "")
		require.Equal(t, after.Accessibility.ID(-1), focus)
	})

	t.Run("popup opened during traversal", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		popup := rasm.Init(&button.Button{String: "Popup"})
		trigger := rasm.Init(&openingButton{})

		trigger.open = func() {
			trigger.open = func() {}
			ctx.Popups.Open(popup, trigger, nil)
		}
		root.Add(trigger)

		nodes, focus := a11y.Tree(ctx, "")
		require.Equal(t, -1, a11yIndex(nodes, popup.Accessibility.ID(-1)))
		require.NotEqual(t, -1, a11yIndex(nodes, focus))

		nodes, focus = a11y.Tree(ctx, "")
		require.Equal(t, popup.Accessibility.ID(-1), focus)
		require.NotEqual(t, -1, a11yIndex(nodes, focus))
	})

	t.Run("generic popup", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		popup := rasm.Init(&column.Column{})
		popup.Add(&button.Button{String: "Child"})
		ctx.Popups.Open(popup, root, nil)

		nodes, focus := a11y.Tree(ctx, "")
		require.Equal(t, -1, a11yIndex(nodes, popup.Accessibility.ID(-1)))
		require.NotEqual(t, -1, a11yIndex(nodes, focus))
	})

	t.Run("Disable during initial request", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		root.On = func(e rasm.Event) {
			if e.EventKind() == rasm.BuiltinKind(rasm.EvA11yTree) {
				a11y.SetWanted(ctx, false)
			}
		}

		nodes, focus := a11y.Tree(ctx, "")
		require.Empty(t, nodes)
		require.Zero(t, focus)
	})

	for _, mode := range []string{"shrink", "disable"} {
		t.Run(mode, func(t *testing.T) {
			ctx, root := a11yRig(t)
			defer ctx.Free()

			ref := func() weak.Pointer[rasm.Base] {
				group := &column.Column{}
				root.Add(group)

				for range 64 {
					group.Add(&button.Button{String: "item"})
				}

				nodes, _ := a11y.Tree(ctx, "")
				require.Greater(t, len(nodes), 64)
				root.Remove(group)

				return weak.Make(group.BaseWidget())
			}()

			if mode == "disable" {
				a11y.SetWanted(ctx, false)
			} else {
				nodes, _ := a11y.Tree(ctx, "small")
				require.Equal(t, "small", nodes[0].Name)
			}

			require.Eventually(t, func() bool {
				runtime.GC()

				return ref.Value() == nil
			}, 5*time.Second, 10*time.Millisecond)
		})
	}

	t.Run("Tooltips supply descriptions and fallback names", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		save := rasm.Init(&button.Button{String: "Save", Tooltip: tooltip.Text("Write changes")})
		root.Add(save)
		root.Add(rasm.Init(&button.Button{Tooltip: tooltip.Text("Close")}))
		ctx.Layout()

		nodes, _ := a11y.Tree(ctx, "Window")
		require.Equal(t, "Write changes", coretest.A11yByName(t, nodes, "Save").Description)
		require.Empty(t, coretest.A11yByName(t, nodes, "Close").Description)

		save.SetTooltip(nil)

		nodes, _ = a11y.Tree(ctx, "Window")
		require.Empty(t, coretest.A11yByName(t, nodes, "Save").Description)
	})

	t.Run("LargeRowIndices", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		rows := rasm.InitBase(&sparseRows{})

		rows.Meta.A11yRole = a11y.RoleButton
		root.Add(rows)

		nodes, _ := a11y.Tree(ctx, "")

		var ids []a11y.ID

		for _, n := range nodes {
			if n.Name == "row" {
				ids = append(ids, n.ID)
			}
		}

		require.Len(t, ids, 2)
		require.NotEqual(t, ids[0], ids[1])

		nodes, _ = a11y.Tree(ctx, "")
		require.Equal(t, 1, a11yCountID(nodes, ids[1]))

		next, dst := a11yRig(t)
		defer next.Free()

		other := rasm.InitBase(&sparseRows{})

		other.Meta.A11yRole = a11y.RoleButton
		dst.Add(other)

		before, _ := a11y.Tree(next, "")
		for _, n := range before {
			require.Equal(t, -1, a11yIndex(nodes, n.ID))
		}

		require.True(t, dst.Add(rows))

		after, _ := a11y.Tree(next, "")
		for _, id := range ids {
			require.Equal(t, 1, a11yCountID(after, id))
		}
	})

	t.Run("A11yControls", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		buttonWidget := rasm.Init(&button.Button{String: "Confirm"})
		buttonWidget.SetLabel("OK")

		buttonWidget.X, buttonWidget.Y, buttonWidget.W, buttonWidget.H = 10, 20, 80, 20
		buttonWidget.SetActiveDefault(true)
		root.Add(buttonWidget)

		checkboxWidget := rasm.Init(&checkbox.Checkbox{Label: text.Text{String: "Toggle"}, Value: 1})
		root.Add(checkboxWidget)

		nodes, _ := a11y.Tree(ctx, "")
		require.NotEmpty(t, nodes)

		btn := a11yByID(t, nodes, buttonWidget.BaseWidget().Accessibility.ID(-1))
		require.Equal(t, uint16(a11y.RoleButton), btn.Role)
		require.Equal(t, "OK", btn.Name)
		require.Equal(t, int32(0), btn.Parent)

		require.Equal(t, [4]float32{10, 20, 80, 20}, [4]float32{btn.X, btn.Y, btn.W, btn.H})
		require.NotZero(t, btn.Flags&a11y.Focusable)
		require.NotZero(t, btn.Flags&a11y.Clickable)
		require.NotZero(t, btn.Flags&a11y.Default)

		cb := a11yByID(t, nodes, checkboxWidget.BaseWidget().Accessibility.ID(-1))
		require.Equal(t, uint16(a11y.RoleCheckbox), cb.Role)
		require.Equal(t, "Toggle", cb.Name)
		require.NotZero(t, cb.Flags&a11y.Checkable)
		require.NotZero(t, cb.Flags&a11y.Checked)
	})

	t.Run("A11yNumeric", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		numw := rasm.Init(&number.Number{})
		numw.Label.SetText("Count")
		numw.SetRange(0, 10)

		numw.Value, numw.Step = 3, 0.5
		root.Add(numw)

		sliderWidget := rasm.Init(&slider.Slider{})

		sliderWidget.Value = 0.5
		root.Add(sliderWidget)

		mtr := rasm.Init(&meter.Meter{Value: 0.4})
		root.Add(mtr)

		nodes, _ := a11y.Tree(ctx, "")
		require.NotEmpty(t, nodes)

		num := a11yByID(t, nodes, numw.BaseWidget().Accessibility.ID(-1))
		require.Equal(t, uint16(a11y.RoleSpinButton), num.Role)
		require.Equal(t, "Count", num.Name)

		require.Equal(t, numw.Display(), num.Value)
		require.NotZero(t, num.Flags&a11y.Numeric)
		require.Zero(t, num.Flags&a11y.Readonly)

		require.InDelta(t, 3.0, num.Num, 0)
		require.InDelta(t, 0.0, num.Min, 0)
		require.InDelta(t, 10.0, num.Max, 0)
		require.InDelta(t, 0.5, num.Step, 0)

		sl := a11yByID(t, nodes, sliderWidget.BaseWidget().Accessibility.ID(-1))
		require.Equal(t, uint16(a11y.RoleSlider), sl.Role)
		require.Equal(t, sliderWidget.Display(), sl.Value)
		require.InDelta(t, 0.0, sl.Min, 0) // sliders are always ranged
		require.InDelta(t, 1.0, sl.Max, 0)

		mt := a11yByID(t, nodes, mtr.BaseWidget().Accessibility.ID(-1))
		require.Equal(t, uint16(a11y.RoleMeter), mt.Role)
		require.NotZero(t, mt.Flags&a11y.Numeric)
		require.NotZero(t, mt.Flags&a11y.Readonly)
	})

	t.Run("A11yText", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		txt := rasm.Init(&textfield.TextField{})

		txt.Placeholder = "Type here"
		txt.Text = "hello"
		root.Add(txt)

		pass := rasm.Init(&textfield.TextField{})

		pass.Placeholder = "Password"
		pass.Text = "secret"
		pass.Mask = '*'
		root.Add(pass)

		title := rasm.Init(&text.Text{String: "Static"}).BaseWidget()
		root.Add(title)

		disabled := rasm.Init(&button.Button{String: "Off"}).BaseWidget()
		disabled.SetEnabled(false)
		root.Add(disabled)

		nodes, _ := a11y.Tree(ctx, "")
		require.NotEmpty(t, nodes)

		tx := a11yByID(t, nodes, txt.BaseWidget().Accessibility.ID(-1))
		require.Equal(t, uint16(a11y.RoleTextInput), tx.Role)
		require.Equal(t, "Type here", tx.Name) // a text field is named by its placeholder
		require.Equal(t, "hello", tx.Value)
		require.NotZero(t, tx.Flags&a11y.Editable)

		pw := a11yByID(t, nodes, pass.BaseWidget().Accessibility.ID(-1))
		require.Equal(t, "Password", pw.Name)
		require.Equal(t, "******", pw.Value)

		lb := a11yByID(t, nodes, title.Accessibility.ID(-1))
		require.Equal(t, uint16(a11y.RoleLabel), lb.Role)
		require.Equal(t, "Static", lb.Name)

		off := a11yByID(t, nodes, disabled.Accessibility.ID(-1))
		require.NotZero(t, off.Flags&a11y.Disabled)
		require.Equal(t, "Off", off.Name)

		pass.Edit = &engine.Editor{Text: "draft"}
		nodes, _ = a11y.Tree(ctx, "")
		require.Equal(t, "*****", a11yByID(t, nodes, pw.ID).Value)
	})

	t.Run("A11yFocusForgetsRemovedNode", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		buttonWidget := rasm.Init(&button.Button{}).BaseWidget()
		root.Add(buttonWidget)

		nodes, window := a11y.Tree(ctx, "")
		require.NotZero(t, a11yIndex(nodes, buttonWidget.Accessibility.ID(-1)))
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: buttonWidget.Accessibility.ID(-1), Action: a11y.Focus}))

		_, focus := a11y.Tree(ctx, "")
		buttonFocused := buttonWidget.Accessibility.ID(-1) == focus
		require.True(t, buttonFocused)

		root.Remove(buttonWidget) // the context forgets a leaving subtree

		_, focus = a11y.Tree(ctx, "")

		windowFocused := window == focus
		require.True(t, windowFocused)
	})

	t.Run("A11yTreeDeterministic", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		root.Add(rasm.Init(&text.Text{String: "Repeat"}))

		first, focus1 := a11y.Tree(ctx, "T")

		first = append([]a11y.Node(nil), first...)

		second, focus2 := a11y.Tree(ctx, "T")
		require.Equal(t, a11yNoNaN(first), a11yNoNaN(second))

		sameFocus := focus1 == focus2
		require.True(t, sameFocus)
	})

	t.Run("A11yBoundsAndVisibility", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		// a node outside the window keeps its laid-out bounds: the tree does not clip them
		out := rasm.Init(&text.Text{String: "Out"}).BaseWidget()

		out.X, out.Y, out.W, out.H = -20, 310, 50, 30
		root.Add(out)

		hidden := rasm.Init(&text.Text{String: "Hidden"})
		hidden.SetVisible(false)
		root.Add(hidden)

		nodes, _ := a11y.Tree(ctx, "")
		o := a11yByID(t, nodes, out.Accessibility.ID(-1))
		require.InDelta(t, float32(-20), o.X, 0)
		require.InDelta(t, float32(310), o.Y, 0)
		require.InDelta(t, float32(50), o.W, 0)
		require.InDelta(t, float32(30), o.H, 0)
		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "Hidden"))
	})
}

func TestSetSubtree(t *testing.T) {
	t.Run("moving anchored layer clears crossing links", func(t *testing.T) {
		old, root := a11yRig(t)
		defer old.Free()

		next, dst := a11yRig(t)

		defer next.Free()

		holder := rasm.Init(&box.Box{}).BaseWidget()
		outside := rasm.Init(&button.Button{String: "Outside"}).BaseWidget()
		widget := rasm.Init(&button.Button{String: "Real"}).BaseWidget()
		inside := rasm.Init(&button.Button{String: "Inside"}).BaseWidget()
		internal := rasm.Init(&box.Box{}).BaseWidget()
		layer := rasm.Init(&column.Column{Content: []rasm.Widget{widget, internal, inside}})

		root.Add(holder)
		root.Add(outside)
		require.True(t, old.Layers.Mount(rasm.Layer{Widget: layer, Anchor: root, Position: rasm.AfterRoot}))
		require.True(t, a11y.SetSubtree(holder, []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Widget: widget},
		}))
		require.True(t, a11y.SetSubtree(internal, []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Name: "Internal", Widget: inside},
			{ID: a11y.ID{Key: 2}, Parent: -1, Widget: outside},
		}))

		require.True(t, old.Layers.Remove(layer))
		require.Nil(t, widget.Accessibility.Holder)
		require.Nil(t, holder.Accessibility.Nodes[0].Widget)
		require.Nil(t, outside.Accessibility.Holder)
		require.Nil(t, internal.Accessibility.Nodes[1].Widget)
		require.Same(t, internal, inside.Accessibility.Holder)
		require.True(t, next.Layers.Mount(rasm.Layer{Widget: layer, Anchor: dst, Position: rasm.AfterRoot}))

		nodes, _ := a11y.Tree(next, "")
		require.Equal(t, 1, a11yCountID(nodes, widget.Accessibility.ID(-1)))
		require.Equal(t, inside.Accessibility.ID(-1), coretest.A11yByName(t, nodes, "Internal").ID)
	})

	for _, action := range []bool{false, true} {
		name := map[bool]string{false: "nested Tree during host subtree", true: "nested Action during host subtree"}[action]

		t.Run(name, func(t *testing.T) {
			ctx, root := a11yRig(t)
			defer ctx.Free()

			trigger := rasm.Init(&openingButton{})
			holder := rasm.Init(&box.Box{})
			root.Add(holder)
			root.Add(trigger)
			require.True(t, a11y.SetSubtree(holder, []a11y.Node{
				{ID: a11y.ID{Key: 1}, Parent: -1, Widget: trigger},
				{ID: a11y.ID{Key: 2}, Parent: 0, Role: a11y.RoleButton, Name: "Child"},
			}))

			called := false

			trigger.open = func() {
				trigger.open = func() {}
				called = true

				if action {
					req := &a11y.Request{ID: trigger.Accessibility.ID(-1), Action: a11y.Focus}
					require.True(t, a11y.Action(ctx, req))
				} else {
					nested, _ := a11y.Tree(ctx, "nested")
					require.Equal(t, "nested", nested[0].Name)
					require.Equal(t, 1, a11yCountID(nested, trigger.Accessibility.ID(-1)))
				}
			}

			nodes, focus := a11y.Tree(ctx, "outer")

			require.True(t, called)
			require.Equal(t, "outer", nodes[0].Name)
			require.Equal(t, 1, a11yCountID(nodes, trigger.Accessibility.ID(-1)))

			child := coretest.A11yByName(t, nodes, "Child")
			require.Equal(t, a11yIndex(nodes, trigger.Accessibility.ID(-1)), int(child.Parent))

			if action {
				require.Equal(t, trigger.Accessibility.ID(-1), focus)
			}
		})
	}

	t.Run("Typed nil leaves a host entry without a widget", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		var widget *rasm.Base

		require.True(t, a11y.SetSubtree(root, []a11y.Node{
			{ID: a11y.ID{Key: 3}, Parent: -1, Role: a11y.RoleButton, Name: "Host", Widget: widget},
		}))

		nodes, _ := a11y.Tree(ctx, "")
		require.Equal(t, uint64(3), coretest.A11yByName(t, nodes, "Host").ID.Key)
	})

	t.Run("DuplicateWidgetWithDistinctKeys", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		widget := rasm.Init(&button.Button{String: "Once"}).BaseWidget()
		holder := rasm.Init(&box.Box{Content: []rasm.Widget{widget}}).BaseWidget()
		root.Add(holder)

		nodes := []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Widget: widget},
			{ID: a11y.ID{Key: 2}, Parent: -1, Widget: widget},
		}
		require.True(t, a11y.SetSubtree(holder, nodes[:1]))
		require.False(t, a11y.SetSubtree(holder, nodes))

		tree, _ := a11y.Tree(ctx, "")
		require.Equal(t, 1, a11yCountID(tree, widget.Accessibility.ID(-1)))
		require.Same(t, holder, widget.Accessibility.Holder)
	})

	t.Run("SameKeyDifferentHolders", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		for _, name := range []string{"First", "Second"} {
			holder := rasm.Init(&box.Box{})
			root.Add(holder)
			require.True(t, a11y.SetSubtree(holder, []a11y.Node{
				{ID: a11y.ID{Key: math.MaxUint64}, Parent: -1, Role: a11y.RoleButton, Name: name},
			}))
		}

		nodes, _ := a11y.Tree(ctx, "")
		first := coretest.A11yByName(t, nodes, "First").ID
		require.Equal(t, 1, a11yCountID(nodes, first))

		nodes, _ = a11y.Tree(ctx, "")

		sameFirst := first == coretest.A11yByName(t, nodes, "First").ID
		require.True(t, sameFirst)
	})

	t.Run("retained siblings separate when their parent is freed", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		holder := rasm.Init(&box.Box{}).BaseWidget()
		widget := rasm.Init(&button.Button{String: "Real"}).BaseWidget()

		root.Add(holder)
		root.Add(widget)

		holder.Retained, widget.Retained = true, true
		t.Cleanup(holder.Free)
		t.Cleanup(widget.Free)
		require.True(t, a11y.SetSubtree(holder, []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Role: a11y.RoleButton, Widget: widget},
		}))

		root.Free()
		require.Nil(t, widget.Accessibility.Holder)
		require.Nil(t, holder.Accessibility.Nodes[0].Widget)
	})

	t.Run("MoveAcrossContexts", func(t *testing.T) {
		old, root := a11yRig(t)
		defer old.Free()

		next, dst := a11yRig(t)
		defer next.Free()

		clicks := 0
		widget := rasm.Init(&button.Button{String: "Real", OnClick: func() { clicks++ }}).BaseWidget()
		group := rasm.Init(&column.Column{Content: []rasm.Widget{widget}}).BaseWidget()
		holder := rasm.Init(&box.Box{}).BaseWidget()
		root.Add(holder)
		root.Add(group)
		require.True(t, a11y.SetSubtree(holder, []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Role: a11y.RoleButton, Name: "Linked", Widget: widget},
		}))

		nodes, _ := a11y.Tree(old, "")
		id := coretest.A11yByName(t, nodes, "Linked").ID
		require.True(t, dst.Add(group))

		req := &a11y.Request{ID: id, Action: a11y.Click}
		require.False(t, a11y.Action(old, req))
		require.Zero(t, clicks)

		nodes, _ = a11y.Tree(old, "")
		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "Linked"))
		require.Nil(t, holder.Accessibility.Nodes[0].Widget)
		require.Nil(t, widget.Accessibility.Holder)

		nodes, _ = a11y.Tree(next, "")

		sameID := id == coretest.A11yByName(t, nodes, "Real").ID
		require.True(t, sameID)
		require.True(t, a11y.Action(next, req))
		require.Equal(t, 1, clicks)
	})

	t.Run("MoveHolderKeepsInternalLinks", func(t *testing.T) {
		old, root := a11yRig(t)
		defer old.Free()

		next, dst := a11yRig(t)
		defer next.Free()

		inside := rasm.Init(&button.Button{String: "Inside"}).BaseWidget()
		outside := rasm.Init(&button.Button{String: "Outside"}).BaseWidget()
		holder := rasm.Init(&column.Column{Content: []rasm.Widget{inside}}).BaseWidget()
		root.Add(holder)
		root.Add(outside)
		require.True(t, a11y.SetSubtree(holder, []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Name: "Internal", Widget: inside},
			{ID: a11y.ID{Key: 2}, Parent: -1, Name: "External", Widget: outside},
		}))

		require.True(t, dst.Add(holder))
		require.Nil(t, outside.Accessibility.Holder)
		require.Same(t, holder, inside.Accessibility.Holder)

		nodes, _ := a11y.Tree(next, "")
		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "External"))

		sameChild := inside.Accessibility.ID(-1) == coretest.A11yByName(t, nodes, "Internal").ID
		require.True(t, sameChild)
	})

	t.Run("DetachedWidgetFreeClearsHolder", func(t *testing.T) {
		widget := rasm.Init(&button.Button{String: "Real"}).BaseWidget()
		holder := rasm.Init(&column.Column{Content: []rasm.Widget{widget}}).BaseWidget()
		require.True(t, a11y.SetSubtree(holder, []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Role: a11y.RoleButton, Widget: widget},
		}))

		widget.Free()
		require.Nil(t, widget.Accessibility.Holder)
		require.Nil(t, holder.Accessibility.Nodes[0].Widget)
	})

	t.Run("A11ySubtreeAttachActAndDetach", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		holder := rasm.Init(&box.Box{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Own"})}}).BaseWidget()
		root.Add(holder)

		widget := rasm.Init(&button.Button{String: "Real"}).BaseWidget()
		root.Add(widget)

		sub := []a11y.Node{
			{ID: a11y.ID{Key: 7}, Parent: -1, Role: a11y.RoleGroup, Name: "Host"},
			{ID: a11y.ID{Key: 8}, Parent: 0, Role: a11y.RoleButton, Name: "Press", Value: "v"},
			{ID: a11y.ID{Key: 9}, Parent: 0, Role: a11y.RoleButton, Name: "Named", Widget: widget},
		}
		require.True(t, a11y.SetSubtree(holder, sub))
		require.Equal(t, holder, widget.Accessibility.Holder)

		nodes, _ := a11y.Tree(ctx, "")
		host := coretest.A11yByName(t, nodes, "Host")
		require.Equal(t, uint16(a11y.RoleGroup), host.Role)
		require.Equal(t, int32(0), host.Parent) // the holder's children replace it

		press := coretest.A11yByName(t, nodes, "Press")
		require.Equal(t, uint64(8), press.ID.Key)
		require.Equal(t, a11yIndex(nodes, host.ID), int(press.Parent))
		require.Equal(t, "v", press.Value)

		named := coretest.A11yByName(t, nodes, "Named")
		sameWidget := widget.Accessibility.ID(-1) == named.ID
		require.True(t, sameWidget)
		require.Equal(t, uint16(a11y.RoleButton), named.Role)
		require.Equal(t, "Named", named.Name) // the host's name replaces the widget's

		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "Own")) // the subtree replaces the holder's children
		require.Equal(t, 1, a11yCountID(nodes, widget.Accessibility.ID(-1)))

		checkHostAction(t, ctx, press.ID)

		// a bad subtree is refused, the previous one stays
		before := &holder.Accessibility.Nodes[0]
		require.False(t, a11y.SetSubtree(holder, []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Role: a11y.RoleButton},
			{ID: a11y.ID{Key: 1}, Parent: 0, Role: a11y.RoleButton},
		}))
		require.Same(t, before, &holder.Accessibility.Nodes[0])

		// detaching shows the holder's own content again
		require.True(t, a11y.SetSubtree(holder, nil))
		require.Nil(t, widget.Accessibility.Holder)
		require.Nil(t, holder.Accessibility.Nodes)

		nodes, _ = a11y.Tree(ctx, "")
		require.NotZero(t, coretest.A11yIndexOfName(nodes, "Own"))
		require.NotZero(t, coretest.A11yIndexOfName(nodes, "Real"))
		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "Host"))
	})

	t.Run("A11ySubtreeValidation", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		kid := rasm.Init(&button.Button{}).BaseWidget()
		holder := rasm.Init(&box.Box{Content: []rasm.Widget{kid}}).BaseWidget()
		root.Add(holder)

		other := rasm.Init(&button.Button{}).BaseWidget()
		root.Add(other)

		ok := []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Role: a11y.RoleGroup},
			{ID: a11y.ID{Key: 2}, Parent: 0, Role: a11y.RoleButton, Flags: a11y.Checkable | a11y.Checked},
		}
		require.True(t, a11y.SetSubtree(holder, ok))
		require.True(t, a11y.SetSubtree(holder, nil))

		for name, nodes := range map[string][]a11y.Node{
			"zero id":               {{ID: a11y.ID{Key: 0}, Parent: -1, Role: a11y.RoleButton}},
			"duplicate id":          {{ID: a11y.ID{Key: 1}, Parent: -1}, {ID: a11y.ID{Key: 1}, Parent: 0}},
			"parent not earlier":    {{ID: a11y.ID{Key: 1}, Parent: -1}, {ID: a11y.ID{Key: 2}, Parent: 2}},
			"bad role":              {{ID: a11y.ID{Key: 1}, Parent: -1, Role: uint16(a11y.RoleCount)}},
			"bad flags":             {{ID: a11y.ID{Key: 1}, Parent: -1, Flags: 1 << 30}},
			"state without ability": {{ID: a11y.ID{Key: 1}, Parent: -1, Flags: a11y.Checked}},
			"both live":             {{ID: a11y.ID{Key: 1}, Parent: -1, Role: a11y.RoleAlert, Flags: a11y.LivePolite | a11y.LiveAssertive}},
		} {
			require.False(t, a11y.SetSubtree(holder, nodes), name)
		}

		// a widget must be in the same tree, not the holder or around it
		far := rasm.Init(&button.Button{}).BaseWidget()
		otherRoot := rasm.Init(&column.Column{})
		rasm.NewContext(otherRoot)
		otherRoot.Add(far)
		require.False(t, a11y.SetSubtree(holder, []a11y.Node{{ID: a11y.ID{Key: 1}, Parent: -1, Widget: holder}}))
		require.False(t, a11y.SetSubtree(holder, []a11y.Node{{ID: a11y.ID{Key: 1}, Parent: -1, Widget: far}}))
		// a widget of another subtree is taken already
		require.True(t, a11y.SetSubtree(other, []a11y.Node{{ID: a11y.ID{Key: 1}, Parent: -1, Widget: kid}}))
		require.False(t, a11y.SetSubtree(holder, []a11y.Node{{ID: a11y.ID{Key: 1}, Parent: -1, Widget: kid}}))
	})
}

func TestA11yCtxFree(t *testing.T) {
	t.Run("Cleanup cannot retain reader state", func(t *testing.T) {
		ctx, _ := a11yRig(t)
		ctx.OnFree(func() { a11y.SetTitle(ctx, "Cleanup") })
		ctx.Free()
		require.Zero(t, ctx.A11y)
	})

	t.Run("FreeReleasesOnlyItsOwnTree", func(t *testing.T) {
		a, _ := a11yRig(t)
		b, _ := a11yRig(t)

		defer b.Free()

		a11y.SetTitle(a, "First")
		a11y.SetTitle(b, "Second")
		require.NotZero(t, a.A11y)
		a.Free()
		require.Zero(t, a.A11y)

		nodes, _ := a11y.Tree(b, "")
		require.Equal(t, "Second", nodes[0].Name)
	})

	t.Run("A11yContextFreeClearsHoldersWithoutTree", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := rasm.NewContext(root)
		a11y.Install(ctx)

		holder := rasm.Init(&column.Column{}).BaseWidget()
		root.Add(holder)

		widget := rasm.Init(&button.Button{String: "Real"}).BaseWidget()
		root.Add(widget)
		require.True(t, a11y.SetSubtree(holder, []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Role: a11y.RoleButton, Widget: widget},
		}))
		require.Equal(t, holder, widget.Accessibility.Holder)
		require.True(t, ctx.Layers.Mount(rasm.Layer{
			Widget: &column.Column{}, Position: rasm.AfterRoot, Input: rasm.LayerModal,
		}))
		ctx.Free() // no A11yTree: the holder cleanup must not need it

		require.Nil(t, widget.Accessibility.Holder)
		require.Nil(t, holder.Accessibility.Nodes)

		root2 := rasm.Init(&column.Column{})
		ctx2 := rasm.NewContext(root2)
		a11y.Install(ctx2)

		defer ctx2.Free()

		root2.Add(widget) // the host may move the widget to a new tree

		holder2 := rasm.Init(&column.Column{}).BaseWidget()
		root2.Add(holder2)
		require.True(t, a11y.SetSubtree(holder2, []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Role: a11y.RoleButton, Widget: widget},
		}), "a freed context leaves no holder that blocks reuse")
	})

	t.Run("FreeClearsMatchingContextField", func(t *testing.T) {
		root := rasm.Init(&column.Column{}).BaseWidget()
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.WinW, ctx.WinH = 100, 100

		header := rasm.Init(&row.Row{})
		header.Add(rasm.Init(&button.Button{}))
		ctx.SetHeader(header)
		ctx.Layout()
		require.NotZero(t, ctx.HeaderHeight())

		header.Free()
		require.Nil(t, ctx.Header())
		require.Same(t, root, ctx.Root(), "freeing the header leaves the body")
		require.True(t, ctx.LayoutDirty, "the header's band must relayout")
		ctx.Layout()
		require.Zero(t, ctx.HeaderHeight())

		ctx.LayoutDirty = false

		root.Free()
		require.Nil(t, ctx.Root())
		require.True(t, ctx.LayoutDirty)
	})
}

func TestPublish(t *testing.T) {
	t.Run("nested publish during traversal", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		first := rasm.Init(&button.Button{String: "First"})
		trigger := rasm.Init(&openingButton{})
		last := rasm.Init(&button.Button{String: "Last"})

		root.Add(first)
		root.Add(trigger)
		root.Add(last)

		var titles []string

		ctx.A11y.Publisher = func(nodes []a11y.Node, _ a11y.ID) {
			if nodes[0].Name == "nested" {
				a11y.Tree(ctx, "reader")
			}

			titles = append(titles, nodes[0].Name)
			for _, id := range []a11y.ID{first.Accessibility.ID(-1), trigger.Accessibility.ID(-1), last.Accessibility.ID(-1)} {
				require.Equal(t, 1, a11yCountID(nodes, id))
			}
		}
		trigger.open = func() {
			trigger.open = func() {}

			a11y.Publish(ctx, "nested")
		}

		a11y.Publish(ctx, "outer")
		require.Equal(t, []string{"nested", "outer"}, titles)
	})

	t.Run("Borrow survives nested rebuild and disable", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		root.Add(&button.Button{String: "Save"})

		called := false

		ctx.A11y.Publisher = func(nodes []a11y.Node, _ a11y.ID) {
			called = true

			nested, _ := a11y.Tree(ctx, "nested")
			require.Equal(t, "nested", nested[0].Name)
			a11y.SetWanted(ctx, false)
			require.Equal(t, "outer", nodes[0].Name)
			require.NotZero(t, coretest.A11yByName(t, nodes, "Save").ID)
		}
		a11y.Publish(ctx, "outer")
		require.True(t, called)
	})

	t.Run("FreeDuringTreeRequest", func(t *testing.T) {
		ctx, root := a11yRig(t)

		root.On = func(e rasm.Event) {
			if e.EventKind() == rasm.BuiltinKind(rasm.EvA11yTree) {
				ctx.Free()
			}
		}

		ctx.A11y.Publisher = func([]a11y.Node, a11y.ID) { t.Error("published after free") }
		a11y.Publish(ctx, "")
		require.Zero(t, ctx.A11y)
	})

	t.Run("RenderReentrantFromFrameCallback", func(t *testing.T) {
		ra := gpu.NewRaster(60, 60)
		rootA := rasm.Init(&column.Column{})
		ctxA := rasm.NewContext(rootA)

		defer ctxA.Free()

		rdA := ctxA.RD
		n := &nestedFrame{}
		rasm.InitBase(n)
		rootA.Add(n)

		rb := gpu.NewRaster(40, 40)
		rootB := rasm.Init(&column.Column{})
		ctxB := rasm.NewContext(rootB)

		defer ctxB.Free()

		b := &nestedFrame{}
		rasm.InitBase(b)
		rootB.Add(b)

		sawNestedRaster := false

		b.run = func() {
			sawNestedRaster = true

			require.Same(t, rb, rasm.RendererOf(b).R, "the nested callback uses its own frame")
		}

		defer b.Free()

		done := false

		n.run = func() {
			if done {
				return
			}

			done = true

			require.Same(t, ra, rasm.RendererOf(n).R, "the outer callback uses its frame")

			_, drawErr := ctxB.Render(rb, 40, 40, true) // a modal window pumped mid-frame
			require.NoError(t, drawErr)
			require.Same(t, ra, rasm.RendererOf(n).R, "the outer frame is restored after nesting")
		}

		defer n.Free()

		n.X, n.Y, n.W, n.H = 0, 0, 20, 20

		ctxA.Configure(60, 60)

		_, drawErr := ctxA.Render(ra, 60, 60, true)
		require.NoError(t, drawErr)
		require.True(t, done)
		require.True(t, sawNestedRaster)
		require.Same(t, rdA, ctxA.RD, "rendering preserves the context renderer")
		require.Nil(t, ctxA.RD.R, "the context renderer remains measurement-only")

		px, ok := ctxB.RD.Sample(0, 0)

		require.True(t, ok)
		require.Equal(t, rb.Pixels()[0], px)
	})

	t.Run("A11yPublishesOnRender", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		root.Add(rasm.Init(&text.Text{String: "live"}))

		ctx := rasm.NewContext(root)
		a11y.Install(ctx)

		defer ctx.Free()

		calls := 0

		ctx.A11y.Publisher = func(nodes []a11y.Node, focus a11y.ID) {
			calls++

			require.NotEmpty(t, nodes)
			require.Equal(t, "My Window", nodes[0].Name)
		}
		a11y.SetTitle(ctx, "My Window")

		r := gpu.NewRaster(80, 40)
		_, drawErr := ctx.Render(r, 80, 40, true)
		require.NoError(t, drawErr)

		_, drawErr = ctx.Render(r, 80, 40, true)

		require.NoError(t, drawErr)
		require.GreaterOrEqual(t, calls, 2)
		require.Empty(t, ctx.Dirty, "publishing does not damage")

		a11y.SetWanted(ctx, false)

		before := calls

		_, drawErr = ctx.Render(r, 80, 40, true)
		require.NoError(t, drawErr)
		require.Equal(t, before, calls, "a disabled reader does not publish")
	})

	t.Run("A11yPublishesFocus", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		root.Add(rasm.Init(&text.Text{String: "hello"}))

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		var got int

		ctx.A11y.Publisher = func(nodes []a11y.Node, focus a11y.ID) {
			got = len(nodes)

			require.NotZero(t, focus)
		}
		a11y.Publish(ctx, "Window")
		require.Positive(t, got)
	})
}

func TestAction(t *testing.T) {
	t.Run("modal excludes cached background actions", func(t *testing.T) {
		var backgroundClicks, modalClicks int

		background := rasm.Init(&button.Button{String: "New", OnClick: func() { backgroundClicks++ }})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{background}})
		s := actionSession(t, root, 320, 180)

		s.Frame()

		nodes, _ := a11y.Tree(s.Ctx, "")
		cached := &a11y.Request{ID: coretest.A11yByName(t, nodes, "New").ID, Action: a11y.Click}
		modalButton := rasm.Init(&button.Button{String: "Open", OnClick: func() { modalClicks++ }})
		modal := rasm.Init(&column.Column{Content: []rasm.Widget{modalButton}})
		require.True(t, s.Ctx.Layers.Mount(rasm.Layer{Widget: modal, Position: rasm.AfterRoot, Input: rasm.LayerModal}))
		require.False(t, a11y.Action(s.Ctx, cached))
		require.Zero(t, backgroundClicks)

		s.Frame()

		nodes, _ = a11y.Tree(s.Ctx, "")
		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "New"))
		require.True(t, a11y.Action(s.Ctx, &a11y.Request{
			ID: coretest.A11yByName(t, nodes, "Open").ID, Action: a11y.Click,
		}))
		require.Equal(t, 1, modalClicks)
		require.False(t, a11y.Action(s.Ctx, cached))
		require.True(t, s.Ctx.Layers.Remove(modal))
		s.Frame()
		require.True(t, a11y.Action(s.Ctx, cached))
		require.Equal(t, 1, backgroundClicks)
	})
	t.Run("modal excludes linked background widgets", func(t *testing.T) {
		var clicks int

		background := rasm.Init(&button.Button{String: "New", OnClick: func() { clicks++ }})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{background}})
		s := actionSession(t, root, 320, 180)

		s.Frame()

		nodes, _ := a11y.Tree(s.Ctx, "")
		cached := &a11y.Request{ID: coretest.A11yByName(t, nodes, "New").ID, Action: a11y.Click}
		modal := rasm.Init(&column.Column{})
		require.True(t, s.Ctx.Layers.Mount(rasm.Layer{
			Widget: modal, Anchor: root, Position: rasm.AfterRoot, Input: rasm.LayerModal,
		}))
		require.True(t, a11y.SetSubtree(modal, []a11y.Node{
			{ID: a11y.ID{Key: 1}, Parent: -1, Widget: background},
			{ID: a11y.ID{Key: 2}, Parent: 0, Role: a11y.RoleButton, Name: "Hidden child"},
		}))

		child := modal.Accessibility.ID(-1)

		child.Key = 2

		s.Frame()

		nodes, _ = a11y.Tree(s.Ctx, "")
		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "New"))
		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "Hidden child"))
		require.False(t, a11y.Action(s.Ctx, &a11y.Request{ID: child, Action: a11y.Click}))
		require.False(t, a11y.Action(s.Ctx, cached))
		require.Zero(t, clicks)
	})
	t.Run("modal opened while building discards background tree", func(t *testing.T) {
		root := rasm.Init(&column.Column{Content: []rasm.Widget{&button.Button{String: "New"}}})
		s := actionSession(t, root, 320, 180)
		modal := rasm.Init(&column.Column{})
		trigger := rasm.Init(&openingButton{})

		trigger.open = func() {
			require.True(t, s.Ctx.Layers.Mount(rasm.Layer{
				Widget: modal, Position: rasm.AfterRoot, Input: rasm.LayerModal,
			}))
		}
		require.True(t, s.Ctx.Layers.Mount(rasm.Layer{Widget: trigger, Position: rasm.AfterRoot}))

		nodes, _ := a11y.Tree(s.Ctx, "")
		require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "New"))
	})
	t.Run("modal removed while building restores background on next tree", func(t *testing.T) {
		root := rasm.Init(&column.Column{Content: []rasm.Widget{&button.Button{String: "New"}}})
		s := actionSession(t, root, 320, 180)
		trigger := rasm.Init(&openingButton{})
		modal := rasm.Init(&column.Column{Content: []rasm.Widget{trigger}})

		trigger.open = func() { require.True(t, s.Ctx.Layers.Remove(modal)) }

		require.True(t, s.Ctx.Layers.Mount(rasm.Layer{
			Widget: modal, Position: rasm.AfterRoot, Input: rasm.LayerModal,
		}))

		nodes, _ := a11y.Tree(s.Ctx, "")
		require.Empty(t, nodes)

		nodes, _ = a11y.Tree(s.Ctx, "")
		require.NotEqual(t, -1, coretest.A11yIndexOfName(nodes, "New"))
	})
	t.Run("modal opened while building rejects background action", func(t *testing.T) {
		var clicks int

		background := rasm.Init(&button.Button{String: "New", OnClick: func() { clicks++ }})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{background}})
		s := actionSession(t, root, 320, 180)

		s.Frame()

		nodes, _ := a11y.Tree(s.Ctx, "")
		cached := &a11y.Request{ID: coretest.A11yByName(t, nodes, "New").ID, Action: a11y.Click}
		modal := rasm.Init(&column.Column{})
		trigger := rasm.Init(&openingButton{})

		trigger.open = func() {
			require.True(t, s.Ctx.Layers.Mount(rasm.Layer{
				Widget: modal, Position: rasm.AfterRoot, Input: rasm.LayerModal,
			}))
		}
		require.True(t, s.Ctx.Layers.Mount(rasm.Layer{Widget: trigger, Position: rasm.AfterRoot}))
		require.False(t, a11y.Action(s.Ctx, cached))
		require.Zero(t, clicks)
	})
	t.Run("modal widget linked from background remains accessible", func(t *testing.T) {
		var clicks int

		root := rasm.Init(&column.Column{})
		s := actionSession(t, root, 320, 180)
		control := rasm.Init(&button.Button{String: "Open", OnClick: func() { clicks++ }})
		modal := rasm.Init(&column.Column{Content: []rasm.Widget{control}})

		require.True(t, s.Ctx.Layers.Mount(rasm.Layer{
			Widget: modal, Anchor: root, Position: rasm.AfterRoot, Input: rasm.LayerModal,
		}))
		require.True(t, a11y.SetSubtree(root, []a11y.Node{{ID: a11y.ID{Key: 1}, Parent: -1, Widget: control}}))
		s.Frame()

		nodes, _ := a11y.Tree(s.Ctx, "")
		request := &a11y.Request{ID: coretest.A11yByName(t, nodes, "Open").ID, Action: a11y.Click}

		require.True(t, a11y.Action(s.Ctx, request))
		require.Equal(t, 1, clicks)
	})
	t.Run("widget and item move between contexts", func(t *testing.T) {
		w := rasm.Init(&list.List{Items: []string{"A", "B"}, Value: 1})
		src := actionSession(t, rasm.Init(&column.Column{Content: []rasm.Widget{w}}), 320, 180)
		root := rasm.Init(&column.Column{})
		dst := actionSession(t, root, 320, 180)
		widget := w.Accessibility.ID(-1)
		first := clickItem(t, src, "A")

		require.True(t, root.Add(w))
		dst.Frame()

		nodes, _ := a11y.Tree(dst.Ctx, "")
		require.Equal(t, 1, a11yCountID(nodes, widget))
		require.False(t, a11y.Action(src.Ctx, first))
		require.True(t, a11y.Action(dst.Ctx, first))
		require.Zero(t, w.ScalarValue())
	})
	t.Run("list scroll and replacement", func(t *testing.T) {
		w := rasm.Init(&list.List{Items: []string{"A", "B", "B", "D", "E", "F", "G", "H"}, Value: 2})
		s := actionSession(t, w, 320, 80)
		first, second := clickItem(t, s, "A"), clickItem(t, s, "B")

		w.SetScroll(1)
		s.Frame()
		a11y.Tree(s.Ctx, "")

		require.False(t, a11y.Action(s.Ctx, first))
		require.Equal(t, 2, int(w.ScalarValue()))
		require.True(t, a11y.Action(s.Ctx, second))
		require.Equal(t, 1, int(w.ScalarValue()))

		w.Items = []string{"A", "B", "B"}

		require.False(t, a11y.Action(s.Ctx, second))
	})
	t.Run("grid scroll and replacement", func(t *testing.T) {
		const labels = "ABCDEFGHIJKLMNOPQRST"

		tiles := make([]gridview.GridItem, len(labels))

		for i, label := range labels {
			tiles[i].Label = string(label)
		}

		w := rasm.Init(&gridview.Gridview{Tiles: tiles, Value: 3})
		s := actionSession(t, w, 200, 100)
		first := clickItem(t, s, "A")

		w.SetScroll(1)
		s.Frame()
		require.False(t, a11y.Action(s.Ctx, first))
		require.Equal(t, 3, int(w.ScalarValue()))

		third := clickItem(t, s, "C")

		w.SetTiles(tiles)
		require.False(t, a11y.Action(s.Ctx, third))
	})

	t.Run("menu filter", func(t *testing.T) {
		w := rasm.Init(&button.Button{String: "Open"})
		s := actionSession(t, w, 400, 300)

		var calls []string

		(&menu.Menu{Items: []menu.Item{
			{Text: "Alpha", OnClick: func() { calls = append(calls, "Alpha") }},
			{Text: "Beta", OnClick: func() { calls = append(calls, "Beta") }},
		}}).OpenAt(s.Ctx, w, 20, 20)
		s.Frame()

		first := clickItem(t, s, "Alpha")
		second := clickItem(t, s, "Beta")
		s.Key("B", "", 0)
		s.Frame()

		filtered := clickItem(t, s, "Beta")
		s.Key("eta", "", 0)
		s.Frame()

		done := a11y.Action(s.Ctx, first)

		require.Empty(t, calls)
		require.False(t, done)

		filtered.Action = a11y.Focus
		require.True(t, a11y.Action(s.Ctx, filtered))
		require.True(t, a11y.Action(s.Ctx, second))
		require.Equal(t, []string{"Beta"}, calls)
	})

	t.Run("dropdown replacement while open", func(t *testing.T) {
		var calls []string

		w := rasm.Init(&dropdown.Dropdown{
			Items:    []string{"Alpha", "Beta"},
			Initial:  "Beta",
			OnChange: func(label string) { calls = append(calls, label) },
		})
		s := actionSession(t, rasm.Init(&column.Column{Content: []rasm.Widget{w}}), 320, 180)
		w.Activate()
		s.Frame()

		first := clickItem(t, s, "Alpha")

		w.SetItems([]string{"Other", "New"})
		s.Frame()

		done := a11y.Action(s.Ctx, first)

		require.Empty(t, calls)
		require.False(t, done)
		require.Equal(t, 1, int(w.ScalarValue()))

		w.Activate()
		s.Frame()
		require.True(t, a11y.Action(s.Ctx, clickItem(t, s, "Other")))
		require.Equal(t, []string{"Other"}, calls)
	})
	t.Run("unrelated menus survive choice replacement", func(t *testing.T) {
		labels := []string{"Alpha", "Beta"}
		for _, choice := range []*menu.Choice{
			&rasm.Init(&dropdown.Dropdown{Items: labels, Initial: "Beta"}).Choice,
			&rasm.Init(&enum.Enum{Items: labels, Initial: "Beta"}).Choice,
		} {
			owner := choice.OwnerBase()
			t.Run(owner.Type(), func(t *testing.T) {
				s := actionSession(t, rasm.Init(&column.Column{Content: []rasm.Widget{owner}}), 320, 180)
				called := false

				popup := menu.Menu{Items: []menu.Item{{Text: "Inspect", OnClick: func() { called = true }}}}
				popup.Open(s.Ctx, owner)
				s.Frame()

				inspect := clickItem(t, s, "Inspect")

				choice.SetItems([]string{"Other", "New"})
				s.Frame()
				require.True(t, a11y.Action(s.Ctx, inspect))
				require.True(t, called)
			})
		}
	})
	t.Run("enum replacement", func(t *testing.T) {
		w := rasm.Init(&enum.Enum{Items: []string{"Alpha", "Beta"}, Initial: "Beta"})
		s := actionSession(t, w, 320, 80)
		first := clickItem(t, s, "Alpha")

		w.SetItems([]string{"Other", "New"})
		s.Frame()
		require.False(t, a11y.Action(s.Ctx, first))
		require.Equal(t, 1, int(w.ScalarValue()))
	})
	t.Run("tab page reorder", func(t *testing.T) {
		page := rasm.Init(&column.Column{})
		w := rasm.Init(&tabs.Tabs{Tabs: []tabs.Tab{{Title: "A", Page: page}, {Title: "B"}}})
		s := actionSession(t, w, 320, 120)
		first := clickItem(t, s, "A")

		require.True(t, w.Move(page, 1))
		w.SetItems([]string{"B", "Renamed"})
		s.Frame()
		require.True(t, a11y.Action(s.Ctx, first))
		require.Same(t, &page.Base, w.CurrentPage())
	})
	t.Run("table sort filter and replacement", func(t *testing.T) {
		cols := []table.Column[string]{{Title: "Name", Text: func(v string) string { return v }}}
		data := []string{"B", "A", "C"}
		w := rasm.Init(&table.Table[string]{Columns: cols, Data: data})
		s := actionSession(t, w, 320, 180)
		first := clickItem(t, s, "Name: B")

		w.SortBy(0, false)
		require.True(t, a11y.Action(s.Ctx, first))
		require.Zero(t, w.Selected())

		w.SetFilter(func(v string) bool { return v != "B" })
		require.False(t, a11y.Action(s.Ctx, first))

		second := clickItem(t, s, "Name: A")

		w.SetData(data)
		require.False(t, a11y.Action(s.Ctx, second))
	})
	t.Run("tree collapse and transfer", func(t *testing.T) {
		child := &tree.Node{Label: "Child"}
		parent := &tree.Node{Label: "Parent", Children: []*tree.Node{child}}
		parent.SetExpanded(true)

		w := rasm.Init(&tree.Tree{Roots: []*tree.Node{parent, {Label: "Next"}}})
		s := actionSession(t, w, 320, 180)
		old := clickItem(t, s, "Child")

		parent.SetExpanded(false)
		require.False(t, a11y.Action(s.Ctx, old))

		parent.SetExpanded(true)

		other := rasm.Init(&tree.Tree{Roots: []*tree.Node{child}})
		dst := actionSession(t, other, 320, 180)
		require.False(t, a11y.Action(s.Ctx, old))
		require.False(t, a11y.Action(dst.Ctx, old))
		require.True(t, a11y.Action(dst.Ctx, clickItem(t, dst, "Child")))
		require.Same(t, child, other.Selected())
	})
	t.Run("meter rejects reader updates", func(t *testing.T) {
		gauge := &meter.Meter{Value: 0.4}
		s := actionSession(t, gauge, 200, 80)
		id := gauge.Accessibility.ID(-1)
		require.NotZero(t, id)
		require.False(t, a11y.Action(s.Ctx, &a11y.Request{ID: id, Action: a11y.SetValue, Num: 0.8}))
		require.InDelta(t, 0.4, gauge.Value, 0)
	})
	t.Run("A11yNumericActions", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		num := rasm.Init(&number.Number{})

		num.Value, num.Step = 1, 1
		root.Add(num)

		nodes, _ := a11y.Tree(ctx, "")
		id := num.BaseWidget().Accessibility.ID(-1)
		require.NotZero(t, a11yIndex(nodes, id))
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: id, Action: a11y.Increment}))
		require.InDelta(t, 2.0, num.Value, 0)
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: id, Action: a11y.Decrement}))
		require.InDelta(t, 1.0, num.Value, 0)

		// Set a numeric value.
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: id, Action: a11y.SetValue, Num: 7}))
		require.InDelta(t, 7.0, num.Value, 0)
		require.False(t, a11y.Action(ctx, &a11y.Request{ID: id, Action: a11y.SetValue, Num: math.NaN()}))
	})

	t.Run("A11yTextActions", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		ta := rasm.Init(&textarea.Textarea{})
		ta.SetTextValue("start")
		root.Add(ta)

		nodes, _ := a11y.Tree(ctx, "")
		id := ta.BaseWidget().Accessibility.ID(-1)
		require.NotZero(t, a11yIndex(nodes, id))
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: id, Action: a11y.Focus}))
		require.Equal(t, ta.BaseWidget(), ctx.Focus)
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: id, Action: a11y.SetValue, Text: new("next")}))
		require.Equal(t, "next", ta.TextValue())

		txt := rasm.Init(&textfield.TextField{})

		txt.Text = "before"
		root.Add(txt)
		a11y.Tree(ctx, "")

		id = txt.BaseWidget().Accessibility.ID(-1)
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: id, Action: a11y.SetValue, Text: new("after")}))
		require.Equal(t, "after", txt.Text)
		require.False(t, a11y.Action(ctx, &a11y.Request{ID: id, Action: a11y.SetValue, Num: 7}))
		require.Equal(t, "after", txt.Text)
	})

	t.Run("A11yActionRespectsDisabledAndOff", func(t *testing.T) {
		ctx, root := a11yRig(t)
		defer ctx.Free()

		holder := rasm.Init(&box.Box{}).BaseWidget()
		root.Add(holder)
		require.True(t, a11y.SetSubtree(holder, []a11y.Node{
			{ID: a11y.ID{Key: 7}, Parent: -1, Role: a11y.RoleButton, Name: "Off", Flags: a11y.Disabled},
			{ID: a11y.ID{Key: 8}, Parent: -1, Role: a11y.RoleButton, Name: "On"},
		}))

		nodes, _ := a11y.Tree(ctx, "")
		off := coretest.A11yByName(t, nodes, "Off")
		on := coretest.A11yByName(t, nodes, "On")

		heard := 0

		ctx.Tap = func(e rasm.Event) {
			if r, ok := e.(rasm.RawEvent); ok && r.Kind == rasm.EvA11yAction {
				heard++
			}
		}
		require.False(t, a11y.Action(ctx, &a11y.Request{ID: off.ID, Action: a11y.Click}))
		require.Zero(t, heard, "a disabled host node hears no action")
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: off.ID, Action: a11y.Focus}))
		require.True(t, a11y.Action(ctx, &a11y.Request{ID: on.ID, Action: a11y.Click}))

		a11y.SetWanted(ctx, false)
		require.False(
			t,
			a11y.Action(ctx, &a11y.Request{ID: on.ID, Action: a11y.Click}),
			"reader off: nothing to act on",
		)
	})
}

func TestInstall(t *testing.T) {
	ctx := rasm.NewContext(rasm.Init(&column.Column{}))

	defer ctx.Free()

	require.True(t, a11y.Install(ctx))
	require.False(t, a11y.Install(ctx))

	calls := 0

	ctx.A11y.Publisher = func([]a11y.Node, a11y.ID) { calls++ }

	_, drawErr := ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
	require.NoError(t, drawErr)
	require.Equal(t, 1, calls)
}

func a11yRig(t *testing.T) (*rasm.Context, *column.Column) {
	t.Helper()

	return coretest.A11yRig(t, &column.Column{})
}

func a11yByID(t *testing.T, nodes []a11y.Node, id a11y.ID) a11y.Node {
	t.Helper()

	for _, n := range nodes {
		if n.ID == id {
			return n
		}
	}

	t.Fatalf("no accessibility node with id %v", id)

	return a11y.Node{}
}

func (*sparseRows) A11yItem(i int, r *a11y.Node) bool {
	if i%65536 == 0 {
		r.Role = a11y.RoleButton
		r.Name = "row"
	}

	return i <= 65536
}

func (f *nestedFrame) Layout(_ *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 20, 20
}

func (f *nestedFrame) Frame() {
	f.run()
}

// a11yNoNaN makes the unbounded range comparable (NaN != NaN).
func a11yNoNaN(nodes []a11y.Node) []a11y.Node {
	out := append([]a11y.Node(nil), nodes...)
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

func a11yIndex(nodes []a11y.Node, id a11y.ID) int {
	for i := range nodes {
		if nodes[i].ID == id {
			return i
		}
	}

	return -1
}

func a11yCountID(nodes []a11y.Node, id a11y.ID) int {
	count := 0

	for i := range nodes {
		if nodes[i].ID == id {
			count++
		}
	}

	return count
}

func actionSession(t *testing.T, w rasm.Widget, width, height int) *coretest.Session {
	t.Helper()

	s := coretest.New(w, width, height)
	t.Cleanup(s.Close)
	a11y.Install(s.Ctx)
	s.Frame()

	return s
}

func clickItem(t *testing.T, s *coretest.Session, name string) *a11y.Request {
	t.Helper()

	nodes, _ := a11y.Tree(s.Ctx, "")

	return &a11y.Request{ID: coretest.A11yByName(t, nodes, name).ID, Action: a11y.Click}
}

func checkHostAction(t *testing.T, ctx *rasm.Context, id a11y.ID) {
	t.Helper()

	// the host hears a request on its own node
	var got *a11y.Request

	ctx.Tap = func(e rasm.Event) {
		if r, ok := e.(rasm.RawEvent); ok && r.Kind == rasm.EvA11yAction {
			var ok bool

			got, ok = r.Ref.(*a11y.Request)
			require.True(t, ok)
		}
	}
	require.True(t, a11y.Action(ctx, &a11y.Request{ID: id, Action: a11y.Click}))
	require.NotNil(t, got)
	require.Equal(t, uint64(8), got.ID.Key)
	require.Equal(t, a11y.Click, got.Action)
}
