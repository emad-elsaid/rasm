// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
	"github.com/stretchr/testify/require"
)

func TestFilebrowserSharesStateWithOwnedWidgets(t *testing.T) {
	w := New("", Opt{})
	f := w.state
	require.NotNil(t, f)
	require.Same(t, w, f.Self)
	require.Same(t, f, filemodel.Of(w.List()))

	for i, n := range w.lists {
		model, category := filemodel.Places(n)
		require.Same(t, f, model)
		require.Equal(t, FBCategory(i), category)
	}
}
