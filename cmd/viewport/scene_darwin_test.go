//go:build darwin && !ios && integration

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/metal"
	"github.com/stretchr/testify/require"
)

func drivers() []string {
	return []string{"metal"}
}

func openBackend(t testing.TB, driver string) (gpu.Sink, func(int) ([]uint32, error)) {
	t.Helper()
	b, err := metal.New()
	require.NoError(t, err)
	t.Cleanup(b.Close)

	return b.Sink(), func(int) ([]uint32, error) { return b.ReadFrame() }
}
