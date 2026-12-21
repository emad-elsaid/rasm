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
	for stage, code := range map[string][]byte{"vertex": vertSPV, "fragment": fragSPV} {
		t.Run(stage, func(t *testing.T) {
			cmd := exec.Command("spirv-val", "--target-env", "vulkan1.1")

			cmd.Stdin = bytes.NewReader(code)

			out, err := cmd.CombinedOutput()
			require.NoError(t, err, "%s", out)
		})
	}
}
