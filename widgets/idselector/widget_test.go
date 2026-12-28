// SPDX-License-Identifier: GPL-3.0-or-later

package idselector

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/stretchr/testify/require"
)

func TestIDSelector_BrowseChanged(t *testing.T) {
	t.Run("wheel steps keep the preceding rename", func(t *testing.T) {
		n := New([]string{"A", "B", "C"}, "A", Opt{})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Motion(n.name.X+10, n.name.Y+5, 0)
		s.SetClipboard("X")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "X", n.Value())

		s.Wheel(n.browse.X+5, n.browse.Y+5, -1, input.Ctrl)
		s.Wheel(n.browse.X+5, n.browse.Y+5, -1, input.Ctrl)
		require.Equal(t, "C", n.Value())

		depth, _ := s.Ctx.History.Depth()
		require.Equal(t, 2, depth)
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B", "C"}, n.Names())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"X", "B", "C"}, n.Names())
		require.Equal(t, "C", n.Value())
	})

	t.Run("undo inside change callback", func(t *testing.T) {
		var n *IDSelector

		n = New([]string{"A", "B"}, "A", Opt{OnChange: func(name string) {
			if name == "B" {
				n.Ctx().History.Undo()
			}
		}})

		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Wheel(n.browse.X+5, n.browse.Y+5, -1, input.Ctrl)
		require.Equal(t, "A", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Value())
	})

	t.Run("wheel steps share a single entry", func(t *testing.T) {
		var changes []string

		n := New([]string{"A", "B", "C"}, "A", Opt{
			OnChange: func(name string) { changes = append(changes, name) },
		})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Ctx.History.Limit = 1

		for _, delta := range []int{-1, 1, -1, -1} {
			s.Wheel(n.browse.X+5, n.browse.Y+5, delta, input.Ctrl)
		}

		require.Equal(t, []string{"B", "A", "B", "C"}, changes)

		depth, _ := s.Ctx.History.Depth()
		require.Equal(t, 1, depth)

		changes = nil

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "C", n.Value())
		require.Equal(t, []string{"A", "C"}, changes)
	})

	t.Run("redo uses redirected selection", func(t *testing.T) {
		var (
			changes []string
			n       *IDSelector
		)

		n = New([]string{"A", "B", "C"}, "A", Opt{OnChange: func(name string) {
			changes = append(changes, name)
			if len(changes) == 1 {
				n.SetValueSilent("C")
			}
		}})

		s := coretest.New(n, 320, 100)

		defer s.Close()

		s.Click(n.browse.X+5, n.browse.Y+5, 0)
		s.Frame()
		s.Key("", "Down", 0)
		s.Key("", "Return", 0)
		require.Equal(t, []string{"B"}, changes)
		require.Equal(t, "C", n.Value())

		n.SetValueSilent("B")
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "C", n.Value())
		require.Equal(t, []string{"B", "A", "C"}, changes)
	})
}

