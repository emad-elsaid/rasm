// SPDX-License-Identifier: GPL-3.0-or-later

// An external package adds a widget with typed constructors alone.

package rasm_test

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm/text"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/canvas"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dial"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/rangeslider"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/tabs"

	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/emad-elsaid/rasm/widgets/viewport"
	"github.com/emad-elsaid/rasm/widgets/xypad"
	"github.com/stretchr/testify/require"
)

type dot struct{ rasm.Base }

type counterButton struct {
	rasm.Base

	clicks   int
	releases int
}

type inlineButton struct {
	counterButton

	name                        string
	inits, frames, destructions int
	animate                     bool
}

type overlappingButtons struct {
	rasm.Base

	bottom, top inlineButton
}

type fixedSidebar struct {
	column.Column

	title       inlineButton
	pair        overlappingButtons
	inits       int
	onPopupBody func()
}

type missingInit struct{ column.Column }

type hoverProbe struct {
	rasm.Base

	hint *hoverProbe
}

type closingInit struct {
	rasm.Base

	ctx *rasm.Context
}

type touchButton struct {
	counterButton

	phases []int
}

type hitCounter struct {
	column.Column

	hits int
}

type touchEditor struct {
	textfield.TextField

	overlay rasm.Widget
}

func (*dot) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "plugin-dot"}
}

func (d *dot) Layout(_ *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 40, 24
}

func (d *dot) Draw(rd *rasm.Renderer) {
	rd.Fill(float32(d.X), float32(d.Y), float32(d.W), float32(d.H), color.NRGBA{255, 0, 0, 255})
}

func TestBase_Children(t *testing.T) {
	t.Run("a panel mounted during body lookup cannot take the child", func(t *testing.T) {
		w := &fixedSidebar{}
		root := &column.Column{Content: []rasm.Widget{w}}
		s := coretest.New(root, 480, 320)

		defer s.Close()

		existing := rasm.Init(&column.Column{})
		s.Ctx.Popups.Open(existing, root, nil)

		panel := &popoverpanel.PopoverPanel{Owner: &w.Base, Body: &w.title.Base}
		calls := 0

		w.onPopupBody = func() {
			calls++
			if calls == 2 {
				require.True(t, root.Add(panel))
			}
		}

		s.Ctx.Popups.Open(panel, w, nil)
		require.Equal(t, 1, s.Ctx.Popups.Len())
		require.Same(t, &existing.Base, s.Ctx.Popups.At(0))
		require.Same(t, root, panel.ParentWidget())
		require.Same(t, w, w.title.ParentWidget())
	})

	for _, kind := range []string{"fixed", "dynamic"} {
		t.Run("borrowed "+kind, func(t *testing.T) {
			w := &fixedSidebar{}
			w.Init()

			owner, body, sibling := &w.Base, &w.title, &w.pair.top
			if kind == "dynamic" {
				body, sibling = &inlineButton{}, &inlineButton{}
				body.Init()
				sibling.Init()

				owner = rasm.Init(&column.Column{Content: []rasm.Widget{body, sibling}}).BaseWidget()
			}

			body.name, sibling.name = "Body", "After"

			s := coretest.New(owner, 480, 320)

			defer s.Close()

			s.Frame()

			original := body.LayoutRect
			panel := rasm.Init(&popoverpanel.PopoverPanel{Owner: owner, Body: &body.Base})

			panel.Placement().AtX, panel.Placement().AtY = 36, 0
			s.Ctx.Popups.Open(panel, owner, nil)

			bounds := body.LayoutRect
			require.NotEqual(t, original, bounds)
			require.Same(t, body, owner.Child(0))
			require.Equal(t, 0, owner.ChildIndex(&body.Base))
			require.Equal(t, []rasm.Widget{owner.Child(1)}, slices.Collect(owner.Children()))

			draws, before := 0, body.frames

			s.Ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) {
				if n == &body.Base {
					draws++
				}
			}}
			body.animate = true
			body.RequestFrame(0)
			owner.Relayout()
			s.Frame()

			ids := 0
			nodes, _ := a11y.Tree(s.Ctx, "Window")

			for _, node := range nodes {
				if node.ID == body.Accessibility.ID(-1) {
					ids++
				}
			}

			require.Equal(t, 1, draws)
			require.Equal(t, 1, body.frames-before)
			require.Equal(t, 1, ids)
			require.Equal(t, bounds, body.LayoutRect)
			require.Equal(t, sibling.Accessibility.ID(-1), coretest.A11yByName(t, nodes, "After").ID)
			require.NotSame(t, &body.Base, rasm.Hit(owner, body.X+2, body.Y+2))

			s.Ctx.Popups.CloseAll()
			s.Frame()
			require.Equal(t, original, body.LayoutRect)
			require.Same(t, owner, body.Parent())
		})
	}
}

func TestBase_ChildBases(t *testing.T) {
	t.Run("literal roots and nested fields initialize once", func(t *testing.T) {
		w := &fixedSidebar{}
		for range 2 {
			ctx := rasm.NewContext(w)
			require.Same(t, &w.Base, ctx.Root())
			require.Same(t, w, ctx.Root().Widget())
			require.Equal(t, 1, w.inits)
			require.Same(t, &w.pair, w.pair.top.ParentWidget())
			require.Equal(t, 1, w.pair.top.inits)
			ctx.Free()
		}
	})

	t.Run("a promoted initializer cannot substitute the inner widget", func(t *testing.T) {
		w := &missingInit{}
		ctx := rasm.NewContext(w)

		defer ctx.Free()

		require.Nil(t, ctx.Root())
		require.Nil(t, w.Widget())
		require.False(t, rasm.Init(&column.Column{}).Add(w))

		w.InitFor(w)
		require.Same(t, w, w.Widget())
		require.Equal(t, "outer", w.Type())
	})

	t.Run("nested fields through base and owner", func(t *testing.T) {
		w := &fixedSidebar{}
		w.Init()

		base := rasm.InitBase(w)
		require.Same(t, w, base.Widget())

		for _, owner := range []rasm.Widget{base, w} {
			require.Equal(t, 2, owner.ChildCount())
			require.Same(t, &w.title, owner.Child(0))
			require.Same(t, &w.pair, owner.Child(1))
			require.Nil(t, owner.Child(-1))
			require.Nil(t, owner.Child(2))
		}

		top := &w.pair.top
		require.Same(t, &top.Base, base.ChildBase(1).ChildBase(1))
		require.Same(t, &w.pair, top.ParentWidget())
		require.Same(t, w, w.pair.ParentWidget())
		require.Same(t, &top.Base, w.pair.A11yChild(1))
		require.Nil(t, w.pair.A11yChild(2))
		require.Equal(t, 1, w.pair.ChildIndex(&top.Base))
		require.Equal(t, -1, base.ChildIndex(&top.Base))

		for range 2 {
			s := coretest.New(base, 240, 100)
			s.Frame()
			require.Same(t, s.Ctx, top.Ctx())
			require.Equal(t, 1, top.inits)
			require.Zero(t, top.ChildCount())
			require.Nil(t, top.Child(0))
			require.Same(t, &top.Base, coretest.FindWidget(base, func(b *rasm.Base) bool { return b == &top.Base }))
			s.Close()
		}

		require.Nil(t, top.Ctx())
		require.Same(t, &w.pair, top.ParentWidget())
	})

	t.Run("layout painting picking focus accessibility and damage", func(t *testing.T) {
		w := &fixedSidebar{Spacing: flex.NoGap}
		bottom, top := &w.pair.bottom, &w.pair.top

		top.name = "Top"

		w.Init()

		s := coretest.New(&w.Base, 240, 120)

		defer s.Close()

		var painted []rasm.Widget

		s.Ctx.Trace = &rasm.Trace{Draw: func(b *rasm.Base, _ image.Rectangle) { painted = append(painted, b.Widget()) }}

		r := s.Frame()
		width, height := rasm.Natural(&w.Base, s.Ctx.RD)
		require.InDelta(t, 4*s.Ctx.RD.LayoutUnit(), width, 0)
		require.InDelta(t, 30+s.Ctx.RD.LayoutUnit(), height, 0)
		require.Equal(t, w.title.Y+30, top.Y)
		require.Equal(t, bottom.LayoutRect, top.LayoutRect)
		require.Equal(t, []rasm.Widget{&w.title, bottom, top}, painted)
		require.Equal(t, 1, top.frames)

		x, y := top.X+3, top.Y+3
		require.Same(t, &top.Base, s.Ctx.InspectAt(x, y))
		require.Same(t, &top.Base, s.Ctx.HitAt(x, y))
		s.Click(x, y, 0)
		require.Equal(t, 1, top.clicks)
		require.Zero(t, bottom.clicks)

		bottom.Activate()
		rasm.EditNext(bottom, 1)
		require.Same(t, &top.Base, s.Focus())

		nodes, _ := a11y.Tree(s.Ctx, "Window")
		require.Equal(t, top.Accessibility.ID(-1), coretest.A11yByName(t, nodes, "Top").ID)

		old := coretest.Pixel(r, x, y)

		top.SetVisible(false)

		_, err := s.Ctx.Render(r, 240, 120, false)
		require.NoError(t, err)
		require.NotEqual(t, old, coretest.Pixel(r, x, y))
		require.Same(t, &bottom.Base, s.Ctx.HitAt(x, y))
		require.Same(t, &w.pair, top.ParentWidget())
		require.Equal(t, []rasm.Widget{bottom, top}, slices.Collect(w.pair.Children()))

		w.Free()
		require.Nil(t, s.Ctx.Root())
		require.Nil(t, s.Focus())
		require.Equal(t, 1, bottom.destructions)
		require.Equal(t, 1, top.destructions)
	})

	t.Run("promoted operations cannot change declared slots", func(t *testing.T) {
		w := &fixedSidebar{}
		w.Init()

		other := rasm.Init(&column.Column{})
		field := &w.title

		require.False(t, w.Add(other))
		require.False(t, w.AddAt(other, 0))
		require.False(t, w.Move(field, 1))
		require.Nil(t, rasm.Replace(w, field, other))
		require.False(t, other.Add(&field.Base))

		w.Remove(field)
		field.Free()
		require.Zero(t, field.destructions)
		require.Same(t, w, field.ParentWidget())
		require.Same(t, field, w.Base.Child(0))

		s := coretest.New(w, 200, 80)
		defer s.Close()

		panel := rasm.Init(&popoverpanel.PopoverPanel{Owner: &w.Base, Body: &field.Base})
		s.Ctx.Popups.Open(panel, w, nil)
		require.Same(t, panel, field.ParentWidget())
		require.Same(t, field, w.Base.Child(0))
		require.False(t, other.Add(field))
		panel.Remove(field)
		field.Free()
		require.Zero(t, field.destructions)
		require.Same(t, field, panel.Child(0))

		s.Ctx.Popups.CloseAll()
		require.Same(t, w, field.ParentWidget())
		require.Zero(t, panel.ChildCount())
	})
}

