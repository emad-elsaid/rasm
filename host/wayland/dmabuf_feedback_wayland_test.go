//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// linux-dmabuf tests: wire encoding, feedback parsing, and a live udmabuf buffer.

package wayland

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestNewDmabufFeedback(t *testing.T) {
	table := []dmabufTableEntry{
		{drmFormatXRGB8888, 0}, {drmFormatARGB8888, 0}, {0x3231564e, 0}, {drmFormatARGB8888, 0x0100000000000001},
	}
	f := newDmabufFeedback(nil)
	fd, size := dmaTableFD(t, table, -1)
	f.Dispatch(1, fd, dmaU32(size))
	require.True(t, dmaFdClosed(fd))
	f.Dispatch(2, -1, dmaDev(0xe280))

	_, ready := f.formats()
	require.False(t, ready)

	f.Dispatch(4, -1, dmaDev(0xe280))
	f.Dispatch(6, -1, dmaU32(1))
	f.Dispatch(5, -1, dmaIdx(1, 3, 99, 1)) // 99 is a bad index, 1 repeats
	f.Dispatch(3, -1, nil)

	f.Dispatch(4, -1, dmaDev(0xe281))
	f.Dispatch(5, -1, dmaIdx(0, 2, 1))
	f.Dispatch(3, -1, nil)
	f.Dispatch(0, -1, nil)

	m, ok := f.mainDevice()
	require.True(t, ok)
	require.Equal(t, uint64(0xe280), m)

	tr := f.trancheList()
	require.Len(t, tr, 2)
	require.Equal(t, dmabufTranche{Device: 0xe280, Flags: 1, Formats: []dmabufFormat{
		{drmFormatARGB8888, []uint64{0, 0x0100000000000001}},
	}}, tr[0])
	require.Equal(t, uint64(0xe281), tr[1].Device)

	got, _ := f.formats()
	require.Equal(t, []dmabufFormat{
		{drmFormatARGB8888, []uint64{0, 0x0100000000000001}},
		{drmFormatXRGB8888, []uint64{0}},
		{0x3231564e, []uint64{0}},
	}, got)

	// a re-sent feedback rebuilds the tranches and keeps the old table when none comes
	f.Dispatch(2, -1, dmaDev(7))
	f.Dispatch(5, -1, dmaIdx(0))
	f.Dispatch(3, -1, nil)
	f.Dispatch(0, -1, nil)

	m, _ = f.mainDevice()
	require.Equal(t, uint64(7), m)

	got, _ = f.formats()
	require.Equal(t, []dmabufFormat{{drmFormatXRGB8888, []uint64{0}}}, got)
}

func TestReadDmabufTable(t *testing.T) {
	ent := []dmabufTableEntry{{1, 1}, {2, 2}}
	fd, _ := dmaTableFD(t, ent, -1)

	defer func() { _ = unix.Close(fd) }()

	require.Nil(t, readDmabufTable(fd, 0))
	require.Nil(t, readDmabufTable(fd, 17))
	require.Nil(t, readDmabufTable(fd, 48), "size past the file would fault")
	require.Nil(t, readDmabufTable(fd, dmabufMaxTable+16))
	require.Len(t, readDmabufTable(fd, 32), 2)
	require.Nil(t, readDmabufTable(-1, 32))
}
