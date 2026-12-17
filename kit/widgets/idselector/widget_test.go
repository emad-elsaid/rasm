// SPDX-License-Identifier: GPL-3.0-or-later

package idselector

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
	"github.com/stretchr/testify/require"
)

func TestIDSelectorMappingAndCallbacks(t *testing.T) {
	var changed string
	var created string
	unlinked := 0
	sel := New([]string{"Metal", "Glass"}, "Metal", Opt{
		Icon:     "MATERIAL",
		FakeUser: true,
		OnChange: func(name string) { changed = name },
		OnNew:    func(name string) { created = name },
		OnUnlink: func() { unlinked++ },
		Padding:  2,
	})
	checkSelectorControls(t, sel)
	browse := kit.As[*dropdown.Dropdown](sel.Child(0))
	name := kit.As[*text.Text](sel.Child(1))
	dup, unlink := sel.Kids[3], sel.Kids[4]

	root := column.New(column.Opt{}, sel)
	coretest.Bind(root)

	// picking from the menu selects the name
	browse.SetValue(1)
	require.Equal(t, "Glass", changed)
	require.Equal(t, "Glass", name.Text)
	require.Equal(t, "Glass", IDSelectorValue(sel))

	// renaming the selected item renames it in place
	name.SetValueString("Plastic")
	require.Equal(t, "Plastic", changed)
	require.Equal(t, []string{"Metal", "Plastic"}, IDSelectorItems(sel))
	require.Equal(t, 1, int(browse.Value))
	require.Equal(t, []string{"MATERIAL", "MATERIAL"}, browse.ItemIconsS)

	// a duplicate gets the next free .NNN name and reports OnNew
	kit.Click(dup)
	require.Equal(t, []string{"Metal", "Plastic", "Plastic.001"}, IDSelectorItems(sel))
	require.Equal(t, "Plastic.001", IDSelectorValue(sel))
	require.Equal(t, "Plastic.001", created)
	require.Equal(t, "Plastic.001", changed)
	kit.Click(dup)
	require.Equal(t, "Plastic.001.001", IDSelectorValue(sel))

	// unlink clears the name but keeps the items
	kit.Click(unlink)
	require.Empty(t, IDSelectorValue(sel))
	require.Equal(t, 1, unlinked)
	require.Len(t, IDSelectorItems(sel), 4)

	// an empty selection duplicates the upstream "Data" base name
	kit.Click(dup)
	require.Equal(t, "Data.001", IDSelectorValue(sel))
	require.Contains(t, IDSelectorItems(sel), "Data.001")
	require.Equal(t, "Data.001", created)
	SetIDSelectorValueSilent(sel, "")
	kit.Click(dup)
	require.Equal(t, "Data.002", IDSelectorValue(sel))
	require.Equal(t, "Data.002", created)
}

func checkSelectorControls(t *testing.T, sel *IDSelector) {
	t.Helper()
	require.Equal(t, "row", sel.Type())
	require.Len(t, sel.Kids, 5)
	require.Equal(t, 2, sel.Padding)
	require.True(t, sel.Align)

	browse := kit.As[*dropdown.Dropdown](sel.Child(0))
	fake := kit.As[*toggle.Toggle](sel.Child(2))
	name, dup, unlink := sel.Kids[1], sel.Kids[3], sel.Kids[4]
	require.Equal(t, "dropdown", browse.Type())
	require.True(t, browse.IconOnly)
	require.Zero(t, browse.Weight)
	require.Equal(t, []string{"Metal", "Glass"}, IDSelectorItems(sel))
	require.Equal(t, []string{"MATERIAL", "MATERIAL"}, browse.ItemIconsS, "one icon per item")
	require.Equal(t, "text", name.Type())
	require.InDelta(t, 6, name.Weight, 1e-6)
	require.Equal(t, "Metal", IDSelectorValue(sel))
	empty := New([]string{"Metal", "Glass"}, "", Opt{})
	require.Equal(t, "", IDSelectorValue(empty), "\"\" is upstream's empty selection")
	require.Equal(t, "toggle", fake.Type())
	require.True(t, fake.Emboss)
	require.Equal(t, kit.IconsLookup("FAKE_USER_OFF"), fake.Icon)
	require.Equal(t, kit.IconsLookup("FAKE_USER_ON"), fake.IconOn)
	require.True(t, IDSelectorFakeUser(sel))
	require.Zero(t, dup.Weight)
	require.Zero(t, unlink.Weight)
}

func TestIDSelectorSetters(t *testing.T) {
	var changed string
	sel := New([]string{"Metal", "Plastic"}, "Plastic", Opt{
		Icon: "MATERIAL", FakeUser: true, OnChange: func(name string) { changed = name },
	})
	coretest.Bind(column.New(column.Opt{}, sel))
	browse := sel.browse

	// the value setter selects an item and reports, silent does not
	SetIDSelectorValue(sel, "Metal")
	require.Equal(t, "Metal", changed)
	require.Equal(t, 0, int(browse.Value))
	changed = ""
	SetIDSelectorValueSilent(sel, "Plastic")
	require.Empty(t, changed)
	require.Equal(t, 1, int(browse.Value))

	// external item replacement keeps an icon per item
	SetIDSelectorItems(sel, []string{"Wood", "Stone", "Air"})
	require.Equal(t, []string{"Wood", "Stone", "Air"}, IDSelectorItems(sel))
	require.Equal(t, []string{"MATERIAL", "MATERIAL", "MATERIAL"}, browse.ItemIconsS)

	SetIDSelectorFakeUser(sel, false)
	require.False(t, IDSelectorFakeUser(sel))
}
