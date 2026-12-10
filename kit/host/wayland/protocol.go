//go:build linux && !js

// String request writer; the client pads the string length field.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

// encodeString is the wire form of a request whose only argument is a string.
func encodeString(id, opcode uint32, s string) []byte {
	strLen := len(s) + 1
	pad := (strLen + 3) &^ 3
	total := 8 + 4 + pad
	buf := make([]byte, total)
	wl.PutUint32(buf[0:], id)
	wl.PutUint32(buf[4:], uint32(total<<16)|(opcode&0xffff))
	wl.PutUint32(buf[8:], uint32(strLen))
	copy(buf[12:], s)
	return buf
}

// writeString sends the encoded request (and an optional fd, < 0 for none).
func writeString(obj wl.Proxy, opcode uint32, s string, fd int) error {
	buf := encodeString(obj.ID(), opcode, s)
	var oob []byte
	if fd >= 0 {
		oob = unix.UnixRights(fd)
	}
	return obj.Context().WriteMsg(buf, oob)
}

// writeIDs sends a request whose arguments are object ids or numbers.
func writeIDs(obj wl.Proxy, opcode uint32, ids ...uint32) error {
	total := 8 + 4*len(ids)
	buf := make([]byte, total)
	wl.PutUint32(buf[0:], obj.ID())
	wl.PutUint32(buf[4:], uint32(total<<16)|(opcode&0xffff))
	for i, v := range ids {
		wl.PutUint32(buf[8+i*4:], v)
	}
	return obj.Context().WriteMsg(buf, nil)
}
