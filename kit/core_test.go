// Tests for the kit node foundation, against the C behavior.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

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
	ChangeHook
	AnimationProgress
	Background
	Disclosure
	HoverIndex
	Editing
	Base
	LabelText
	LeadingIcon
	NumericRange
	FieldStyle
	TextInput
	ChoiceItems
	IconItems
	VerticalScroll
	HorizontalScroll
	FactorValue
	ColorField
	Selection
}

func newPropFixture() *propFixture {
	w := &propFixture{}
	InitBase(
		w,
		&w.Background,
		&w.Disclosure,
		&w.HoverIndex,
		&w.LabelText,
		&w.LeadingIcon,
		&w.NumericRange,
		&w.FieldStyle,
		&w.TextInput,
		&w.ChoiceItems,
		&w.IconItems,
		&w.VerticalScroll,
		&w.HorizontalScroll,
		&w.FactorValue,
		&w.ColorField,
		&w.Selection,
	)

	return w
}

type freeFixture struct {
	Base
	free func()
}

func (c *freeFixture) Destroy() {
	c.free()
}

type pressFixture struct{ Base }

func (*pressFixture) Press(*InputEvent) int {
	return 1
}

type stackFixture struct {
	Base
	StackLayout
}

func newTestStack(children ...Widget) *stackFixture {
	w := &stackFixture{}
	w.Meta = Metadata{Name: "column", Caps: CapColumn}

	return InitStack(w, StackOpt{}, children)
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
	Caption
}

func newTestCaption(text string) *captionFixture {
	w := &captionFixture{}
	InitBase(w, &w.Caption)
	w.SetText(text)

	return w
}

func (w *captionFixture) Measure(rd *Renderer) (int, int) {
	return int(rd.TextWidth(w.Text, false)) + 2*rd.Pad(), rd.Unit()
}

type scalarFixture struct {
	Base
	Scalar
	FactorValue
}

func newTestScalar() *scalarFixture {
	w := &scalarFixture{}
	InitBase(w, &w.Scalar, &w.FactorValue)

	return w
}

func CheckBaseDefaults(t *testing.T) {
	t.Run("ConstructorDefaults", func(t *testing.T) {
		n := newTestStack()
		require.NotNil(t, n)
		require.Equal(t, "column", n.Type())
		require.True(t, n.Visible())
		require.True(t, n.Enabled())
		require.True(t, n.Visible())
		require.True(t, n.arrange)
		require.InDelta(t, 1.0, n.Weight, 0)
		require.Equal(t, CnrAll, n.Corners)
		require.Equal(t, -1, n.Spacing)

		w := newPropFixture()
		require.Equal(t, 0.1, w.Step)
		require.Zero(t, w.Vmin)
		require.Equal(t, 1.0, w.Vmax)
		require.Equal(t, 3, w.Precision)
		require.Equal(t, -1, w.Hot)
	})

	t.Run("CustomWidgetProperties", func(t *testing.T) {
		w := newPropFixture()
		w.SetMin(-2)
		w.SetMax(4)
		w.SetValue(8)
		require.Equal(t, 4.0, w.Value)
		require.Equal(t, 4.0, w.Vmax)
		w.SetItems([]string{"A", "B"})
		require.Equal(t, 1.0, w.Value)
		require.Equal(t, []string{"A", "B"}, w.Items)
		w.SetCurrent(1)
		require.Equal(t, 1, w.Current)
		w.SetValueSilent(0)
		require.Equal(t, 1, w.Current)
		w.SetPrecision(99)
		require.Equal(t, 99, w.Precision)

		BeginEdit(w, "secret", false)
		w.SetMask("•")
		require.Equal(t, '•', w.Mask)
		require.Equal(t, w.Mask, w.Edit.Mask)
		w.SetScrollX(12)
		require.Equal(t, 12, w.ScrollX)
		w.SetFactor(0.25)
		require.Equal(t, 0.25, w.Factor)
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
		var detached *Base
		var hooked *detachFixture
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

func CheckTreeInsertion(t *testing.T) {
	t.Run("TreeAddMoveRemove", func(t *testing.T) {
		root := newTestStack().BaseWidget()
		a, b, c := newTestStack(), newTestRow(), newTestStack()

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
	})

	t.Run("TypedNilChild", func(t *testing.T) {
		var child *captionFixture
		parent := newTestStack(child)
		require.Zero(t, parent.ChildCount())
		parent.Remove(child)
		require.False(t, parent.Move(child, 0))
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

func TestMeasureReset(t *testing.T) {
	n := newTestStack().BaseWidget()
	require.Zero(t, n.NatGen) // starts stale
	MeasureReset()
	n.Stale()
	require.Zero(t, n.NatGen)
	require.True(t, n.arrange)
}

func TestBase_Relayout(t *testing.T) {
	w := newTestCaption("")
	w.SetText("hello")
	ctx := NewContext(w)
	ctx.LayoutDirty = false
	w.SetText("hello")
	require.Equal(t, "hello", w.Text)
	require.Empty(t, ctx.Dirty)
	require.True(t, ctx.LayoutDirty)
}

func TestBase_Free(t *testing.T) {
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

	t.Run("CustomFreeClearsRegistrySlot", func(t *testing.T) {
		a, b := newCustomFixture().BaseWidget(), newCustomFixture().BaseWidget()
		before := len(customsSnapshot())
		a.Free()
		b.Free()
		require.Equal(t, before-2, len(customsSnapshot()))
		customsMu.Lock()
		defer customsMu.Unlock()

		for _, c := range customs[len(customs):cap(customs)] {
			require.Nil(t, c, "vacated registry slots hold no pointer")
		}
	})
}

func TestVersionInt(t *testing.T) {
	require.Equal(t, 600, VersionInt())
	require.True(t, VersionAtLeast(0, 6, 0))
	require.False(t, VersionAtLeast(0, 7, 0))
}

type acceptingClass struct {
	Base
	accept func(child *Base) bool
}

func (c *acceptingClass) Accept(child *Base) bool {
	return c.accept(child)
}

func TestBase_Remove(t *testing.T) {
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
