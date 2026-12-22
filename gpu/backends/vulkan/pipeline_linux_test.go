//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"bytes"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBackend_ShaderModule(t *testing.T) {
	t.Run("RejectPartialWordsBeforeDriverCall", func(t *testing.T) {
		var b Backend

		for _, code := range [][]byte{nil, {1, 2, 3}} {
			_, err := b.shaderModule(code)
			require.ErrorContains(t, err, "invalid SPIR-V size")
		}
	})

	for stage, code := range map[string][]byte{"vertex": vertSPV, "fragment": fragSPV} {
		t.Run(stage, func(t *testing.T) {
			cmd := exec.Command("spirv-val", "--target-env", "vulkan1.1")

			cmd.Stdin = bytes.NewReader(code)

			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", out)
		})
	}
}
