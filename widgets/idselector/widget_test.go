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

func TestSetIDSelectorValue(t *testing.T) {
	var calls []string

	root := rasm.Init(&column.Column{})
	n := rasm.Init(&IDSelector{
		InitialItems: []string{"A", "B"},
		OnChange:     func(name string) { calls = append(calls, name) },
		OnNew:        func(string) { calls = append(calls, "new") },
	})
	SetIDSelectorValue(n, "A")
	root.Add(n)

	s := coretest.New(root, 320, 80)

	defer s.Close()

	s.Ctx.Tap = func(e rasm.Event) {
		if c, ok := e.(rasm.ChangeEvent); ok && c.N == &n.Base {
			calls = append(calls, "tap")
		}
	}

	SetIDSelectorValue(n, "B")
	SetIDSelectorValue(n, "B")
	SetIDSelectorValueSilent(n, "A")
	require.Equal(t, []string{"A", "tap", "B"}, calls)

	calls = nil

	n.browse.SetValue(1)
	n.name.SetValueString("C")
	Duplicate(n)
	require.Equal(t, []string{"tap", "B", "tap", "C", "tap", "C.001", "new"}, calls)

	rasm.On(n, rasm.Handlers{Change: func(w rasm.Widget) { root.Remove(w) }})
	SetIDSelectorValue(n, "A")
	require.Nil(t, n.Ctx())
	require.Equal(t, "tap", calls[len(calls)-1])
}

func TestSetIDSelectorValueSilent(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*IDSelector, string)
	}{
		{"silent", SetIDSelectorValueSilent},
		{"notifying", SetIDSelectorValue},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var changes []string

			n := rasm.Init(&IDSelector{
				InitialItems: []string{"A"},
				Initial:      "A",
				OnChange:     func(name string) { changes = append(changes, name) },
			})
			s := coretest.New(n, 320, 40)

			defer s.Close()

			s.Click(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
			s.Key("x", "x", 0)
			require.Contains(t, n.name.Edit.Text, "x")
			require.Equal(t, "A", Value(n))

			tc.set(n, "A")
			s.Key("", "Return", 0)
			require.Equal(t, "A", Value(n))
			require.Equal(t, []string{"A"}, Items(n))
			require.Empty(t, changes)
			require.False(t, s.Ctx.History.Undo())
		})
	}
}

func TestIdSelectorRenamed(t *testing.T) {
	var changes []string

	n := rasm.Init(&IDSelector{
		InitialItems: []string{"A"},
		Initial:      "A",
		OnChange:     func(name string) { changes = append(changes, name) },
	})
	s := coretest.New(n, 320, 40)

	defer s.Close()

	taps := 0

	s.Ctx.Tap = func(e rasm.Event) {
		if c, ok := e.(rasm.ChangeEvent); ok && c.N == &n.Base {
			taps++
		}
	}
	s.Click(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
	s.Key("x", "x", 0)
	s.Key("", "Return", 0)
	require.Equal(t, []string{Value(n)}, changes)
	require.Contains(t, Value(n), "x")

	require.True(t, s.Ctx.History.Undo())
	require.Equal(t, []string{"A"}, Items(n))
	require.Equal(t, []string{"A"}, changes[1:])
	require.Equal(t, 2, taps)
}

func TestValue(t *testing.T) {
	var (
		changed string
		created string
	)

	unlinked := 0
	sel := rasm.Init(&IDSelector{
		InitialItems:    []string{"Metal", "Glass"},
		Initial:         "Metal",
		Icon:            icons.Material(),
		InitialFakeUser: true,
		OnChange:        func(name string) { changed = name },
		OnNew:           func(name string) { created = name },
		OnUnlink:        func() { unlinked++ },
	})
	checkSelectorControls(t, sel)

	browse := rasm.As[*dropdown.Dropdown](sel.Child(0))
	name := rasm.As[*textfield.TextField](sel.Child(1))
	dup, unlink := sel.ChildBase(3), sel.ChildBase(4)

	root := rasm.Init(&column.Column{Content: []rasm.Widget{sel}})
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

	t.Run("Empty selection uses Data as the base name", func(t *testing.T) {
		rasm.Click(dup)
		require.Equal(t, "Data.001", Value(sel))
		require.Contains(t, Items(sel), "Data.001")
		require.Equal(t, "Data.001", created)
		SetIDSelectorValueSilent(sel, "")
		rasm.Click(dup)
		require.Equal(t, "Data.002", Value(sel))
		require.Equal(t, "Data.002", created)
	})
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

	empty := rasm.Init(&IDSelector{InitialItems: []string{"Metal", "Glass"}})

	require.Empty(t, Value(empty), "\"\" is upstream's empty selection")
	require.Equal(t, "toggle", fake.Type())
	require.True(t, fake.Embossed())
	require.Equal(t, icons.FakeUserOff(), fake.Icon)
	require.Equal(t, icons.FakeUserOn(), fake.IconOn)
	require.True(t, FakeUser(sel))
}

func TestIDSelector_Arrange(t *testing.T) {
	sel := rasm.Init(&IDSelector{InitialItems: []string{"Metal"}, Initial: "Metal"})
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

	sel := rasm.Init(&IDSelector{
		InitialItems:    []string{"Metal", "Plastic"},
		Initial:         "Plastic",
		Icon:            icons.Material(),
		InitialFakeUser: true,
		OnChange:        func(name string) { changed = name },
	})
	coretest.Bind(rasm.Init(&column.Column{Content: []rasm.Widget{sel}}))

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
