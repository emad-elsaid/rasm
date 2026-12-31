// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"go/types"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/text"
	"github.com/stretchr/testify/require"
)

type acceptFixture struct {
	Base
	Container

	accept func(*Base) bool
}

type detachFixture struct {
	Base
	Container

	detach   func(*Base)
	detached func(*Base)
}

type propFixture struct {
	Base
	Container
	ChangeHook
	AnimationProgress

	Edit      *text.Editor
	Collapsed bool
	Value     float64
	Text      string
}

type freeFixture struct {
	Base
	Container

	free func()
}

type pressFixture struct{ Base }

type stackFixture struct {
	Base
	Container
}

type rowFixture struct{ Base }

type captionFixture struct {
	Base

	Text string
}

type declaredChildrenFixture struct {
	Base

	first, second Widget
}

type incompleteFixture struct{ Base }

type acceptingClass struct {
	Base
	Container

	accept func(child *Base) bool
}

type baseOfTestWidget struct{ Base }

type animationFixture struct {
	Base

	refs int
}

type clockFixture struct {
	animationFixture

	clock *anim.Player
}

func (c *acceptFixture) Accept(child *Base) bool {
	return c.accept(child)
}

func (c *detachFixture) Detach(child *Base) {
	c.detach(child)
}

func (c *detachFixture) Detached(child *Base) {
	c.detached(child)
}

func TestBase_MoveHandlers(t *testing.T) {
	src, dst := InitBase(&Base{}), InitBase(&Base{})

	var calls []string

	src.On = func(Event) { calls = append(calls, "raw") }
	On(src, Handlers{Click: func() { calls = append(calls, "typed") }})
	dst.MoveHandlers(src)
	require.Nil(t, src.On)

	e := ClickEvent{N: dst}
	dst.On(e)
	require.Equal(t, []string{"typed", "raw"}, calls)

	ctx := NewContext(dst)
	On(dst, Handlers{Click: func() {
		ctx.Free()
		t.Cleanup(NewContext(dst).Free)
	}})

	calls = nil

	ctx.Deliver(dst, e)
	require.True(t, ctx.closed)
	require.NotNil(t, dst.Ctx())
	require.Empty(t, calls)
}

func TestBase_Init(t *testing.T) {
	w := &captionFixture{Text: "Title"}

	var widget Widget = w

	require.Panics(t, widget.Init)
	require.Nil(t, w.Widget())

	InitBase(w)
	widget.Init()
	require.Same(t, w, w.Widget())
}

func TestBase_InitChildren(t *testing.T) {
	t.Run("raw and promoted defaults", func(t *testing.T) {
		for _, owner := range []Widget{&Base{}, &rowFixture{}} {
			n := InitBase(owner)
			require.Zero(t, n.ChildCount())
			require.Nil(t, n.Child(0))
			require.Nil(t, n.ChildBase(-1))

			var foreign Container

			foreign.Component().AttachTo(n)
			require.False(t, foreign.Add(newTestRow()))
		}
	})

	t.Run("declared slots need no backing list", func(t *testing.T) {
		first, second := newTestRow(), InitBase(&Base{})
		n := InitBase(&declaredChildrenFixture{first: first, second: second})
		require.Nil(t, n.list)
		require.Same(t, first, n.Child(0))
		require.Same(t, second, n.Child(1))
		require.Same(t, n, second.Parent())
	})

	t.Run("invalid declarations", func(t *testing.T) {
		mounted, owned, duplicate := newTestRow(), newTestRow(), newTestRow()
		ctx := NewContext(mounted)

		defer ctx.Free()

		owner := newTestStack(owned)
		cycle := &declaredChildrenFixture{}

		cycle.first = &declaredChildrenFixture{first: cycle}

		for name, w := range map[string]Widget{
			"missing reader": &incompleteFixture{},
			"missing child":  &declaredChildrenFixture{},
			"typed nil":      &declaredChildrenFixture{first: (*rowFixture)(nil)},
			"mounted":        &declaredChildrenFixture{first: mounted},
			"owned":          &declaredChildrenFixture{first: owned},
			"duplicate":      &declaredChildrenFixture{first: duplicate, second: duplicate},
			"cycle":          cycle,
		} {
			t.Run(name, func(t *testing.T) {
				require.Panics(t, func() { InitBase(w) })
			})
		}

		require.Same(t, ctx, mounted.Ctx())
		require.Same(t, owner, owned.ParentWidget())
	})
}

