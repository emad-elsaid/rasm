// SPDX-License-Identifier: GPL-3.0-or-later

package idselector

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/stretchr/testify/require"
)

func TestValue(t *testing.T) {
	var (
		changed string
		created string
	)

	unlinked := 0
	sel := New([]string{"Metal", "Glass"}, "Metal", Opt{
		Icon:     icons.Material(),
		FakeUser: true,
		OnChange: func(name string) { changed = name },
		OnNew:    func(name string) { created = name },
		OnUnlink: func() { unlinked++ },
	})
	checkSelectorControls(t, sel)

	browse := rasm.As[*dropdown.Dropdown](sel.Child(0))
	name := rasm.As[*textfield.TextField](sel.Child(1))
	dup, unlink := sel.ChildBase(3), sel.ChildBase(4)

	root := column.New(column.Opt{}, sel)
	coretest.Bind(root)

	// picking from the menu selects the name
	browse.SetValue(1)
	require.Equal(t, "Glass", changed)
	require.Equal(t, "Glass", name.Text)
	require.Equal(t, "Glass", Value(sel))

	// renaming the selected item renames it in place
	name.SetValueString("Plastic")
	require.Equal(t, "Plastic", changed)
	require.Equal(t, []string{"Metal", "Plastic"}, Items(sel))
	require.Equal(t, 1, int(browse.Value))
	require.Equal(t, []icons.Icon{icons.Material(), icons.Material()}, browse.ItemIcons)

	// a duplicate gets the next free .NNN name and reports OnNew
	rasm.Click(dup)
	require.Equal(t, []string{"Metal", "Plastic", "Plastic.001"}, Items(sel))
	require.Equal(t, "Plastic.001", Value(sel))
	require.Equal(t, "Plastic.001", created)
	require.Equal(t, "Plastic.001", changed)
	rasm.Click(dup)
	require.Equal(t, "Plastic.001.001", Value(sel))

	// unlink clears the name but keeps the items
	rasm.Click(unlink)
	require.Empty(t, Value(sel))
	require.Equal(t, 1, unlinked)
	require.Len(t, Items(sel), 4)

	// An empty selection uses "Data" as the base name.
	rasm.Click(dup)
	require.Equal(t, "Data.001", Value(sel))
	require.Contains(t, Items(sel), "Data.001")
	require.Equal(t, "Data.001", created)
	SetIDSelectorValueSilent(sel, "")
	rasm.Click(dup)
	require.Equal(t, "Data.002", Value(sel))
	require.Equal(t, "Data.002", created)
}

func checkSelectorControls(t *testing.T, sel *IDSelector) {
	t.Helper()
	require.Equal(t, "idselector", sel.Type())
	require.Equal(t, 5, sel.ChildCount())

	browse := rasm.As[*dropdown.Dropdown](sel.Child(0))
	fake := rasm.As[*toggle.Toggle](sel.Child(2))
	name := sel.ChildBase(1)

	require.Equal(t, "dropdown", browse.Type())
	require.True(t, browse.IconOnly)

	require.Equal(t, []string{"Metal", "Glass"}, Items(sel))
	require.Equal(t, []icons.Icon{icons.Material(), icons.Material()}, browse.ItemIcons, "one icon per item")
	require.Equal(t, "textfield", name.Type())
	require.Equal(t, "Metal", Value(sel))

	empty := New([]string{"Metal", "Glass"}, "", Opt{})

	require.Empty(t, Value(empty), "\"\" is upstream's empty selection")
	require.Equal(t, "toggle", fake.Type())
	require.True(t, fake.Emboss)
	require.Equal(t, icons.FakeUserOff(), fake.Icon)
	require.Equal(t, icons.FakeUserOn(), fake.IconOn)
	require.True(t, FakeUser(sel))
}

func TestIDSelector_Arrange(t *testing.T) {
	sel := New([]string{"Metal"}, "Metal", Opt{})
	rd := rasm.NewRenderer()
	rasm.Arrange(sel, 0, 0, 300, 20, rd)

	name := sel.ChildBase(1)
	width := name.W

	rasm.Arrange(sel, 0, 0, 400, 20, rd)
	require.Equal(t, width+100, name.W)
	require.Zero(t, name.Corners)
	require.Equal(t, 400, sel.ChildBase(4).X+sel.ChildBase(4).W)

	for i := range sel.ChildCount() - 1 {
		child := sel.ChildBase(i + 1)
		prev := sel.ChildBase(i)
		require.Equal(t, prev.X+prev.W, child.X)
	}
}

func TestItems(t *testing.T) {
	var changed string

	sel := New([]string{"Metal", "Plastic"}, "Plastic", Opt{
		Icon: icons.Material(), FakeUser: true, OnChange: func(name string) { changed = name },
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
	require.Equal(t, []string{"Wood", "Stone", "Air"}, Items(sel))
	require.Equal(t, []icons.Icon{icons.Material(), icons.Material(), icons.Material()}, browse.ItemIcons)

	SetIDSelectorFakeUser(sel, false)
	require.False(t, FakeUser(sel))
}
