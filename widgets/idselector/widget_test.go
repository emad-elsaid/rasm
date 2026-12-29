// SPDX-License-Identifier: GPL-3.0-or-later

package idselector

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/divider"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/stretchr/testify/require"
)

func TestIDSelector_Init(t *testing.T) {
	t.Run("Disabled name rejects paste", func(t *testing.T) {
		w := rasm.Init(&IDSelector{
			Disabled: true,
			Browse:   dropdown.Dropdown{Items: []string{"A"}, Disabled: true},
			Name:     textfield.TextField{Text: "A"},
		})
		s := coretest.New(w, 320, 40)

		defer s.Close()

		s.Frame()
		s.SetClipboard("Z")
		s.Motion(w.Name.Box().X+2, w.Name.Box().Y+2, 0)
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "A", w.Value())
		require.False(t, s.Ctx.History.Undo())

		w.SetEnabled(true)
		require.False(t, w.Browse.Enabled())
		s.Key("", "v", input.Ctrl)
		require.Equal(t, []string{"Z"}, w.Names())
	})

	for _, tc := range []struct {
		name, selected, key, want string
	}{
		{"First choice from empty", "", "Home", "A"},
		{"Reselect after unlink", "B", "End", "B"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var changes []string

			w := rasm.Init(&IDSelector{
				Browse:   dropdown.Dropdown{Items: []string{"A", "B"}},
				Name:     textfield.TextField{Text: tc.selected},
				OnChange: func(name string) { changes = append(changes, name) },
			})
			s := coretest.New(w, 320, 100)

			defer s.Close()

			s.Frame()

			if tc.selected != "" {
				s.Click(w.unlink.Box().X+2, w.unlink.Box().Y+2, 0)
			}

			require.Empty(t, w.Value())

			pickChoice(s, w, tc.key)
			require.Zero(t, s.Ctx.Popups.Len())
			require.Equal(t, tc.want, w.Value())
			require.Equal(t, []string{tc.want}, changes)

			require.True(t, s.Ctx.History.Undo())
			require.Empty(t, w.Value())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.want, w.Value())
			require.Equal(t, []string{tc.want, "", tc.want}, changes)
		})
	}

	t.Run("Late child handlers", func(t *testing.T) {
		var calls []string

		w := rasm.Init(&IDSelector{
			Browse:   dropdown.Dropdown{Items: []string{"A", "B"}},
			Name:     textfield.TextField{Text: "A"},
			OnChange: func(name string) { calls = append(calls, name) },
		})
		s := coretest.New(w, 320, 100)

		defer s.Close()

		w.Browse.OnChange = func(string) { calls = append(calls, "browse") }
		w.Name.OnChange = func(string) { calls = append(calls, "rename") }

		h := rasm.Handlers{ChangeArgs: func(rasm.Widget, float64, float64) {
			calls = append(calls, "args")
		}}
		rasm.On(&w.Browse, h)
		rasm.On(&w.Name, h)

		s.Frame()
		pickChoice(s, w, "End")
		require.Equal(t, "B", w.Value())

		s.Motion(w.Name.Box().X+2, w.Name.Box().Y+2, 0)
		s.SetClipboard("Z")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, []string{"browse", "args", "B", "rename", "args", "Z"}, calls)
		require.Equal(t, []string{"A", "Z"}, w.Names())
	})
}

func TestIDSelector_CoalesceChildText(t *testing.T) {
	t.Run("replacement with the same name owns its rename", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.OnChange = func(string) {
			w.OnChange = nil
			w.SetNames([]string{"B"})
			w.SetNames([]string{"X", "B"})
			w.Name.SetValueString("Y")
		}

		pasteName(s, w, "X")
		require.Equal(t, []string{"Y", "B"}, w.Names())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.Equal(t, "A", w.Value())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Y", "B"}, w.Names())
		require.Equal(t, "Y", w.Value())
	})

	for _, tc := range []struct {
		name, initial  string
		paste, replace bool
	}{
		{"type then rewrite same item", "Z", false, true},
		{"paste then rewrite same item", "Z", true, false},
		{"type then rename switched item", "B", false, false},
		{"paste then rename switched item", "B", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			var changes []string

			w.OnChange = func(name string) {
				changes = append(changes, name)
				if len(changes) == 1 {
					if tc.replace {
						w.Name.FromText("X")
					} else {
						w.Name.SetValueString("X")
					}
				}
			}

			if tc.paste {
				pasteName(s, w, tc.initial)
			} else {
				w.Name.Live = true

				s.Click(w.Name.Box().X+2, w.Name.Box().Y+2, 0)
				s.Key("", "a", input.Ctrl)
				s.Key(tc.initial, tc.initial, 0)
			}

			want := []string{"X", "B"}
			if tc.initial == "B" {
				want = []string{"A", "X"}
			}

			require.Equal(t, want, w.Names())
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, []string{"A", "B"}, w.Names())
			require.Equal(t, "A", w.Value())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, want, w.Names())
			require.Equal(t, "X", w.Value())

			if tc.initial != "B" {
				require.Equal(t, []string{"Z", "X", "A", "X"}, changes)
			}
		})
	}
}

func TestIDSelector_ReplaceNames(t *testing.T) {
	for _, handler := range []string{"BeforeChange", "OnChange"} {
		t.Run("replacement during undo "+handler, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			pasteName(s, w, "X")

			replace := func() {
				w.SetNames([]string{"B"})
				w.SetNames([]string{"X", "B"})
			}

			if handler == "BeforeChange" {
				w.Name.BeforeChange = replace
			} else {
				w.Name.OnChange = func(string) { replace() }
			}

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, "A", w.Value())
			require.Equal(t, []string{"X", "B"}, w.Names())
		})
	}

	for _, tc := range []struct {
		step, replacement, selected, choice string
	}{
		{"undo", "X", "X", "X"},
		{"redo", "A", "X", ""},
		{"redirected redo", "A", "B", "B"},
	} {
		t.Run(tc.step+" skips same-name replacement", func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			if tc.selected == "B" {
				w.OnChange = func(string) {
					w.OnChange = nil
					w.SetValueSilent("B")
				}
			}

			pasteName(s, w, "X")

			if tc.step != "undo" {
				require.True(t, s.Ctx.History.Undo())
			}

			items := []string{tc.replacement, "B"}

			w.SetNames([]string{"B"})
			w.SetNames(items)

			if tc.step == "undo" {
				require.True(t, s.Ctx.History.Undo())
				require.Equal(t, "A", w.Value())
				require.Equal(t, items, w.Names())
			}

			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.selected, w.Value())
			require.Equal(t, items, w.Names())
			require.Equal(t, tc.choice, w.Browse.ItemText(int(w.Browse.Value)))
		})
	}
}