func TestContainer_Add(t *testing.T) {
	t.Run("a fixed order rejects a candidate before initializing its content", func(t *testing.T) {
		fixed := &fixedSidebar{}
		fixed.Mixed()
		fixed.Init()

		child := newDot()
		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		candidate := &column.Column{Content: []rasm.Widget{child}}

		require.False(t, fixed.Add(candidate))
		require.Nil(t, candidate.Widget())
		require.Same(t, source, child.ParentWidget())
	})

	t.Run("moving content cannot steal the owner's caption", func(t *testing.T) {
		f := rasm.Init(&frame.Frame{String: "Frame"})

		for _, owner := range []interface {
			rasm.Widget
			Add(child rasm.Widget) bool
			Move(child rasm.Widget, index int) bool
			Remove(child rasm.Widget)
		}{f, &tabs.Tabs{}, &sidebar.Sidebar{}, &timeline.Timeline{}, &canvas.Canvas{}} {
			n := rasm.InitWidget(owner)
			t.Run(n.Type(), func(t *testing.T) {
				rasm.Arrange(owner, 0, 0, 200, 80, rasm.NewRenderer())
				require.Equal(t, 1, n.ChildCount())

				caption := n.Child(0)
				a, b := &column.Column{}, rasm.Init(&column.Column{})
				require.True(t, owner.Add(a))
				require.False(t, b.Add(caption))
				require.False(t, owner.Move(caption, 0))
				require.Nil(t, rasm.Replace(owner, caption, b))
				owner.Remove(caption)
				caption.BaseWidget().Free()
				require.Same(t, owner, caption.BaseWidget().ParentWidget())

				require.Same(t, b, rasm.Replace(owner, a, b))
				require.True(t, a.Add(b))
				require.Equal(t, 1, owner.ChildCount())
				require.Same(t, caption, owner.Child(0))
			})
		}
	})

	t.Run("a transferred side tab selector gets a replacement", func(t *testing.T) {
		strip := rasm.Init(&sidetabs.Sidetabs{Tabs: []sidetabs.SideTab{{Title: "Page"}}})
		other := rasm.Init(&column.Column{})
		selector := strip.Child(1)
		require.True(t, other.Add(selector))
		rasm.Arrange(strip, 0, 0, 200, 80, rasm.NewRenderer())
		require.Equal(t, 1, strip.PageCount())
		require.NotNil(t, strip.Child(1))
		require.NotSame(t, selector, strip.Child(1))
		require.Same(t, other, selector.BaseWidget().ParentWidget())
	})

	t.Run("unavailable pages keep later tabs aligned", func(t *testing.T) {
		fixed := rasm.Init(&fixedSidebar{})

		for _, side := range []bool{false, true} {
			page := &column.Column{}

			var strip interface {
				rasm.Widget
				Titles() []string
			}

			if side {
				strip = &sidetabs.Sidetabs{
					Tabs: []sidetabs.SideTab{{Page: &fixed.title}, {Page: page, Title: "Valid"}, {Page: page}},
				}
			} else {
				strip = &tabs.Tabs{Tabs: []tabs.Tab{{Page: &fixed.title}, {Page: page, Title: "Valid"}, {Page: page}}}
			}

			rasm.InitWidget(strip)
			require.Same(t, fixed, fixed.title.ParentWidget())
			require.Same(t, page, strip.Child(0))
			require.Equal(t, []string{"Valid"}, strip.Titles())
		}
	})

	t.Run("TreeInsertion", func(t *testing.T) {
		t.Run("TreeAddMoveRemove", func(t *testing.T) {
			root := rasm.Init(&column.Column{})
			a, b, c := rasm.Init(&column.Column{}), rasm.Init(&row.Row{}), rasm.Init(&column.Column{})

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
			require.Same(t, root, c.ParentWidget())
			require.Zero(t, b.ChildCount())

			root.Remove(c)
			require.Nil(t, c.Parent())
			require.Equal(t, 2, root.ChildCount())
		})

		t.Run("TypedNilChild", func(t *testing.T) {
			var child *counterButton

			parent := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
			require.Zero(t, parent.ChildCount())
			parent.Remove(child)
			require.False(t, parent.Move(child, 0))
		})
	})

	t.Run("Reparenting", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		first := newCounterButton()
		second := newCounterButton()

		require.Equal(t, "counter", first.Type())
		require.Nil(t, first.Parent())
		require.Same(t, first, first.Widget())

		require.True(t, first.Visible() && first.Enabled())
		require.Equal(t, 1, first.Press(nil))
		require.Equal(t, 1, first.clicks)

		ctx := rasm.NewContext(root)
		defer ctx.Free()

		require.False(t, root.Add(&counterButton{}))
		require.True(t, root.Add(first))
		root.SetItem(first, flex.Item{Grow: 2})
		require.True(t, root.Add(second))
		require.Same(t, &first.Base, root.ChildBase(0))
		require.Same(t, first, root.Child(0))
		require.InDelta(t, float32(2), root.Item(first).Grow, 0)
		ctx.Configure(200, 100)
		ctx.Layout()

		require.Equal(t, 1, ctx.Press(first.X+1, first.Y+1, 0))
		ctx.Release(first.X+1, first.Y+1, 0)
		require.Equal(t, 2, first.clicks)
		require.Zero(t, second.clicks)

		row := rasm.Init(&row.Row{})
		require.True(t, root.Add(row))
		require.True(t, row.Add(first))
		require.Same(t, row.BaseWidget(), first.Parent())
		require.Same(t, row, first.ParentWidget())
		require.Same(t, first, row.Child(0))
		require.Equal(t, 2, first.clicks)
	})
}

func TestContext_StartHover(t *testing.T) {
	owner := &hoverProbe{hint: &hoverProbe{}}
	s := coretest.New(owner, 240, 100)

	defer s.Close()

	s.Motion(5, 5, 0)
	s.Ctx.StartHover(true)
	s.Frame()
	require.Same(t, owner, owner.hint.ParentWidget())
	require.Equal(t, 40, owner.hint.W)

	s.Ctx.DismissHover()
	s.Ctx.StartHover(true)
	require.Nil(t, s.Ctx.HoverLayer())
}

func TestContext_BeginModal(t *testing.T) {
	t.Run("close during tool init", func(t *testing.T) {
		ctx := rasm.NewContext(newDot())
		tool := &closingInit{ctx: ctx}
		ctx.BeginModal(tool)
		require.Nil(t, ctx.Root())
		require.Nil(t, ctx.Modal)
		require.Nil(t, tool.Parent())
	})

	tool := &inlineButton{}
	empty := rasm.NewContext(nil)
	empty.BeginModal(tool)
	require.Nil(t, empty.Modal)
	require.Zero(t, tool.inits)
	empty.Free()

	s := coretest.New(newDot(), 240, 100)
	defer s.Close()

	s.Ctx.BeginModal(tool)
	s.Frame()
	s.Click(10, 10, 0)
	require.Equal(t, 1, tool.clicks)

	s.Ctx.EndModal()
	require.Equal(t, 1, tool.destructions)
	s.Ctx.BeginModal(tool)
	require.Nil(t, s.Ctx.Modal)
	require.Equal(t, 1, tool.inits)
}

func TestContext_SetHeader(t *testing.T) {
	t.Run("close during header init", func(t *testing.T) {
		ctx := rasm.NewContext(newDot())
		header := &closingInit{ctx: ctx}
		ctx.SetHeader(header)
		require.Nil(t, ctx.Root())
		require.Nil(t, ctx.Header())
		require.Nil(t, header.Ctx())
	})

	t.Run("a freed replacement preserves the captured header", func(t *testing.T) {
		s := coretest.New(newDot(), 300, 200)
		defer s.Close()

		header, freed := newCounterButton(), newCounterButton()
		freed.Free()
		s.Ctx.SetHeader(header)
		s.Frame()
		s.Press(5, 5, 0)
		require.Same(t, &header.Base, s.Ctx.Grab)

		s.Ctx.SetHeader(freed)
		require.Same(t, &header.Base, s.Ctx.Header())
		require.Same(t, &header.Base, s.Ctx.Grab)
		s.Release(5, 5, 0)
		require.Equal(t, 1, header.releases)
	})

	t.Run("ReplaceDuringPress", func(t *testing.T) {
		ctx := rasm.NewContext(newDot())
		defer ctx.Free()

		r := gpu.NewRaster(300, 200)
		old := newCounterButton()
		ctx.SetHeader(old)

		_, drawErr := ctx.Render(r, 300, 200, true)
		require.NoError(t, drawErr)

		x, y := old.X+old.W/2, old.Y+old.H/2
		ctx.Press(x, y, 0)
		ctx.SetHeader(old)
		require.Same(t, &old.Base, ctx.Grab)

		ctx.SetHeader(newCounterButton())

		_, drawErr = ctx.Render(r, 300, 200, false)
		require.NoError(t, drawErr)
		ctx.Release(x, y, 0)
		require.Zero(t, old.releases)
		require.Nil(t, old.Ctx())
	})

	t.Run("RemoveFocusedHeader", func(t *testing.T) {
		ctx := rasm.NewContext(newDot())
		defer ctx.Free()

		field := rasm.Init(&textarea.Textarea{Text: "draft"})
		ctx.SetHeader(field)

		_, drawErr := ctx.Render(gpu.NewRaster(300, 200), 300, 200, true)
		require.NoError(t, drawErr)
		ctx.FocusNode(field)
		require.Same(t, field.BaseWidget(), ctx.Focus)
		ctx.SetHeader(nil)
		require.Nil(t, ctx.Focus)
	})

	t.Run("ExclusiveMounts", func(t *testing.T) {
		child := newDot()
		root := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		a := rasm.NewContext(root)

		defer a.Free()

		destination := rasm.Init(&column.Column{})
		b := rasm.NewContext(destination)

		defer b.Free()

		header := newDot()
		a.SetHeader(header)
		b.SetHeader(child)
		require.Nil(t, b.Header())
		a.SetHeader(root)
		require.Same(t, &header.Base, a.Header())

		for _, mounted := range []rasm.Widget{root, header, child} {
			other := rasm.NewContext(mounted)
			require.Nil(t, other.Root())
			other.Free()
			require.Same(t, a, mounted.BaseWidget().Ctx())
		}

		require.False(t, destination.Add(root))
		require.False(t, destination.Add(header))
		b.Popups.Open(header, b.Root(), nil)
		b.Popups.Open(newDot(), header, nil)
		b.BeginModal(root)
		require.Zero(t, b.Popups.Len())
		require.Nil(t, b.Modal)
		require.True(t, destination.Add(child))
		require.Same(t, b, child.Ctx())
	})

	t.Run("HeaderReplacement", func(t *testing.T) {
		root := rasm.Init(&column.Column{}).BaseWidget()
		ctx := rasm.NewContext(root)
		header := rasm.Init(&column.Column{}).BaseWidget()
		ctx.SetHeader(header)
		require.Equal(t, ctx, header.Ctx())
		require.True(t, ctx.LayoutDirty)

		other := rasm.Init(&column.Column{}).BaseWidget()
		ctx.SetHeader(other)
		require.Nil(t, header.Ctx())
		require.Equal(t, ctx, other.Ctx())
		require.Equal(t, other, ctx.Header())
	})

	t.Run("RootAndHeaderOwnership", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		header := rasm.Init(&column.Column{})
		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.SetHeader(header)
		require.Same(t, ctx, root.Ctx())
		require.Same(t, ctx, header.BaseWidget().Ctx())
		require.Same(t, root.BaseWidget(), ctx.Root())
		require.Same(t, header.BaseWidget(), ctx.Header())
	})
}

