//go:build linux && !js

// Clipboard over wl_data_device: reading offers, serving our source.
// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"time"

	"github.com/emad-elsaid/bui-go/kit/host/hostutil"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

// selectOffer is device_selection.
func (h *hostState) selectOffer(offer *wl.DataOffer) {
	if h.offer != nil && h.offer != offer {
		h.forgetOffer(h.offer)
	}
	h.offer = offer
	if offer == nil {
		h.pendingOffer = nil
		h.offerMime = ""
	}
}

// readOfferText receives one mime type from an offer into a pipe.
func readOfferText(offer wl.Proxy, opcode uint32, mime string) (string, bool) {
	if offer == nil || mime == "" {
		return "", false
	}
	var fds [2]int
	if err := unix.Pipe2(fds[:], unix.O_CLOEXEC); err != nil {
		return "", false
	}
	_ = writeString(offer, opcode, mime, fds[1])
	_ = unix.Close(fds[1])
	defer func() { _ = unix.Close(fds[0]) }()
	var out []byte
	buf := make([]byte, 4096)

	deadline := time.Now().Add(hostutil.ClipTimeout)
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return "", false
		}
		pfd := []unix.PollFd{{Fd: int32(fds[0]), Events: unix.POLLIN}}
		n, err := unix.Poll(pfd, int(left/time.Millisecond)+1)
		if err == unix.EINTR {
			continue
		}
		if err != nil || n <= 0 {
			return "", false
		}
		nr, err := unix.Read(fds[0], buf)
		if err == unix.EINTR || err == unix.EAGAIN {
			continue
		}
		if err != nil {
			return "", false
		}
		if nr == 0 {
			return hostutil.ClipSanitize(string(out)), true
		}
		if len(out)+nr > hostutil.ClipMaxBytes {
			return "", false
		}
		out = append(out, buf[:nr]...)
	}
}

// sendAsync hands the fd to a goroutine so a slow reader never blocks dispatch.
func sendAsync(fd int, data string) {
	go writeAll(fd, data)
}

// writeAll is a data source's send: the whole buffer within a deadline, then close.
func writeAll(fd int, data string) {
	defer func() { _ = unix.Close(fd) }()
	if unix.SetNonblock(fd, true) != nil {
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

// clipboardGet is host_clipboard_get.
func (h *hostState) clipboardGet() (string, bool) {
	h.clipMu.Lock()
	own := h.source != nil
	text := h.clipText
	h.clipMu.Unlock()
	if own {
		return text, true // ours
	}

	return readOfferText(h.offer, 1, h.offerMime)
}

// clipboardSet is host_clipboard_set.
func (h *hostState) clipboardSet(text string) {
	if h.dataManager == nil || h.dataDevice == nil || len(text) > hostutil.ClipMaxBytes {
		return
	}
	h.clipMu.Lock()
	h.clipText = text
	h.clipMu.Unlock()
	src, err := h.dataManager.CreateDataSource()
	if err != nil {
		return
	}
	src.SetSendHandler(func(e wl.DataSourceSendEvent) {
		h.clipMu.Lock()
		data := h.clipText
		h.clipMu.Unlock()
		sendAsync(e.Fd, data)
	})
	src.SetCancelledHandler(func(wl.DataSourceCancelledEvent) {
		h.post(func() {
			if h.source == src {
				h.source = nil
			}
			_ = src.Destroy()
		})
	})
	_ = writeString(src, 0, "text/plain;charset=utf-8", -1) // offer
	_ = writeString(src, 0, "UTF8_STRING", -1)
	_ = writeString(src, 0, "text/plain", -1)
	_ = h.dataDevice.SetSelection(src, h.lastSerial())
	if h.source != nil {
		_ = h.source.Destroy()
	}
	h.source = src
	// the same text becomes the primary selection, a separate channel
	h.primarySet(text)
}
