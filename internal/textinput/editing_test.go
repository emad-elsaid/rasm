// SPDX-License-Identifier: GPL-3.0-or-later

package textinput_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestEditing_BeginEdit(t *testing.T) {
	a, b := textfield.New("", "one", textfield.Opt{}), textfield.New("", "two", textfield.Opt{})
	ctx := rasm.NewContext(column.New(column.Opt{}, a, b))
	a.Activate()
	a.Key(&input.Event{Text: "changed"})
	b.Activate()
	require.Same(t, &b.Base, ctx.Focus)
	require.Equal(t, "changed", a.Text)
	require.Nil(t, a.Edit)
}

func TestEditing_HandleKey(t *testing.T) {
	w := textfield.New("", "aé", textfield.Opt{})
	ctx := rasm.NewContext(w)
	w.BeginEdit(w, w.Text, false)

	ctx.RD = nil
	w.HandleKey(ctx, &input.Event{Keysym: "Left"})
	require.Equal(t, 1, w.Edit.Caret)
}