func TestBase_Invalidate(t *testing.T) {
	t.Run("WidgetOperationsAcceptConcreteWidgets", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		button := newCounterButton()
		require.True(t, root.Add(button))

		ctx := rasm.NewContext(root)

		defer ctx.Free()

		ctx.Configure(200, 100)
		ctx.Layout()

		button.Invalidate()

		ctx.LayoutDirty = false

		button.Relayout()
		require.True(t, ctx.LayoutDirty)

		textarea := rasm.Init(&textarea.Textarea{})
		require.True(t, root.Add(textarea))
		ctx.FocusNode(textarea)
		require.Same(t, textarea.BaseWidget(), ctx.Focus)
	})

	t.Run("InvalidateNilWidgetIsSafe", func(t *testing.T) {
		require.NotPanics(t, func() {
			(*rasm.Base)(nil).Invalidate()

			var button *counterButton

			rasm.BaseOf(button).Invalidate()
		})
	})
}

func TestBase_A11yInfo(t *testing.T) {
	t.Run("popup accessibility follows activation", func(t *testing.T) {
		require.False(t, rasm.Init(&enum.Enum{}).A11yInfo().Popup)
		require.True(t, rasm.Init(&swatch.Swatch{}).A11yInfo().Popup)
	})
}

func TestBase_A11yKey(t *testing.T) {
	t.Run("reader click falls back to pointer", func(t *testing.T) {
		pad := &xypad.XYPad{}
		s := coretest.New(pad, 200, 200)

		defer s.Close()

		require.True(t, a11y.Action(s.Ctx, &a11y.Request{ID: pad.Accessibility.ID(-1), Action: a11y.Click}))
		require.InDelta(t, .5, pad.XValue, .01)
	})
}

func TestBase_Has(t *testing.T) {
	cases := []struct {
		name string
		new  func() *rasm.Base
		want rasm.WidgetFlags
	}{
		{
			"textfield",
			func() *rasm.Base { return rasm.Init(&textfield.TextField{}).BaseWidget() },
			rasm.FlagTextInput | rasm.FlagTabStop,
		},
		{
			"search",
			func() *rasm.Base { return rasm.Init(&search.Search{}).BaseWidget() },
			rasm.FlagTextInput | rasm.FlagTabStop,
		},
		{
			"textarea",
			func() *rasm.Base { return rasm.Init(&textarea.Textarea{}).BaseWidget() },
			rasm.FlagMultilineInput,
		},
		{
			"number",
			func() *rasm.Base { return rasm.Init(&number.Number{}).BaseWidget() },
			rasm.FlagTextInput | rasm.FlagTabStop,
		},
		{
			"slider",
			func() *rasm.Base { return rasm.Init(&slider.Slider{}).BaseWidget() },
			rasm.FlagTabStop,
		},
		{
			"dropdown",
			func() *rasm.Base { return rasm.Init(&dropdown.Dropdown{}).BaseWidget() },
			rasm.FlagPopupOwner,
		},
		{
			"menubutton",
			func() *rasm.Base { return rasm.Init(&menubutton.Menubutton{}).BaseWidget() },
			rasm.FlagPopupOwner,
		},
		{"popover", func() *rasm.Base { return rasm.Init(&popover.Popover{}).BaseWidget() }, rasm.FlagPopupOwner},
		{"canvas", func() *rasm.Base { return rasm.Init(&canvas.Canvas{}).BaseWidget() }, rasm.FlagTouchRightEdge},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := c.new()
			require.True(t, n.Has(c.want))
			require.Equal(t, c.want, n.Meta.Flags&c.want)
		})
	}
}

func TestContext_PreservesFocus(t *testing.T) {
	for _, tc := range []struct{ action, effect, phase string }{
		{"press", "returns borrowed target", "Placement"},
		{"context menu", "returns borrowed target", "Placement"},
		{"TakeFocus", "returns borrowed target", "Placement"},
		{"press", "returns borrowed target", "OnChange"},
		{"context menu", "returns borrowed target", "OnChange"},
		{"press", "opens modal", "Placement"},
		{"context menu", "opens modal", "Placement"},
		{"TakeFocus", "opens modal", "Placement"},
		{"press", "opens modal", "OnChange"},
		{"context menu", "opens modal", "OnChange"},
		{"TakeFocus", "opens modal", "OnChange"},
	} {
		t.Run(tc.action+" "+tc.effect+" during "+tc.phase, func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{})
			button := newCounterButton()
			owner := rasm.Init(&column.Column{Content: []rasm.Widget{editor, button}})
			s := coretest.New(owner, 400, 300)

			defer s.Close()

			s.Ctx.FocusNode(editor)
			s.Key("x", "x", 0)

			parent := &popupProbe{}
			rasm.InitBase(parent)
			s.Ctx.Popups.Open(parent, owner, nil)

			panel := rasm.Init(&popoverpanel.PopoverPanel{Owner: &owner.Base, Body: &button.Base})

			panel.Placement().AtX, panel.Placement().AtY = 20, 50
			s.Ctx.Popups.Open(panel, owner, parent)
			s.Frame()

			x, y := button.X+button.W/2, button.Y+button.H/2
			require.Same(t, &button.Base, s.Ctx.HitAt(x, y))

			trigger := s.Ctx.Popups.CloseAll
			expectedParent := &owner.Base

			if tc.effect == "opens modal" {
				trigger = func() { s.Ctx.BeginModal(newDot()) }
				expectedParent = &panel.Base
			}

			if tc.phase == "OnChange" {
				editor.OnChange = func(string) { trigger() }
			} else {
				parent.placement = func() *rasm.PopupPlacement {
					trigger()

					return nil
				}
			}

			rasm.BindEvent(s.Ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) {
				button.clicks++
			})

			switch tc.action {
			case "TakeFocus":
				require.False(t, s.Ctx.TakeFocus(button))
			case "context menu":
				require.Equal(t, 1, s.Ctx.ContextMenu(x, y, 0))
			default:
				require.Equal(t, 1, s.Press(x, y, 0))
			}

			require.Equal(t, tc.effect == "opens modal", s.Ctx.Modal != nil)
			require.Same(t, expectedParent, button.Parent())
			require.Same(t, &button.Base, s.Ctx.HitAt(x, y))
			require.Zero(t, button.clicks)
			require.Nil(t, s.Ctx.Grab)

			if tc.phase == "OnChange" {
				require.Equal(t, "x", editor.Text)
				require.Nil(t, s.Focus())
			} else {
				require.Empty(t, editor.Text)
				require.Same(t, &editor.Base, s.Focus())
				require.Equal(t, "x", editor.Edit.Text)
			}
		})
	}

	for _, action := range []string{"press", "context menu"} {
		t.Run(action+" without popups", func(t *testing.T) {
			root := &hitCounter{}
			root.InitFor(root)

			beforeCommit := 0
			editor := rasm.Init(&textfield.TextField{OnChange: func(string) {
				beforeCommit = root.hits
			}})
			root.Add(editor)

			s := coretest.New(root, 400, 300)
			defer s.Close()

			s.Ctx.FocusNode(editor)
			s.Key("x", "x", 0)

			root.hits = 0

			if action == "press" {
				s.Press(20, 20, 0)
				require.Equal(t, 1, beforeCommit)
				require.Equal(t, 2, root.hits)
			} else {
				s.Ctx.ContextMenu(20, 20, 0)
				require.Equal(t, 2, beforeCommit)
				require.Equal(t, 4, root.hits)
			}

			require.Equal(t, "x", editor.Text)
		})

		t.Run(action+" dismisses popup during placement", func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{})
			s := coretest.New(editor, 400, 300)

			defer s.Close()

			s.Ctx.FocusNode(editor)
			s.Key("x", "x", 0)

			popup := &popupProbe{}
			rasm.InitBase(popup)

			popup.Meta.Flags |= rasm.FlagInteractive
			s.Ctx.Popups.Open(popup, editor, nil)
			s.Frame()
			require.Same(t, &popup.Base, s.Ctx.HitAt(20, 20))

			popup.placement = func() *rasm.PopupPlacement {
				s.Ctx.Popups.CloseAll()

				return &rasm.PopupPlacement{CaptureKeys: true}
			}

			click := s.Press
			if action == "context menu" {
				click = s.Ctx.ContextMenu
			}

			require.Equal(t, 1, click(20, 20, 0))
			require.Zero(t, s.Ctx.Popups.Len())
			require.Nil(t, s.Ctx.Grab)
			require.Empty(t, editor.Text)
			require.Same(t, &editor.Base, s.Focus())
			require.Equal(t, "x", editor.Edit.Text)
		})
	}
}

