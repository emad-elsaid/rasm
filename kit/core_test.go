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

func TestConstructorDefaults(t *testing.T) {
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
}

func TestCustomWidgetProperties(t *testing.T) {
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
}

func TestTreeAddMoveRemove(t *testing.T) {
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
}

func TestAcceptHook(t *testing.T) {
	picky := &acceptFixture{
		Meta:   Metadata{Name: "picky"},
		accept: func(child *Base) bool { return child.Type() == "row" },
	}
	root := InitBase(picky)
	require.False(t, root.Add(newTestStack()))
	require.True(t, root.Add(newTestRow()))
}

func TestRejectedReplacementKeepsBothTrees(t *testing.T) {
	parent := &acceptFixture{accept: func(child *Base) bool { return Is[*rowFixture](child) }}
	InitBase(parent)
	old, next := newTestRow(), newTestCaption("not a row")
	other := newTestStack(next)
	require.True(t, parent.Add(old))
	require.Nil(t, Replace(parent, old, next))
	require.Same(t, old, parent.Child(0))
	require.Same(t, next, other.Child(0))
}

func TestTypedNilChild(t *testing.T) {
	var child *captionFixture
	parent := newTestStack(child)
	require.Zero(t, parent.ChildCount())
	parent.Remove(child)
	require.False(t, parent.Move(child, 0))
}

func TestDetachHooks(t *testing.T) {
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
}

