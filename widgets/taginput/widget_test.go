// SPDX-License-Identifier: GPL-3.0-or-later

package taginput

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestTagInput_Init(t *testing.T) {
	t.Run("only chips change membership", func(t *testing.T) {
		w := &TagInput{Initial: []string{"One", "Two"}}
		s := coretest.New(w, 400, 120)

		defer s.Close()

		s.Frame()

		editor := w.Child(2)
		require.Same(t, &w.editor, editor)
		require.Same(t, &w.field, editor.Child(0))
		require.Same(t, &w.add, editor.Child(1))

		first, second := w.Child(0), w.Child(1)
		w.field.Activate()
		require.True(t, w.RemoveTag("One"))
		require.Nil(t, first.BaseWidget().Parent())
		require.Same(t, second, w.Child(0))
		require.Same(t, editor, w.Child(1))
		require.False(t, w.RemoveTag("One"))

		require.True(t, w.AddTag("Three"))
		require.False(t, w.AddTag(" Two "))
		require.Same(t, editor, w.Child(2))
		require.Same(t, &w.field.Base, s.Focus())
		require.Equal(t, []string{"Two", "Three"}, w.Tags())
		require.Nil(t, w.Child(-1))
		require.Nil(t, w.Child(w.ChildCount()))

		w.Placeholder = "Enter a label"
		w.Redraw()
		s.Frame()
		require.Equal(t, w.Placeholder, w.field.Placeholder)
		require.Same(t, &w.field.Base, s.Focus())
	})

	t.Run("keyboard", func(t *testing.T) {
		var changes [][]string

		w := rasm.Init(&TagInput{
			Initial: []string{" go ", "", "go"},
			OnChange: func(tags []string) {
				changes = append(changes, tags)
			},
		})
		s := coretest.New(w, 480, 120)

		defer s.Close()

		s.Frame()
		s.Click(w.field.X+5, w.field.Y+5, 0)
		s.Key(" ui ", "", 0)
		s.Key("", "Return", 0)
		s.Frame()
		require.Equal(t, []string{"go", "ui"}, w.Tags())
		require.Same(t, &w.field.Base, s.Focus())

		s.Key("go", "", 0)
		s.Key("", "KP_Enter", 0)
		s.Key("a", "a", 0)
		s.Key("", "BackSpace", 0)
		require.Len(t, changes, 1)
		s.Key("", "BackSpace", 0)
		s.Frame()
		require.Equal(t, [][]string{{"go", "ui"}, {"go"}}, changes)

		changes[1][0] = "modified"

		require.Equal(t, []string{"go"}, w.Tags())
	})

	t.Run("pointer and wrapping", func(t *testing.T) {
		w := rasm.Init(&TagInput{Initial: []string{"Design", "Review"}})
		next := rasm.Init(&text.Text{Text: "Notes"})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{w, next}}), 520, 160)

		defer s.Close()

		s.Frame()
		s.Resize(210, 160)
		s.Frame()
		require.Greater(t, w.field.Y, w.ChildBase(0).Y)
		require.GreaterOrEqual(t, next.Y, w.field.Y+w.field.H)
		s.Click(w.field.X+5, w.field.Y+5, 0)
		s.Key("Ready", "", 0)

		add := w.field.Parent().ChildBase(1)
		s.Click(add.X+5, add.Y+5, 0)
		s.Frame()
		require.Equal(t, []string{"Design", "Review", "Ready"}, w.Tags())

		chip := w.ChildBase(1)
		s.Click(chip.X+5, chip.Y+5, 0)
		s.Frame()
		require.Equal(t, []string{"Design", "Ready"}, w.Tags())
		s.Resize(520, 160)
		s.Frame()
		require.Equal(t, w.ChildBase(0).Y, w.field.Y)
	})
}
