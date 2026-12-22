//go:build !js || !wasm

// SPDX-License-Identifier: GPL-3.0-or-later

// The headless capability probe: no browser, no WebGL.

package webgl

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAvailable(t *testing.T) {
	require.False(t, Available())
}
