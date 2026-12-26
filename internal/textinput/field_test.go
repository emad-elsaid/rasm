// SPDX-License-Identifier: GPL-3.0-or-later

package textinput_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestField_Configure(t *testing.T) {
	n := textfield.New("Old", "value", textfield.Opt{})
	n.Configure("", "new", rasm.Opt{}, nil)
	require.Len(t, n.Kids, 1)
	require.Equal(t, "Old", n.Label)
	require.Equal(t, "new", n.Text)
}

func TestField_TextValue(t *testing.T) {
	w := textfield.New("", "", textfield.Opt{})

	var changes []string

	w.OnChange = func() { changes = append(changes, w.TextValue()) }
	w.SetPlaceholder("hint")
	w.SetTextValue("first")
	require.Equal(t, "hint", w.Placeholder)
	require.Equal(t, "first", w.TextValue())
	w.SetValueString("second")
	w.SetValueString("second")

	require.Equal(t, []string{"second"}, changes)
}