func TestIDSelector_SetValue(t *testing.T) {
	t.Run("browse after editing an unmatched name", func(t *testing.T) {
		n := New([]string{"A", "B"}, "missing", Opt{})
		s := coretest.New(n, 320, 100)

		defer s.Close()

		s.Click(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
		s.Key("", "End", 0)
		s.Key("2", "2", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "missing2", n.Value())

		s.Click(n.browse.X+n.browse.W/2, n.browse.Y+n.browse.H/2, 0)
		s.Frame()
		s.Key("", "Down", 0)
		s.Key("", "Down", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "B", n.Value())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing2", n.Value())
		require.Empty(t, idBrowseValue(n.browse))
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing", n.Value())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "missing2", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Value())
		require.Equal(t, "B", idBrowseValue(n.browse))
		require.Equal(t, []string{"A", "B"}, n.Names())
	})

	t.Run("undo clearing after browsing from an unmatched name", func(t *testing.T) {
		n := New([]string{"A", "B"}, "missing", Opt{})
		s := coretest.New(n, 320, 100)

		defer s.Close()

		s.Click(n.browse.X+n.browse.W/2, n.browse.Y+n.browse.H/2, 0)
		s.Frame()
		s.Key("", "Down", 0)
		s.Key("", "Down", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "B", n.Value())

		s.Click(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
		s.Key("", "a", input.Ctrl)
		s.Key("", "BackSpace", 0)
		s.Key("", "Return", 0)
		require.Empty(t, n.Value())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "B", n.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing", n.Value())
		require.Empty(t, idBrowseValue(n.browse))

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Empty(t, n.Value())
		require.Equal(t, []string{"A", "B"}, n.Names())
	})

	t.Run("undo browsing from an empty name", func(t *testing.T) {
		n := New([]string{"A", "B"}, "", Opt{})
		s := coretest.New(n, 320, 100)

		defer s.Close()

		s.Click(n.browse.X+n.browse.W/2, n.browse.Y+n.browse.H/2, 0)
		s.Frame()
		s.Key("", "Down", 0)
		s.Key("", "Return", 0)
		require.NotEmpty(t, n.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Empty(t, n.Value())
	})

	var calls []string

	root := column.New(column.Opt{})
	n := New([]string{"A", "B"}, "", Opt{
		OnChange: func(name string) { calls = append(calls, name) },
		OnNew:    func(string) { calls = append(calls, "new") },
	})
	n.SetValue("A")
	root.Add(n)

	s := coretest.New(root, 320, 80)

	defer s.Close()

	s.Ctx.Tap = func(e rasm.Event) {
		if c, ok := e.(rasm.ChangeEvent); ok && c.N == &n.Base {
			calls = append(calls, "tap")
		}
	}

	n.SetValue("B")
	n.SetValue("B")
	n.SetValueSilent("A")
	require.Equal(t, []string{"A", "tap", "B"}, calls)

	calls = nil

	n.browse.SetValue(1)
	n.name.SetValueString("C")
	n.Duplicate()
	require.Equal(t, []string{"tap", "B", "tap", "C", "tap", "C.001", "new"}, calls)

	rasm.On(n, rasm.Handlers{Change: func(w rasm.Widget) { root.Remove(w) }})
	n.SetValue("A")
	require.Nil(t, n.Ctx())
	require.Equal(t, "tap", calls[len(calls)-1])
}

func TestIDSelector_SetValueSilent(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*IDSelector, string)
	}{
		{"silent", (*IDSelector).SetValueSilent},
		{"notifying", (*IDSelector).SetValue},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var changes []string

			n := New([]string{"A"}, "A", Opt{
				OnChange: func(name string) { changes = append(changes, name) },
			})
			s := coretest.New(n, 320, 40)

			defer s.Close()

			s.Click(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
			s.Key("x", "x", 0)
			require.Contains(t, n.name.Edit.Text, "x")
			require.Equal(t, "A", n.Value())

			tc.set(n, "A")
			s.Key("", "Return", 0)
			require.Equal(t, "A", n.Value())
			require.Equal(t, []string{"A"}, n.Names())
			require.Empty(t, changes)
			require.False(t, s.Ctx.History.Undo())
		})
	}
}

