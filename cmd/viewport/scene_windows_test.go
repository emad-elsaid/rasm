//go:build windows && live

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/backends/d3d11"
	"github.com/stretchr/testify/require"
)

func drivers() []string {
	return []string{"d3d11"}
}

func openBackend(t testing.TB, driver string) (gpu.Sink, func(int) ([]uint32, error)) {
	t.Helper()
	b, err := d3d11.New(0)
	require.NoError(t, err)
	t.Cleanup(b.Close)

	return b.Sink(), func(int) ([]uint32, error) { return b.ReadFrame() }
}
