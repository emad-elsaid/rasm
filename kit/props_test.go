// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCaption_SetText(t *testing.T) {
	base := reflect.TypeFor[*Base]()
	for field := range base.Elem().Fields() {
		require.False(t, field.Type.Kind() == reflect.Interface && field.Type.NumMethod() == 0,
			"untyped Base field %s", field.Name)
	}

	for _, name := range []string{
		"Flags", "LayoutData", "User", "Ref", "Anim", "ViewSeen", "Collapsed", "Vector",
		"OnClick", "OnChange", "Opaque",
		"extras", "Text", "Label", "Icon", "IconOn", "Value", "Defval", "Color",
		"Spacing", "Padding", "Rows", "Columns", "Current", "Items", "Mask", "Factor", "ScrollX",
		"BG", "Hot", "DragMode", "Edit", "Image", "ImageFit", "ImageFrame",
	} {
		_, found := base.Elem().FieldByName(name)
		require.False(t, found, "Base field %s", name)
	}

	for _, name := range []string{
		"SetFlag", "SetRef", "SetNoPropagate", "SetCollapsed", "SetInteger", "SetVertical",
		"Numeric", "Choices", "Field", "Links", "Offsets", "SetNum", "GetNum", "SetStr", "GetStr",
		"SetStrs", "GetStrs", "SetText", "SetLabel", "SetIcon", "SetValue", "SetValueSilent",
		"SetValueInitial", "SetMin", "SetMask", "SetTextValue", "TextValue", "SetItems", "SetIconNames",
		"SetScrollX", "SetFactor", "SetColor", "ColorValue", "SetCurrent", "SetSpacing", "SetRows",
		"SetBG", "SetImage", "SetVideo", "ItemText", "ItemIcon",
	} {
		_, found := base.MethodByName(name)
		require.False(t, found, "Base method %s", name)
	}
}

func TestFieldStyle_SetMask(t *testing.T) {
	for _, tc := range []struct {
		name, v string
		want    rune
	}{
		{"set", "x", 'x'},
		{"first multibyte rune", "éx", 'é'},
		{"empty clears", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := newPropFixture()
			n.SetMask("*")
			n.SetMask(tc.v)
			require.Equal(t, tc.want, n.Mask)
		})
	}
}

func TestChoiceItems_SetItems(t *testing.T) {
	t.Run("SetItemsStalesAncestors", func(t *testing.T) {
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
	})

	t.Run("ChoiceListsCopyInputs", func(t *testing.T) {
		w := newPropFixture()
		items := []string{"Open", "Save"}
		w.SetItems(items)
		items[0] = ""
		require.Equal(t, []string{"Open", "Save"}, w.Items)

		w.SetValueSilent(1)
		w.SetItems(nil)
		require.Empty(t, w.Items)
		require.Zero(t, w.Value)
	})
}

func TestIconItems_SetIconNames(t *testing.T) {
	w := newPropFixture()
	names := []string{"ADD", "", "REMOVE"}
	w.SetIconNames(names)
	names[0] = ""
	require.Equal(t, 3, w.IconNameCount())

	for i, want := range []string{"ADD", "", "REMOVE"} {
		name, ok := w.IconNameAt(i)
		require.True(t, ok)
		require.Equal(t, want, name)
		require.Equal(t, IconsLookup(want), w.ItemIconAt(i))
	}

	for _, i := range []int{-1, w.IconNameCount()} {
		_, ok := w.IconNameAt(i)
		require.False(t, ok)
		require.Zero(t, w.ItemIconAt(i))
	}
}

func TestScalar_SetValueInitial(t *testing.T) {
	t.Run("InitialValueKeepsFirstDefault", func(t *testing.T) {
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
	})

	t.Run("IntegerValueRounds", func(t *testing.T) {
		w := newPropFixture()
		w.SetInteger(true)
		w.SetValueInitial(1.6)
		require.Equal(t, 2.0, w.Value)
		w.SetValueInitial(1.4)
		require.Equal(t, 1.0, w.Value)
	})
}

func TestBase_SetFill(t *testing.T) {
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

func TestTextInput_TextValue(t *testing.T) {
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

func TestColorField_ColorValue(t *testing.T) {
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

func TestBase_SetViewEvents(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := InitBase(newScrollTestWidget())
	root.Add(n)

	var configure int
	ctx.Tap = func(e Event) {
		node, kind, ref, a, b := rawOf(e)
		_ = node
		_ = kind
		_ = ref
		_ = a
		_ = b
		if kind == EvView {
			configure++
		}
	}
	n.SetViewEvents(true)

	// a scroll change emits BK_EV_VIEW once, and only once
	Arrange(n, 0, 0, 100, 20, testRD)
	n.configured = true
	ctx.viewsCheck()
	require.Equal(t, 1, configure)
	ViewScroll(n, 0, 5)
	ctx.viewsCheck()
	require.Equal(t, 2, configure)
	ctx.viewsCheck() // no change: no event
	require.Equal(t, 2, configure)
}

func TestColorField_SetValueColor(t *testing.T) {
	root := newTestStack().BaseWidget()
	ctx := NewContext(root)
	n := newPropFixture()
	root.Add(n)

	inputBegin(ctx)
	n.SetValueColor([4]float32{1.5, -1, 0.5, 1})
	inputEnd(ctx)
	require.Equal(t, [4]float32{1, 0, 0.5, 1}, n.Color)
	require.Equal(t, 1, ctx.NUndo)

	inputBegin(ctx)
	n.SetValueColor([4]float32{1.5, -1, 0.5, 1}) // the same after clamping
	inputEnd(ctx)
	require.Equal(t, 1, ctx.NUndo)
}
