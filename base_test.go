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
	accept func(*Base) bool
}

func (c *acceptFixture) Accept(child *Base) bool {
	return c.accept(child)
}

type detachFixture struct {
	Base
	detach   func(*Base)
	detached func(*Base)
}

func (c *detachFixture) Detach(child *Base) {
	c.detach(child)
}

func (c *detachFixture) Detached(child *Base) {
	c.detached(child)
}

type propFixture struct {
	Base
	ChangeHook
	AnimationProgress
	Edit      *text.Editor
	Collapsed bool
	Value     float64
	Text      string
}

func newPropFixture() *propFixture {
	w := &propFixture{}
	InitBase(w)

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

type freeFixture struct {
	Base
	free func()
}

func (c *freeFixture) Destroy() {
	c.free()
}

type pressFixture struct{ Base }

func (*pressFixture) Press(*input.Event) int {
	return 1
}

type stackFixture struct {
	Base
}

func newTestStack(children ...Widget) *stackFixture {
	w := &stackFixture{}

	w.Meta = Metadata{Name: "column"}

	InitBase(w)

	for _, c := range children {
		w.Add(c)
	}

	return w
}

type rowFixture struct{ Base }

func newTestRow() *rowFixture {
	w := &rowFixture{}
	InitBase(w)

	w.Meta.Name = "row"

	return w
}

type captionFixture struct {
	Base
	Text string
}

func newTestCaption(label string) *captionFixture {
	w := &captionFixture{}
	InitBase(w)

	w.Text = label

	return w
}

func (w *captionFixture) Measure(rd *Renderer) (width, height float32) {
	return rd.TextWidth(w.Text, false) + 2*rd.LayoutPad(), rd.LayoutUnit()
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
			"BG", "Hot", "DragMode", "Edit", "Image", "ImageFit", "ImageFrame",
		} {
			obj, _, _ := types.LookupFieldOrMethod(base, false, pkg, name)
			_, found := obj.(*types.Var)
			require.False(t, found, "Base field %s", name)
		}

		methods := types.NewMethodSet(types.NewPointer(base))

		for _, name := range []string{
			"SetFlag", "SetRef", "SetNoPropagate", "SetCollapsed", "SetInteger", "SetVertical",
			"Numeric", "Choices", "Field", "Links", "Offsets", "SetNum", "GetNum", "SetStr", "GetStr",
			"SetStrs", "GetStrs", "SetText", "SetLabel", "SetIcon", "SetValue", "SetValueSilent",
			"SetValueInitial", "SetMin", "SetMask", "SetTextValue", "TextValue", "SetItems", "SetIcons",
			"SetScrollX", "SetFactor", "SetColor", "ColorValue", "SetCurrent", "SetSpacing", "SetRows",
			"SetBG", "SetImage", "SetVideo", "ItemText", "ItemIcon", "SetDescription", "SetTooltip",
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
		root := InitBase(picky)
		require.False(t, root.Add(newTestStack()))
		require.True(t, root.Add(newTestRow()))
	})

	t.Run("DetachHooks", func(t *testing.T) {
		var (
			detached *Base
			hooked   *detachFixture
		)

		hooked = &detachFixture{
			Meta:     Metadata{Name: "hooked"},
			detach:   func(c *Base) { require.Equal(t, hooked.BaseWidget(), c.Parent) },
			detached: func(c *Base) { detached = c },
		}

		root := InitBase(hooked)
		child := newTestStack().BaseWidget()
		root.Add(child)
		root.Remove(child)
		require.Equal(t, child, detached)
		require.Nil(t, child.Parent)
	})
}

func TestBase_Ctx(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	require.Equal(t, ctx, root.Ctx())

	child := newTestStack().BaseWidget()
	root.Add(child)
	require.Equal(t, ctx, child.Ctx())

	// forget clears the interaction state of a leaving subtree
	ctx.Hover = child
	ctx.forget(root)
	require.Nil(t, ctx.Hover)
}