func TestIDSelector_RestoreChildUndo(t *testing.T) {
	for _, tc := range []struct {
		paste, target string
		redirect      bool
		want          []string
	}{
		{"X", "B", false, []string{"X", "B"}},
		{"X", "Y", true, []string{"X", "Y"}},
		{"B", "Y", false, []string{"A", "Y"}},
	} {
		t.Run("paste "+tc.paste+" then set name to "+tc.target, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			w.OnChange = func(string) {
				w.OnChange = nil
				if tc.redirect {
					w.SetValueSilent("B")
				}

				w.Name.SetValueString(tc.target)
			}

			pasteName(s, w, tc.paste)
			require.Equal(t, tc.want, w.Names())
			require.Equal(t, tc.target, w.Value())

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, []string{"A", "B"}, w.Names())
			require.Equal(t, "A", w.Value())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.want, w.Names())
			require.Equal(t, tc.target, w.Value())
		})
	}

	t.Run("nested rename after a silent redirect", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.OnChange = func(string) {
			w.OnChange = nil
			w.SetValueSilent("B")
			pasteName(s, w, "Y")
		}

		pasteName(s, w, "X")
		require.Equal(t, []string{"X", "Y"}, w.Names())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, w.Names())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"X", "Y"}, w.Names())
	})

	t.Run("rename then browse in one click", func(t *testing.T) {
		w := &IDSelector{
			Browse: dropdown.Dropdown{Items: []string{"A", "B"}},
			Name:   textfield.TextField{Text: "A"},
		}
		btn := &button.Button{Label: "Apply", OnClick: func() {
			w.Name.SetValueString("X")
			w.Browse.SetValue(1)
		}}
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{w, btn}}), 320, 100)

		defer s.Close()

		s.Click(btn.Box().X+5, btn.Box().Y+5, 0)
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.Equal(t, "B", w.Value())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, w.Names())
		require.Equal(t, "A", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.Equal(t, "B", w.Value())
	})

	t.Run("wheel steps separated by a rename", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.SetNames([]string{"A", "B", "C"})

		w.OnChange = func(string) {
			w.OnChange = nil
			w.Name.SetValueString("X")
		}

		s.Wheel(w.Browse.Box().X+5, w.Browse.Box().Y+5, -1, input.Ctrl)
		require.Equal(t, "X", w.Value())
		s.Wheel(w.Browse.Box().X+5, w.Browse.Box().Y+5, -1, input.Ctrl)
		require.Equal(t, "C", w.Value())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B", "C"}, w.Names())
		require.Equal(t, "A", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"A", "X", "C"}, w.Names())
		require.Equal(t, "C", w.Value())
	})

	for _, tc := range []struct {
		name, first, second     string
		firstItems, secondItems []string
		live                    bool
	}{
		{"Pick then rename", "B", "Z", []string{"A", "B"}, []string{"A", "Z"}, false},
		{"Rename then pick", "Z", "B", []string{"Z", "B"}, []string{"Z", "B"}, false},
		{"Live pick then rename", "B", "Bx", []string{"A", "B"}, []string{"A", "Bx"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			s.Frame()

			if tc.live {
				w.Name.Live = true

				s.Click(w.Name.Box().X+2, w.Name.Box().Y+2, 0)
				s.Key("", "a", input.Ctrl)
				s.Key("B", "B", 0)
				s.Key("x", "x", 0)
				s.Key("", "Return", 0)
			} else {
				pasteName(s, w, tc.first)
				pasteName(s, w, tc.second)
			}

			require.Equal(t, tc.second, w.Value())
			require.Equal(t, tc.secondItems, w.Names())

			var calls []string

			w.Name.OnChange = func(string) { calls = append(calls, "name") }
			w.OnChange = func(name string) { calls = append(calls, name) }

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, tc.first, w.Value())
			require.Equal(t, tc.firstItems, w.Names())
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, "A", w.Value())
			require.Equal(t, []string{"A", "B"}, w.Names())

			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.first, w.Value())
			require.Equal(t, tc.firstItems, w.Names())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.second, w.Value())
			require.Equal(t, tc.secondItems, w.Names())
			require.Equal(t, []string{"name", tc.first, "name", "A", "name", tc.first, "name", tc.second}, calls)
		})
	}

	t.Run("live synchronous rewrite", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		var changes []string

		w.Name.Live = true
		w.OnChange = func(name string) {
			changes = append(changes, name)
			if len(changes) == 1 {
				w.Name.SetValueString("X")
			}
		}

		s.Click(w.Name.Box().X+5, w.Name.Box().Y+5, 0)
		s.Key("", "End", 0)
		s.Key("x", "x", 0)
		require.Equal(t, []string{"Ax", "X"}, changes)

		depth, _ := s.Ctx.History.Depth()
		require.Equal(t, 1, depth)
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"Ax", "X", "A"}, changes)
		require.Equal(t, []string{"A", "B"}, w.Names())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.Equal(t, []string{"Ax", "X", "A", "X"}, changes)
	})

	t.Run("nested key edits the same selector separately", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.OnChange = func(name string) {
			if name == "B" {
				w.OnChange = nil
				pasteName(s, w, "X")
			}
		}

		s.Wheel(w.Browse.Box().X+5, w.Browse.Box().Y+5, -1, input.Ctrl)
		require.Equal(t, []string{"A", "X"}, w.Names())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "B", w.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", w.Value())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"A", "X"}, w.Names())
	})

	t.Run("Moving the selector into a popup keeps its history", func(t *testing.T) {
		w, s := popupSelectorSession()

		defer s.Close()

		s.Frame()
		pickChoice(s, w, "End")
		require.Equal(t, "B", w.Value())
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: w.Parent(), Body: &w.Base}, w.Parent(), nil)
		require.Same(t, s.Ctx.Popups.At(0), w.Parent())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", w.Value())

		w.SetNames([]string{"B", "A"})
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", w.Value())
		require.True(t, s.Ctx.History.Undo())
		s.Ctx.Popups.CloseAll()
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", w.Value())
	})

	for _, tc := range []struct {
		name, initial, first, second, before, after string
	}{
		{"Successive picks", "", "Home", "End", "A", "B"},
		{"Reset after pick", "A", "End", "BackSpace", "B", "A"},
		{"Reselect after unlink", "A", "End", "Unlink", "", "B"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, s := selectorSession(tc.initial)

			defer s.Close()

			s.Frame()
			pickChoice(s, w, tc.first)

			switch tc.second {
			case "BackSpace":
				s.Motion(w.Browse.Box().X+2, w.Browse.Box().Y+2, 0)
				s.Key("", "BackSpace", 0)
			case "Unlink":
				s.Click(w.unlink.Box().X+2, w.unlink.Box().Y+2, 0)
				require.Empty(t, w.Value())
				pickChoice(s, w, "End")
			default:
				pickChoice(s, w, tc.second)
			}

			require.Equal(t, tc.after, w.Value())
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, tc.before, w.Value())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.after, w.Value())
		})
	}

	t.Run("Replay dispatches child before selector", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pickChoice(s, w, "End")
		w.SetNames([]string{"B", "A"})

		var calls []string

		w.Browse.OnChange = func(name string) { calls = append(calls, "browse:"+name) }
		w.OnChange = func(name string) { calls = append(calls, "selector:"+name) }
		rasm.On(&w.Browse, rasm.Handlers{ChangeArgs: func(_ rasm.Widget, index, _ float64) {
			calls = append(calls, "args:"+w.Browse.ItemText(int(index)))
		}})
		require.True(t, s.Ctx.History.Undo())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"browse:A", "args:A", "selector:A", "browse:B", "args:B", "selector:B"}, calls)
	})

	t.Run("Replay unlisted names still runs the dropdown hook", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pickChoice(s, w, "End")
		w.SetNames([]string{"X"})

		var calls []string

		w.Browse.BeforeChange = func() {
			calls = append(calls, "before")

			w.SetNames(w.Names())
		}
		w.Browse.OnChange = func(string) { calls = append(calls, "browse") }
		w.OnChange = func(name string) { calls = append(calls, name) }

		require.True(t, s.Ctx.History.Undo())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"before", "browse", "A", "before", "browse", "B"}, calls)
	})
}

func TestIDSelector_RenameSnapshot(t *testing.T) {
	t.Run("browse during child change discards draft", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.Name.OnChange = func(string) {
			w.Name.OnChange = nil
			w.Browse.SetValue(1)
		}

		pasteName(s, w, "X")
		require.Equal(t, "B", w.Value())
		require.Equal(t, []string{"A", "B"}, w.Names())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", w.Value())
		require.Equal(t, []string{"A", "B"}, w.Names())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", w.Value())
		require.Equal(t, []string{"A", "B"}, w.Names())
	})

	t.Run("clear undone in child callback stays independent of rename", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.Name.OnChange = func(string) {
			w.Name.OnChange = nil

			require.True(t, s.Ctx.History.Undo())
		}

		pasteName(s, w, "")
		require.Equal(t, "A", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Empty(t, w.Value())

		w.SetValueSilent("A")
		w.Name.SetValueString("Z")
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "Z", w.Value())
		require.Equal(t, []string{"Z", "B"}, w.Names())
		require.True(t, s.Ctx.History.Redo())
		require.Empty(t, w.Value())
		require.Equal(t, []string{"Z", "B"}, w.Names())
	})
}

