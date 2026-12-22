//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Clipboard over wl_data_device: reading offers, serving our source.

package wayland

import (
	"math"
	"time"

	"golang.org/x/sys/unix"
)

// sendAsync hands the fd to a goroutine so a slow reader never blocks dispatch.
func sendAsync(fd int, data string) {
	go writeAll(fd, data)
}

// writeAll is a data source's send: the whole buffer within a deadline, then close.
func writeAll(fd int, data string) {
	defer func() { _ = unix.Close(fd) }()

	if fd < 0 || fd > math.MaxInt32 || unix.SetNonblock(fd, true) != nil {
		return
	}

	deadline := time.Now().Add(5 * time.Second)

	for len(data) > 0 {
		n, err := unix.Write(fd, []byte(data))
		if n > 0 {
			data = data[n:]

			continue
		}

		if err == unix.EINTR {
			continue
		}

		left := time.Until(deadline)
		if err != unix.EAGAIN || left <= 0 {
			return
		}

		pfd := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLOUT}}

		_, _ = unix.Poll(pfd, int(left/time.Millisecond)+1)
	}
}
