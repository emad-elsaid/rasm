// SPDX-License-Identifier: GPL-3.0-or-later

// Command declarative edits two panes made of inline widgets.
package main

import (
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// #region declarative

type workspace struct {
	split.Split

	Left  sidebar
	Right text.Text
}

func (w *workspace) Init() {
	w.InitFor(w, &w.Left, &w.Right)
}

func main() {
	w := workspace{
		Resizable:    true,
		InitialRatio: 0.55,
		Left: sidebar{
			Padding: 10,
			Title:   text.Text{String: "Draft"},
			Edit:    button.Button{String: "Edit title"},
			Resize:  button.Button{String: "Toggle divider"},
			Publish: button.Button{String: "Publish"},
		},
		Right: text.Text{String: "Preview"},
	}
	w.Init()

	s := &w.Left

	s.Edit.OnClick = func() {
		s.Title.String = "New draft"
		s.Title.Bold = true
		s.Publish.String = "Publish changes"
		s.Redraw()
	}
	s.Resize.OnClick = func() {
		w.SetResizable(!w.Resizable)
	}
	s.Publish.OnClick = func() {
		w.Right.String = s.Title.String
		s.Title.String = "Draft"
		s.Title.Bold = false
		s.Publish.String = "Publish"

		w.Ctx().Redraw()
	}

	example.ShowFilled("declarative", 560, 220, &w)
}

// #endregion declarative
