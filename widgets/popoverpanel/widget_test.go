// SPDX-License-Identifier: GPL-3.0-or-later

package popoverpanel

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestPopoverPanel_Destroy(t *testing.T) {
	owner := label.New("Open", label.Opt{})
	body := label.New("Value", label.Opt{})
	owner.Add(body)

	popup := New(rasm.BaseOf(owner), rasm.BaseOf(body))
	require.Same(t, rasm.BaseOf(popup), body.Parent)
	popup.Destroy()
	require.Same(t, rasm.BaseOf(owner), body.Parent)
}