func TestContext_CanFocus(t *testing.T) {
	for _, phase := range []string{"before placement", "during placement"} {
		t.Run("capturing popup with modal opened "+phase, func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{})
			s := coretest.New(editor, 400, 300)

			defer s.Close()

			s.Ctx.FocusNode(editor)
			s.Key("x", "x", 0)

			popup := &popupProbe{}
			rasm.InitBase(popup)
			s.Ctx.Popups.Open(popup, editor, nil)

			tool := newDot()
			if phase == "before placement" {
				s.Ctx.BeginModal(tool)
			}

			popup.placement = func() *rasm.PopupPlacement {
				if phase == "during placement" {
					s.Ctx.BeginModal(tool)
				}

				return &rasm.PopupPlacement{CaptureKeys: true}
			}

			taken := s.Ctx.TakeFocus(popup)
			require.Same(t, &tool.Base, s.Ctx.Modal)
			require.Empty(t, editor.Text)
			require.False(t, taken)
			require.Same(t, &editor.Base, s.Focus())
			require.Equal(t, "x", editor.Edit.Text)
		})
	}

	t.Run("placement redirects focus after commit", func(t *testing.T) {
		editor := rasm.Init(&textfield.TextField{})
		redirect := rasm.Init(&textfield.TextField{Text: "keep"})
		s := coretest.New(&column.Column{Content: []rasm.Widget{editor, redirect}}, 400, 300)

		defer s.Close()

		s.Ctx.FocusNode(editor)
		s.Key("x", "x", 0)

		target := &popupProbe{}
		rasm.InitBase(target)
		s.Ctx.Popups.Open(target, s.Ctx.Root(), nil)

		editor.OnChange = func(string) {
			target.placement = func() *rasm.PopupPlacement {
				s.Ctx.FocusNode(redirect)

				return nil
			}
		}

		require.False(t, s.Ctx.TakeFocus(target))
		require.Equal(t, "x", editor.Text)
		require.Same(t, &redirect.Base, s.Focus())
		require.Equal(t, "keep", redirect.Edit.Text)
	})

	for _, tc := range []struct {
		scope                 string
		captures, afterCommit bool
	}{
		{"child", true, false},
		{"stack", true, false},
		{"deeper", true, false},
		{"noncapturing", false, false},
		{"noncapturing after commit", false, true},
	} {
		t.Run(tc.scope+" replacement borrows the same body", func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{})
			field := rasm.Init(&textfield.TextField{})
			owner := rasm.Init(&column.Column{Content: []rasm.Widget{field}})
			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{editor, owner}}), 400, 300)

			defer s.Close()

			s.Ctx.FocusNode(editor)
			s.Key("x", "x", 0)

			parent := &popupProbe{}
			rasm.InitBase(parent)
			s.Ctx.Popups.Open(parent, owner, nil)
			s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &owner.Base, Body: &field.Base}, owner, parent)

			replacement := rasm.Init(&popoverpanel.PopoverPanel{Owner: &owner.Base, Body: &field.Base})

			replacement.Placement().CaptureKeys = tc.captures

			replace := func() *rasm.PopupPlacement {
				parent.placement = nil

				var keep rasm.Widget = parent

				switch tc.scope {
				case "stack":
					keep = nil

					s.Ctx.Popups.CloseAll()
				case "deeper":
					keep = newDot()
					s.Ctx.Popups.Open(keep, owner, parent)
				default:
					s.Ctx.Popups.CloseAfter(parent)
				}

				s.Ctx.Popups.Open(replacement, owner, keep)

				return nil
			}

			if tc.afterCommit {
				editor.OnChange = func(string) { parent.placement = replace }
			} else {
				parent.placement = replace
			}

			taken := s.Ctx.TakeFocus(field)
			require.Same(t, &replacement.Base, field.Parent())
			require.False(t, taken)

			if tc.afterCommit {
				require.Equal(t, "x", editor.Text)
				require.Nil(t, s.Focus())

				return
			}

			require.Empty(t, editor.Text)
			require.Same(t, &editor.Base, s.Focus())
			require.Equal(t, "x", editor.Edit.Text)
		})
	}
}

func TestContext_TakeFocus(t *testing.T) {
	t.Run("committing the edit returns the borrowed field", func(t *testing.T) {
		editor := rasm.Init(&textfield.TextField{})
		field := rasm.Init(&textfield.TextField{})
		owner := rasm.Init(&column.Column{Content: []rasm.Widget{editor, field}})
		s := coretest.New(owner, 400, 300)

		defer s.Close()

		s.Ctx.FocusNode(editor)
		s.Key("x", "x", 0)
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &owner.Base, Body: &field.Base}, owner, nil)
		require.Same(t, s.Ctx.Popups.At(0), field.Parent())

		editor.OnChange = func(string) { s.Ctx.Popups.CloseAll() }

		taken := s.Ctx.TakeFocus(field)

		require.Equal(t, "x", editor.Text)
		require.Same(t, &owner.Base, field.Parent())
		require.False(t, taken)
		require.Nil(t, s.Focus())
	})

	t.Run("placement opens first capturing child", func(t *testing.T) {
		editor := rasm.Init(&textfield.TextField{})
		s := coretest.New(editor, 400, 300)

		defer s.Close()

		s.Ctx.FocusNode(editor)
		s.Key("x", "x", 0)

		field := rasm.Init(&textfield.TextField{})
		parent := &popupProbe{}

		var children rasm.Container

		rasm.InitBase(parent, children.Component())
		require.True(t, children.Add(field))
		s.Ctx.Popups.Open(parent, editor, nil)
		require.Equal(t, 1, s.Ctx.Popups.Len())
		require.Same(t, &parent.Base, field.Parent())

		child := rasm.Init(&popoverpanel.PopoverPanel{Owner: &parent.Base, Body: &field.Base})

		child.Placement().CaptureKeys = true

		parent.placement = func() *rasm.PopupPlacement {
			parent.placement = nil
			s.Ctx.Popups.Open(child, parent, parent)

			return nil
		}

		taken := s.Ctx.TakeFocus(field)
		require.Same(t, &parent.Base, s.Ctx.Popups.At(0))
		require.Same(t, &child.Base, s.Ctx.Popups.At(1))
		require.Same(t, &child.Base, field.Parent())
		require.False(t, taken)
		require.Empty(t, editor.Text)
		require.Same(t, &editor.Base, s.Focus())
		require.Equal(t, "x", editor.Edit.Text)
	})

	for _, state := range []string{"disabled", "hidden"} {
		t.Run(state+" popup skips placement", func(t *testing.T) {
			s := coretest.New(newDot(), 400, 300)
			defer s.Close()

			target := &popupProbe{}
			rasm.InitBase(target)
			s.Ctx.Popups.Open(target, s.Ctx.Root(), nil)
			target.SetEnabled(state != "disabled")
			target.SetVisible(state != "hidden")

			target.placement = func() *rasm.PopupPlacement {
				s.Ctx.Popups.CloseAll()

				return nil
			}

			require.False(t, s.Ctx.TakeFocus(target))
			require.Equal(t, 1, s.Ctx.Popups.Len())
		})
	}

	t.Run("placement dismisses focus target", func(t *testing.T) {
		s := coretest.New(newDot(), 400, 300)
		defer s.Close()

		target := &popupProbe{}
		rasm.InitBase(target)
		s.Ctx.Popups.Open(target, s.Ctx.Root(), nil)

		target.placement = func() *rasm.PopupPlacement {
			s.Ctx.Popups.CloseAll()

			return nil
		}

		taken := s.Ctx.TakeFocus(target)
		require.Zero(t, s.Ctx.Popups.Len())
		require.False(t, taken)
		require.Nil(t, s.Focus())
	})

	t.Run("context click respects redirected focus", func(t *testing.T) {
		a := rasm.Init(&textfield.TextField{})
		b := rasm.Init(&textfield.TextField{})
		c := rasm.Init(&textfield.TextField{})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{a, b, c}}), 320, 180)

		defer s.Close()

		menu.Bind(s.Ctx)

		a.BeforeChange = func() { s.Ctx.FocusNode(c) }

		s.Ctx.FocusNode(a)
		s.Key("x", "x", 0)
		s.Ctx.ContextMenu(b.X+5, b.Y+5, 0)
		require.Same(t, &c.Base, s.Focus())
		require.Zero(t, s.Ctx.Popups.Len())
	})

	t.Run("rejected textarea press cannot start a selection", func(t *testing.T) {
		field := rasm.Init(&textfield.TextField{})
		area := rasm.Init(&textarea.Textarea{Text: "one two three"})
		panel := rasm.Init(&popover.Popover{String: "Edit", Content: []rasm.Widget{area}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{field, panel}}), 480, 320)

		defer s.Close()

		s.Ctx.FocusNode(field)
		panel.Press(&input.Event{})

		rasm.PopupPlaceOf(s.Ctx.Popups.At(0)).CaptureKeys = true
		s.Frame()

		x, y := area.X+10, area.Y+10
		require.Same(t, &area.Base, s.Ctx.HitAt(x, y))
		s.Press(x, y, 0)
		s.Motion(x+40, y, input.Button1)
		s.Release(x+40, y, 0)
		require.False(t, area.HasSelection())

		s.Click(x, y, 0)
		s.Click(x, y, 0)
		require.False(t, area.HasSelection())
		require.Same(t, &field.Base, s.Focus())
	})

	for _, action := range []string{
		"redirect focus", "redirect IME commit", "replace contact",
		"hide target", "disable target", "hide parent", "disable parent",
	} {
		t.Run("raw touch/"+action, func(t *testing.T) {
			target := &touchButton{}
			rasm.InitBase(target)

			parent := rasm.Init(&column.Column{Content: []rasm.Widget{target}})
			other := rasm.Init(&textfield.TextField{})

			var s *coretest.Session

			editor := rasm.Init(&textfield.TextField{
				OnChange: func(string) {
					switch action {
					case "redirect focus", "redirect IME commit":
						s.Ctx.FocusNode(other)
					case "replace contact":
						s.Touch(1, input.TouchDown, 10, 10, 0)
					case "hide target":
						target.SetVisible(false)
					case "disable target":
						target.SetEnabled(false)
					case "hide parent":
						parent.SetVisible(false)
					case "disable parent":
						parent.SetEnabled(false)
					}
				},
			})

			s = coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{parent, editor, other}}), 300, 200)

			defer s.Close()

			s.Frame()
			s.Ctx.FocusNode(editor)

			if action == "redirect IME commit" {
				editor.SetLive(true)
				s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
				s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "x"})
			} else {
				s.Key("x", "x", 0)
			}

			require.Zero(t, s.Touch(1, input.TouchDown, 10, 10, 0))
			s.Touch(1, input.TouchMove, 20, 10, 0)
			s.Touch(1, input.TouchUp, 20, 10, 0)
			require.Equal(t, "x", editor.Text)

			switch action {
			case "replace contact":
				require.Equal(t, []int{input.TouchDown, input.TouchMove, input.TouchUp}, target.phases)
			case "redirect focus", "redirect IME commit":
				require.Same(t, &other.Base, s.Focus())
				require.Empty(t, target.phases)
			default:
				require.Nil(t, s.Focus())
				require.Empty(t, target.phases)
			}
		})
	}

	for _, name := range []string{"ordinary", "capturing"} {
		t.Run("nested popover/"+name, func(t *testing.T) {
			capture := name == "capturing"
			editor := rasm.Init(&textfield.TextField{})
			field := rasm.Init(&textfield.TextField{})
			inner := rasm.Init(&popover.Popover{String: "Inner", Content: []rasm.Widget{field}})
			outer := rasm.Init(&popover.Popover{String: "Outer", Content: []rasm.Widget{inner}})
			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{editor, outer}}), 400, 300)

			defer s.Close()

			s.Frame()
			s.Ctx.FocusNode(editor)
			s.Key("x", "x", 0)
			outer.Press(&input.Event{})

			rasm.PopupPlaceOf(s.Ctx.Popups.At(0)).CaptureKeys = capture

			inner.Press(&input.Event{})
			s.Frame()
			require.Equal(t, 2, s.Ctx.Popups.Len())

			x, y := field.X+field.W/2, field.Y+field.H/2
			require.Same(t, &field.Base, s.Ctx.HitAt(x, y))
			s.Click(x, y, 0)
			s.Key("y", "y", 0)

			if capture {
				require.Same(t, &editor.Base, s.Focus())
				require.Empty(t, editor.Text)
				require.Equal(t, "x", editor.Edit.Text)
				require.Nil(t, field.Edit)
			} else {
				require.Same(t, &field.Base, s.Focus())
				require.Equal(t, "x", editor.Text)
				require.Equal(t, "y", field.Edit.Text)
			}
		})
	}
}

