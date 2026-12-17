// SPDX-License-Identifier: GPL-3.0-or-later

package menus

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestPopoverButton(t *testing.T) {
	label := kit.NewLabel("inside", kit.LabelOpts{})
	pop := NewPopoverButton("Open", PopoverOpts{Icon: "FILE"}, label)
	require.Equal(t, "popover", pop.Type())
	require.Equal(t, "Open", pop.Text)
	require.Equal(t, kit.IconsLookup("FILE"), pop.Icon)
	body := PopoverBody(pop)
	require.NotNil(t, body)
	require.Len(t, body.Kids, 1)
	require.Same(t, label.BaseWidget(), body.Kids[0])
	require.Nil(t, PopoverBody(nil))
}
