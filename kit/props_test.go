// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBaseExcludesWidgetProperties(t *testing.T) {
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

func TestMaskEmptyClears(t *testing.T) {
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

func TestChoiceListsCopyInputs(t *testing.T) {
	w := newPropFixture()
	items := []string{"Open", "Save"}
	w.SetItems(items)
	items[0] = ""
	require.Equal(t, []string{"Open", "Save"}, w.Items)

	w.SetValueSilent(1)
	w.SetItems(nil)
	require.Empty(t, w.Items)
	require.Zero(t, w.Value)
}

func TestIconNamesPreserveOrderAndEmptySlots(t *testing.T) {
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
