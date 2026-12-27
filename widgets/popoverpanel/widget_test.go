// SPDX-License-Identifier: GPL-3.0-or-later

package popoverpanel

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestPopoverPanel_Destroy(t *testing.T) {
	owner := rasm.Init(&text.Text{Text: "Open"})
	body := rasm.Init(&text.Text{Text: "Value"})
	owner.Add(body)

	popup := rasm.Init(&PopoverPanel{Owner: rasm.BaseOf(owner), Body: rasm.BaseOf(body)})
	require.Same(t, rasm.BaseOf(popup), body.Parent)
	popup.Destroy()
	require.Same(t, rasm.BaseOf(owner), body.Parent)
}