func TestContext_MeasureReset(t *testing.T) {
	a, b := NewContext(newTestStack()), NewContext(newTestStack())
	defer a.Free()
	defer b.Free()

	a.Layout()
	b.Layout()

	first, second := a.Root.natGen, b.Root.natGen

	a.MeasureReset()
	require.True(t, a.LayoutDirty)
	require.False(t, b.LayoutDirty)
	a.Layout()
	Natural(b.Root, b.RD)

	require.NotSame(t, first, a.Root.natGen)
	require.Same(t, second, b.Root.natGen)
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
			ctx := NewContext(nil)
			defer ctx.Free()

			parent := &detachFixture{detach: func(*Base) {}}
			InitBase(parent)

			parent.detached = func(n *Base) {
				if kind == "popup" {
					ctx.Popups.Open(n, ctx.Root, nil)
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

	t.Run("Detached remounts a retained descendant across clocks", func(t *testing.T) {
		parent := &detachFixture{detach: func(*Base) {}}
		InitBase(parent)

		child := InitBase(new(wakeProbe))

		child.Retained = true

		destroyed := 0
		subtree := InitBase(&freeFixture{free: func() { destroyed++ }})
		subtree.Add(child)
		parent.Add(subtree)

		sibling := InitBase(new(wakeProbe))
		src := NewContext(newTestStack(parent, sibling))

		defer src.Free()

		dst := NewContext(newTestStack())
		defer dst.Free()

		src.SetHost(&virtualTimerHost{now: time.Unix(0, 0)})
		dst.SetHost(&virtualTimerHost{now: time.Unix(7200, 0)})

		parent.detached = func(n *Base) { require.True(t, dst.Root.Add(n)) }

		sibling.RequestFrame(4 * time.Hour)
		child.RequestFrame(time.Hour)
		subtree.Free()
		require.Equal(t, 1, destroyed)
		require.Nil(t, subtree.Parent)
		require.Empty(t, dst.Root.Kids)
		require.Nil(t, child.Parent)
		require.Zero(t, dst.nextFrameWake())
		require.Equal(t, sibling.frame.wakeAt, src.nextFrameWake())

		require.True(t, src.Root.Add(child))
		require.Equal(t, time.Hour, src.nextFrameWake().Sub(src.Now()))
	})

	t.Run("destination callbacks cannot restart destruction", func(t *testing.T) {
		var calls []string

		src := &detachFixture{detach: func(*Base) {}}
		dst := &detachFixture{
			detach: func(n *Base) {
				calls = append(calls, "detach")

				n.Free()
			},
			detached: func(n *Base) {
				calls = append(calls, "detached")

				require.False(t, src.Add(n))
			},
		}

		InitBase(src)
		InitBase(dst)

		src.detached = func(n *Base) { require.True(t, dst.Add(n)) }

		child := InitBase(&freeFixture{free: func() { calls = append(calls, "destroy") }})
		src.Add(child)
		child.Free()
		require.Equal(t, []string{"detach", "detached", "destroy"}, calls)
		require.Nil(t, child.Parent)
		require.Empty(t, dst.Kids)
	})

	t.Run("Destroy requests a later sibling frame after remount", func(t *testing.T) {
		parent := &detachFixture{detach: func(*Base) {}}
		InitBase(parent)

		later := InitBase(new(wakeProbe))
		first := InitBase(&freeFixture{free: func() { later.RequestFrame(time.Hour) }})
		subtree := newTestStack(first, later)
		parent.Add(subtree)

		remaining := InitBase(new(wakeProbe))
		ctx := NewContext(newTestStack(parent, remaining))

		defer ctx.Free()

		parent.detached = func(n *Base) { require.True(t, ctx.Root.Add(n)) }

		remaining.RequestFrame(2 * time.Hour)
		subtree.Free()
		require.Equal(t, remaining.frame.wakeAt, ctx.nextFrameWake())
	})

	for _, name := range []string{"same context", "other context", "other header"} {
		t.Run("Detached reattaches to "+name, func(t *testing.T) {
			parent := &detachFixture{detach: func(*Base) {}}
			InitBase(parent)

			child := InitBase(new(wakeProbe))
			parent.Add(child)

			ctx := NewContext(newTestStack(parent))

			defer ctx.Free()

			target := ctx
			if name != "same context" {
				target = NewContext(newTestStack())
				defer target.Free()
			}

			parent.detached = func(n *Base) { require.True(t, target.Root.Add(n)) }
			if name == "other header" {
				parent.detached = func(n *Base) { target.SetHeader(n) }
			}

			sibling := InitBase(new(wakeProbe))
			target.Root.Add(sibling)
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
		parent := newTestStack().BaseWidget()
		child := InitBase(newFreeFixture())
		parent.Add(child)
		parent.Free()
		require.Equal(t, 1, freed)

		// host-owned children are detached, not freed
		freed = 0

		parent2 := newTestStack().BaseWidget()
		child2 := InitBase(newFreeFixture())

		child2.Retained = true
		parent2.Add(child2)
		parent2.Free()
		require.Zero(t, freed)
		require.Nil(t, child2.Parent)
	})

	t.Run("FreeChildSkipsDetachHooks", func(t *testing.T) {
		detached, detachedAfter := 0, 0
		parentCls := &detachFixture{
			Meta:     Metadata{Name: "free-parent"},
			detach:   func(*Base) { detached++ },
			detached: func(*Base) { detachedAfter++ },
		}
		parent := InitBase(parentCls)
		child := newTestStack().BaseWidget()
		parent.Add(child)
		parent.Free()
		require.Zero(t, detached, "C clears the child's parent before freeing")
		require.Zero(t, detachedAfter)
	})
}

type acceptingClass struct {
	Base
	accept func(child *Base) bool
}

func (c *acceptingClass) Accept(child *Base) bool {
	return c.accept(child)
}

func TestBase_Remove(t *testing.T) {
	t.Run("cleanup disables playback", func(t *testing.T) {
		parent := newTestStack(newTestStack())
		ctx := NewContext(newTestStack(parent))

		defer ctx.Free()

		v := anim.DefaultMotionVars()

		v.Cleanup = func() { ctx.Playback = nil }
		anim.Setter(parent.SetHeight).To(3).Options(v).Play(parent.AnimationPlayer()).Release()
		ctx.Root.Remove(parent)
		require.Nil(t, ctx.Playback)
	})

	root := newTestStack().BaseWidget()
	a, b, c := newTestStack().BaseWidget(), newTestStack().BaseWidget(), newTestStack().BaseWidget()
	root.Add(a)
	root.Add(b)
	root.Add(c)

	backing := root.Kids[:3:3]
	root.Remove(a)
	require.Equal(t, []*Base{b, c}, root.Kids)
	require.Nil(t, backing[2], "the vacated slot must not retain the node")
}

func TestBase_AddAt(t *testing.T) {
	t.Run("DetachHookReparents", func(t *testing.T) {
		target, other, child := newTestStack(), newTestStack(), newTestStack()
		from := &detachFixture{detached: func(*Base) {}}
		InitBase(from)

		from.detach = func(n *Base) {
			from.detach = func(*Base) {}

			require.True(t, other.Add(n))
		}
		from.Add(child)
		require.False(t, target.Add(child))
		require.Same(t, other.BaseWidget(), child.Parent)
		require.Same(t, child, other.Child(0))
		require.Empty(t, target.Kids)
	})

	calls := 0
	stateful := &acceptingClass{
		Meta: Metadata{Name: "stateful"},
		accept: func(child *Base) bool {
			calls++

			return calls == 1
		},
	}
	from, to := newTestStack().BaseWidget(), InitBase(stateful)
	child := newTestStack().BaseWidget()
	from.Add(child)

	require.True(t, to.Add(child))
	require.Equal(t, 1, calls)
	require.Equal(t, to, child.Parent)
	require.Equal(t, []*Base{child}, to.Kids)
	require.Zero(t, from.ChildCount())
}

type baseOfTestWidget struct{ Base }

func TestBaseOf(t *testing.T) {
	t.Run("BaseOfNilWidget", func(t *testing.T) {
		var widget *baseOfTestWidget

		require.Nil(t, BaseOf(widget))
		require.Nil(t, constructedBase(widget))
		require.Nil(t, As[*baseOfTestWidget](widget))
	})

	t.Run("BaseOfWidget", func(t *testing.T) {
		widget := &baseOfTestWidget{}
		require.Same(t, &widget.Base, BaseOf(widget))
	})
}

type animationFixture struct {
	Base
	refs int
}

func (w *animationFixture) RetainAnimation() {
	w.refs++
}

func (w *animationFixture) ReleaseAnimation() {
	w.refs--
}

type clockFixture struct {
	animationFixture
	clock *anim.Player
}

func (w *clockFixture) AnimationClock() *anim.Player {
	return w.clock
}

func (w *clockFixture) AnimationOwner() any {
	return w.clock
}

func TestBase_AnimationPlayer(t *testing.T) {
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

	t.Run("RemoveSiblingDuringAdoption", func(t *testing.T) {
		first, second := newTestStack(), newTestStack()
		parent := newTestStack(first, second)
		ctx := NewContext(newTestStack())

		defer ctx.Free()
		defer second.Free()

		var x int

		v := anim.DefaultMotionVars()

		v.Events = anim.EvMotionInterrupt
		v.On = func(*anim.Motion, int) { parent.Remove(second) }
		anim.Value(&x).To(1).Options(v).Play(ctx.Playback).Release()
		anim.Value(&x).To(2).Play(first.AnimationPlayer()).Release()
		anim.Setter(second.SetHeight).To(3).Repeat(-1).Play(second.AnimationPlayer()).Release()
		ctx.Root.Add(parent)
		require.Nil(t, second.Parent)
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
		ctx := NewContext(newTestStack())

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
		ctx.Root.Add(parent)
		require.Nil(t, child.Parent)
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

		b := NewContext(newTestStack())

		defer b.Free()

		get := func() int {
			b.Root.Add(w)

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
		b := NewContext(newTestStack())

		defer b.Free()

		require.True(t, b.Root.Add(child))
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

		b := NewContext(newTestStack())

		defer b.Free()

		play(child, nil).Release()

		middle := play(child, nil)

		defer middle.Release()

		v := anim.DefaultMotionVars()

		v.Cleanup = middle.Cancel
		play(child, &v).Release()
		require.True(t, b.Root.Add(child))
		require.False(t, a.Playback.Active())
	})

	t.Run("CleanupStartsMotionDuringMove", func(t *testing.T) {
		child := newTestStack()
		a := NewContext(newTestStack(child))

		defer a.Free()

		b := NewContext(newTestStack())

		defer b.Free()

		v := anim.DefaultMotionVars()

		v.Cleanup = func() {
			play(child, nil).Release()
		}
		play(child, &v).Release()
		require.True(t, b.Root.Add(child))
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