func TestContext(t *testing.T) {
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

func TestHitTest(t *testing.T) {
	type hotWidget struct{ Base }
	interactive := &hotWidget{Meta: Metadata{Name: "hot", Flags: ClsInteractive}}

	root := newTestStack().BaseWidget()
	root.X, root.Y, root.W, root.H = 0, 0, 100, 100
	btn := InitBase(interactive)
	btn.X, btn.Y, btn.W, btn.H = 10, 10, 20, 10
	root.Add(btn)

	require.Equal(t, btn, Hit(root, 15, 15))
	require.Nil(t, Hit(root, 50, 50))  // a plain container is not interactive
	require.Nil(t, Hit(root, 150, 15)) // outside

	// an invisible child is not hit
	btn.SetLayoutVisible(false)
	require.Nil(t, Hit(root, 15, 15))
}

func TestInitialValueKeepsFirstDefault(t *testing.T) {
	w := newPropFixture()
	w.SetValueInitial(0.5)
	require.True(t, w.defaultSet)
	w.SetValueInitial(2)
	require.Equal(t, 2.0, w.Value)

	w.SetMin(0)
	w.SetMax(1)
	w.SetValueInitial(2)
	require.Equal(t, 1.0, w.Value)
	w.SetValueSilent(-1)
	require.Zero(t, w.Value)
	require.Equal(t, 0.5, w.Defval)
}

func TestSetItemsStalesAncestors(t *testing.T) {
	n := newPropFixture()
	root := newTestStack(n)
	n.NatGen, root.NatGen = 7, 7
	n.arrange = false
	root.arrange = false

	n.SetItems([]string{"x"})
	require.Zero(t, n.NatGen)
	require.Zero(t, root.NatGen)
	require.NotZero(t, n.arrange)
	require.NotZero(t, root.arrange)
}

func TestMeasureEpoch(t *testing.T) {
	n := newTestStack().BaseWidget()
	require.Zero(t, n.NatGen) // starts stale
	MeasureReset()
	n.Stale()
	require.Zero(t, n.NatGen)
	require.True(t, n.arrange)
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
	w := newPropFixture()
	w.OnChange = func() { t.Error("unexpected change notification") }
	w.SetValueInitial(1)
	w.SetValue(1)
	w.SetValueSilent(2)
	require.Equal(t, 2.0, w.Value)
}

func TestIntegerValueRounds(t *testing.T) {
	w := newPropFixture()
	w.SetInteger(true)
	w.SetValueInitial(1.6)
	require.Equal(t, 2.0, w.Value)
	w.SetValueInitial(1.4)
	require.Equal(t, 1.0, w.Value)
}

func TestBaseSetters(t *testing.T) {
	n := newTestStack()
	n.SetWeight(2)
	n.SetFill(true)
	n.SetDescription("tooltip")
	require.Equal(t, float32(2), n.Weight)
	require.Equal(t, 1, n.Fill)
	require.Equal(t, "tooltip", n.Desc)
	n.SetFill(false)
	require.Zero(t, n.Fill)

	n.SetCursor(0)
	require.Equal(t, 1, n.CursorOverride)
	n.SetCursor(-3)
	require.Zero(t, n.CursorOverride)
}

func TestSameCaptionStillRelayouts(t *testing.T) {
	w := newTestCaption("")
	w.SetText("hello")
	ctx := NewContext(w)
	ctx.LayoutDirty = false
	w.SetText("hello")
	require.Equal(t, "hello", w.Text)
	require.Empty(t, ctx.Dirty)
	require.True(t, ctx.LayoutDirty)
}

func TestTextValueNotifications(t *testing.T) {
	w := newPropFixture()
	var changes []string
	w.OnChange = func() { changes = append(changes, w.TextValue()) }
	w.SetPlaceholder("hint")
	w.SetTextValue("first")
	require.Equal(t, "hint", w.Placeholder)
	require.Equal(t, "first", w.TextValue())
	w.SetValueString("second")
	w.SetValueString("second")
	require.Equal(t, []string{"second"}, changes)
}

func TestFlagForgetOnHide(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	child := newTestStack().BaseWidget()
	root.Add(child)
	ctx.Hover = child
	ctx.Grab = child
	root.SetVisible(false)
	require.Nil(t, ctx.Hover)
	require.Nil(t, ctx.Grab)
}

func TestNodeInPopupWalksClassFlags(t *testing.T) {
	type popupWidget struct{ Base }
	menu := InitBase(&popupWidget{Meta: Metadata{Name: "test_popup", Flags: ClsPopup}})
	item := newTestStack().BaseWidget()
	menu.Add(item)
	require.True(t, nodeInPopup(item)) // an item inside the popup
	require.True(t, nodeInPopup(menu)) // the popup itself
	require.False(t, nodeInPopup(newTestStack().BaseWidget()))
}

func TestChangedPayloadCarriesValue(t *testing.T) {
	root := newTestStack().BaseWidget()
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
	w := newPropFixture()
	root.Add(w)
	w.SetValue(3.5)
	require.InDelta(t, 3.5, got, 0)
}

func TestFreeRecursesIntoRefLessChildren(t *testing.T) {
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
}

func TestHitAt(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 100
	root.X, root.Y, root.W, root.H = 0, 0, 200, 100
	b := InitBase(&pressFixture{Meta: Metadata{Name: "hit-probe", Flags: ClsInteractive}})
	b.X, b.Y, b.W, b.H = 10, 10, 50, 20
	root.Add(b)
	require.Equal(t, b, ctx.HitAt(20, 15))
}

func TestFreeChildSkipsDetachHooks(t *testing.T) {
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
}

func TestVersionIntAndAtLeast(t *testing.T) {
	require.Equal(t, 600, VersionInt())
	require.True(t, VersionAtLeast(0, 6, 0))
	require.False(t, VersionAtLeast(0, 7, 0))
}

func TestColorValueIndependentOfBackground(t *testing.T) {
	w := newPropFixture()
	var changes []Color
	w.OnChange = func() { changes = append(changes, w.ColorValue()) }
	w.SetColor([4]float32{1.5, -0.5, 0.25, 2})
	bg := [4]float32{2, 0, 0, 1}
	w.SetBG(bg)
	require.Equal(t, Color{1, 0, 0.25, 1}, w.ColorValue())
	require.True(t, w.HasBG)

	w.SetValueColor(Color{0, 2, 0, 1})
	w.SetValueColor(Color{0, 1, 0, 1})
	require.Equal(t, []Color{{0, 1, 0, 1}}, changes)
	require.Equal(t, bg, w.BG)
	w.SetBG([4]float32{})
	require.False(t, w.HasBG)
}

type acceptingClass struct {
	Base
	accept func(child *Base) bool
}

func (c *acceptingClass) Accept(child *Base) bool {
	return c.accept(child)
}

func TestDetachClearsVacatedSlot(t *testing.T) {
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

func TestAddAtAcrossParentsAcceptsOnce(t *testing.T) {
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

func TestContextForgetAndFreeClearAnim(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	a, b, c := newTestStack().BaseWidget(), newTestStack().BaseWidget(), newTestStack().BaseWidget()
	root.Add(a)
	root.Add(b)
	root.Add(c)
	ctx.Anim = []*Base{a, b, c}
	ctx.AnimStart = []float64{1, 2, 3}
	ctx.AnimFrom = []float32{1, 2, 3}
	backing := ctx.Anim[:3:3]
	ctx.forget(a)
	require.Equal(t, []*Base{c, b}, ctx.Anim)
	require.Nil(t, backing[2], "vacated Anim slot must be cleared")

	ctx.Anim = []*Base{b, c}
	ctx.AnimStart = []float64{1, 2}
	ctx.AnimFrom = []float32{1, 2}
	ctx.Free()
	require.Nil(t, ctx.Anim)
	require.Nil(t, ctx.AnimStart)
	require.Nil(t, ctx.AnimFrom)
}

type baseOfTestWidget struct{ Base }

func TestBaseOfNilWidget(t *testing.T) {
	var widget *baseOfTestWidget
	require.Nil(t, BaseOf(widget))
	require.Nil(t, constructedBase(widget))
	require.Nil(t, As[*baseOfTestWidget](widget))
}

func TestBaseOfWidget(t *testing.T) {
	widget := &baseOfTestWidget{}
	require.Same(t, &widget.Base, BaseOf(widget))
}