func TestInitBase(t *testing.T) {
	t.Run("Base state stays generic", func(t *testing.T) {
		pkg := kernelTypes(t)
		base := pkg.Scope().Lookup("Base").Type()
		fields, ok := base.Underlying().(*types.Struct)
		require.True(t, ok)

		for field := range fields.Fields() {
			if iface, ok := field.Type().Underlying().(*types.Interface); ok {
				require.NotZero(t, iface.NumMethods(), "untyped Base field %s", field.Name())
			}
		}

		for _, name := range []string{
			"Flags", "LayoutData", "User", "Ref", "Anim", "ViewSeen", "Collapsed", "Vector",
			"OnClick", "OnChange", "Opaque", "Desc", "Tooltip",
			"extras", "Text", "Label", "Icon", "IconOn", "Value", "Defval", "Color",
			"Spacing", "Padding", "Rows", "Columns", "Current", "Items", "Mask", "Factor", "ScrollX",
			"BackgroundColor", "Hot", "DragMode", "Edit", "Image", "ImageFit", "ImageFrame",
		} {
			obj, _, _ := types.LookupFieldOrMethod(base, false, pkg, name)
			_, found := obj.(*types.Var)
			require.False(t, found, "Base field %s", name)
		}

		methods := types.NewMethodSet(types.NewPointer(base))

		for _, name := range []string{
			"Add", "AddAt", "Remove", "Move",
			"SetFlag", "SetRef", "SetNoPropagate", "SetCollapsed", "SetInteger", "SetVertical",
			"Numeric", "Choices", "Field", "Links", "Offsets", "SetNum", "GetNum", "SetStr", "GetStr",
			"SetStrs", "GetStrs", "SetText", "SetLabel", "SetIcon", "SetValue", "SetValueSilent",
			"SetValueInitial", "SetMin", "SetMask", "SetTextValue", "TextValue", "SetItems", "SetIcons",
			"SetScrollX", "SetFactor", "SetColor", "ColorValue", "SetCurrent", "SetSpacing", "SetRows",
			"SetBackgroundColor", "SetImage", "SetVideo", "ItemText", "ItemIcon", "SetDescription", "SetTooltip",
		} {
			require.Nil(t, methods.Lookup(pkg, name), "Base method %s", name)
		}
	})

	t.Run("ConstructorDefaults", func(t *testing.T) {
		n := newTestStack()
		require.NotNil(t, n)
		require.Equal(t, "column", n.Type())
		require.True(t, n.Visible())
		require.True(t, n.Enabled())
		require.True(t, n.Visible())

		require.True(t, n.arrange)

		require.Equal(t, CnrAll, n.Corners)
	})

	t.Run("AcceptHook", func(t *testing.T) {
		picky := &acceptFixture{
			Meta:   Metadata{Name: "picky"},
			accept: func(child *Base) bool { return child.Type() == "row" },
		}
		InitBase(picky, picky.Component())
		require.False(t, picky.Add(newTestStack()))
		require.True(t, picky.Add(newTestRow()))
	})

	t.Run("DetachHooks", func(t *testing.T) {
		var (
			detached *Base
			hooked   *detachFixture
		)

		hooked = &detachFixture{
			Meta:     Metadata{Name: "hooked"},
			detach:   func(c *Base) { require.Equal(t, hooked.BaseWidget(), c.parent) },
			detached: func(c *Base) { detached = c },
		}

		InitBase(hooked, hooked.Component())

		child := newTestStack().BaseWidget()
		hooked.Add(child)
		hooked.Remove(child)
		require.Equal(t, child, detached)
		require.Nil(t, child.parent)
	})
}

func TestBase_Ctx(t *testing.T) {
	root := newTestStack()
	ctx := NewContext(root)
	require.Equal(t, ctx, root.Ctx())

	child := newTestStack().BaseWidget()
	root.Add(child)
	require.Equal(t, ctx, child.Ctx())

	// forget clears the interaction state of a leaving subtree
	ctx.Hover = child
	ctx.forget(&root.Base)
	require.Nil(t, ctx.Hover)
}

func TestContext_MeasureReset(t *testing.T) {
	a, b := NewContext(newTestStack()), NewContext(newTestStack())
	defer a.Free()
	defer b.Free()

	a.Layout()
	b.Layout()

	first, second := a.Root().layoutGen, b.Root().layoutGen

	a.MeasureReset()
	require.True(t, a.LayoutDirty)
	require.False(t, b.LayoutDirty)
	a.Layout()
	Natural(b.Root(), b.RD)

	require.NotSame(t, first, a.Root().layoutGen)
	require.Same(t, second, b.Root().layoutGen)
}

func TestBase_Relayout(t *testing.T) {
	w := newTestCaption("hello")

	ctx := NewContext(w)

	ctx.LayoutDirty = false

	w.Relayout()
	require.Empty(t, ctx.Dirty)
	require.True(t, ctx.LayoutDirty)
}