func TestContext_KeyTarget(t *testing.T) {
	t.Run("collapsed panel keeps header controls interactive", func(t *testing.T) {
		field := &textfield.TextField{}
		box := rasm.Init(&checkbox.Checkbox{})

		box.Meta.Flags |= rasm.FlagTabStop

		group := &panel.Panel{Collapsed: true, Header: []rasm.Widget{box}, Content: []rasm.Widget{&dial.Dial{}}}
		s := coretest.New(&column.Column{Content: []rasm.Widget{field, group}}, 400, 180)

		defer s.Close()

		field.Activate()
		s.Key("", "Tab", 0)
		require.Same(t, &box.Base, s.Focus())
		s.Key("", "Return", 0)
		s.Key("", "c", input.Ctrl)
		require.Equal(t, "True", s.Clipboard())

		s.SetClipboard("False")
		s.Key("", "v", input.Ctrl)
		require.Zero(t, box.Value)
		require.True(t, group.IsCollapsed())
	})

	t.Run("collapsed panel blocks activation before layout", func(t *testing.T) {
		box := &checkbox.Checkbox{}
		group := &panel.Panel{Content: []rasm.Widget{box}}
		s := coretest.New(group, 300, 120)

		defer s.Close()

		require.True(t, s.Ctx.TakeFocus(box))
		box.SetEvents(true)

		s.Ctx.Hover = &box.Base
		s.Ctx.Tap = func(e rasm.Event) {
			if key, ok := e.(rasm.KeyEvent); ok && key.N == &box.Base {
				t.Fatal("collapsed checkbox received a key")
			}
		}

		group.SetCollapsed(true)
		s.Ctx.Key("", "Return", 0)
		require.Zero(t, box.Value)
	})
}

func TestContext_FocusedKey(t *testing.T) {
	t.Run("focused popup sees Escape once", func(t *testing.T) {
		s := coretest.New(newDot(), 300, 180)
		defer s.Close()

		popup := &popupProbe{}
		rasm.InitBase(popup)

		popup.Meta.Flags |= rasm.FlagTabStop

		s.Ctx.Popups.Open(popup, s.Ctx.Root(), nil)
		require.True(t, s.Ctx.TakeFocus(popup))
		s.Key("", "Escape", 0)
		require.Equal(t, 1, popup.keys)
		require.Zero(t, s.Ctx.Popups.Len())
	})

	t.Run("Tab stop keeps value actions without a key handler", func(t *testing.T) {
		field := &textfield.TextField{}
		box := rasm.Init(&checkbox.Checkbox{})

		box.Meta.Flags |= rasm.FlagTabStop

		s := coretest.New(&column.Column{Content: []rasm.Widget{field, box}}, 300, 120)

		defer s.Close()

		field.Activate()
		s.Key("", "Tab", 0)
		require.Same(t, &box.Base, s.Focus())
		require.Equal(t, 1, s.Key("", "Return", 0))
		require.Equal(t, 1, s.Key("", "c", input.Ctrl))
		require.Equal(t, "True", s.Clipboard())
		require.Equal(t, 1, s.Key("", "BackSpace", 0))
		require.Zero(t, box.Value)
	})
	t.Run("only non-editing controls pass shortcuts to the window", func(t *testing.T) {
		field, knob := &textfield.TextField{}, &dial.Dial{}
		group := &panel.Panel{Content: []rasm.Widget{field, knob}}
		s := coretest.New(group, 300, 180)

		defer s.Close()

		saved := 0

		s.Ctx.Bind("Ctrl+S", func() { saved++ })
		field.Activate()
		s.Key("", "s", input.Ctrl)
		require.Zero(t, saved)

		s.Key("", "Tab", 0)
		require.Same(t, &knob.Base, s.Focus())
		s.Key("", "s", input.Ctrl)
		require.Equal(t, 1, saved)

		s.Key("", "space", 0)
		require.False(t, group.IsCollapsed())
	})
	t.Run("clipboard callback collapses the parent", func(t *testing.T) {
		knob := &dial.Dial{Value: .25}
		group := &panel.Panel{Content: []rasm.Widget{knob}}
		s := coretest.New(group, 300, 180)

		defer s.Close()

		require.True(t, s.Ctx.TakeFocus(knob))
		s.Ctx.SetHost(rasm.HostFuncs{ClipGetFunc: func() (string, bool) {
			group.SetCollapsed(true)

			return "0.75", true
		}})
		s.Key("", "v", input.Ctrl)
		require.True(t, group.IsCollapsed())
		require.Same(t, &knob.Base, s.Focus())
		require.InDelta(t, .25, knob.Value, 0)
	})
}

func TestContext_InKey(t *testing.T) {
	t.Run("placement closes context before modal routing", func(t *testing.T) {
		s := coretest.New(newDot(), 300, 100)
		defer s.Close()

		popup := &popupProbe{}
		rasm.InitBase(popup)
		s.Ctx.Popups.Open(popup, s.Ctx.Root(), nil)

		popup.placement = func() *rasm.PopupPlacement {
			s.Close()

			return &rasm.PopupPlacement{CaptureKeys: true}
		}

		s.Key("", "Escape", 0)
		require.Nil(t, s.Ctx.Root())
		require.Zero(t, popup.keys)
	})

	t.Run("Escape cancels a drag when placement moves focus", func(t *testing.T) {
		num := rasm.Init(&number.Number{Value: 10})
		editor := rasm.Init(&textfield.TextField{Text: "keep"})
		s := coretest.New(&column.Column{Content: []rasm.Widget{num, editor}}, 300, 100)

		defer s.Close()

		s.Press(150, 10, 0)
		s.Motion(190, 10, input.Button1)
		require.Greater(t, num.Value, 10.0)

		popup := &popupProbe{}
		rasm.InitBase(popup)
		s.Ctx.Popups.Open(popup, s.Ctx.Root(), nil)

		popup.placement = func() *rasm.PopupPlacement {
			s.Ctx.FocusNode(editor)

			return nil
		}

		s.Key("", "Escape", 0)
		require.Same(t, &editor.Base, s.Focus())
		require.InDelta(t, 10, num.Value, 0)
	})

	for _, tc := range []struct{ key, mode string }{
		{"Ctrl+S", "noncapturing"},
		{"Escape", "noncapturing"},
		{"Ctrl+S", "capturing"},
		{"Escape", "capturing"},
	} {
		t.Run("placement opens a modal and moves focus "+tc.mode+" "+tc.key, func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{Text: "keep"})
			s := coretest.New(editor, 400, 300)

			defer s.Close()

			popup := &popupProbe{}
			rasm.InitBase(popup)
			s.Ctx.Popups.Open(popup, editor, nil)

			tool := newDot()
			saved := false

			s.Ctx.Bind("ctrl+s", func() { saved = true })

			popup.placement = func() *rasm.PopupPlacement {
				s.Ctx.BeginModal(tool)
				s.Ctx.FocusNode(editor)

				return &rasm.PopupPlacement{CaptureKeys: tc.mode == "capturing"}
			}

			mods, sym := input.ParseCombo(tc.key)
			handled := s.Key("", sym, mods)
			require.Same(t, &editor.Base, s.Focus())
			require.False(t, saved)
			require.Equal(t, tc.key == "Escape", s.Ctx.Modal == nil)
			require.Same(t, &popup.Base, s.Ctx.Popups.At(0))
			require.Zero(t, popup.keys)
			require.Equal(t, 1, handled)
		})
	}

	for _, key := range []string{"Ctrl+X", "Delete"} {
		t.Run("placement returns and refocuses the borrowed editor "+key, func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{Text: "keep"})
			owner := rasm.Init(&column.Column{Content: []rasm.Widget{editor}})
			s := coretest.New(owner, 400, 300)

			defer s.Close()

			parent := &popupProbe{}
			rasm.InitBase(parent)
			s.Ctx.Popups.Open(parent, owner, nil)
			s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &owner.Base, Body: &editor.Base}, owner, parent)
			s.Ctx.FocusNode(editor)
			require.Same(t, &editor.Base, s.Focus())
			require.Same(t, s.Ctx.Popups.At(1), editor.Parent())

			parent.placement = func() *rasm.PopupPlacement {
				s.Ctx.Popups.CloseAll()
				s.Ctx.FocusNode(editor)

				return nil
			}

			mods, sym := input.ParseCombo(key)
			s.Key("", sym, mods)
			require.Same(t, &owner.Base, editor.Parent())
			require.Same(t, &editor.Base, s.Focus())
			require.Equal(t, "keep", editor.Edit.Text)
			s.Key("", sym, mods)
			require.Empty(t, editor.Edit.Text)
		})
	}

	for _, tc := range []struct{ target, key, afterRepeat string }{
		{"popup", "Ctrl+X", ""},
		{"popup", "Delete", ""},
		{"root", "Ctrl+X", ""},
		{"root", "Delete", ""},
		{"root", "Ctrl+S", "keep"},
	} {
		t.Run("host transfers focus during menu dismissal "+tc.target+" "+tc.key, func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{Text: "draft"})
			replacement := rasm.Init(&textfield.TextField{Text: "keep"})

			var root rasm.Widget = editor

			if tc.target == "root" {
				root = &column.Column{Content: []rasm.Widget{editor, replacement}}
			}

			s := coretest.New(root, 400, 300)

			defer s.Close()

			s.Ctx.FocusNode(editor)

			menu := newDot()

			rasm.BindEvent(s.Ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) {
				s.Ctx.Popups.Open(menu, editor, nil)
			})
			s.Ctx.ContextMenu(10, 10, 0)
			require.Same(t, &menu.Base, s.Ctx.Popups.At(0))

			saved := false

			s.Ctx.Bind("ctrl+s", func() { saved = true })

			host := s.Ctx.Host
			s.Ctx.SetHost(rasm.HostFuncs{RequestFunc: func() {
				if menu.Parent() != nil {
					return
				}

				s.Ctx.SetHost(host)

				if tc.target == "popup" {
					s.Ctx.Popups.Open(replacement, editor, nil)
				}

				s.Ctx.FocusNode(replacement)
			}})

			mods, sym := input.ParseCombo(tc.key)
			s.Key("", sym, mods)
			require.Same(t, &replacement.Base, s.Ctx.Focus)
			require.Equal(t, "keep", replacement.Edit.Text)

			require.Equal(t, tc.key == "Ctrl+S", saved)

			s.Key("", sym, mods)
			require.Equal(t, tc.afterRepeat, replacement.Edit.Text)
		})
	}

	for _, key := range []string{"Ctrl+S", "x"} {
		t.Run("focused parent survives child replacement "+key, func(t *testing.T) {
			s := coretest.New(newDot(), 400, 300)
			defer s.Close()

			editor := rasm.Init(&textfield.TextField{})
			parent := rasm.Init(&column.Column{Content: []rasm.Widget{editor}})
			child := &popupProbe{}
			rasm.InitBase(child)
			s.Ctx.Popups.Open(parent, s.Ctx.Root(), nil)
			s.Ctx.FocusNode(editor)
			s.Ctx.Popups.Open(child, parent, parent)

			replacement := newDot()

			child.placement = func() *rasm.PopupPlacement {
				s.Ctx.Popups.Open(replacement, parent, parent)

				return nil
			}

			if key == "Ctrl+S" {
				editor.SetEvents(true)

				taken := false

				s.Ctx.Tap = func(e rasm.Event) {
					if ev, ok := e.(rasm.KeyEvent); ok && ev.N == &editor.Base {
						taken = true

						s.Ctx.KeyTaken()
					}
				}
				s.Key("", "s", input.Ctrl)
				require.True(t, taken)
			} else {
				s.Key("x", "x", 0)
				require.Equal(t, "x", editor.Edit.Text)
			}

			require.Same(t, &editor.Base, s.Ctx.Focus)
			require.Same(t, &replacement.Base, s.Ctx.Popups.At(1))
		})
	}
}

