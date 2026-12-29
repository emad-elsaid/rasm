// SPDX-License-Identifier: GPL-3.0-or-later

package taginput

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestTagInput_Init(t *testing.T) {
	for _, part := range []string{"field", "chip"} {
		t.Run(part, func(t *testing.T) {
			w := &TagInput{Initial: []string{"One"}}
			s := coretest.New(w, 420, 120)

			defer s.Close()

			s.Frame()
			w.SetEnabled(false)

			chip := w.ChildBase(0)
			body := &w.field.Base

			if part == "chip" {
				body = chip
			}

			panel := &popoverpanel.PopoverPanel{Owner: body.Parent(), Body: body}
			s.Ctx.Popups.Open(panel, panel.Owner, nil)

			if part == "chip" {
				require.Same(t, &panel.Base, body.Parent())
			} else {
				require.Same(t, &w.editor.Base, body.Parent())
				require.Zero(t, s.Ctx.Popups.Len())
			}

			w.SetEnabled(true)
			s.Ctx.Popups.CloseAll()
			s.Frame()

			s.Click(w.field.Box().X+5, w.field.Box().Y+5, 0)
			s.Key("Two", "", 0)
			s.Key("", "Return", 0)
			s.Frame()
			require.Equal(t, []string{"One", "Two"}, w.Tags())
			s.Click(chip.Box().X+5, chip.Box().Y+5, 0)
			require.Equal(t, []string{"Two"}, w.Tags())
		})
	}

	t.Run("a detached dynamic row cannot replace the permanent editor", func(t *testing.T) {
		w := &TagInput{}
		editor := w.Child(0)
		dest := rasm.Init(&column.Column{})
		require.True(t, dest.Add(editor))
		dest.Remove(editor)
		require.Panics(t, w.Init)
		require.Nil(t, editor.BaseWidget().Parent())
	})

	t.Run("mounted editor keeps its owner", func(t *testing.T) {
		w := &TagInput{}
		editor := w.Child(0)
		s := coretest.New(editor, 320, 80)

		defer s.Close()

		require.Panics(t, w.Init)
		require.Same(t, s.Ctx, editor.BaseWidget().Ctx())
		require.Nil(t, editor.BaseWidget().Parent())
	})

	t.Run("only chips change membership", func(t *testing.T) {
		w := &TagInput{Initial: []string{"One", "Two"}}
		s := coretest.New(w, 400, 120)

		defer s.Close()

		s.Frame()

		editor := w.Child(2)
		require.Same(t, &w.editor, editor)
		require.Same(t, &w.field, editor.Child(0))
		require.Same(t, &w.add, editor.Child(1))
		require.False(t, w.editor.Move(&w.add, 0))

		dest := rasm.Init(&column.Column{})
		require.False(t, dest.Add(&w.field))
		require.False(t, dest.Add(&w.add))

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
		s.Click(w.field.Box().X+5, w.field.Box().Y+5, 0)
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
		next := rasm.Init(&text.Text{String: "Notes"})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{w, next}}), 520, 160)

		defer s.Close()

		s.Frame()
		s.Resize(210, 160)
		s.Frame()
		require.Greater(t, w.field.Box().Y, w.ChildBase(0).Box().Y)
		require.GreaterOrEqual(t, next.Box().Y, w.field.Box().Y+w.field.Box().H)
		s.Click(w.field.Box().X+5, w.field.Box().Y+5, 0)
		s.Key("Ready", "", 0)

		add := w.field.Parent().ChildBase(1)
		s.Click(add.Box().X+5, add.Box().Y+5, 0)
		s.Frame()
		require.Equal(t, []string{"Design", "Review", "Ready"}, w.Tags())

		chip := w.ChildBase(1)
		s.Click(chip.Box().X+5, chip.Box().Y+5, 0)
		s.Frame()
		require.Equal(t, []string{"Design", "Ready"}, w.Tags())
		s.Resize(520, 160)
		s.Frame()
		require.Equal(t, w.ChildBase(0).Box().Y, w.field.Box().Y)
	})
}

func TestTagInput_RemoveTag(t *testing.T) {
	t.Run("changing a caption does not rename a tag", func(t *testing.T) {
		w := &TagInput{Initial: []string{"One", "Two"}}
		s := coretest.New(w, 420, 120)

		defer s.Close()

		chip := rasm.As[*button.Button](w.Child(0))
		chip.SetText("Two")
		s.Frame()
		require.Equal(t, []string{"One", "Two"}, w.Tags())
		require.False(t, w.AddTag("One"))
		s.Click(chip.Box().X+5, chip.Box().Y+5, 0)
		require.Equal(t, []string{"Two"}, w.Tags())
	})

	t.Run("animation cleanup adopts removed chip", func(t *testing.T) {
		var changes [][]string

		w := &TagInput{Initial: []string{"One", "Two"}, OnChange: func(tags []string) {
			changes = append(changes, tags)
		}}
		dest := &column.Column{}
		s := coretest.New(&column.Column{Content: []rasm.Widget{w, dest}}, 420, 120)

		defer s.Close()

		s.Frame()

		chip := w.ChildBase(0)
		opts := anim.DefaultMotionVars()

		opts.Cleanup = func() { require.True(t, dest.Add(chip)) }
		anim.Setter(chip.SetHeight).From(1).To(2).Options(opts).Play(chip.AnimationPlayer()).Release()
		require.True(t, w.RemoveTag("One"))
		require.Same(t, dest, chip.ParentWidget())
		require.Same(t, chip, rasm.InitWidget(chip))
		rasm.Click(chip)
		require.Equal(t, [][]string{{"Two"}}, changes)
	})
}

func TestTagInput_Submit(t *testing.T) {
	w := rasm.Init(&TagInput{})
	w.field.SetTextValue(" Go ")
	require.NotPanics(t, func() { rasm.Click(&w.add) })
	require.Equal(t, []string{"Go"}, w.Tags())
	require.Empty(t, w.field.Text)
}