func TestBase_Free(t *testing.T) {
	t.Run("Detached schedules a retained child's first wall-clock frame", func(t *testing.T) {
		child := InitBase(new(wakeProbe))

		child.Retained = true

		parent := &detachFixture{
			detach:   func(*Base) {},
			detached: func(*Base) { child.RequestFrame(time.Hour) },
		}
		InitBase(parent, parent.Component())

		subtree := newTestStack(child)
		parent.Add(subtree)

		ctx := NewContext(parent)
		defer ctx.Free()

		host := &virtualTimerHost{now: time.Unix(0, 0)}
		ctx.SetHost(host)
		subtree.Free()
		require.True(t, parent.Add(child))
		require.Len(t, host.timers, 1)
		require.InDelta(t, time.Hour, host.timers[0].delay, float64(time.Second))
	})

	t.Run("freeing the outgoing header preserves its replacement", func(t *testing.T) {
		ctx := NewContext(newTestStack())
		defer ctx.Free()

		old := InitBase(new(wakeProbe))
		next := InitBase(new(wakeProbe))

		ctx.SetHeader(old)

		ctx.Grab = old
		ctx.unlockPointer = func() bool {
			old.Free()

			return true
		}

		ctx.SetHeader(next)
		require.Nil(t, old.frame)
		require.Same(t, next, ctx.Header())
		require.Same(t, ctx, next.Ctx())
	})

	for _, kind := range []string{"popup", "modal"} {
		t.Run("Detached cannot open a "+kind+" during Free", func(t *testing.T) {
			ctx := NewContext(newTestStack())
			defer ctx.Free()

			parent := &detachFixture{detach: func(*Base) {}}
			InitBase(parent, parent.Component())

			parent.detached = func(n *Base) {
				if kind == "popup" {
					ctx.Popups.Open(n, ctx.Root(), nil)
				} else {
					ctx.BeginModal(n)
				}
			}

			destroyed := 0
			child := InitBase(&freeFixture{free: func() { destroyed++ }})
			parent.Add(child)
			child.Free()
			require.Equal(t, 1, destroyed)
			require.Zero(t, ctx.Popups.Len())
			require.Nil(t, ctx.Modal)
		})
	}

	t.Run("Detached cannot remount a freeing tree across clocks", func(t *testing.T) {
		parent := &detachFixture{detach: func(*Base) {}}
		InitBase(parent, parent.Component())

		child := InitBase(new(wakeProbe))

		child.Retained = true

		destroyed := 0
		subtree := &freeFixture{free: func() { destroyed++ }}
		InitBase(subtree, subtree.Component())
		subtree.Add(child)
		parent.Add(subtree)

		sibling := InitBase(new(wakeProbe))
		src := NewContext(newTestStack(parent, sibling))

		defer src.Free()

		dst := NewContext(newTestStack())
		defer dst.Free()

		src.SetHost(&virtualTimerHost{now: time.Unix(0, 0)})
		dst.SetHost(&virtualTimerHost{now: time.Unix(7200, 0)})

		parent.detached = func(n *Base) {
			n.Free()
			require.False(t, As[*stackFixture](dst.Root()).Add(n))
		}

		sibling.RequestFrame(4 * time.Hour)
		child.RequestFrame(time.Hour)
		subtree.Free()
		require.Equal(t, 1, destroyed)
		require.Nil(t, subtree.Parent())
		require.Zero(t, dst.Root().ChildCount())
		require.Nil(t, child.Parent())
		require.Zero(t, dst.nextFrameWake())
		require.Equal(t, sibling.frame.wakeAt, src.nextFrameWake())

		require.True(t, As[*stackFixture](dst.Root()).Add(child))
		require.Equal(t, time.Hour, dst.nextFrameWake().Sub(dst.Now()))
	})

	t.Run("Destroy requests a later sibling frame after rejected remount", func(t *testing.T) {
		parent := &detachFixture{detach: func(*Base) {}}
		InitBase(parent, parent.Component())

		later := InitBase(new(wakeProbe))
		first := InitBase(&freeFixture{free: func() { later.RequestFrame(time.Hour) }})
		subtree := newTestStack(first, later)
		parent.Add(subtree)

		remaining := InitBase(new(wakeProbe))
		ctx := NewContext(newTestStack(parent, remaining))

		defer ctx.Free()

		parent.detached = func(n *Base) { require.False(t, As[*stackFixture](ctx.Root()).Add(n)) }

		remaining.RequestFrame(2 * time.Hour)
		subtree.Free()
		require.Equal(t, remaining.frame.wakeAt, ctx.nextFrameWake())
	})

	for _, name := range []string{"same context", "other context", "other header"} {
		t.Run("Detached cannot reattach to "+name, func(t *testing.T) {
			parent := &detachFixture{detach: func(*Base) {}}
			InitBase(parent, parent.Component())

			child := InitBase(new(wakeProbe))
			parent.Add(child)

			ctx := NewContext(newTestStack(parent))

			defer ctx.Free()

			target := ctx
			if name != "same context" {
				target = NewContext(newTestStack())
				defer target.Free()
			}

			parent.detached = func(n *Base) { require.False(t, As[*stackFixture](target.Root()).Add(n)) }
			if name == "other header" {
				parent.detached = func(n *Base) { target.SetHeader(n) }
			}

			sibling := InitBase(new(wakeProbe))
			As[*stackFixture](target.Root()).Add(sibling)
			sibling.RequestFrame(2 * time.Hour)
			child.RequestFrame(time.Hour)
			child.Free()
			require.Equal(t, sibling.frame.wakeAt, target.nextFrameWake())
		})
	}

	t.Run("FreeRecursesIntoRefLessChildren", func(t *testing.T) {
		freed := 0
		newFreeFixture := func() *freeFixture {
			return &freeFixture{Meta: Metadata{Name: "free-child"}, free: func() { freed++ }}
		}
		parent := newTestStack()
		child := InitBase(newFreeFixture())
		parent.Add(child)
		parent.Free()
		require.Equal(t, 1, freed)

		// host-owned children are detached, not freed
		freed = 0

		parent2 := newTestStack()
		child2 := InitBase(newFreeFixture())

		child2.Retained = true
		parent2.Add(child2)
		parent2.Free()
		require.Zero(t, freed)
		require.Nil(t, child2.parent)
	})

	t.Run("FreeChildSkipsDetachHooks", func(t *testing.T) {
		detached, detachedAfter := 0, 0
		parent := &detachFixture{
			Meta:     Metadata{Name: "free-parent"},
			detach:   func(*Base) { detached++ },
			detached: func(*Base) { detachedAfter++ },
		}
		InitBase(parent, parent.Component())

		child := newTestStack().BaseWidget()
		parent.Add(child)
		parent.Free()
		require.Zero(t, detached, "C clears the child's parent before freeing")
		require.Zero(t, detachedAfter)
	})
}

