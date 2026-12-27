//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"bytes"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseDisplay(t *testing.T) {
	for _, tc := range []struct {
		value, network, address string
		screen                  int
	}{
		{":1", "unix", "/tmp/.X11-unix/X1", 0},
		{"unix:3.1", "unix", "/tmp/.X11-unix/X3", 1},
		{"/tmp/socket:2.4", "unix", "/tmp/socket:2", 4},
		{"tcp/server:10.2", "tcp", "server:6010", 2},
	} {
		t.Run(tc.value, func(t *testing.T) {
			d, err := parseDisplay(tc.value)
			require.NoError(t, err)
			require.Equal(t, tc.network, d.network)
			require.Equal(t, tc.address, d.address)
			require.Equal(t, tc.screen, d.screen)
		})
	}

	for _, value := range []string{"server", ":", ":-1", ":0.bad"} {
		_, err := parseDisplay(value)
		require.Error(t, err)
	}
}

func TestAuthorityCookie(t *testing.T) {
	const (
		auth   = "\x00\x12MIT-MAGIC-COOKIE-1\x00\x10"
		record = "\x01\x00\x00\x03box\x00\x011" + auth + "0123456789abcdef"
	)

	const wildcard = "\xff\xff\x00\x00\x00\x00" + auth + "abcdefghijklmnop"

	for _, tc := range []struct{ host, number, want string }{
		{"other", "1", ""},
		{"box", "2", ""},
		{"box", "1", "30313233343536373839616263646566"},
	} {
		cookie, err := authorityCookie(strings.NewReader(record), tc.host, tc.number)
		require.NoError(t, err)
		require.Equal(t, tc.want, cookie)
	}

	cookie, err := authorityCookie(strings.NewReader(record+wildcard), "box", "2")
	require.NoError(t, err)
	require.Equal(t, "6162636465666768696a6b6c6d6e6f70", cookie)

	for _, bad := range []string{record[:len(record)-1], strings.ReplaceAll(record, "MIT", "BAD")} {
		_, err := authorityCookie(strings.NewReader(bad), "box", "1")
		require.Error(t, err)
	}
}

func TestSetupDisplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "authority")
	require.NoError(t, os.WriteFile(path, []byte("\xff\xff\x00\x00\x00\x00\x00\x03BAD\x00\x00"), 0o600))
	t.Setenv("XAUTHORITY", path)

	client, server := net.Pipe()
	defer func() { _ = client.Close() }()
	defer func() { _ = server.Close() }()

	done := make(chan error, 1)

	go func() {
		_, err := setupDisplay(client, "")

		_ = client.Close()

		done <- err
	}()

	var header [48]byte

	n, err := server.Read(header[:])

	_ = server.Close()

	require.NoError(t, err)
	require.Equal(t, []byte{'l', 0, 11, 0, 0, 0, 0, 0, 0, 0, 0, 0}, header[:n])
	require.ErrorIs(t, <-done, io.EOF)
}

func TestDisplayConn_Read(t *testing.T) {
	client, server := net.Pipe()
	defer func() { _ = client.Close() }()

	c := &displayConn{Conn: client, setup: true}
	reply := make([]byte, 32)

	reply[0], reply[4] = 1, 8

	payload := bytes.Repeat([]byte{0, 150}, 16)

	go func() {
		defer func() { _ = server.Close() }()

		for _, part := range [][]byte{{1, 0, 11, 0, 0, 0, 8, 0}, payload, reply, payload, payload[:1], payload[1:]} {
			if _, err := server.Write(part); err != nil {
				return
			}
		}
	}()

	buf := make([]byte, 32)
	_, err := io.ReadFull(c, buf[:8])
	require.NoError(t, err)

	for _, want := range [][]byte{payload, reply, payload} {
		_, readErr := io.ReadFull(c, buf)
		require.NoError(t, readErr)
		require.Equal(t, want, buf)
	}

	_, err = io.ReadFull(c, buf)
	require.NoError(t, err)
	require.Equal(t, byte(1), buf[1])
	require.Equal(t, payload[2:], buf[2:])
}
