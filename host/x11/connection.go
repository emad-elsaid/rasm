//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jezek/xgb"
)

type displayAddress struct {
	network, address, host, number string
	screen                         int
}

type displayConn struct {
	net.Conn

	setup, anonymous bool
	payload          int64
}

func parseDisplay(value string) (displayAddress, error) {
	var d displayAddress

	prefix, after, found := strings.CutLast(value, ":")
	if !found {
		return d, errors.New("missing X display number")
	}

	number, screen, _ := strings.Cut(after, ".")

	n, err := strconv.ParseUint(number, 10, 16)
	if err != nil {
		return d, err
	}

	d.number = number

	if screen != "" {
		index, err := strconv.ParseUint(screen, 10, 16)
		if err != nil {
			return d, err
		}

		d.screen = int(index)
	}

	if strings.HasPrefix(prefix, "/") {
		d.network, d.address = "unix", prefix+":"+number

		return d, nil
	}

	network, host, ok := strings.Cut(prefix, "/")
	if !ok {
		network, host = "tcp", prefix
	}

	if host == "" || host == "unix" {
		d.network, d.address = "unix", "/tmp/.X11-unix/X"+number
	} else {
		d.network, d.host, d.address = network, host, host+":"+strconv.FormatUint(6000+n, 10)
	}

	return d, nil
}

func (d displayAddress) cookie() (string, error) {
	path := os.Getenv("XAUTHORITY")
	if path == "" {
		home := os.Getenv("HOME")
		if home == "" {
			return "", nil
		}

		path = filepath.Join(home, ".Xauthority")
	}

	f, err := os.Open(path)
	if err != nil {
		return "", nil
	}

	defer func() { _ = f.Close() }()

	host := d.host
	if host == "" || host == "localhost" {
		host, _ = os.Hostname()
	}

	return authorityCookie(f, host, d.number)
}

func authorityCookie(r io.Reader, host, number string) (string, error) {
	reader := bufio.NewReaderSize(r, 512)

	var (
		word    [2]byte
		scratch [1024]byte
		fields  [4][]byte
	)

	for {
		_, err := io.ReadFull(reader, word[:])
		if errors.Is(err, io.EOF) {
			return "", nil
		}

		if err != nil {
			return "", err
		}

		family := binary.BigEndian.Uint16(word[:])
		buf := scratch[:]

		for i := range fields {
			if _, err := io.ReadFull(reader, word[:]); err != nil {
				return "", err
			}

			size := int(binary.BigEndian.Uint16(word[:]))
			if size > len(buf) {
				return "", errors.New("oversized X authority record")
			}

			fields[i], buf = buf[:size], buf[size:]
			if _, err := io.ReadFull(reader, fields[i]); err != nil {
				return "", err
			}
		}

		local := family == 256 && string(fields[0]) == host
		display := len(fields[1]) == 0 || string(fields[1]) == number

		if !display || (!local && family != 65535) {
			continue
		}

		if string(fields[2]) != "MIT-MAGIC-COOKIE-1" || len(fields[3]) != 16 {
			return "", errors.New("unsupported X authority record")
		}

		return hex.EncodeToString(fields[3]), nil
	}
}

func connectDisplay() (*xgb.Conn, error) {
	d, err := parseDisplay(os.Getenv("DISPLAY"))
	if err != nil {
		return nil, err
	}

	cookie, err := d.cookie()
	if err != nil {
		return nil, err
	}

	socket, err := (&net.Dialer{}).DialContext(context.Background(), d.network, d.address)
	if err != nil {
		return nil, err
	}

	conn, err := setupDisplay(socket, cookie)
	if err != nil {
		_ = socket.Close()

		return nil, err
	}

	conn.DefaultScreen = d.screen
	conn.DisplayNumber, _ = strconv.Atoi(d.number)

	return conn, nil
}

func setupDisplay(socket net.Conn, cookie string) (*xgb.Conn, error) {
	wire := &displayConn{Conn: socket, setup: true, anonymous: cookie == ""}
	if wire.anonymous {
		// An empty cookie makes XGB look up another display; Write omits this placeholder.
		cookie = "00000000000000000000000000000000"
	}

	return xgb.NewConnNetWithCookieHex(wire, cookie)
}

func (c *displayConn) Write(p []byte) (int, error) {
	if !c.anonymous {
		return c.Conn.Write(p)
	}

	c.anonymous = false

	if len(p) < 12 {
		return 0, io.ErrShortBuffer
	}

	var header [12]byte

	copy(header[:6], p)

	if _, err := c.Conn.Write(header[:]); err != nil {
		return 0, err
	}

	return len(p), nil
}

func (c *displayConn) Read(p []byte) (int, error) {
	if c.payload > 0 {
		n, err := c.Conn.Read(p[:min(int64(len(p)), c.payload)])

		c.payload -= int64(n)

		return n, err
	}

	size := 32
	if c.setup {
		size = 8
	}

	if len(p) < size {
		return 0, io.ErrShortBuffer
	}

	n, err := io.ReadFull(c.Conn, p[:size])
	if err != nil {
		return n, err
	}

	switch {
	case c.setup:
		c.setup = false
		c.payload = 4 * int64(xgb.Get16(p[6:]))
	case p[0] == 1:
		c.payload = 4 * int64(xgb.Get32(p[4:]))
	case p[0] == 0 && p[1] >= 128 && xgb.NewErrorFuncs[int(p[1])] == nil:
		// XGB drops unknown extension errors; BadRequest completes the original cookie.
		p[1] = 1
	}

	return n, nil
}