func TestContainer_Remove(t *testing.T) {
	t.Run("cleanup disables playback", func(t *testing.T) {
		parent := newTestStack(newTestStack())
		ctx := NewContext(newTestStack(parent))

		defer ctx.Free()

		v := anim.DefaultMotionVars()

		v.Cleanup = func() { ctx.Playback = nil }
		anim.Setter(parent.SetHeight).To(3).Options(v).Play(parent.AnimationPlayer()).Release()
		As[*stackFixture](ctx.Root()).Remove(parent)
		require.Nil(t, ctx.Playback)
	})

	root := newTestStack()
	a, b, c := newTestStack().BaseWidget(), newTestStack().BaseWidget(), newTestStack().BaseWidget()
	root.Add(a)
	root.Add(b)
	root.Add(c)

	backing := root.list.nodes[:3:3]
	root.Remove(a)
	require.Equal(t, []*Base{b, c}, root.list.nodes)
	require.Nil(t, backing[2], "the vacated slot must not retain the node")
}

func TestChildList_Detach(t *testing.T) {
	var rows ChildList

	calls := 0
	owner := &detachFixture{detached: func(*Base) { calls++ }}
	InitBase(owner, &rows)

	owner.detach = func(child *Base) {
		owner.detach = func(*Base) { t.Fatal("called Detach twice") }

		require.False(t, rows.Remove(child))
		require.Same(t, owner, child.ParentWidget())
	}

	row := newTestRow()
	require.True(t, rows.Add(row))
	require.True(t, rows.Remove(row))
	require.Equal(t, 1, calls)
	require.Nil(t, row.Parent())
}