func TestContext_DispatchKeyBinding(t *testing.T) {
	for _, action := range []string{"opens modal", "closes context"} {
		t.Run("menu dismissal "+action, func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{})
			s := coretest.New(editor, 400, 300)

			defer s.Close()

			s.Ctx.FocusNode(editor)

			menu := newDot()

			rasm.BindEvent(s.Ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) {
				s.Ctx.Popups.Open(menu, editor, nil)
			})
			s.Ctx.ContextMenu(10, 10, 0)
			require.Same(t, &menu.Base, s.Ctx.Popups.At(0))

			editor.SetEvents(true)

			s.Ctx.Tap = func(e rasm.Event) {
				if key, ok := e.(rasm.KeyEvent); ok && key.N == &editor.Base {
					t.Fatal("dismissal shortcut reached the editor")
				}
			}

			tool := newDot()
			host := s.Ctx.Host
			s.Ctx.SetHost(rasm.HostFuncs{RequestFunc: func() {
				if menu.Parent() != nil {
					return
				}

				s.Ctx.SetHost(host)

				if action == "closes context" {
					s.Close()

					return
				}

				s.Ctx.BeginModal(tool)
			}})
			s.Key("", "s", input.Ctrl)
			require.Zero(t, s.Ctx.Popups.Len())

			if action == "closes context" {
				require.Nil(t, s.Ctx.Root())
			} else {
				require.Same(t, &tool.Base, s.Ctx.Modal)
				require.Same(t, &editor.Base, s.Focus())
			}
		})
	}
}

func TestContext_ModalKey(t *testing.T) {
	for _, action := range []string{"stays open", "closes itself", "closes context"} {
		t.Run("declining child "+action, func(t *testing.T) {
			s := coretest.New(newDot(), 400, 300)
			defer s.Close()

			parent := &popupProbe{}
			rasm.InitBase(parent)
			s.Ctx.Popups.Open(parent, s.Ctx.Root(), nil)

			tool := &inlineButton{}

			parent.placement = func() *rasm.PopupPlacement {
				return &rasm.PopupPlacement{CaptureKeys: true}
			}

			child := &viewport.Viewport{OnKey: func(*input.Event) int {
				if action == "closes context" {
					s.Close()

					return 0
				}

				if action == "closes itself" {
					s.Ctx.Popups.CloseAfter(parent)
				}

				s.Ctx.BeginModal(tool)

				parent.placement = func() *rasm.PopupPlacement {
					t.Fatal("rechecked placement behind the modal")

					return nil
				}

				return 0
			}}
			s.Ctx.Popups.Open(child, parent, parent)

			handled := s.Key("", "Escape", 0)
			if action == "closes context" {
				require.Nil(t, s.Ctx.Root())

				return
			}

			require.Equal(t, 1, handled)
			require.Nil(t, s.Ctx.Modal)
			require.Equal(t, 1, tool.destructions)
			require.Same(t, &parent.Base, s.Ctx.Popups.At(0))
			require.Equal(t, action == "stays open", s.Ctx.Popups.At(1) == &child.Base)
		})
	}

	for _, action := range []string{"declines", "handles", "closes context on recheck"} {
		t.Run("child "+action+" Escape before modal", func(t *testing.T) {
			s := coretest.New(newDot(), 400, 300)
			defer s.Close()

			parent := &popupProbe{}
			rasm.InitBase(parent)
			s.Ctx.Popups.Open(parent, s.Ctx.Root(), nil)

			capture := &rasm.PopupPlacement{CaptureKeys: true}
			tool := &inlineButton{}

			parent.placement = func() *rasm.PopupPlacement { return capture }

			child := &viewport.Viewport{OnKey: func(*input.Event) int {
				s.Ctx.Popups.CloseAfter(parent)

				if action == "handles" {
					s.Ctx.BeginModal(tool)

					return 1
				}

				parent.placement = func() *rasm.PopupPlacement {
					if action == "closes context on recheck" {
						s.Close()

						return capture
					}

					s.Ctx.BeginModal(tool)

					return capture
				}

				return 0
			}}
			s.Ctx.Popups.Open(child, parent, parent)

			handled := s.Key("", "Escape", 0)

			if action == "closes context on recheck" {
				require.Nil(t, s.Ctx.Root())
				require.Zero(t, tool.inits)

				return
			}

			require.Equal(t, 1, s.Ctx.Popups.Len())
			require.Same(t, &parent.Base, s.Ctx.Popups.At(0))
			require.Equal(t, 1, tool.inits)
			require.Equal(t, action == "handles", s.Ctx.Modal == &tool.Base)
			require.Equal(t, 1, handled)
		})
	}
}

func TestPopupStack_CapturesKeys(t *testing.T) {
	for _, phase := range []string{"initial scan", "after decline"} {
		t.Run("modal stops "+phase, func(t *testing.T) {
			s := coretest.New(newDot(), 400, 300)
			defer s.Close()

			parent, child := &popupProbe{}, &popupProbe{}
			rasm.InitBase(parent)
			rasm.InitBase(child)
			s.Ctx.Popups.Open(parent, s.Ctx.Root(), nil)
			s.Ctx.Popups.Open(child, parent, parent)

			tool := &inlineButton{}

			parent.placement = func() *rasm.PopupPlacement {
				if s.Ctx.Popups.Len() == 3 {
					return &rasm.PopupPlacement{CaptureKeys: true}
				}

				s.Ctx.BeginModal(tool)

				return nil
			}
			child.placement = func() *rasm.PopupPlacement {
				t.Fatal("child placement ran behind the modal")

				return nil
			}

			if phase == "after decline" {
				s.Ctx.Popups.Open(&viewport.Viewport{OnKey: func(*input.Event) int {
					s.Ctx.Popups.CloseAfter(child)

					return 0
				}}, child, child)
			}

			require.Equal(t, 1, s.Key("", "Escape", 0))
			require.Equal(t, 1, tool.destructions)
			require.Nil(t, s.Ctx.Modal)
			require.Same(t, &child.Base, s.Ctx.Popups.At(1))
		})
	}
}

