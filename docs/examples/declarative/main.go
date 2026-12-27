// SPDX-License-Identifier: GPL-3.0-or-later

// Command declarative edits two panes made of inline widgets.
package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// #region sidebar

type sidebar struct {
	column.Column
	Title   text.Text
	Edit    button.Button
	Resize  button.Button
	Publish button.Button
}

func (s *sidebar) Init() {
	s.Column.InitFor(s)
}

func (*sidebar) ChildCount() int {
	return 4
}

func (s *sidebar) Child(i int) rasm.Widget {
	switch i {
	case 0:
		return &s.Title
	case 1:
		return &s.Edit
	case 2:
		return &s.Resize
	case 3:
		return &s.Publish
	}

	return nil
}

// #endregion sidebar

// #region declarative

type workspace struct {
	split.Split
	Left  sidebar
	Right text.Text
}

func (w *workspace) Init() {
	w.Split.InitFor(w, &w.Left, &w.Right)
}

func main() {
	w := workspace{
		Resizable:    true,
		InitialRatio: 0.55,
		Left: sidebar{
			Padding: 10,
			Title:   text.Text{Text: "Draft"},
			Edit:    button.Button{Caption: text.Text{Text: "Edit title"}},
			Resize:  button.Button{Caption: text.Text{Text: "Toggle divider"}},
			Publish: button.Button{Caption: text.Text{Text: "Publish"}},
		},
		Right: text.Text{Text: "Preview"},
	}
	w.Init()

	s := &w.Left
	s.Edit.OnClick = func() {
		s.Title.Text = "New draft"
		s.Title.Bold = true
		s.Publish.Caption.Text = "Publish changes"
		s.Redraw()
	}
	s.Resize.OnClick = func() {
		w.SetResizable(!w.Resizable)
	}
	s.Publish.OnClick = func() {
		w.Right.Text = s.Title.Text
		s.Title.Text = "Draft"
		s.Title.Bold = false
		s.Publish.Caption.Text = "Publish"
		w.Ctx().Redraw()
	}
	example.ShowFilled("declarative", 560, 220, &w)
}

// #endregion declarative