func TestContainer_AddAt(t *testing.T) {
	transfer := func(child Widget) (*detachFixture, *stackFixture, *Context) {
		from := &detachFixture{detach: func(*Base) {}}
		InitBase(from, from.Component())
		from.Add(child)

		target := newTestStack()

		return from, target, NewContext(newTestStack(from, target))
	}
	play := func(n *Base, cleanup func()) {
		opts := anim.DefaultMotionVars()

		opts.Cleanup = cleanup
		anim.Setter(n.SetHeight).To(3).Options(opts).Repeat(-1).Play(n.AnimationPlayer()).Release()
	}

	t.Run("Detached frees the pending child", func(t *testing.T) {
		destroyed := 0
		child := &freeFixture{free: func() { destroyed++ }}
		InitBase(child, child.Component())

		row := newTestRow()
		child.Add(row)

		from, target, ctx := transfer(child)
		defer ctx.Free()

		from.detached = func(n *Base) { n.Free() }

		play(&child.Base, nil)
		play(&row.Base, nil)
		require.True(t, ctx.Playback.Active())

		require.False(t, target.Add(child))
		require.Equal(t, 1, destroyed)
		require.Nil(t, child.Parent())
		require.Zero(t, target.ChildCount())
		require.False(t, ctx.Playback.Active())
	})

	t.Run("Detached frees the source before the pending subtree", func(t *testing.T) {
		row := newTestRow()
		child := newTestStack(row)
		from, target, ctx := transfer(child)

		defer ctx.Free()

		var order []string

		from.detached = func(n *Base) {
			from.Free()
			n.Free()

			order = append(order, "detached")
		}

		play(&row.Base, func() { order = append(order, "row") })
		play(&child.Base, func() { order = append(order, "child") })

		require.False(t, target.Add(child))
		require.Equal(t, []string{"detached", "child", "row"}, order)
		require.False(t, ctx.Playback.Active())
	})

	for _, name := range []string{"visible", "hidden"} {
		t.Run("Detached frees only the "+name+" descendant", func(t *testing.T) {
			row := newTestRow()
			child := newTestStack(row)
			from, target, ctx := transfer(child)

			defer ctx.Free()

			cleaned := 0

			from.detached = func(*Base) { row.Free() }

			row.SetVisible(name == "visible")
			play(&row.Base, func() { cleaned++ })
			require.Equal(t, row.Visible(), ctx.Playback.Active())

			require.True(t, target.Add(child))
			require.Same(t, target, child.ParentWidget())
			require.Equal(t, 1, cleaned)
			require.False(t, ctx.Playback.Active())
		})
	}

	t.Run("Detached redirects the subtree to another context", func(t *testing.T) {
		row := newTestRow()
		child, other := newTestStack(row), newTestStack()
		from, target, ctx := transfer(child)

		defer ctx.Free()

		next := NewContext(other)
		defer next.Free()

		cleaned := 0

		play(&row.Base, func() { cleaned++ })

		from.detached = func(n *Base) {
			require.True(t, other.Add(n))
			play(&row.Base, nil)
		}

		require.False(t, target.Add(child))
		require.Same(t, other, child.ParentWidget())
		require.Equal(t, 1, cleaned)
		require.False(t, ctx.Playback.Active())
		require.True(t, next.Playback.Active())
	})

	t.Run("Detached frees the destination before mount", func(t *testing.T) {
		child := newTestRow()
		from, target, ctx := transfer(child)

		defer ctx.Free()

		cleaned := 0

		from.detach = func(n *Base) { play(n, func() { cleaned++ }) }
		from.detached = func(*Base) { target.Free() }

		require.False(t, target.Add(child))
		require.Nil(t, child.Parent())
		require.Equal(t, 1, cleaned)
		require.False(t, ctx.Playback.Active())
	})

	t.Run("a successful transfer keeps playback in the same context", func(t *testing.T) {
		child := newTestRow()
		from, target := newTestStack(child), newTestStack()
		ctx := NewContext(newTestStack(from, target))

		defer ctx.Free()

		anim.Setter(child.SetHeight).To(3).Repeat(-1).Play(child.AnimationPlayer()).Release()
		require.True(t, target.Add(child))
		require.True(t, ctx.Playback.Active())
		target.Remove(child)
		require.False(t, ctx.Playback.Active())
	})

	t.Run("DetachHookReparents", func(t *testing.T) {
		target, other, child := newTestStack(), newTestStack(), newTestStack()
		from := &detachFixture{detached: func(*Base) {}}
		InitBase(from, from.Component())

		from.detach = func(n *Base) {
			from.detach = func(*Base) { t.Fatal("called Detach twice") }

			require.True(t, other.Add(n))
		}
		from.Add(child)
		require.False(t, target.Add(child))
		require.Same(t, other.BaseWidget(), child.parent)
		require.Same(t, child, other.Child(0))
		require.Zero(t, target.ChildCount())
	})

	calls := 0
	stateful := &acceptingClass{
		Meta: Metadata{Name: "stateful"},
		accept: func(child *Base) bool {
			calls++

			return calls == 1
		},
	}
	from := newTestStack()
	to := InitBase(stateful, stateful.Component())
	child := newTestStack().BaseWidget()
	from.Add(child)

	require.True(t, stateful.Add(child))
	require.Equal(t, 1, calls)
	require.Equal(t, to, child.parent)
	require.Same(t, child, to.ChildBase(0))
	require.Zero(t, from.ChildCount())
}