func TestIDSelector_ChildRedo(t *testing.T) {
	for _, tc := range []struct {
		draft, first string
		index        int
	}{
		{"X", "X", 0},
		{"B", "A", 1},
	} {
		t.Run("nested paste during child callback for "+tc.draft, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			w.Name.OnChange = func(string) {
				w.Name.OnChange = nil
				pasteName(s, w, "Y")
			}

			pasteName(s, w, tc.draft)

			check := func(first string, index int) {
				t.Helper()

				names := []string{first, "B"}
				require.Equal(t, names, w.Names())
				require.Equal(t, names[index], w.Value())
				require.Equal(t, index, int(w.Browse.Value))
			}

			check("Y", 0)
			require.True(t, s.Ctx.History.Undo())
			check(tc.first, tc.index)
			require.True(t, s.Ctx.History.Undo())
			check("A", 0)

			require.True(t, s.Ctx.History.Redo())
			check(tc.first, tc.index)
			require.True(t, s.Ctx.History.Redo())
			check("Y", 0)
		})
	}

	t.Run("selection follows renamed original item", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		pasteName(s, w, "B")
		w.SetValueSilent("A")
		w.Name.SetValueString("X")
		require.Equal(t, []string{"X", "B"}, w.Names())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.Equal(t, "X", w.Value())
		require.Equal(t, 0, int(w.Browse.Value))

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.Equal(t, "B", w.Value())
		require.Equal(t, 1, int(w.Browse.Value))
	})

	t.Run("selection preserves the preceding rename", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		pasteName(s, w, "X")
		pasteName(s, w, "B")
		w.SetValueSilent("X")
		w.Name.SetValueString("Z")

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "Z", w.Value())
		require.Equal(t, []string{"Z", "B"}, w.Names())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, w.Names())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Z", "B"}, w.Names())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", w.Value())
		require.Equal(t, []string{"Z", "B"}, w.Names())
	})

	for _, draft := range []string{"x", "B"} {
		t.Run("child callback rewrites draft "+draft, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			w.Name.OnChange = func(string) {
				w.Name.OnChange = nil
				w.Name.SetValueString("X")
			}

			pasteName(s, w, draft)
			require.Equal(t, []string{"X", "B"}, w.Names())
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, []string{"A", "B"}, w.Names())
			require.Equal(t, "A", w.Value())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, []string{"X", "B"}, w.Names())

			depth, _ := s.Ctx.History.Depth()
			require.Equal(t, 1, depth)
		})
	}

	t.Run("dropdown follows programmatic rename", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		pickChoice(s, w, "End")
		require.Equal(t, "B", w.Value())
		w.Name.SetValueString("Y")
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "Y", w.Value())
		require.Equal(t, 1, int(w.Browse.Value))
		require.Equal(t, []string{"A", "Y"}, w.Names())
	})

	t.Run("reselect and rename after silent redirect", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.OnChange = func(string) {
			w.OnChange = nil
			w.SetValueSilent("B")
		}

		pasteName(s, w, "X")
		require.Equal(t, "B", w.Value())
		w.SetValueSilent("X")
		w.Name.SetValueString("Z")
		require.Equal(t, []string{"Z", "B"}, w.Names())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, w.Names())
		require.Equal(t, "A", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Z", "B"}, w.Names())
		require.Equal(t, "B", w.Value())
	})
}

func TestIDSelector_ChildUndo(t *testing.T) {
	t.Run("undo callback rewrites the preceding rename", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		pasteName(s, w, "X")
		pasteName(s, w, "Y")

		w.OnChange = func(name string) {
			w.OnChange = nil

			require.Equal(t, "X", name)
			w.Name.SetValueString("Z")
		}

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"Z", "B"}, w.Names())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, w.Names())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Z", "B"}, w.Names())
		require.Equal(t, "Z", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Y", "B"}, w.Names())

		require.True(t, s.Ctx.History.Undo())
		require.True(t, s.Ctx.History.Undo())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Z", "B"}, w.Names())
	})

	t.Run("undo reconnects the preceding rename", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		pasteName(s, w, "X")
		pasteName(s, w, "Y")
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"X", "B"}, w.Names())
		w.Name.SetValueString("Z")

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, w.Names())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Z", "B"}, w.Names())
		require.Equal(t, "Z", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Y", "B"}, w.Names())
	})

	t.Run("redo selection follows programmatic rename", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		pasteName(s, w, "B")
		w.Name.SetValueString("Y")
		require.Equal(t, []string{"A", "Y"}, w.Names())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"A", "Y"}, w.Names())
		require.Equal(t, "Y", w.Value())
	})

	t.Run("undo in name callback before rename", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.Name.OnChange = func(string) {
			w.Name.OnChange = nil

			require.True(t, s.Ctx.History.Undo())
		}

		pasteName(s, w, "X")
		require.Equal(t, "A", w.Value())
		require.Equal(t, []string{"A", "B"}, w.Names())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "X", w.Value())
		require.Equal(t, []string{"X", "B"}, w.Names())
	})

	t.Run("nested fake user toggle before redirect", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.SetNames([]string{"A", "B", "C"})

		w.OnChange = func(string) {
			w.OnChange = nil
			s.Click(w.FakeUser.Box().X+5, w.FakeUser.Box().Y+5, 0)
			w.SetValueSilent("C")
		}

		s.Wheel(w.Browse.Box().X+5, w.Browse.Box().Y+5, -1, input.Ctrl)
		require.True(t, w.IsFakeUser())
		require.Equal(t, "C", w.Value())

		require.True(t, s.Ctx.History.Undo())
		require.False(t, w.IsFakeUser())
		require.Equal(t, "C", w.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", w.Value())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "C", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.True(t, w.IsFakeUser())
	})

	for _, action := range []string{"click", "edit"} {
		t.Run("nested "+action+" before redirect", func(t *testing.T) {
			w := &IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B", "C"}},
				Name:   textfield.TextField{Text: "A"},
			}
			btn := &button.Button{Label: "Apply"}
			other := &textfield.TextField{}
			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{w, btn, other}}), 320, 120)

			defer s.Close()

			clicked := false

			btn.OnClick = func() {
				clicked = true

				if action == "edit" {
					other.FromText("edited")
				}
			}
			w.OnChange = func(name string) {
				if name == "B" && !clicked {
					s.Click(btn.Box().X+5, btn.Box().Y+5, 0)
					w.SetValueSilent("C")
				}
			}

			s.Wheel(w.Browse.Box().X+5, w.Browse.Box().Y+5, -1, input.Ctrl)
			require.True(t, clicked)
			require.Equal(t, "C", w.Value())

			if action == "edit" {
				require.Equal(t, "edited", other.Text)
				require.True(t, s.Ctx.History.Undo())
				require.Empty(t, other.Text)
				require.Equal(t, "C", w.Value())
			}

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, "A", w.Value())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, "C", w.Value())
		})
	}

	t.Run("alternating wheel steps keep one entry per selector", func(t *testing.T) {
		var changes []string

		a := &IDSelector{
			Browse: dropdown.Dropdown{Items: []string{"A", "B", "C"}},
			Name:   textfield.TextField{Text: "A"},
		}
		b := &IDSelector{
			Browse: dropdown.Dropdown{Items: []string{"X", "Y", "Z"}},
			Name:   textfield.TextField{Text: "X"},
		}
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{a, b}}), 320, 100)

		defer s.Close()

		s.Ctx.History.Limit = 2
		a.OnChange = func(name string) { changes = append(changes, name) }
		b.OnChange = a.OnChange

		for _, w := range []*IDSelector{a, b, a, b} {
			s.Wheel(w.Browse.Box().X+5, w.Browse.Box().Y+5, -1, input.Ctrl)
		}

		require.Equal(t, []string{"B", "Y", "C", "Z"}, changes)

		depth, _ := s.Ctx.History.Depth()
		require.Equal(t, 2, depth)

		changes = nil

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"X", "A"}, changes)
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"X", "A", "C", "Z"}, changes)
	})

	t.Run("wheel steps keep the preceding rename", func(t *testing.T) {
		n := rasm.Init(
			&IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B", "C"}},
				Name:   textfield.TextField{Text: "A"},
			},
		)
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Motion(n.Name.Box().X+10, n.Name.Box().Y+5, 0)
		s.SetClipboard("X")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "X", n.Value())

		s.Wheel(n.Browse.Box().X+5, n.Browse.Box().Y+5, -1, input.Ctrl)
		s.Wheel(n.Browse.Box().X+5, n.Browse.Box().Y+5, -1, input.Ctrl)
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

		n = rasm.Init(
			&IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B"}},
				Name:   textfield.TextField{Text: "A"},
				OnChange: func(name string) {
					if name == "B" {
						n.Ctx().History.Undo()
					}
				},
			},
		)

		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Wheel(n.Browse.Box().X+5, n.Browse.Box().Y+5, -1, input.Ctrl)
		require.Equal(t, "A", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Value())
	})

	t.Run("wheel steps share a single entry", func(t *testing.T) {
		var changes []string

		n := rasm.Init(&IDSelector{
			Browse: dropdown.Dropdown{Items: []string{"A", "B", "C"}}, Name: textfield.TextField{Text: "A"},
			OnChange: func(name string) { changes = append(changes, name) },
		})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Ctx.History.Limit = 1

		for _, delta := range []int{-1, 1, -1, -1} {
			s.Wheel(n.Browse.Box().X+5, n.Browse.Box().Y+5, delta, input.Ctrl)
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

		n = rasm.Init(
			&IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B", "C"}},
				Name:   textfield.TextField{Text: "A"},
				OnChange: func(name string) {
					changes = append(changes, name)
					if len(changes) == 1 {
						n.SetValueSilent("C")
					}
				},
			},
		)

		s := coretest.New(n, 320, 100)

		defer s.Close()

		s.Click(n.Browse.Box().X+5, n.Browse.Box().Y+5, 0)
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
	t.Run("Ctrl wheel on dropdown in popup", func(t *testing.T) {
		w, s := popupSelectorSession()

		defer s.Close()

		s.Frame()
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: w.Parent(), Body: &w.Base}, w.Parent(), nil)
		s.Frame()
		s.Wheel(w.Browse.Box().X+2, w.Browse.Box().Y+2, -1, input.Ctrl)
		require.Same(t, s.Ctx.Popups.At(0), w.Parent())
		require.Equal(t, "B", w.Value())
		s.Ctx.Popups.CloseAll()

		w.SetNames([]string{"B", "A"})
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", w.Value())
	})

	t.Run("Commit name in popup", func(t *testing.T) {
		w, s := popupSelectorSession()

		defer s.Close()

		s.Frame()
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: w.Parent(), Body: &w.Base}, w.Parent(), nil)
		s.Frame()
		s.Click(w.Name.Box().X+2, w.Name.Box().Y+2, 0)
		s.Key("", "a", input.Ctrl)
		s.Key("Z", "Z", 0)
		s.Key("", "Return", 0)
		require.Same(t, s.Ctx.Popups.At(0), w.Parent())
		require.Equal(t, []string{"Z", "B"}, w.Names())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, w.Names())
		s.Ctx.Popups.CloseAll()
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Z", "B"}, w.Names())
	})

	t.Run("Disable undo after init", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.Browse.NoUndo = true

		s.Frame()
		pickChoice(s, w, "End")
		require.Equal(t, "B", w.Value())
		require.False(t, s.Ctx.History.Undo())
	})

	t.Run("Enable undo after init", func(t *testing.T) {
		w := rasm.Init(&IDSelector{
			Browse: dropdown.Dropdown{Items: []string{"A", "B"}, NoUndo: true},
			Name:   textfield.TextField{Text: "A"},
		})
		s := coretest.New(w, 320, 100)

		defer s.Close()

		w.Browse.NoUndo = false

		s.Frame()
		pickChoice(s, w, "End")
		require.Equal(t, "B", w.Value())
		w.SetNames([]string{"B", "A"})
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", w.Value())
		require.False(t, s.Ctx.History.Undo())
	})

	t.Run("Detaching during replay drops the child history", func(t *testing.T) {
		w := &IDSelector{Browse: dropdown.Dropdown{Items: []string{"A", "B"}}}
		root := rasm.Init(&column.Column{Content: []rasm.Widget{w}})
		s := coretest.New(root, 320, 100)

		defer s.Close()

		s.Frame()
		pickChoice(s, w, "Home")
		pickChoice(s, w, "End")
		require.Equal(t, "B", w.Value())

		w.Browse.OnChange = func(string) { root.Remove(w) }

		require.True(t, s.Ctx.History.Undo())
		require.Nil(t, w.Ctx())
		require.False(t, s.Ctx.History.Undo())
		require.False(t, s.Ctx.History.Redo())
	})
}