func TestPopupStack_CaptureKey(t *testing.T) {
	t.Run("touch replacement waits for the next key", func(t *testing.T) {
		editor := &touchEditor{overlay: newDot()}
		editor.InitFor(editor)

		s := coretest.New(editor, 400, 300)
		defer s.Close()

		s.Ctx.FocusNode(editor)
		require.True(t, s.Ctx.ShowTouchOverlay())

		replacement := &popupProbe{}
		rasm.InitBase(replacement)

		popup := rasm.Init(&viewport.Viewport{OnKey: func(*input.Event) int {
			s.Ctx.Popups.Open(replacement, editor.overlay, nil)

			return 0
		}})
		s.Ctx.Popups.Open(popup, editor.overlay, nil)
		s.Key("x", "x", 0)
		require.Same(t, &replacement.Base, s.Ctx.Popups.At(0))
		require.Equal(t, "x", editor.Edit.Text)
		s.Key("y", "y", 0)
		require.Equal(t, 1, replacement.keys)
		require.Equal(t, "x", editor.Edit.Text)
	})

	for _, tc := range []struct {
		phase, key, chars string
	}{
		{"placement", "x", "x"},
		{"placement", "Ctrl+X", ""},
		{"placement", "Delete", ""},
		{"decline", "x", "x"},
	} {
		t.Run("replacement context menu during "+tc.phase+" "+tc.key, func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{Text: "draft"})
			s := coretest.New(editor, 400, 300)

			defer s.Close()

			s.Ctx.FocusNode(editor)

			parent, menu := &popupProbe{}, &popupProbe{}
			rasm.InitBase(parent)
			rasm.InitBase(menu)
			rasm.BindEvent(s.Ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) {
				s.Ctx.Popups.Open(menu, editor, nil)
			})

			replace := func() {
				s.Ctx.Popups.CloseAll()
				s.Ctx.ContextMenu(10, 10, 0)
			}

			s.Ctx.Popups.Open(parent, editor, nil)

			if tc.phase == "decline" {
				parent.placement = func() *rasm.PopupPlacement {
					return &rasm.PopupPlacement{CaptureKeys: true}
				}

				child := rasm.Init(&viewport.Viewport{OnKey: func(*input.Event) int {
					replace()

					return 0
				}})
				s.Ctx.Popups.Open(child, parent, parent)
			} else {
				parent.placement = func() *rasm.PopupPlacement {
					replace()

					return nil
				}
			}

			mods, sym := input.ParseCombo(tc.key)
			s.Key(tc.chars, sym, mods)
			require.Same(t, &menu.Base, s.Ctx.Popups.At(0))
			require.Equal(t, tc.chars, editor.Edit.Text)
			s.Key("", "a", input.Ctrl)
			require.Zero(t, s.Ctx.Popups.Len())
		})
	}

	t.Run("focused replacement starts on the next key", func(t *testing.T) {
		s := coretest.New(newDot(), 400, 300)
		defer s.Close()

		popup := &popupProbe{}
		rasm.InitBase(popup)
		s.Ctx.Popups.Open(popup, s.Ctx.Root(), nil)

		editor := rasm.Init(&textfield.TextField{})

		popup.placement = func() *rasm.PopupPlacement {
			s.Ctx.Popups.Open(rasm.Init(&column.Column{Content: []rasm.Widget{editor}}), s.Ctx.Root(), nil)
			s.Ctx.FocusNode(editor)

			return nil
		}

		s.Key("x", "x", 0)
		require.Same(t, &editor.Base, s.Ctx.Focus)
		s.Key("y", "y", 0)
		require.Equal(t, "y", editor.Edit.Text)
	})

	t.Run("replacement capture starts on the next key", func(t *testing.T) {
		editor := rasm.Init(&textfield.TextField{})
		s := coretest.New(editor, 400, 300)

		defer s.Close()

		s.Ctx.FocusNode(editor)

		parent := &popupProbe{}
		rasm.InitBase(parent)

		replacement := &popupProbe{placement: func() *rasm.PopupPlacement {
			return &rasm.PopupPlacement{CaptureKeys: true}
		}}
		rasm.InitBase(replacement)
		s.Ctx.Popups.Open(parent, editor, nil)
		s.Ctx.Popups.Open(newDot(), parent, parent)

		parent.placement = func() *rasm.PopupPlacement {
			parent.placement = nil
			s.Ctx.Popups.Open(replacement, parent, parent)

			return nil
		}

		s.Key("x", "x", 0)
		s.Key("y", "y", 0)
		require.Equal(t, "x", editor.Edit.Text)
		require.Equal(t, 1, replacement.keys)
	})

	t.Run("declining handler replaces itself", func(t *testing.T) {
		s := coretest.New(newDot(), 400, 300)
		defer s.Close()

		parent, replacement := &popupProbe{}, &popupProbe{}
		rasm.InitBase(parent)
		rasm.InitBase(replacement)

		parent.placement = func() *rasm.PopupPlacement {
			return &rasm.PopupPlacement{CaptureKeys: true}
		}

		child := rasm.Init(&viewport.Viewport{OnKey: func(*input.Event) int {
			s.Ctx.Popups.CloseAll()
			s.Ctx.Popups.Open(replacement, s.Ctx.Root(), nil)

			return 0
		}})

		s.Ctx.Popups.Open(parent, s.Ctx.Root(), nil)
		s.Ctx.Popups.Open(child, parent, parent)
		s.Key("", "Down", 0)
		require.Same(t, &replacement.Base, s.Ctx.Popups.At(0))
		require.Zero(t, replacement.keys)
		s.Key("", "Up", 0)
		require.Equal(t, 1, replacement.keys)
	})

	t.Run("replacement and dismissal preserve hovered root", func(t *testing.T) {
		root := &popupProbe{}
		rasm.InitBase(root)

		root.Meta.Flags |= rasm.FlagInteractive

		s := coretest.New(root, 400, 300)
		defer s.Close()

		popup := &popupProbe{}
		rasm.InitBase(popup)
		s.Motion(20, 20, 0)
		s.Ctx.Popups.Open(popup, root, nil)
		require.Same(t, &root.Base, s.Ctx.Hover)

		replacement := &popupProbe{}
		rasm.InitBase(replacement)

		popup.placement = func() *rasm.PopupPlacement {
			s.Ctx.Popups.Open(replacement, root, nil)

			return nil
		}

		s.Key("", "Down", 0)
		require.Same(t, &replacement.Base, s.Ctx.Popups.At(0))
		require.Zero(t, replacement.keys)
		require.Equal(t, 1, root.keys)

		replacement.placement = func() *rasm.PopupPlacement {
			s.Ctx.Popups.CloseAll()

			return nil
		}

		s.Key("", "Down", 0)
		require.Zero(t, s.Ctx.Popups.Len())
		require.Equal(t, 2, root.keys)
	})

	t.Run("dismissed popup cannot capture", func(t *testing.T) {
		editor := rasm.Init(&textfield.TextField{})
		s := coretest.New(editor, 400, 300)

		defer s.Close()

		s.Ctx.FocusNode(editor)

		popup := &popupProbe{}
		rasm.InitBase(popup)
		s.Ctx.Popups.Open(popup, editor, nil)

		popup.placement = func() *rasm.PopupPlacement {
			s.Ctx.Popups.CloseAll()

			return &rasm.PopupPlacement{CaptureKeys: true}
		}

		s.Key("x", "x", 0)
		require.Zero(t, s.Ctx.Popups.Len())
		require.Equal(t, "x", editor.Edit.Text)
	})

	for _, key := range []string{"Delete", "Ctrl+X"} {
		t.Run("context child closes during "+key, func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{Text: "draft"})
			s := coretest.New(editor, 400, 300)

			defer s.Close()

			s.Ctx.FocusNode(editor)

			parent := &popupProbe{}
			rasm.InitBase(parent)
			rasm.BindEvent(s.Ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) {
				s.Ctx.Popups.Open(parent, editor, nil)
				s.Ctx.Popups.Open(newDot(), editor, parent)
			})
			s.Ctx.ContextMenu(10, 10, 0)
			require.Equal(t, 2, s.Ctx.Popups.Len())

			parent.placement = func() *rasm.PopupPlacement {
				s.Ctx.Popups.CloseAfter(parent)

				return nil
			}

			mods, sym := input.ParseCombo(key)
			s.Key("", sym, mods)
			require.Zero(t, s.Ctx.Popups.Len())
			require.Empty(t, editor.Edit.Text)
		})
	}

	t.Run("placement leaves hovered parent and shortcut", func(t *testing.T) {
		s := coretest.New(newDot(), 400, 300)
		defer s.Close()

		parent := &popupProbe{}
		rasm.InitBase(parent)

		parent.Meta.Flags |= rasm.FlagInteractive
		s.Ctx.Popups.Open(parent, s.Ctx.Root(), nil)
		s.Ctx.Popups.Open(newDot(), parent, parent)
		s.Frame()
		s.Motion(20, 20, 0)
		require.Same(t, &parent.Base, s.Ctx.Hover)
		require.Nil(t, s.Focus())

		parent.placement = func() *rasm.PopupPlacement {
			s.Ctx.Popups.CloseAfter(parent)

			return nil
		}

		parent.SetEvents(true)

		taken := false

		s.Ctx.Tap = func(e rasm.Event) {
			if key, ok := e.(rasm.KeyEvent); ok && key.N == &parent.Base {
				taken = true

				s.Ctx.KeyTaken()
			}
		}
		s.Ctx.Bind("ctrl+s", "save")
		require.Equal(t, 1, s.Key("", "s", input.Ctrl))
		require.False(t, taken)
		require.Equal(t, 1, s.Ctx.Popups.Len())
		require.Zero(t, parent.keys)
	})

	for _, phase := range []string{"before dispatch", "after decline"} {
		t.Run("placement preserves editor input "+phase, func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{})
			s := coretest.New(editor, 400, 300)

			defer s.Close()

			s.Ctx.FocusNode(editor)

			parent := &popupProbe{}
			rasm.InitBase(parent)
			s.Ctx.Popups.Open(parent, editor, nil)

			parent.placement = func() *rasm.PopupPlacement {
				if phase == "after decline" && s.Ctx.Popups.Len() == 2 {
					return &rasm.PopupPlacement{CaptureKeys: true}
				}

				parent.placement = nil
				s.Ctx.Popups.Open(newDot(), parent, parent)

				return nil
			}

			child := rasm.Init(&viewport.Viewport{OnKey: func(*input.Event) int {
				s.Ctx.Popups.CloseAfter(parent)

				return 0
			}})
			s.Ctx.Popups.Open(child, parent, parent)
			s.Key("x", "x", 0)
			require.Equal(t, "x", editor.Edit.Text)
		})
	}

	t.Run("replacement misses declined key", func(t *testing.T) {
		s := coretest.New(newDot(), 400, 300)
		defer s.Close()

		var keys []string

		replacement := rasm.Init(&viewport.Viewport{OnKey: func(e *input.Event) int {
			keys = append(keys, e.Keysym)

			return 1
		}})
		parent := &popupProbe{}
		rasm.InitBase(parent)

		parent.placement = func() *rasm.PopupPlacement {
			return &rasm.PopupPlacement{CaptureKeys: true}
		}

		child := rasm.Init(&viewport.Viewport{OnKey: func(*input.Event) int {
			s.Ctx.Popups.CloseAfter(parent)

			parent.placement = func() *rasm.PopupPlacement {
				parent.placement = nil
				s.Ctx.Popups.Open(replacement, parent, parent)

				return nil
			}

			return 0
		}})

		s.Ctx.Popups.Open(parent, s.Ctx.Root(), nil)
		s.Ctx.Popups.Open(child, parent, parent)
		s.Key("", "Down", 0)
		require.Same(t, &replacement.Base, s.Ctx.Popups.At(1))
		s.Key("", "Up", 0)
		require.Equal(t, []string{"Up"}, keys)
	})

	for _, tc := range []struct {
		name    string
		capture bool
	}{
		{"placement closes child", false},
		{"capturing placement closes child", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := coretest.New(newDot(), 400, 300)
			defer s.Close()

			parent := &popupProbe{}
			rasm.InitBase(parent)
			s.Ctx.Popups.Open(parent, s.Ctx.Root(), nil)
			s.Ctx.Popups.Open(newDot(), parent, parent)
			require.Equal(t, 2, s.Ctx.Popups.Len())

			parent.placement = func() *rasm.PopupPlacement {
				s.Ctx.Popups.CloseAfter(parent)

				return &rasm.PopupPlacement{CaptureKeys: tc.capture}
			}

			s.Key("", "Escape", 0)
			require.Same(t, &parent.Base, s.Ctx.Popups.At(0))
			require.Equal(t, 1, s.Ctx.Popups.Len())
		})
	}

	t.Run("child declines Delete", func(t *testing.T) {
		editor := rasm.Init(&textfield.TextField{Text: "draft"})
		s := coretest.New(editor, 400, 300)

		defer s.Close()

		s.Ctx.FocusNode(editor)

		outer := rasm.Init(&menu.Menu{})

		outer.Placement().CaptureKeys = true
		s.Ctx.Popups.Open(outer, editor, nil)

		inner := rasm.Init(&viewport.Viewport{
			OnKey: func(*input.Event) int {
				s.Ctx.Popups.CloseAfter(outer)

				return 0
			},
		})
		s.Ctx.Popups.Open(inner, editor, outer)
		s.Key("", "Delete", 0)
		require.Equal(t, 1, s.Ctx.Popups.Len())
		require.Equal(t, "draft", editor.Edit.Text)
	})

	t.Run("nested context click", func(t *testing.T) {
		editor := rasm.Init(&textfield.TextField{Text: "draft"})
		s := coretest.New(editor, 400, 300)

		defer s.Close()

		s.Ctx.FocusNode(editor)
		rasm.BindEvent(s.Ctx, rasm.BuiltinKind(rasm.EvContextClick), func(rasm.Event) {
			outer := rasm.Init(&menu.Menu{})
			s.Ctx.Popups.Open(outer, editor, nil)
			s.Ctx.Popups.Open(rasm.Init(&menu.Menu{}), editor, outer)
		})
		s.Ctx.ContextMenu(10, 10, 0)
		require.Equal(t, 2, s.Ctx.Popups.Len())
		s.Key("", "Escape", 0)
		require.Equal(t, 1, s.Ctx.Popups.Len())
		s.Key("x", "x", 0)
		require.Equal(t, "draft", editor.Edit.Text)
	})

	for _, name := range []string{"explicit", "context menu"} {
		t.Run("shared anchor/"+name, func(t *testing.T) {
			editor := rasm.Init(&textfield.TextField{Text: "draft"})
			s := coretest.New(editor, 400, 300)

			defer s.Close()

			s.Frame()
			s.Ctx.FocusNode(editor)

			if name == "context menu" {
				menu.Bind(s.Ctx)
				s.Ctx.ContextMenu(10, 10, 0)
			} else {
				outer := rasm.Init(&menu.Menu{})

				outer.Placement().CaptureKeys = true
				s.Ctx.Popups.Open(outer, editor, nil)
			}

			inner := rasm.Init(&menu.Menu{Items: []menu.Item{{Text: "Exit"}}})
			s.Ctx.Popups.Open(inner, editor, s.Ctx.Popups.At(0))
			require.Equal(t, 2, s.Ctx.Popups.Len())
			s.Key("x", "x", 0)
			require.Equal(t, "draft", editor.Edit.Text)
			require.False(t, s.Ctx.TakeFocus(inner))
			require.Same(t, &editor.Base, s.Focus())

			if name == "context menu" {
				s.Key("", "Delete", 0)
				require.Zero(t, s.Ctx.Popups.Len())
				require.Empty(t, editor.Edit.Text)
			}
		})
	}

	t.Run("touch overlay", func(t *testing.T) {
		owner := newFrameProbe()

		owner.overlay = newDot()

		s := coretest.New(owner, 400, 300)

		defer s.Close()

		s.Frame()
		require.True(t, s.Ctx.TakeFocus(owner))
		require.True(t, s.Ctx.ShowTouchOverlay())

		outer := rasm.Init(&menu.Menu{})
		inner := rasm.Init(&menu.Menu{Items: []menu.Item{{Text: "Exit"}}})

		s.Ctx.Popups.Open(outer, owner.overlay, nil)
		s.Ctx.Popups.Open(inner, owner, outer)
		s.Key("", "Down", 0)
		require.Equal(t, 0, inner.HoveredIndex())
		require.False(t, s.Ctx.TakeFocus(inner))
	})
}

