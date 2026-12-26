// SPDX-License-Identifier: GPL-3.0-or-later
package wasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCanvasReplaceErr(t *testing.T) {
	require.NoError(t, canvasReplaceErr(true))
	require.Error(t, canvasReplaceErr(false))
}