func TestIDSelector_SetValue(t *testing.T) {
	t.Run("browse after editing an unmatched name", func(t *testing.T) {
		n := rasm.Init(
			&IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B"}},
				Name:   textfield.TextField{Text: "missing"},
			},
		)
		s := coretest.New(n, 320, 100)

		defer s.Close()

		s.Click(n.Name.Box().X+n.Name.Box().W/2, n.Name.Box().Y+n.Name.Box().H/2, 0)
		s.Key("", "End", 0)
		s.Key("2", "2", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "missing2", n.Value())

		s.Click(n.Browse.Box().X+n.Browse.Box().W/2, n.Browse.Box().Y+n.Browse.Box().H/2, 0)
		s.Frame()
		s.Key("", "Down", 0)
		s.Key("", "Down", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "B", n.Value())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing2", n.Value())
		require.Empty(t, n.Browse.ItemText(int(n.Browse.Value)))
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing", n.Value())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "missing2", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Value())
		require.Equal(t, "B", n.Browse.ItemText(int(n.Browse.Value)))
		require.Equal(t, []string{"A", "B"}, n.Names())
	})

	t.Run("undo clearing after browsing from an unmatched name", func(t *testing.T) {
		n := rasm.Init(
			&IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B"}},
				Name:   textfield.TextField{Text: "missing"},
			},
		)
		s := coretest.New(n, 320, 100)

		defer s.Close()

		s.Click(n.Browse.Box().X+n.Browse.Box().W/2, n.Browse.Box().Y+n.Browse.Box().H/2, 0)
		s.Frame()
		s.Key("", "Down", 0)
		s.Key("", "Down", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "B", n.Value())

		s.Click(n.Name.Box().X+n.Name.Box().W/2, n.Name.Box().Y+n.Name.Box().H/2, 0)
		s.Key("", "a", input.Ctrl)
		s.Key("", "BackSpace", 0)
		s.Key("", "Return", 0)
		require.Empty(t, n.Value())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "B", n.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing", n.Value())
		require.Empty(t, n.Browse.ItemText(int(n.Browse.Value)))

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Empty(t, n.Value())
		require.Equal(t, []string{"A", "B"}, n.Names())
	})

	t.Run("undo browsing from an empty name", func(t *testing.T) {
		n := rasm.Init(
			&IDSelector{Browse: dropdown.Dropdown{Items: []string{"A", "B"}}, Name: textfield.TextField{Text: ""}},
		)
		s := coretest.New(n, 320, 100)

		defer s.Close()

		s.Click(n.Browse.Box().X+n.Browse.Box().W/2, n.Browse.Box().Y+n.Browse.Box().H/2, 0)
		s.Frame()
		s.Key("", "Down", 0)
		s.Key("", "Return", 0)
		require.NotEmpty(t, n.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Empty(t, n.Value())
	})

	var calls []string

	root := rasm.Init(&column.Column{})
	n := rasm.Init(&IDSelector{
		Browse:   dropdown.Dropdown{Items: []string{"A", "B"}},
		OnChange: func(name string) { calls = append(calls, name) },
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

	n.OnNew = func(string) { calls = append(calls, "new") }
	n.Browse.OnChange = func(string) { calls = append(calls, "browse") }
	n.Name.OnChange = func(string) { calls = append(calls, "rename") }
	n.Browse.SetValue(1)
	n.Name.SetValueString("C")
	n.Duplicate()
	require.Equal(t, []string{"browse", "tap", "B", "rename", "tap", "C", "tap", "C.001", "new"}, calls)

	rasm.On(n, rasm.Handlers{Change: func(w rasm.Widget) { root.Remove(w) }})
	n.SetValue("A")
	require.Nil(t, n.Ctx())
	require.Equal(t, "tap", calls[len(calls)-1])
}

func TestIDSelector_SetValueSilent(t *testing.T) {
	t.Run("select after programmatic rename", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		pasteName(s, w, "X")
		w.Name.SetValueString("Z")
		w.SetValueSilent("B")
		pasteName(s, w, "Y")

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"Z", "B"}, w.Names())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, w.Names())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Z", "B"}, w.Names())
		require.Equal(t, "Z", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"Z", "Y"}, w.Names())
		require.Equal(t, "Y", w.Value())
	})

	for _, tc := range []struct {
		name string
		set  func(*IDSelector, string)
	}{
		{"silent", (*IDSelector).SetValueSilent},
		{"notifying", (*IDSelector).SetValue},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var changes []string

			n := rasm.Init(&IDSelector{
				Browse:   dropdown.Dropdown{Items: []string{"A"}},
				Name:     textfield.TextField{Text: "A"},
				OnChange: func(name string) { changes = append(changes, name) },
			})
			s := coretest.New(n, 320, 40)

			defer s.Close()

			s.Click(n.Name.Box().X+n.Name.Box().W/2, n.Name.Box().Y+n.Name.Box().H/2, 0)
			s.Key("x", "x", 0)
			require.Contains(t, n.Name.Edit.Text, "x")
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

func TestIDSelector_RenameItem(t *testing.T) {
	for _, tc := range []struct {
		action, value string
		want          []string
		depth         int
		redirect      bool
	}{
		{"rename", "Y", []string{"Y", "B"}, 1, false},
		{"switch", "Y", []string{"X", "Y"}, 2, false},
		{"redirect", "B", []string{"X", "B"}, 1, true},
		{"redirect then rename", "Y", []string{"X", "Y"}, 2, true},
	} {
		t.Run("drag then "+tc.action, func(t *testing.T) {
			w := &IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B"}},
				Name:   textfield.TextField{Text: "A"},
			}
			d := &divider.Divider{}
			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{w, d}}), 320, 100)

			defer s.Close()

			s.Ctx.History.Limit = 1

			d.OnDrag = func(dx int) {
				if dx == 10 {
					w.Name.SetValueString("X")

					if tc.redirect {
						w.SetValueSilent("B")
					}

					return
				}

				if tc.action == "switch" {
					w.SetValueSilent("B")
				}

				w.Name.SetValueString("Y")
			}

			x, y := d.Box().X+2, d.Box().Y+2
			s.Press(x, y, 0)
			s.Motion(x+10, y, 0)

			if tc.action != "redirect" {
				s.Motion(x+20, y, 0)
			}

			s.Release(x+20, y, 0)

			require.Equal(t, tc.want, w.Names())

			depth, _ := s.Ctx.History.Depth()
			require.Equal(t, tc.depth, depth)

			var changes []string

			w.OnChange = func(name string) { changes = append(changes, name) }

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, []string{"A", "B"}, w.Names())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.want, w.Names())
			require.Equal(t, tc.value, w.Value())

			if tc.action == "rename" {
				require.Equal(t, []string{"A", "Y"}, changes)
			}
		})
	}

	for _, method := range []string{"SetValueString", "FromText"} {
		t.Run("rename another item after paste via "+method, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			pasteName(s, w, "X")

			if method == "FromText" {
				require.True(t, w.Name.FromText("B"))
			} else {
				w.Name.SetValueString("B")
			}

			w.Name.SetValueString("Y")
			require.Equal(t, []string{"X", "Y"}, w.Names())
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, []string{"A", "Y"}, w.Names())
			require.Equal(t, "A", w.Value())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, []string{"X", "Y"}, w.Names())
			require.Equal(t, "X", w.Value())
		})
	}
}