func TestBaseOf(t *testing.T) {
	t.Run("BaseOfNilWidget", func(t *testing.T) {
		var widget *baseOfTestWidget

		require.Nil(t, BaseOf(widget))
		require.Nil(t, InitWidget(widget))
		require.Nil(t, As[*baseOfTestWidget](widget))
	})

	t.Run("BaseOfWidget", func(t *testing.T) {
		widget := &baseOfTestWidget{}
		require.Same(t, &widget.Base, BaseOf(widget))
	})
}

func TestAnimationOwner(t *testing.T) {
	t.Run("ExplicitPlayerKeepsConcreteOwner", func(t *testing.T) {
		w := &clockFixture{clock: anim.NewPlayer()}
		InitBase(w)

		ctx := NewContext(newTestStack(w))

		defer ctx.Free()

		anim.Setter(w.SetHeight).To(3).Repeat(-1).Play(ctx.Playback.For(w)).Release()
		w.Free()
		require.False(t, ctx.Playback.Active())

		var absent *anim.Player

		require.Nil(t, absent.For(w).Player())
	})

	t.Run("EmbeddedBaseUsesConcreteOwner", func(t *testing.T) {
		w := &animationFixture{}
		InitBase(w)

		ctx := NewContext(newTestStack(w))

		defer ctx.Free()

		anim.Setter(w.SetHeight).To(3).Repeat(-1).Play(ctx.Playback.For(BaseOf(w))).Release()
		require.Equal(t, 1, w.refs)
		w.Free()
		require.False(t, ctx.Playback.Active())
		require.Zero(t, w.refs)
	})

	t.Run("CancelByEmbeddedBase", func(t *testing.T) {
		w := &animationFixture{}
		InitBase(w)

		ctx := NewContext(newTestStack(w))

		defer ctx.Free()

		base := BaseOf(w)
		anim.Setter(w.SetHeight).To(3).Repeat(-1).Play(ctx.Playback.For(base)).Release()
		ctx.Playback.CancelOwner(base)
		require.Zero(t, w.refs)
	})
}

func TestBase_AnimationVisible(t *testing.T) {
	anchor := newPropFixture()

	anchor.Collapsed = true

	ctx := NewContext(anchor)

	defer ctx.Free()

	layer := newPropFixture()
	child := newTestStack()
	require.True(t, layer.Add(child))
	require.True(t, ctx.Layers.Mount(Layer{Widget: layer, Position: AfterHeader, Anchor: anchor}))
	require.True(t, layer.AnimationVisible())
	require.True(t, child.AnimationVisible())

	layer.Collapsed = true
	require.True(t, layer.AnimationVisible())
	require.False(t, child.AnimationVisible())

	layer.Collapsed = false

	child.SetLayoutVisible(false)
	require.False(t, child.AnimationVisible())
	child.SetLayoutVisible(true)
	layer.SetLayoutVisible(false)
	require.False(t, layer.AnimationVisible())
	require.False(t, child.AnimationVisible())
}

