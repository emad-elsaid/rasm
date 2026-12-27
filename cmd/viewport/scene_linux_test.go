//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/gl"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	"github.com/stretchr/testify/require"
)

func drivers() []string {
	return []string{"gl", "vulkan"}
}

func openBackend(tb testing.TB, driver string) (gpu.Sink, func(int) ([]uint32, error)) {
	tb.Helper()

	var (
		b interface {
			Sink() gpu.Sink
			Close()
			ReadFrame(dst []uint32) error
		}
		err error
	)

	if driver == "gl" {
		b, err = gl.New(gpu.NewRuntime())
	} else {
		b, err = vulkan.NewWithConfig(vulkan.Config{Validation: true})
	}

	require.NoError(tb, err)
	tb.Cleanup(b.Close)

	return b.Sink(), func(n int) ([]uint32, error) {
		pixels := make([]uint32, n)

		return pixels, b.ReadFrame(pixels)
	}
}
