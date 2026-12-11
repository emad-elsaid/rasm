//go:build !js || !wasm

// The headless capability probe: no browser, no WebGL.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package webgl

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAvailableWithoutBrowser(t *testing.T) {
	require.False(t, Available())
}