func TestIDSelector_RestoreRename(t *testing.T) {
	t.Run("duplicate blocks list-only undo without notifying", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		pasteName(s, w, "X")
		w.SetNames([]string{"X", "B", "A"})
		w.SetValueSilent("A")

		var changes []string

		w.OnChange = func(name string) { changes = append(changes, name) }

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"X", "B", "A"}, w.Names())
		require.Equal(t, "A", w.Value())
		require.Equal(t, 2, int(w.Browse.Value))
		require.Empty(t, changes)
	})
}

func TestIdSelectorRenamed(t *testing.T) {
	t.Run("redo notifies after silent reset to the original name", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.OnChange = func(string) {
			w.OnChange = nil
			w.SetValueSilent("A")
		}

		pasteName(s, w, "X")
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, w.Names())

		var changes []string

		w.OnChange = func(name string) { changes = append(changes, name) }

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.Equal(t, "A", w.Value())
		require.Equal(t, []string{"A"}, changes)
	})

	t.Run("redo rename after a one-time silent redirect", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		w.OnChange = func(name string) {
			if name == "X" {
				w.OnChange = nil
				w.SetValueSilent("")
				w.SetValueSilent("B")
			}
		}

		pasteName(s, w, "X")
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.Equal(t, "B", w.Value())

		pasteName(s, w, "Y")
		require.Equal(t, []string{"X", "Y"}, w.Names())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.Equal(t, "B", w.Value())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, w.Names())
		require.Equal(t, "A", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"X", "B"}, w.Names())
		require.Equal(t, "B", w.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"X", "Y"}, w.Names())
	})

	t.Run("undo rename after restoring only the field", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		pasteName(s, w, "C")
		w.SetValueSilent("A")
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"A", "B"}, w.Names())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"C", "B"}, w.Names())
	})

	t.Run("undo rename after silent selection", func(t *testing.T) {
		n := rasm.Init(
			&IDSelector{Browse: dropdown.Dropdown{Items: []string{"A", "B"}}, Name: textfield.TextField{Text: "A"}},
		)
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Click(n.Name.Box().X+n.Name.Box().W/2, n.Name.Box().Y+n.Name.Box().H/2, 0)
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

		n = rasm.Init(
			&IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B"}},
				Name:   textfield.TextField{Text: "missing"},
				OnChange: func(name string) {
					if name == "missing" {
						n.SetValueSilent("A")
					}
				},
			},
		)

		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Motion(n.Name.Box().X+10, n.Name.Box().Y+n.Name.Box().H/2, 0)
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
		n := rasm.Init(
			&IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B"}},
				Name:   textfield.TextField{Text: "missing"},
			},
		)
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Motion(n.Name.Box().X+n.Name.Box().W/2, n.Name.Box().Y+n.Name.Box().H/2, 0)
		s.SetClipboard("missing2")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "missing2", n.Value())

		s.SetClipboard("B")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "B", n.Browse.ItemText(int(n.Browse.Value)))
		require.Nil(t, n.Name.Edit)

		require.True(t, s.Ctx.History.Undo())
		require.Empty(t, n.Browse.ItemText(int(n.Browse.Value)))
		require.Equal(t, "missing2", n.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing", n.Value())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "missing2", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Browse.ItemText(int(n.Browse.Value)))
		require.Equal(t, []string{"A", "B"}, n.Names())
	})

	t.Run("consecutive commits from unmatched to selected", func(t *testing.T) {
		n := rasm.Init(
			&IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B"}},
				Name:   textfield.TextField{Text: "missing"},
			},
		)
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Click(n.Name.Box().X+n.Name.Box().W/2, n.Name.Box().Y+n.Name.Box().H/2, 0)
		s.Key("", "End", 0)
		s.Key("2", "2", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "missing2", n.Value())

		s.Click(n.Name.Box().X+n.Name.Box().W/2, n.Name.Box().Y+n.Name.Box().H/2, 0)
		s.Key("", "a", input.Ctrl)
		s.Key("B", "B", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "B", n.Browse.ItemText(int(n.Browse.Value)))

		require.True(t, s.Ctx.History.Undo())
		require.Empty(t, n.Browse.ItemText(int(n.Browse.Value)))
		require.Equal(t, "missing2", n.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing", n.Value())

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "missing2", n.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Value())
		require.Equal(t, "B", n.Browse.ItemText(int(n.Browse.Value)))
		require.Equal(t, []string{"A", "B"}, n.Names())
	})

	t.Run("undo matching an existing name", func(t *testing.T) {
		var changes []string

		n := rasm.Init(&IDSelector{
			Browse: dropdown.Dropdown{Items: []string{"A", "B"}}, Name: textfield.TextField{Text: "missing"},
			OnChange: func(name string) { changes = append(changes, name) },
		})
		s := coretest.New(n, 320, 40)

		defer s.Close()

		s.Click(n.Name.Box().X+n.Name.Box().W/2, n.Name.Box().Y+n.Name.Box().H/2, 0)
		s.Key("", "a", input.Ctrl)
		s.Key("B", "B", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "B", n.Value())
		require.Equal(t, "B", n.Browse.ItemText(int(n.Browse.Value)))

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "missing", n.Value())
		require.Equal(t, []string{"A", "B"}, n.Names())
		require.Empty(t, n.Browse.ItemText(int(n.Browse.Value)))

		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", n.Value())
		require.Equal(t, "B", n.Browse.ItemText(int(n.Browse.Value)))
		require.Equal(t, []string{"A", "B"}, n.Names())
		require.Equal(t, []string{"B", "missing", "B"}, changes)
	})

	t.Run("unmatched name leaves previous item alone", func(t *testing.T) {
		n := rasm.Init(
			&IDSelector{Browse: dropdown.Dropdown{Items: []string{"A", "B"}}, Name: textfield.TextField{Text: "B"}},
		)
		s := coretest.New(n, 320, 40)

		defer s.Close()

		n.SetValueSilent("missing")
		s.Click(n.Name.Box().X+n.Name.Box().W/2, n.Name.Box().Y+n.Name.Box().H/2, 0)
		s.Key("x", "x", 0)
		s.Key("", "Return", 0)
		require.Contains(t, n.Value(), "x")
		require.Equal(t, []string{"A", "B"}, n.Names())

		n.Browse.SetValue(1)
		require.Equal(t, "B", n.Value())
	})
	t.Run("Explicit change with redraw before delivery", func(t *testing.T) {
		w, s := selectorSession("B")

		defer s.Close()

		s.Frame()

		w.Name.BeforeChange = s.Ctx.Redraw
		w.Name.Text = "Z"
		rasm.Changed(&w.Name)
		require.Equal(t, []string{"A", "Z"}, w.Names())
	})

	t.Run("Direct edit during selector notification", func(t *testing.T) {
		w, s := selectorSession("B")

		defer s.Close()

		s.Frame()

		w.OnChange = func(string) {
			w.Name.Text = "A"
			w.Redraw()
		}
		pasteName(s, w, "Z")
		require.Equal(t, "A", w.Browse.ItemText(int(w.Browse.Value)))
	})

	for _, tc := range []struct {
		name                   string
		beforeUndo, beforeRedo []string
	}{
		{"Remove source before undo", []string{"B"}, []string{"B"}},
		{"Remove destination before redo", []string{"A", "B"}, []string{"X", "A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			s.Frame()
			pasteName(s, w, "B")
			require.Equal(t, "B", w.Value())
			require.Equal(t, []string{"A", "B"}, w.Names())

			w.SetNames(tc.beforeUndo)
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, "A", w.Value())
			require.Equal(t, tc.beforeUndo, w.Names())

			w.SetNames(tc.beforeRedo)
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, "B", w.Value())
			require.Equal(t, tc.beforeRedo, w.Names())
		})
	}

	t.Run("Rename undo encounters a different item with the old name", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pasteName(s, w, "Z")
		require.Equal(t, []string{"Z", "B"}, w.Names())

		w.SetNames([]string{"Z", "B", "A"})
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", w.Value())
		require.Equal(t, []string{"Z", "B", "A"}, w.Names())

		w.SetNames([]string{"B", "A"})
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "Z", w.Value())
		require.Equal(t, []string{"B", "A"}, w.Names())
	})

	t.Run("Redo after selecting an unrelated item", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pasteName(s, w, "B")
		require.True(t, s.Ctx.History.Undo())
		w.SetNames([]string{"A", "X"})
		w.SetValue("X")
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "B", w.Value())
		require.Equal(t, []string{"A", "X"}, w.Names())
	})

	for _, handler := range []string{"BeforeChange", "OnChange"} {
		t.Run("Remove existing destination during "+handler, func(t *testing.T) {
			w, s := selectorSession("A")

			defer s.Close()

			if handler == "BeforeChange" {
				w.Name.BeforeChange = func() { w.SetNames([]string{"X", "A"}) }
			} else {
				w.Name.OnChange = func(string) { w.SetNames([]string{"X", "A"}) }
			}

			s.Frame()
			pasteName(s, w, "B")
			require.Equal(t, "B", w.Value())
			require.Equal(t, []string{"X", "A"}, w.Names())
		})
	}

	t.Run("Callback refresh during undo", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pasteName(s, w, "B")

		w.Name.OnChange = func(string) { w.SetNames([]string{"B", "X"}) }

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "A", w.Value())
		require.Equal(t, []string{"B", "X"}, w.Names())
	})

	t.Run("Undo paste of existing name after removal", func(t *testing.T) {
		w, s := selectorSession("A")

		defer s.Close()

		s.Frame()
		pickChoice(s, w, "End")
		w.SetNames([]string{"X"})

		s.Motion(w.Name.Box().X+2, w.Name.Box().Y+2, 0)
		s.SetClipboard("X")
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "X", w.Value())

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "B", w.Value())
		require.Equal(t, []string{"X"}, w.Names())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "X", w.Value())
		require.Equal(t, []string{"X"}, w.Names())
	})

	for _, tc := range []struct {
		name, initial string
		reorder, want []string
	}{
		{"Name overrides initial choice", "A", nil, []string{"A", "Z"}},
		{"Reordered choices", "", []string{"B", "A"}, []string{"Z", "A"}},
		{"Removed choice", "", []string{"X"}, []string{"X"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := rasm.Init(&IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B"}, Initial: tc.initial},
				Name:   textfield.TextField{Text: "B"},
			})
			s := coretest.New(w, 320, 100)

			defer s.Close()

			if tc.reorder != nil {
				w.SetNames(tc.reorder)
			}

			s.Frame()
			s.Click(w.Name.Box().X+2, w.Name.Box().Y+2, 0)
			s.Key("", "a", input.Ctrl)
			s.Key("Z", "Z", 0)
			s.Key("", "Return", 0)
			require.Equal(t, "Z", w.Value())
			require.Equal(t, tc.want, w.Names())
		})
	}

	for _, handler := range []string{"BeforeChange", "OnChange"} {
		t.Run("Rename reorders choices during "+handler, func(t *testing.T) {
			w, s := selectorSession("B")

			defer s.Close()

			refresh := func() {
				s.Ctx.Redraw()
				w.SetNames([]string{"B", "A"})
			}
			if handler == "BeforeChange" {
				w.Name.BeforeChange = refresh
			} else {
				w.Name.OnChange = func(string) { refresh() }
			}

			s.Frame()
			pasteName(s, w, "Z")
			require.Equal(t, []string{"Z", "A"}, w.Names())

			w.Name.BeforeChange = w.Redraw
			w.Name.OnChange = func(string) { w.Redraw() }

			w.SetNames([]string{"X", "Z", "A"})
			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, []string{"X", "B", "A"}, w.Names())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, []string{"X", "Z", "A"}, w.Names())
		})
	}

	var changes []string

	n := rasm.Init(&IDSelector{
		Browse:   dropdown.Dropdown{Items: []string{"A"}},
		Name:     textfield.TextField{Text: "A"},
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
	s.Click(n.Name.Box().X+n.Name.Box().W/2, n.Name.Box().Y+n.Name.Box().H/2, 0)
	s.Key("x", "x", 0)
	s.Key("", "Return", 0)
	require.Equal(t, []string{n.Value()}, changes)
	require.Contains(t, n.Value(), "x")

	require.True(t, s.Ctx.History.Undo())
	require.Equal(t, []string{"A"}, n.Names())
	require.Equal(t, []string{"A"}, changes[1:])
	require.Equal(t, 2, taps)
}

func TestIDSelector_Value(t *testing.T) {
	t.Run("detached child update", func(t *testing.T) {
		n := rasm.Init(
			&IDSelector{Browse: dropdown.Dropdown{Items: []string{"A", "B"}}, Name: textfield.TextField{Text: "A"}},
		)
		n.Name.SetValueString("B")
		require.Equal(t, "B", n.Value())
		n.Duplicate()
		require.Equal(t, "B.001", n.Value())
	})

	t.Run("browse icon without selection", func(t *testing.T) {
		n := rasm.Init(
			&IDSelector{
				Browse: dropdown.Dropdown{
					Items:     []string{"A", "B"},
					ItemIcons: []icons.Icon{icons.Material(), icons.Material()},
				},
				Name: textfield.TextField{Text: "A"},
			},
		)
		s := coretest.New(n, 320, 40)

		defer s.Close()

		b := &n.Browse
		selected := s.Frame()

		for _, name := range []string{"", "missing"} {
			n.SetValueSilent(name)
			require.Empty(t, b.ItemText(int(b.Value)))

			frame := s.Frame()

			for y := b.Box().Y; y < b.Box().Y+b.Box().H; y++ {
				for x := b.Box().X; x < b.Box().X+b.Box().W; x++ {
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
	sel := rasm.Init(&IDSelector{
		Browse: dropdown.Dropdown{
			Items:     []string{"Metal", "Glass"},
			ItemIcons: []icons.Icon{icons.Material(), icons.Material()},
		},
		Name:     textfield.TextField{Text: "Metal"},
		FakeUser: toggle.Toggle{Value: 1},
		OnChange: func(name string) { changed = name },
		OnNew:    func(name string) { created = name },
		OnUnlink: func() { unlinked++ },
	})
	checkSelectorControls(t, sel)

	browse, name := &sel.Browse, &sel.Name
	dup, unlink := sel.Child(3), sel.Child(4)

	root := rasm.Init(&column.Column{Content: []rasm.Widget{sel}})
	ctx := coretest.Bind(root)

	defer ctx.Free()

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
	require.Equal(t, 1, unlinked)
	require.Len(t, sel.Names(), 4)

	t.Run("Empty selection uses Data as the base name", func(t *testing.T) {
		rasm.Click(dup)
		require.Equal(t, "Data.001", sel.Value())
		require.Contains(t, sel.Names(), "Data.001")
		require.Equal(t, "Data.001", created)
		sel.SetValueSilent("")
		rasm.Click(dup)
		require.Equal(t, "Data.002", sel.Value())
		require.Equal(t, "Data.002", created)
	})
}

func TestIDSelector_Child(t *testing.T) {
	sel := rasm.Init(&IDSelector{})
	sel.Init()
	require.Equal(t, 5, sel.ChildCount())
	require.Nil(t, sel.Child(-1))
	require.Nil(t, sel.Child(5))

	for i, child := range []rasm.Widget{&sel.Browse, &sel.Name, &sel.FakeUser, &sel.duplicate, &sel.unlink} {
		require.Same(t, child, sel.Child(i))
		require.Same(t, sel, child.BaseWidget().ParentWidget())
	}
}

func TestIDSelector_Layout(t *testing.T) {
	sel := rasm.Init(&IDSelector{
		Browse: dropdown.Dropdown{Items: []string{"Metal"}},
		Name:   textfield.TextField{Text: "Metal"},
	})
	rd := rasm.NewRenderer()
	rasm.Layout(sel, rd, rasm.Tight(300, 20)).At(rd, 0, 0)

	name := &sel.Name
	width := name.Box().W

	rasm.Layout(sel, rd, rasm.Tight(400, 20)).At(rd, 0, 0)
	require.Equal(t, width+100, name.Box().W)
	require.Zero(t, name.Box().Corners)
	require.Equal(t, 400, sel.unlink.Box().X+sel.unlink.Box().W)

	for i := 1; i < sel.ChildCount(); i++ {
		child := sel.Child(i).BaseWidget()
		prev := sel.Child(i - 1).BaseWidget()
		require.Equal(t, prev.Box().X+prev.Box().W, child.Box().X)
	}
}

func TestIDSelector_SetNames(t *testing.T) {
	t.Run("Rename after adding the edited name", func(t *testing.T) {
		w, s := selectorSession("B")

		defer s.Close()

		s.Frame()

		w.Name.Text = "Z"
		w.Redraw()
		w.SetNames([]string{"B", "Z"})
		require.Equal(t, "Z", w.Browse.ItemText(int(w.Browse.Value)))

		pasteName(s, w, "Y")
		require.Equal(t, []string{"B", "Y"}, w.Names())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"B", "Z"}, w.Names())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"B", "Y"}, w.Names())
	})

	for _, action := range []string{"Pick", "Edit"} {
		t.Run(action+" initial name after direct edit", func(t *testing.T) {
			w, s := selectorSession("B")

			defer s.Close()

			s.Frame()

			w.Name.Text = "A"
			w.Redraw()
			w.SetNames([]string{"B", "A"})
			require.Equal(t, "A", w.Browse.ItemText(int(w.Browse.Value)))

			refresh := func() { w.SetNames([]string{"B", "C"}) }
			if action == "Pick" {
				w.Browse.BeforeChange = refresh
				pickChoice(s, w, "Home")
				require.Equal(t, "B", w.Value())
				require.True(t, s.Ctx.History.Undo())
				require.Equal(t, "A", w.Value())
				require.True(t, s.Ctx.History.Redo())
			} else {
				w.Name.Text = "B"
				w.Redraw()
				s.Frame()
				refresh()
				require.False(t, s.Ctx.History.Undo())
			}

			require.Equal(t, "B", w.Browse.ItemText(int(w.Browse.Value)))
		})
	}

	for _, tc := range []struct {
		name  string
		items []string
		undo  bool
	}{
		{"Remove previous", []string{"A", "C"}, false},
		{"Remove pick", []string{"B", "C"}, false},
		{"Remove both", []string{"X"}, false},
		{"Remove previous on undo", []string{"B", "C"}, true},
	} {
		t.Run("BeforeChange "+tc.name, func(t *testing.T) {
			w, s := selectorSession("B")

			defer s.Close()

			refresh := func() { w.SetNames(tc.items) }
			if !tc.undo {
				w.Browse.BeforeChange = refresh
			}

			s.Frame()
			pickChoice(s, w, "Home")
			require.Equal(t, "A", w.Value())

			w.Browse.BeforeChange = refresh

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, "B", w.Value())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, "A", w.Value())
			require.Equal(t, tc.items, w.Names())
		})
	}

	t.Run("Pick after removal", func(t *testing.T) {
		w, s := selectorSession("B")

		defer s.Close()

		w.SetNames([]string{"X"})
		s.Frame()
		pickChoice(s, w, "Home")
		require.Equal(t, "X", w.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "B", w.Value())
		require.Equal(t, []string{"X"}, w.Names())
	})

	for _, handler := range []string{"BeforeChange", "OnChange", "ChangeArgs"} {
		t.Run("Refresh during "+handler, func(t *testing.T) {
			var calls []string

			w, s := selectorSession("B")

			defer s.Close()

			w.OnChange = func(name string) { calls = append(calls, "selector:"+name) }
			w.Browse.BeforeChange = func() {
				calls = append(calls, "before")

				if handler == "BeforeChange" {
					w.SetNames([]string{"B", "A"})
				}
			}
			w.Browse.OnChange = func(name string) {
				calls = append(calls, "browse:"+name)

				if handler == "OnChange" {
					w.SetNames(w.Names())
				}
			}
			rasm.On(&w.Browse, rasm.Handlers{ChangeArgs: func(rasm.Widget, float64, float64) {
				calls = append(calls, "args")

				if handler == "ChangeArgs" {
					w.SetNames([]string{"B", "A"})
				}
			}})
			s.Frame()
			pickChoice(s, w, "Home")
			require.Equal(t, []string{"before", "browse:A", "args", "selector:A"}, calls)
			require.Equal(t, "A", w.Value())
			require.Equal(t, "A", w.Browse.ItemText(int(w.Browse.Value)))

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, "B", w.Value())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, "A", w.Value())
		})
	}

	for _, tc := range []struct {
		name, initial, key, pick string
		items                    []string
	}{
		{"Append after empty selection", "", "Home", "A", []string{"A", "B", "C"}},
		{"Reorder after picking B", "A", "End", "B", []string{"B", "A"}},
		{"Remove the initial choice", "B", "Home", "A", []string{"A", "C"}},
		{"Remove both choices", "B", "Home", "A", []string{"X"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, s := selectorSession(tc.initial)

			defer s.Close()

			s.Frame()
			pickChoice(s, w, tc.key)
			require.Equal(t, tc.pick, w.Value())
			w.SetNames(tc.items)

			require.True(t, s.Ctx.History.Undo())
			require.Equal(t, tc.initial, w.Value())
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, tc.pick, w.Value())
			require.Equal(t, tc.items, w.Names())

			s.Motion(w.Browse.Box().X+2, w.Browse.Box().Y+2, 0)
			s.Key("", "BackSpace", 0)
			require.Equal(t, tc.initial, w.Value())
			require.Equal(t, tc.items, w.Names())
		})
	}

	sel := rasm.Init(&IDSelector{
		Browse: dropdown.Dropdown{Items: []string{"Metal", "Glass"}},
		Name:   textfield.TextField{Text: "Glass"},
	})
	s := coretest.New(sel, 320, 100)

	defer s.Close()

	s.Click(sel.Browse.Box().W/2, sel.Browse.Box().H/2, 0)
	require.Equal(t, 1, s.Ctx.Popups.Len())

	names := []string{"Wood"}
	sel.SetNames(names)
	require.Zero(t, s.Ctx.Popups.Len())
	require.Empty(t, sel.Browse.ItemText(int(sel.Browse.Value)))
	require.Equal(t, "Glass", sel.Value())

	names[0] = "Changed"

	sel.Names()[0] = "Edited"

	require.Equal(t, []string{"Wood"}, sel.Browse.Items)
}

