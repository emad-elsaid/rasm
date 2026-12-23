// SPDX-License-Identifier: GPL-3.0-or-later

package textedit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMask(t *testing.T) {
	require.Equal(t, "•••", Mask("abc", 3, "•"))
	require.Equal(t, "••", Mask("aé", 3, "•")) // one mask per rune, not byte
}
