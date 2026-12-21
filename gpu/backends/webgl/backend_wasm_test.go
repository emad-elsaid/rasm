//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later

package webgl

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestBackend_DrawMesh(t *testing.T) {
	b := &Backend{maxTexDim: 8}
	id := gpu.TextureCreate(9, 1, nil, 0)
	require.Positive(t, id)

	defer gpu.TextureFree(id)

	v := []gpu.MeshVertex{{Col: 0xffffffff}, {X: 8, Col: 0xffffffff}, {Y: 8, Col: 0xffffffff}}

	b.batch.Begin(8, 8)
	b.drawMesh(v, []uint32{0, 1, 2}, id, 0, 0, 0)
	require.ErrorContains(t, b.Err(), "mesh texture")
	require.Empty(t, b.batch.Draws())
}
