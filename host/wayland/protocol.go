//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Request writer: one encoder for uint32 and string arguments.

package wayland

import (
	"math"

	"github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

func coordinate(n int) int32 {
	return int32(min(max(n, math.MinInt32), math.MaxInt32))
}

func signedWord(data []byte) int32 {
	v := client.Uint32(data)
	if v > math.MaxInt32 {
		return math.MinInt32 + int32(v&math.MaxInt32)
	}

	return int32(v)
}

// encode is the wire form of a request; args are uint32, int32 or string.
func encode(id, opcode uint32, args ...any) []byte {
	buf := make([]byte, 8, 8+4*len(args))

	u32 := func(v uint32) {
		buf = append(buf, 0, 0, 0, 0)
		client.PutUint32(buf[len(buf)-4:], v)
	}
	for _, a := range args {
		switch v := a.(type) {
		case uint32:
			u32(v)
		case int32:
			u32(uint32(v))
		case string:
			strLen := len(v) + 1
			if strLen <= 0 || strLen > math.MaxUint16 {
				return nil
			}

			u32(uint32(strLen))

			buf = append(buf, v...)
			buf = append(buf, make([]byte, (strLen+3)&^3-len(v))...)
		}
	}

	size := len(buf)
	if size > math.MaxUint16 {
		return nil
	}

	client.PutUint32(buf[0:], id)
	client.PutUint32(buf[4:], uint32(size)<<16|(opcode&0xffff))

	return buf
}

// encodeString is the wire form of a request whose only argument is a string.
func encodeString(id, opcode uint32, s string) []byte {
	return encode(id, opcode, s)
}

// writeString sends the encoded request (and an optional fd, < 0 for none).
func writeString(obj client.Proxy, opcode uint32, s string, fd int) error {
	var oob []byte

	if fd >= 0 {
		oob = unix.UnixRights(fd)
	}

	buf := encodeString(obj.ID(), opcode, s)
	if buf == nil {
		return unix.EMSGSIZE
	}

	return obj.Context().WriteMsg(buf, oob)
}

// writeArgs sends opcode zero with unpadded string lengths as required by Wayland.
func writeArgs(obj client.Proxy, args ...any) error {
	buf := encode(obj.ID(), 0, args...)
	if buf == nil {
		return unix.EMSGSIZE
	}

	return obj.Context().WriteMsg(buf, nil)
}

// writeIDs sends a request whose arguments are object ids or numbers.
func writeIDs(obj client.Proxy, opcode uint32, ids ...uint32) error {
	args := make([]any, len(ids))
	for i, v := range ids {
		args[i] = v
	}

	return obj.Context().WriteMsg(encode(obj.ID(), opcode, args...), nil)
}