func TestIdSelectorRenamed(t *testing.T) {
	t.Run("undo rename after silent selection", func(t *testing.T) {
		n := New([]string{"A", "B"}, "A", Opt{})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Click(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
		s.Key("", "a", input.Ctrl)
		s.Key("C", "C", 0)
		s.Key("", "Return", 0)
		require.Equal(t, []string{"C", "B"}, n.Names())

		n.SetValueSilent("B")
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, n.Names())
		require.Equal(t, "A", n.Value())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"C", "B"}, n.Names())
		require.Equal(t, "C", n.Value())
	})

	t.Run("selection uses one history entry", func(t *testing.T) {
		var n *IDSelector

		n = New([]string{"A", "B"}, "missing", Opt{OnChange: func(name string) {
			if name == "missing" {
				n.SetValueSilent("A")
			}
		}})

		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Motion(n.name.X+10, n.name.Y+n.name.H/2, 0)
		s.SetClipboard("B")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "B", n.Value())

		depth, _ := s.Ctx.History.Depth()
		require.Equal(t, 1, depth)
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Value())
		require.Equal(t, []string{"A", "B"}, n.Names())
	})

	t.Run("consecutive pastes into an inactive field", func(t *testing.T) {
		n := New([]string{"A", "B"}, "missing", Opt{})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Motion(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
		s.SetClipboard("missing2")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "missing2", n.Value())

		s.SetClipboard("B")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "B", idBrowseValue(n.browse))
		require.Nil(t, n.name.Edit)

		require.True(t, s.Ctx.History.Undo())
		require.Empty(t, idBrowseValue(n.browse))
		require.Equal(t, "missing2", n.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing", n.Value())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "missing2", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", idBrowseValue(n.browse))
		require.Equal(t, []string{"A", "B"}, n.Names())
	})

	t.Run("consecutive commits from unmatched to selected", func(t *testing.T) {
		n := New([]string{"A", "B"}, "missing", Opt{})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Click(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
		s.Key("", "End", 0)
		s.Key("2", "2", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "missing2", n.Value())

		s.Click(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
		s.Key("", "a", input.Ctrl)
		s.Key("B", "B", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "B", idBrowseValue(n.browse))

		require.True(t, s.Ctx.History.Undo())
		require.Empty(t, idBrowseValue(n.browse))
		require.Equal(t, "missing2", n.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing", n.Value())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "missing2", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Value())
		require.Equal(t, "B", idBrowseValue(n.browse))
		require.Equal(t, []string{"A", "B"}, n.Names())
	})

	t.Run("undo matching an existing name", func(t *testing.T) {
		var changes []string

		n := New([]string{"A", "B"}, "missing", Opt{
			OnChange: func(name string) { changes = append(changes, name) },
		})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Click(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
		s.Key("", "a", input.Ctrl)
		s.Key("B", "B", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "B", n.Value())
		require.Equal(t, "B", idBrowseValue(n.browse))

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing", n.Value())
		require.Equal(t, []string{"A", "B"}, n.Names())
		require.Empty(t, idBrowseValue(n.browse))

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Value())
		require.Equal(t, "B", idBrowseValue(n.browse))
		require.Equal(t, []string{"A", "B"}, n.Names())
		require.Equal(t, []string{"B", "missing", "B"}, changes)
	})

	t.Run("unmatched name leaves previous item alone", func(t *testing.T) {
		n := New([]string{"A", "B"}, "B", Opt{})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		n.SetValueSilent("missing")
		s.Click(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
		s.Key("x", "x", 0)
		s.Key("", "Return", 0)
		require.Contains(t, n.Value(), "x")
		require.Equal(t, []string{"A", "B"}, n.Names())

		n.browse.SetValue(1)
		require.Equal(t, "B", n.Value())
	})

	var changes []string

	n := New([]string{"A"}, "A", Opt{
		OnChange: func(name string) { changes = append(changes, name) },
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
	require.Equal(t, []string{n.Value()}, changes)
	require.Contains(t, n.Value(), "x")

	require.True(t, s.Ctx.History.Undo())
	require.Equal(t, []string{"A"}, n.Names())
	require.Equal(t, []string{"A"}, changes[1:])
	require.Equal(t, 2, taps)

	require.True(t, s.Ctx.History.Redo())
	require.Equal(t, []string{changes[0]}, n.Names())
	require.Equal(t, changes[0], n.Value())
	require.Equal(t, 3, taps)
}

func TestIDSelector_Value(t *testing.T) {
	t.Run("detached child update", func(t *testing.T) {
		n := New([]string{"A", "B"}, "A", Opt{})
		n.name.SetValueString("B")
		require.Equal(t, "B", n.Value())
		n.Duplicate()
		require.Equal(t, "B.001", n.Value())
	})

	t.Run("browse icon without selection", func(t *testing.T) {
		n := New([]string{"A", "B"}, "A", Opt{Icon: icons.Material()})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		b := n.browse
		selected := s.Frame()

		for _, name := range []string{"", "missing"} {
			n.SetValueSilent(name)
			require.Empty(t, idBrowseValue(b))

			frame := s.Frame()

			for y := b.Y; y < b.Y+b.H; y++ {
				for x := b.X; x < b.X+b.W; x++ {
					require.Equal(t, coretest.Pixel(selected, x, y), coretest.Pixel(frame, x, y), name)
				}
			}
		}
	})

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
	require.Equal(t, "Glass", sel.Value())

	// renaming the selected item renames it in place
	name.SetValueString("Plastic")
	require.Equal(t, "Plastic", changed)
	require.Equal(t, []string{"Metal", "Plastic"}, sel.Names())
	require.Equal(t, 1, int(browse.Value))
	require.Equal(t, []icons.Icon{icons.Material(), icons.Material()}, browse.ItemIcons)

	// a duplicate gets the next free .NNN name and reports OnNew
	rasm.Click(dup)
	require.Equal(t, []string{"Metal", "Plastic", "Plastic.001"}, sel.Names())
	require.Equal(t, "Plastic.001", sel.Value())
	require.Equal(t, "Plastic.001", created)
	require.Equal(t, "Plastic.001", changed)
	rasm.Click(dup)
	require.Equal(t, "Plastic.001.001", sel.Value())

	// unlink clears the name but keeps the items
	rasm.Click(unlink)
	require.Empty(t, sel.Value())
	require.Empty(t, idBrowseValue(browse))
	require.Equal(t, 1, unlinked)
	require.Len(t, sel.Names(), 4)

	// An empty selection uses "Data" as the base name.
	rasm.Click(dup)
	require.Equal(t, "Data.001", sel.Value())
	require.Contains(t, sel.Names(), "Data.001")
	require.Equal(t, "Data.001", created)
	sel.SetValueSilent("")
	rasm.Click(dup)
	require.Equal(t, "Data.002", sel.Value())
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

	require.Equal(t, []string{"Metal", "Glass"}, sel.Names())
	require.Equal(t, []icons.Icon{icons.Material(), icons.Material()}, browse.ItemIcons, "one icon per item")
	require.Equal(t, "textfield", name.Type())
	require.Equal(t, "Metal", sel.Value())

	empty := New([]string{"Metal", "Glass"}, "", Opt{})

	require.Empty(t, empty.Value(), "\"\" is upstream's empty selection")
	require.Empty(t, idBrowseValue(empty.browse))
	require.Equal(t, "toggle", fake.Type())
	require.True(t, fake.Emboss)
	require.Equal(t, icons.FakeUserOff(), fake.Icon)
	require.Equal(t, icons.FakeUserOn(), fake.IconOn)
	require.True(t, sel.FakeUser())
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

func TestIDSelector_Names(t *testing.T) {
	for _, action := range []string{"browse", "type"} {
		t.Run(action+" then extend and reorder names", func(t *testing.T) {
			var changes []string

			n := New([]string{"A", "B"}, "missing", Opt{
				OnChange: func(name string) { changes = append(changes, name) },
			})
			s := coretest.New(n, 320, 100)

			defer s.Close()

			if action == "browse" {
				s.Click(n.browse.X+n.browse.W/2, n.browse.Y+n.browse.H/2, 0)
				s.Frame()
				s.Key("", "Down", 0)
				s.Key("", "Down", 0)
			} else {
				s.Click(n.name.X+n.name.W/2, n.name.Y+n.name.H/2, 0)
				s.Key("", "a", input.Ctrl)
				s.Key("B", "B", 0)
			}

			s.Key("", "Return", 0)
			require.Equal(t, "B", n.Value())

			names := []string{"A", "B", "C", "D"}
			n.SetNames(names)
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, "missing", n.Value())
			require.Equal(t, names, n.Names())
			require.Empty(t, idBrowseValue(n.browse))

			names = []string{"B", "A", "C", "D"}
			n.SetNames(names)
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, []string{"B", "missing", "B"}, changes)
			require.Equal(t, "B", n.Value())
			require.Equal(t, "B", idBrowseValue(n.browse))
			require.Equal(t, names, n.Names())
		})
	}

	t.Run("empty default", func(t *testing.T) {
		n := New([]string{"A", "B"}, "", Opt{})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		n.browse.Reset()
		require.Empty(t, n.Value())
		require.Empty(t, idBrowseValue(n.browse))
	})

	t.Run("reset after replacement", func(t *testing.T) {
		n := New([]string{"A", "B"}, "B", Opt{})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		n.SetNames([]string{"B", "A"})
		n.SetValueSilent("A")
		n.browse.Reset()
		require.Equal(t, "B", n.Value())

		n.SetNames([]string{"A"})
		n.SetValueSilent("A")
		n.browse.Reset()
		require.Empty(t, idBrowseValue(n.browse))
		require.Empty(t, n.Value())

		n.SetNames([]string{"A", "B"})
		n.browse.Reset()
		require.Equal(t, "B", n.Value())
	})

	var changed string

	sel := New([]string{"Metal", "Plastic"}, "Plastic", Opt{
		Icon: icons.Material(), FakeUser: true, OnChange: func(name string) { changed = name },
	})
	coretest.Bind(column.New(column.Opt{}, sel))

	browse := sel.browse

	// the value setter selects an item and reports, silent does not
	sel.SetValue("Metal")
	require.Equal(t, "Metal", changed)
	require.Equal(t, 0, int(browse.Value))

	changed = ""

	sel.SetValueSilent("Plastic")
	require.Empty(t, changed)
	require.Equal(t, 1, int(browse.Value))

	// external item replacement keeps an icon per item
	sel.SetNames([]string{"Wood", "Stone", "Air"})
	require.Equal(t, "Plastic", sel.Value())
	require.Empty(t, idBrowseValue(browse))
	require.Equal(t, []string{"Wood", "Stone", "Air"}, sel.Names())
	require.Equal(t, []icons.Icon{icons.Material(), icons.Material(), icons.Material()}, browse.ItemIcons)

	sel.SetNames([]string{"Plastic", "Wood"})
	require.Equal(t, "Plastic", idBrowseValue(browse))
	require.Empty(t, changed)

	sel.SetFakeUser(false)
	require.False(t, sel.FakeUser())
}
