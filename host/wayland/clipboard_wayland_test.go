//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Wayland host tests: buffer/damage bookkeeping and live protocol runs.

package wayland

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestWindow_ClipGet(t *testing.T) {
	h := &hostState{source: &client.DataSource{}, clipText: "日本"}
	a, b := &Window{host: h}, &Window{host: h}
	a.SetClipboardBudget(5)
	b.SetClipboardBudget(6)

	text, ok := a.ClipGet()
	require.False(t, ok)
	require.Empty(t, text)

	text, ok = b.ClipGet()
	require.True(t, ok)
	require.Equal(t, h.clipText, text)
}

func TestWindow_ClipImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "display")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	require.NoError(t, err)

	defer func() { _ = listener.Close() }()

	display, err := client.Connect(path)
	require.NoError(t, err)

	defer func() { _ = display.Context().Close() }()

	conn, err := listener.AcceptUnix()
	require.NoError(t, err)

	defer func() { _ = conn.Close() }()

	require.NoError(t, conn.SetDeadline(time.Now().Add(time.Second)))

	offer := client.NewDataOffer(display.Context())
	host := &hostState{offer: offer}
	win := &Window{host: host}
	host.acceptMime(offer, "text/plain")

	_, ok := win.ClipImage()
	require.False(t, ok)
	host.acceptMime(offer, "image/png")

	got := make(chan []byte, 1)

	go func() {
		img, _ := win.ClipImage()
		got <- img.Data
	}()

	msg, control := make([]byte, 256), make([]byte, unix.CmsgSpace(4))
	n, oob, _, _, err := conn.ReadMsgUnix(msg, control)
	require.NoError(t, err)
	require.Equal(t, encodeString(offer.ID(), 1, "image/png"), msg[:n])

	rights, err := unix.ParseSocketControlMessage(control[:oob])
	require.NoError(t, err)
	require.Len(t, rights, 1)

	fds, err := unix.ParseUnixRights(&rights[0])

	require.NoError(t, err)
	require.Len(t, fds, 1)

	data := "\x89PNG\r\n\x1a\n\xff\x00"
	writeAll(fds[0], data)
	require.Equal(t, []byte(data), <-got)
}

func TestWindow_ReadOfferPipe(t *testing.T) {
	h := &hostState{}
	a, b := &Window{host: h}, &Window{host: h}
	a.SetClipboardBudget(2)

	read := func(w *Window) ([]byte, bool) {
		var p [2]int

		require.NoError(t, unix.Pipe(p[:]))

		defer func() { _ = unix.Close(p[0]) }()

		writeAll(p[1], "abc")

		return w.readOfferPipe(p[0])
	}

	_, ok := read(a)
	require.False(t, ok)

	data, ok := read(b)
	require.True(t, ok)
	require.Equal(t, "abc", string(data))
}

func TestSendAsync(t *testing.T) {
	var p [2]int

	require.NoError(t, unix.Pipe(p[:]))

	f := os.NewFile(uintptr(p[0]), "r")

	defer func() { _ = f.Close() }()

	data := string(make([]byte, 1<<20))
	start := time.Now()

	sendAsync(p[1], data)
	require.Less(t, time.Since(start), time.Second)

	got, err := io.ReadAll(f)
	require.NoError(t, err)
	require.Len(t, got, len(data))
}
