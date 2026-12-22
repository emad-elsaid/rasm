//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Clipboard over wl_data_device: reading offers, serving our source.

package wayland

import (
	"math"
	"slices"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/hostutil"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

func (h *hostState) selectOffer(offer *wl.DataOffer) {
	if h.offer != nil && h.offer != offer {
		h.forgetOffer(h.offer)
	}

	h.offer = offer
	h.offerMime = ""

	if offer == nil {
		h.pendingOffer = nil

		return
	}

	for _, mime := range h.offerMimes[offer.ID()] {
		switch mime {
		case "text/plain;charset=utf-8", "UTF8_STRING", "text/plain":
			h.offerMime = mime

			return
		}
	}
}

func (w *Window) localOfferText(text string) (string, bool) {
	if len(text) > w.ClipboardBudget() {
		return "", false
	}

	return text, true
}

// readOfferText receives one mime type from an offer into a pipe.
func (w *Window) readOfferText(offer wl.Proxy, opcode uint32, mime string) (string, bool) {
	data, ok := w.readOffer(offer, opcode, mime)

	return hostutil.ClipSanitize(string(data)), ok
}

// ClipImage receives the first supported image representation without text conversion.
func (w *Window) ClipImage() (rasm.ClipboardImage, bool) {
	h := w.host
	if h == nil || h.source != nil || h.offer == nil {
		return rasm.ClipboardImage{}, false
	}

	for _, mime := range []string{"image/png", "image/jpeg", "image/webp", "image/gif"} {
		if slices.Contains(h.offerMimes[h.offer.ID()], mime) {
			data, ok := w.readOffer(h.offer, 1, mime)
			if ok && len(data) > 0 {
				return rasm.ClipboardImage{MIME: mime, Data: data}, true
			}

			break
		}
	}

	return rasm.ClipboardImage{}, false
}

func (w *Window) readOffer(offer wl.Proxy, opcode uint32, mime string) ([]byte, bool) {
	if offer == nil || mime == "" {
		return nil, false
	}

	var fds [2]int

	if err := unix.Pipe2(fds[:], unix.O_CLOEXEC); err != nil {
		return nil, false
	}

	err := writeString(offer, opcode, mime, fds[1])

	_ = unix.Close(fds[1])

	defer func() { _ = unix.Close(fds[0]) }()

	if err != nil {
		return nil, false
	}

	return w.readOfferPipe(fds[0])
}

func (w *Window) readOfferPipe(fd int) ([]byte, bool) {
	if fd < 0 || fd > math.MaxInt32 {
		return nil, false
	}

	var out []byte

	buf := make([]byte, 4096)

	limit := w.ClipboardBudget()

	deadline := time.Now().Add(w.ClipboardTimeout())
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return nil, false
		}

		pfd := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(pfd, int(left/time.Millisecond)+1)

		if err == unix.EINTR {
			continue
		}

		if err != nil || n <= 0 {
			return nil, false
		}

		nr, err := unix.Read(fd, buf)
		if err == unix.EINTR || err == unix.EAGAIN {
			continue
		}

		if err != nil {
			return nil, false
		}

		if nr == 0 {
			return out, true
		}

		if nr > limit-len(out) {
			return nil, false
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

// ClipGet reads text from the Wayland clipboard.
func (w *Window) ClipGet() (string, bool) {
	h := w.host
	h.clipMu.Lock()

	own := h.source != nil
	text := h.clipText
	h.clipMu.Unlock()

	if own {
		return w.localOfferText(text)
	}

	return w.readOfferText(h.offer, 1, h.offerMime)
}

// ClipSet offers text on the Wayland clipboard.
func (w *Window) ClipSet(text string) {
	h := w.host
	if h.dataManager == nil || h.dataDevice == nil || len(text) > w.ClipboardBudget() {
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
