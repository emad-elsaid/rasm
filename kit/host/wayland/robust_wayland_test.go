//go:build linux && !js

// Regression tests: timers after close, async sends, configure deadline, dmabuf close race.
// SPDX-License-Identifier: GPL-3.0-or-later
package wayland

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestRunDueTimersStopsAfterClose(t *testing.T) {
	win := &Window{open: true, host: &hostState{wake: make(chan struct{}, 1)}}
	h := win.host
	h.windows = []*Window{win}
	var ran []int
	win.After(0, func() {
		ran = append(ran, 1)
		win.mu.Lock()
		win.open = false
		win.mu.Unlock()
	})
	win.After(0, func() { ran = append(ran, 2) })
	time.Sleep(time.Millisecond)
	h.runDueTimers()
	require.Equal(t, []int{1}, ran)
}

func TestSendAsyncDoesNotBlockOnStalledReader(t *testing.T) {
	var p [2]int
	require.NoError(t, unix.Pipe(p[:]))
	defer func() { _ = unix.Close(p[0]) }()
	data := string(make([]byte, 1<<20))
	start := time.Now()
	sendAsync(p[1], data)
	require.Less(t, time.Since(start), time.Second)
	f := os.NewFile(uintptr(p[0]), "r")
	got, err := io.ReadAll(f)
	require.NoError(t, err)
	require.Len(t, got, len(data))
}

func TestWaitConfigureTimesOutBeforeReader(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	ln, err := net.Listen("unix", filepath.Join(dir, "wl-silent"))
	require.NoError(t, err)
	defer func() { _ = ln.Close() }()
	go func() {
		c, err := ln.Accept()
		if err == nil {
			defer func() { _ = c.Close() }()
			_, _ = io.Copy(io.Discard, c)
		}
	}()
	display, err := wl.Connect(filepath.Join(dir, "wl-silent"))
	require.NoError(t, err)
	old := configureTimeout
	configureTimeout = 100 * time.Millisecond
	defer func() { configureTimeout = old }()
	h := &hostState{display: display, pendingFD: -1}
	win := &Window{host: h}
	done := make(chan struct{})
	go func() { h.waitConfigure(win); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("waitConfigure never returned")
	}
	require.ErrorIs(t, h.err(), errConfigureTimeout)
}

func TestPresentDmabufAfterTeardownSkips(t *testing.T) {
	win := &Window{host: &hostState{}}
	require.NotPanics(t, func() { win.host.presentDmabuf(win, &dmabufSet{}, 0) })
}

func TestDmabufPresentCloseStress(t *testing.T) {
	win := &Window{host: &hostState{}, vkBack: &dmaFake{}}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			win.host.presentDmabuf(win, &dmabufSet{}, 0)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			win.mu.Lock()
			win.vkBack = nil
			win.mu.Unlock()
			win.mu.Lock()
			win.vkBack = &dmaFake{}
			win.mu.Unlock()
		}
	}()
	wg.Wait()
}
