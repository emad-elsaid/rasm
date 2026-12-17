//go:build linux && !js

// Request writer: one encoder for uint32 and string arguments.
// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

// encode is the wire form of a request; args are uint32, int32 or string.
func encode(id, opcode uint32, args ...any) []byte {
	buf := make([]byte, 8, 8+4*len(args))

	u32 := func(v uint32) {
		buf = append(buf, 0, 0, 0, 0)
		wl.PutUint32(buf[len(buf)-4:], v)
	}
	for _, a := range args {
		switch v := a.(type) {
		case uint32:
			u32(v)
		case int32:
			u32(uint32(v))
		case string:
			strLen := len(v) + 1
			u32(uint32(strLen))
			buf = append(buf, v...)
			buf = append(buf, make([]byte, (strLen+3)&^3-len(v))...)
		}
	}
	wl.PutUint32(buf[0:], id)
	wl.PutUint32(buf[4:], uint32(len(buf)<<16)|(opcode&0xffff))
	return buf
}

// encodeString is the wire form of a request whose only argument is a string.
func encodeString(id, opcode uint32, s string) []byte {
	return encode(id, opcode, s)
}

// writeString sends the encoded request (and an optional fd, < 0 for none).
func writeString(obj wl.Proxy, opcode uint32, s string, fd int) error {
	var oob []byte
	if fd >= 0 {
		oob = unix.UnixRights(fd)
	}
	return obj.Context().WriteMsg(encodeString(obj.ID(), opcode, s), oob)
}

// writeArgs sends a request with mixed number and string arguments; the vendored string encoders length-prefix the padded size, which compositors reject.
func writeArgs(obj wl.Proxy, opcode uint32, args ...any) error {
	return obj.Context().WriteMsg(encode(obj.ID(), opcode, args...), nil)
}

// writeIDs sends a request whose arguments are object ids or numbers.
func writeIDs(obj wl.Proxy, opcode uint32, ids ...uint32) error {
	args := make([]any, len(ids))
	for i, v := range ids {
		args[i] = v
	}
	return obj.Context().WriteMsg(encode(obj.ID(), opcode, args...), nil)
}
