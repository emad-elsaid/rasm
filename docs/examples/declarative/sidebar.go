// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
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
	s.InitFor(s)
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