func TestBase_AnimationPlayer(t *testing.T) {
	t.Run("RemoveSiblingDuringAdoption", func(t *testing.T) {
		first, second := newTestStack(), newTestStack()
		parent := newTestStack(first, second)
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()
		defer second.Free()

		var x int

		v := anim.DefaultMotionVars()

		v.Events = anim.EvMotionInterrupt
		v.On = func(*anim.Motion, int) { parent.Remove(second) }
		anim.Value(&x).To(1).Options(v).Play(ctx.Playback).Release()
		anim.Value(&x).To(2).Play(first.AnimationPlayer()).Release()
		anim.Setter(second.SetHeight).To(3).Repeat(-1).Play(second.AnimationPlayer()).Release()
		root.Add(parent)
		require.Nil(t, second.parent)
		require.False(t, second.AnimationPlayer().Player().Active())
	})

	t.Run("WidgetMethodCannotRedirectPlayback", func(t *testing.T) {
		w := &clockFixture{clock: anim.NewPlayer()}
		InitBase(w)

		ctx := NewContext(newTestStack(w))

		defer ctx.Free()

		anim.Setter(w.SetHeight).To(3).Repeat(-1).Play(w.AnimationPlayer()).Release()
		require.True(t, ctx.Playback.Active())
		require.Same(t, ctx.Playback, ctx.Playback.For(w).Player())
		w.Free()
		require.False(t, w.clock.Active())
		require.Zero(t, w.refs)
	})

	t.Run("DetachedDuringAdoption", func(t *testing.T) {
		leaf := newTestStack()
		child := newTestStack(leaf)
		sibling := newTestStack()
		parent := newTestStack(child, sibling)
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()
		defer child.Free()

		var x int

		v := anim.DefaultMotionVars()

		v.Events = anim.EvMotionInterrupt
		v.On = func(*anim.Motion, int) {
			parent.Remove(child)
			anim.Setter(child.SetHeight).To(3).Play(child.AnimationPlayer()).Release()
			anim.Setter(leaf.SetHeight).To(3).Play(leaf.AnimationPlayer()).Release()
		}
		anim.Value(&x).To(1).Options(v).Play(ctx.Playback).Release()
		anim.Value(&x).To(2).Play(child.AnimationPlayer()).Release()
		anim.Setter(sibling.SetHeight).To(3).Play(sibling.AnimationPlayer()).Release()
		root.Add(parent)
		require.Nil(t, child.parent)
		require.True(t, child.AnimationPlayer().Player().Active())
		require.True(t, leaf.AnimationPlayer().Player().Active())

		require.True(t, ctx.Playback.Active())

		parent.Remove(sibling)
		sibling.Free()
		require.False(t, ctx.Playback.Active())
	})

	t.Run("GetterReparentsBeforePlay", func(t *testing.T) {
		w := newTestStack()
		a := NewContext(newTestStack(w))

		defer a.Free()

		root := newTestStack()
		b := NewContext(root)

		defer b.Free()

		get := func() int {
			root.Add(w)

			return 0
		}
		anim.Bind(get, func(int) {}).To(1).Play(w.AnimationPlayer()).Release()
		require.False(t, a.Playback.Active())
		require.True(t, b.Playback.Active())
	})

	t.Run("ConcreteLifecycle", func(t *testing.T) {
		w := &animationFixture{}
		InitBase(w)

		ctx := NewContext(newTestStack(w))

		defer ctx.Free()

		m := anim.Setter(w.SetHeight).To(3).Play(w.AnimationPlayer())
		require.Equal(t, 1, w.refs)
		w.Free()
		require.False(t, ctx.Playback.Active())
		require.Equal(t, 1, w.refs)
		m.Release()
		require.Zero(t, w.refs)
	})

	t.Run("SavedScopeFollowsOwner", func(t *testing.T) {
		child := newTestStack()
		detached := child.AnimationPlayer()
		a := NewContext(newTestStack(child))

		defer a.Free()

		move := anim.Setter(child.SetHeight).To(3)
		move.Play(detached).Release()
		require.True(t, a.Playback.Active())

		mounted := child.AnimationPlayer()
		saved := a.Playback.For(BaseOf(child))
		root := newTestStack()
		b := NewContext(root)

		defer b.Free()

		require.True(t, root.Add(child))
		require.Same(t, b.Playback, mounted.Player())
		require.Same(t, a.Playback, saved.Player())

		move.Key(child).Play(saved).Release()
		require.True(t, a.Playback.Active())
		saved.CancelKey(child)
		require.False(t, a.Playback.Active())

		move.Play(mounted).Release()
		require.False(t, a.Playback.Active())
		require.True(t, b.Playback.Active())
		child.Free()
		require.False(t, b.Playback.Active())
	})
}

