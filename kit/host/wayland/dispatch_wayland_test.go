//go:build linux && !js

// Malformed protocol payloads are dropped, never a panic.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"testing"

	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestShortPayloadsAreDropped(t *testing.T) {
	h := &hostState{syncMode: true, offers: map[uint32]*wl.DataOffer{}, offerMimes: map[uint32][]string{}}
	proxies := map[string]wl.Dispatcher{
		"pointer":    &pointerProxy{h: h},
		"keyboard":   &keyboardProxy{h: h},
		"touch":      &touchProxy{h: h},
		"textinput":  &textInputProxy{h: h},
		"datadevice": &dataDevice{h: h},
		"layer":      &layerSurface{h: h},
		"primarydev": &primaryDevice{h: h},
		"primaryoff": &primaryOffer{h: h},
	}
	for name, p := range proxies {
		for opcode := uint32(0); opcode < 12; opcode++ {
			for _, n := range []int{0, 1, 3, 7} {
				t.Run(name, func(t *testing.T) {
					require.NotPanics(t, func() { safeDispatch(p, opcode, -1, make([]byte, n)) })
				})
			}
		}
	}
}

func TestMalformedMessageClosesFD(t *testing.T) {
	var fds [2]int
	require.NoError(t, unix.Pipe2(fds[:], unix.O_CLOEXEC))
	defer func() { _ = unix.Close(fds[0]) }()
	h := &hostState{syncMode: true}
	safeDispatch(&keyboardProxy{h: h}, 0, fds[1], nil)
	_, err := unix.FcntlInt(uintptr(fds[1]), unix.F_GETFD, 0)
	require.Equal(t, unix.EBADF, err)
}

func TestEncodePadsAndTypes(t *testing.T) {
	buf := encode(3, 5, uint32(7), int32(-1), "abc")
	require.Equal(t, 8+4+4+4+4, len(buf))
	require.Equal(t, uint32(len(buf)<<16|5), wl.Uint32(buf[4:]))
	require.Equal(t, uint32(0xffffffff), wl.Uint32(buf[12:]))
	require.Equal(t, uint32(4), wl.Uint32(buf[16:]))
	require.Equal(t, "abc", string(buf[20:23]))
}
