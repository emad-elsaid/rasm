// Tests for the blocking file dialog without a window host.
// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestFileDialogWithoutHost(t *testing.T) {
	require.NotNil(t, kit.Picker)
	paths, count, err := FileDialog("open", kit.FBModeOpen, "", "", nil, false)
	require.ErrorIs(t, err, kit.ErrNoHost)
	require.Nil(t, paths)
	require.Equal(t, -1, count)
}