func TestIDSelector_Duplicate(t *testing.T) {
	t.Run("Reset to empty after adding an item", func(t *testing.T) {
		w, s := selectorSession("")

		defer s.Close()

		s.Frame()
		s.Click(w.duplicate.Box().X+2, w.duplicate.Box().Y+2, 0)
		require.Equal(t, "Data.001", w.Value())
		s.Motion(w.Browse.Box().X+2, w.Browse.Box().Y+2, 0)
		s.Key("", "BackSpace", 0)
		require.Empty(t, w.Value())
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "Data.001", w.Value())
	})
}

func TestIDSelector_Names(t *testing.T) {
	for _, action := range []string{"browse", "type"} {
		t.Run(action+" then extend and reorder names", func(t *testing.T) {
			var changes []string

			n := rasm.Init(&IDSelector{
				Browse: dropdown.Dropdown{Items: []string{"A", "B"}}, Name: textfield.TextField{Text: "missing"},
				OnChange: func(name string) { changes = append(changes, name) },
			})
			s := coretest.New(n, 320, 100)

			defer s.Close()

			if action == "browse" {
				s.Click(n.Browse.Box().X+n.Browse.Box().W/2, n.Browse.Box().Y+n.Browse.Box().H/2, 0)
				s.Frame()
				s.Key("", "Down", 0)
				s.Key("", "Down", 0)
			} else {
				s.Click(n.Name.Box().X+n.Name.Box().W/2, n.Name.Box().Y+n.Name.Box().H/2, 0)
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
			require.Empty(t, n.Browse.ItemText(int(n.Browse.Value)))

			names = []string{"B", "A", "C", "D"}
			n.SetNames(names)
			require.True(t, s.Ctx.History.Redo())
			require.Equal(t, []string{"B", "missing", "B"}, changes)
			require.Equal(t, "B", n.Value())
			require.Equal(t, "B", n.Browse.ItemText(int(n.Browse.Value)))
			require.Equal(t, names, n.Names())
		})
	}

	t.Run("empty default", func(t *testing.T) {
		n := rasm.Init(
			&IDSelector{Browse: dropdown.Dropdown{Items: []string{"A", "B"}}, Name: textfield.TextField{Text: ""}},
		)
		s := coretest.New(n, 320, 40)

		defer s.Close()

		n.Browse.Reset()
		require.Empty(t, n.Value())
		require.Empty(t, n.Browse.ItemText(int(n.Browse.Value)))
	})

	var changed string

	sel := rasm.Init(&IDSelector{
		Browse:   dropdown.Dropdown{Items: []string{"Metal", "Plastic"}},
		Name:     textfield.TextField{Text: "Plastic"},
		FakeUser: toggle.Toggle{Value: 1},
	})
	ctx := coretest.Bind(sel)

	defer ctx.Free()

	sel.OnChange = func(name string) { changed = name }

	browse := &sel.Browse
	browse.SetIcons([]icons.Icon{icons.Material(), icons.Material()})
	require.Equal(t, 1, int(browse.Value))

	// the value setter selects an item and reports, silent does not
	sel.SetValue("Metal")
	require.Equal(t, "Metal", changed)
	require.Equal(t, 0, int(browse.Value))

	changed = ""

	sel.SetValueSilent("Plastic")
	require.Empty(t, changed)
	require.Equal(t, 1, int(browse.Value))
	sel.SetValueSilent("Metal")
	browse.Reset()
	require.Equal(t, "Plastic", sel.Value())
	require.Equal(t, "Plastic", changed)

	// external item replacement keeps an icon per item
	sel.SetNames([]string{"Wood", "Stone", "Air"})
	require.Equal(t, []string{"Wood", "Stone", "Air"}, sel.Names())
	require.Equal(t, []icons.Icon{icons.Material(), icons.Material(), icons.Material()}, browse.ItemIcons)

	sel.SetFakeUser(false)
	require.False(t, sel.IsFakeUser())
	sel.FakeUser.Reset()
	require.True(t, sel.IsFakeUser())
}

func selectorSession(initial string) (*IDSelector, *coretest.Session) {
	w := rasm.Init(&IDSelector{
		Browse: dropdown.Dropdown{Items: []string{"A", "B"}},
		Name:   textfield.TextField{Text: initial},
	})

	return w, coretest.New(w, 320, 100)
}

func popupSelectorSession() (*IDSelector, *coretest.Session) {
	w := &IDSelector{
		Browse: dropdown.Dropdown{Items: []string{"A", "B"}},
		Name:   textfield.TextField{Text: "A"},
	}

	return w, coretest.New(&column.Column{Content: []rasm.Widget{w}}, 320, 120)
}

func pickChoice(s *coretest.Session, w *IDSelector, key string) {
	s.Click(w.Browse.Box().X+2, w.Browse.Box().Y+2, 0)
	s.Key("", key, 0)
	s.Key("", "Return", 0)
}

func pasteName(s *coretest.Session, w *IDSelector, name string) {
	s.Motion(w.Name.Box().X+2, w.Name.Box().Y+2, 0)
	s.SetClipboard(name)
	s.Key("", "v", input.Ctrl)
}

func checkSelectorControls(t *testing.T, sel *IDSelector) {
	t.Helper()
	require.Equal(t, "idselector", sel.Type())

	browse, fake, name := &sel.Browse, &sel.FakeUser, &sel.Name
	require.Equal(t, "dropdown", browse.Type())
	require.True(t, browse.IconOnly)

	require.Equal(t, []string{"Metal", "Glass"}, sel.Names())
	require.Equal(t, []icons.Icon{icons.Material(), icons.Material()}, browse.ItemIcons, "one icon per item")
	require.Equal(t, "textfield", name.Type())
	require.Equal(t, "Metal", sel.Value())

	empty := rasm.Init(&IDSelector{Browse: dropdown.Dropdown{Items: []string{"Metal", "Glass"}}})

	require.Empty(t, empty.Value())
	require.Equal(t, "toggle", fake.Type())
	require.True(t, fake.Embossed())
	require.Equal(t, icons.FakeUserOff(), fake.Icon)
	require.Equal(t, icons.FakeUserOn(), fake.IconOn)
	require.True(t, sel.IsFakeUser())
}
