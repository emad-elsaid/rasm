// SPDX-License-Identifier: GPL-3.0-or-later

package popoverpanel

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestPopoverPanel_Destroy(t *testing.T) {
	owner := text.New("Open", text.Opt{})
	body := text.New("Value", text.Opt{})
	owner.Add(body)

	popup := New(rasm.BaseOf(owner), rasm.BaseOf(body))
	require.Same(t, rasm.BaseOf(popup), body.Parent)
	popup.Destroy()
	require.Same(t, rasm.BaseOf(owner), body.Parent)
}
