// SPDX-License-Identifier: GPL-3.0-or-later

package hostutil

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClipSanitize(t *testing.T) {
	require.Equal(t, "ab", ClipSanitize("a\xffb"))
	require.Equal(t, "é", ClipSanitize("é"))
}
