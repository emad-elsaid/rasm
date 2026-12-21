//go:build integration && !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestBackend_Mesh(t *testing.T) {
	b, err := New()
	require.NoError(t, err)

	defer b.Close()

	id := gpu.TextureCreate(b.maxTexDim+1, 1, nil, 0)
	require.Positive(t, id)

	defer gpu.TextureFree(id)

	v := []gpu.MeshVertex{{Col: 0xffffffff}, {X: 8, Col: 0xffffffff}, {Y: 8, Col: 0xffffffff}}

	b.Sink().BeginFrame(8, 8)
	b.Sink().Mesh(v, []uint32{0, 1, 2}, id, 0, 0, 0)
	require.Error(t, b.Sink().EndFrame())
	require.ErrorContains(t, b.Err(), "mesh texture")
	require.Empty(t, b.batch.Draws())
}

func TestBackend_Upload(t *testing.T) {
	b, err := New()
	require.NoError(t, err)

	defer b.Close()

	pixels := make([]byte, (b.maxTexDim+1)*4)
	require.Zero(t, b.upload(b.maxTexDim+1, 1, pixels))

	id := b.upload(b.maxTexDim, 1, pixels)
	require.NotZero(t, id)

	defer send(id, "release")

	require.Equal(t, b.maxTexDim, int(send(id, "width")))
}