func TestContext_FocusNode(t *testing.T) {
	ctx, root := rig()

	txt := rasm.Init(&textfield.TextField{})

	txt.Text = "abc"
	root.Add(txt)
	ctx.FocusNode(txt)
	require.Same(t, txt, ctx.Focus.Widget()) // a single-line field opens its edit
	ctx.EndEdit(true)

	num := rasm.Init(&number.Number{})
	root.Add(num)
	ctx.FocusNode(num)
	require.Same(t, num, ctx.Focus.Widget()) // a number field opens its edit
	ctx.EndEdit(true)

	sl := rasm.Init(&slider.Slider{})
	root.Add(sl)
	ctx.FocusNode(sl)
	require.Nil(t, ctx.Focus) // a slider does not activate on focus

	ta := rasm.Init(&textarea.Textarea{}).BaseWidget()
	root.Add(ta)
	ctx.FocusNode(ta)
	require.Same(t, ta, ctx.Focus) // a text area takes the focus
	ctx.EndEdit(true)

	txt.Edit = text.NewEditor(txt.Text, false)
	require.NotNil(t, rasm.ImeCompOf(txt.BaseWidget()))

	num.Edit = text.NewEditor("1", false)
	require.Nil(t, rasm.ImeCompOf(num.BaseWidget()))

	sl.Edit = text.NewEditor("0", false)
	require.Nil(t, rasm.ImeCompOf(sl.BaseWidget()))

	hot := rasm.Init(&hotkey.Hotkey{})
	require.Nil(t, rasm.ImeCompOf(hot.BaseWidget()))
	require.NotNil(t, rasm.ImeCompOf(ta)) // the textarea's own composition
}

func TestEditNext(t *testing.T) {
	t.Run("only visit popover fields inside their open panel", func(t *testing.T) {
		first, last := &textfield.TextField{}, &textfield.TextField{}
		a, b := &textfield.TextField{}, &dial.Dial{}
		trigger := &popover.Popover{Content: []rasm.Widget{a, b}}
		s := coretest.New(&column.Column{Content: []rasm.Widget{first, trigger, last}}, 400, 480)

		defer s.Close()

		first.Activate()
		s.Key("", "Tab", 0)
		require.Same(t, &last.Base, s.Focus())

		trigger.Meta.Flags |= rasm.FlagTabStop

		s.Key("", "Tab", input.Shift)
		require.Same(t, &trigger.Base, s.Focus())
		s.Key("", "Tab", 0)
		require.Same(t, &last.Base, s.Focus())

		s.Ctx.EndEdit(true)
		trigger.Press(&input.Event{})
		a.Activate()
		s.Key("", "Tab", 0)
		require.Same(t, &b.Base, s.Focus())

		s.Key("", "Tab", 0)
		require.Same(t, &a.Base, s.Focus())

		s.Key("", "Tab", 0)
		require.Same(t, &b.Base, s.Focus())
		s.Key("", "Escape", 0)
		require.Zero(t, s.Ctx.Popups.Len())
		require.Nil(t, s.Focus())
	})
	t.Run("popup traversal stays in the popup", func(t *testing.T) {
		root := &textfield.TextField{}
		s := coretest.New(root, 360, 240)

		defer s.Close()

		first, last := &textfield.TextField{}, &dial.Dial{}
		panel := &column.Column{Content: []rasm.Widget{first, last}}
		s.Ctx.Popups.Open(panel, root, nil)
		first.Activate()
		require.Same(t, &first.Base, s.Focus())
		s.Key("", "Tab", 0)
		require.Same(t, &last.Base, s.Focus())
		s.Key("", "ISO_Left_Tab", input.Shift)
		require.Same(t, &first.Base, s.Focus())
	})
	t.Run("Tab through non-editing controls in both directions", func(t *testing.T) {
		first, last := &textfield.TextField{}, &textfield.TextField{}
		items := []rasm.Widget{first, &dial.Dial{}, &rangeslider.RangeSlider{}, &xypad.XYPad{}, last}
		s := coretest.New(&column.Column{Content: items}, 360, 640)

		defer s.Close()

		first.Activate()

		for _, item := range items[1:] {
			s.Key("", "Tab", 0)
			require.Same(t, item.BaseWidget(), s.Focus())
		}

		for _, item := range slices.Backward(items[:len(items)-1]) {
			s.Key("", "Tab", input.Shift)
			require.Same(t, item.BaseWidget(), s.Focus())
		}

		s.Key("", "Tab", 0)
		s.Key("", "ISO_Left_Tab", input.Shift)
		require.Same(t, &first.Base, s.Focus())
	})
	t.Run("skip disabled containers", func(t *testing.T) {
		first := rasm.Init(&textfield.TextField{})
		middle := rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&textfield.TextField{})}})
		last := rasm.Init(&textfield.TextField{})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{first, middle, last}}), 320, 180)

		defer s.Close()

		middle.SetEnabled(false)
		s.Ctx.FocusNode(first)
		s.Key("", "Tab", 0)
		require.Same(t, &last.Base, s.Focus())
		s.Key("", "Tab", input.Shift)
		require.Same(t, &first.Base, s.Focus())
	})

	ctx, root := rig()
	a := rasm.Init(&textfield.TextField{})

	a.Text = "one"
	root.Add(a)

	b := rasm.Init(&textfield.TextField{})

	b.Text = "two"
	root.Add(b)

	a.Activate()
	require.Same(t, a, ctx.Focus.Widget())
	require.NotNil(t, a.Edit)

	rasm.EditNext(a, 1) // Tab: the next editable field activates
	require.Same(t, b, ctx.Focus.Widget())
	require.NotNil(t, b.Edit)

	require.Equal(t, 1, b.Key(&input.Event{Keysym: "Return"}))
	require.Nil(t, ctx.Focus)
	require.Nil(t, b.Edit)
}

func newDot() *dot {
	d := &dot{}
	rasm.InitBase(d)

	return d
}

func (b *counterButton) Release(*input.Event) int {
	b.releases++

	return 1
}

func (b *counterButton) Layout(_ *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 100, 30
}

func (*counterButton) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "counter", Flags: rasm.FlagInteractive}
}

func newCounterButton() *counterButton {
	b := &counterButton{}
	rasm.InitBase(b)

	return b
}

func (b *counterButton) Press(*input.Event) int {
	b.clicks++
	b.Invalidate()

	return 1
}

func (b *inlineButton) Init() {
	b.inits++
	rasm.InitBase(b)

	b.Meta.Flags |= rasm.FlagTabStop

	b.Meta.A11yRole = a11y.RoleButton
}

func (b *inlineButton) LabelValue() string {
	return b.name
}

func (b *inlineButton) Activate() {
	b.Ctx().TakeFocus(b)
}

func (b *inlineButton) Frame() {
	b.frames++
	if b.animate {
		b.RequestFrame(0)
	}
}

func (b *inlineButton) Draw(rd *rasm.Renderer) {
	ink := color.NRGBA{255, 0, 0, 255}
	if b.name == "Top" {
		ink = color.NRGBA{0, 255, 0, 255}
	}

	rd.Fill(float32(b.X), float32(b.Y), float32(b.W), float32(b.H), ink)
}

func (b *inlineButton) Destroy() {
	b.destructions++
}

func (p *overlappingButtons) Init() {
	rasm.InitBase(p)
}

func (*overlappingButtons) ChildCount() int {
	return 2
}

func (p *overlappingButtons) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &p.bottom
	case 1:
		return &p.top
	}

	return nil
}

func (p *overlappingButtons) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 4 * rd.LayoutUnit(), rd.LayoutUnit()
}

func (p *overlappingButtons) Placed(rd *rasm.Renderer) {
	for child := range p.Children() {
		rasm.Arrange(child, float32(p.X), float32(p.Y), float32(p.W), float32(p.H), rd)
	}
}

func (s *fixedSidebar) Init() {
	s.inits++
	s.InitFor(s)
}

func (s *fixedSidebar) PopupBody() *rasm.Base {
	if s.onPopupBody != nil {
		s.onPopupBody()
	}

	return &s.title.Base
}

func (*fixedSidebar) ChildCount() int {
	return 2
}

func (s *fixedSidebar) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &s.title
	case 1:
		return &s.pair
	}

	return nil
}

func (*missingInit) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "outer"}
}

func (w *hoverProbe) Init() {
	rasm.InitBase(w)
}

func (w *hoverProbe) HasHoverOverlay() bool {
	return w.hint != nil
}

func (w *hoverProbe) HoverOverlay(*rasm.Base, bool) rasm.HoverLayer {
	return w.hint
}

func (w *hoverProbe) PlaceHover(rd *rasm.Renderer) {
	rasm.Arrange(w, 10, 10, 40, 20, rd)
}

func (w *closingInit) Init() {
	rasm.InitBase(w)
	w.ctx.Free()
}

func rig() (*rasm.Context, *column.Column) {
	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func (b *touchButton) Touch(_ *input.Event, _, phase int) int {
	b.phases = append(b.phases, phase)

	return 1
}

func (w *hitCounter) Hit(_, _ int) *rasm.Base {
	w.hits++

	return &w.Base
}

func (w *touchEditor) TouchOverlay() rasm.Widget {
	return w.overlay
}
