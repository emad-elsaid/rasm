//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

package vulkan

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBackend_ShaderModule(t *testing.T) {
	t.Run("RejectPartialWordsBeforeDriverCall", func(t *testing.T) {
		var b Backend

		for _, code := range []string{"", "abc"} {
			_, err := b.shaderModule(code)
			require.ErrorContains(t, err, "invalid SPIR-V size")
		}
	})

	for stage, code := range map[string]string{
		"vertex": vertSPV, "fragment": fragSPV,
		"roundedVertex": roundedVertSPV, "roundedFragment": roundedFragSPV,
	} {
		t.Run(stage, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), "spirv-val", "--target-env", "vulkan1.1")

			cmd.Stdin = strings.NewReader(code)

			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", out)
		})
	}
}