func TestBase_AnimationClock(t *testing.T) {
	play := func(w Widget, v *anim.MotionVars) *anim.Motion {
		n := BaseOf(w)
		a := anim.Setter(n.SetHeight).From(1).To(3)

		if v != nil {
			a = a.Options(*v)
		}

		return a.Play(n.AnimationPlayer())
	}

	t.Run("FreeCancelsCleanupPlayback", func(t *testing.T) {
		child := newTestStack()
		ctx := NewContext(newTestStack(child))

		defer ctx.Free()

		v := anim.DefaultMotionVars()

		v.Cleanup = func() {
			play(child, nil).Release()
		}
		play(child, &v).Release()
		child.Free()
		require.False(t, child.AnimationPlayer().Player().Active())
	})

	t.Run("CleanupKillsNextMotion", func(t *testing.T) {
		child := newTestStack()
		a := NewContext(newTestStack(child))

		defer a.Free()

		root := newTestStack()
		b := NewContext(root)

		defer b.Free()

		play(child, nil).Release()

		middle := play(child, nil)

		defer middle.Release()

		v := anim.DefaultMotionVars()

		v.Cleanup = middle.Cancel
		play(child, &v).Release()
		require.True(t, root.Add(child))
		require.False(t, a.Playback.Active())
	})

	t.Run("CleanupStartsMotionDuringMove", func(t *testing.T) {
		child := newTestStack()
		a := NewContext(newTestStack(child))

		defer a.Free()

		root := newTestStack()
		b := NewContext(root)

		defer b.Free()

		v := anim.DefaultMotionVars()

		v.Cleanup = func() {
			play(child, nil).Release()
		}
		play(child, &v).Release()
		require.True(t, root.Add(child))
		require.False(t, a.Playback.Active())
		require.True(t, b.Playback.Active())
	})

	t.Run("CompletedHandleAfterFree", func(t *testing.T) {
		w := newTestStack()
		ctx := NewContext(w)
		ctx.Playback.SetClock(nil)

		m := play(w, nil)

		defer m.Release()

		ctx.Playback.Tick(time.Time{})
		ctx.Playback.Tick(time.Time{}.Add(500 * time.Millisecond))
		require.False(t, ctx.Playback.Active())
		ctx.Free()

		other := NewContext(w)

		defer other.Free()

		w.SetHeight(7)

		m.Restart()
		require.InDelta(t, float32(7), w.HeightUnits, 0)
	})

	t.Run("MountCompletedTimeline", func(t *testing.T) {
		w := newTestStack()
		player := w.AnimationPlayer().Player()
		tl := player.Timeline(nil)

		defer tl.Release()

		m := play(w, nil)
		tl.Add(m, "0")
		m.Release()
		player.Tick(time.Time{})
		player.Tick(time.Time{}.Add(500 * time.Millisecond))
		require.False(t, player.Active())

		ctx := NewContext(w)

		defer ctx.Free()

		tl.Restart()
		require.True(t, ctx.Playback.Active())
		require.False(t, player.Active())
	})

	t.Run("ContextFreeStopsOwnedMotions", func(t *testing.T) {
		for _, header := range []bool{false, true} {
			child := newTestStack()
			root := newTestStack(child)
			ctx := NewContext(root)

			if header {
				child = newTestStack()
				ctx.SetHeader(newTestStack(child))
			}

			play(child, nil).Release()
			require.True(t, ctx.Playback.Active())
			ctx.Free()
			require.False(t, ctx.Playback.Active())
		}
	})

	t.Run("FreeStopsConcreteWidgetMotion", func(t *testing.T) {
		w := newPropFixture()
		anim.Setter(w.SetValue).To(1).Play(w.AnimationPlayer()).Release()
		require.True(t, w.AnimationPlayer().Player().Active())
		w.Free()
		require.False(t, w.AnimationPlayer().Player().Active())
	})
}

func newPropFixture() *propFixture {
	w := &propFixture{}
	InitBase(w, w.Component())

	return w
}

func (w *propFixture) ActiveEdit() *text.Editor {
	return w.Edit
}

func (w *propFixture) ClearEdit() {
	w.Edit = nil
}

func (w *propFixture) IsCollapsed() bool {
	return w.Collapsed
}

func (w *propFixture) ScalarValue() float64 {
	return w.Value
}

func (w *propFixture) SetValue(value float64) {
	RecordUndo(w, UndoNumber)

	w.Value = value
	Changed(w)
}

func (w *propFixture) TextValue() string {
	return w.Text
}

func (w *propFixture) SetTextValue(value string) {
	w.Text = value
}

func (w *propFixture) SetValueString(value string) {
	RecordUndo(w, UndoText)

	w.Text = value
	Changed(w)
}

func (c *freeFixture) Destroy() {
	c.free()
}

func (*pressFixture) Press(*input.Event) int {
	return 1
}

func newTestStack(children ...Widget) *stackFixture {
	w := &stackFixture{}

	w.Meta = Metadata{Name: "column"}

	InitBase(w, w.Component())

	for _, c := range children {
		w.Add(c)
	}

	return w
}

func newTestRow() *rowFixture {
	w := &rowFixture{}
	InitBase(w)

	w.Meta.Name = "row"

	return w
}

func newTestCaption(label string) *captionFixture {
	w := &captionFixture{}
	InitBase(w)

	w.Text = label

	return w
}

func (w *captionFixture) Layout(rd *Renderer, _ Constraints) (width, height float32) {
	return rd.TextWidth(w.Text, false) + 2*rd.LayoutPad(), rd.LayoutUnit()
}

func (*declaredChildrenFixture) ChildCount() int {
	return 2
}

func (w *declaredChildrenFixture) Child(i int) Widget {
	switch i {
	case 0:
		return w.first
	case 1:
		return w.second
	}

	return nil
}

func (*incompleteFixture) ChildCount() int {
	return 1
}

func (c *acceptingClass) Accept(child *Base) bool {
	return c.accept(child)
}

func (w *animationFixture) RetainAnimation() {
	w.refs++
}

func (w *animationFixture) ReleaseAnimation() {
	w.refs--
}

func (w *clockFixture) AnimationClock() *anim.Player {
	return w.clock
}

func (w *clockFixture) AnimationOwner() any {
	return w.clock
}
