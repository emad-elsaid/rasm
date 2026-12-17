// SPDX-License-Identifier: GPL-3.0-or-later

package popoverpanel

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestPopoverPanel_Destroy(t *testing.T) {
	owner := label.New("Open", label.Opt{})
	body := label.New("Value", label.Opt{})
	owner.Add(body)
	popup := New(kit.BaseOf(owner), kit.BaseOf(body))
	require.Same(t, kit.BaseOf(popup), body.Parent)
	popup.Destroy()
	require.Same(t, kit.BaseOf(owner), body.Parent)
}
