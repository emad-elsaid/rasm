//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit/host/hostutil"
	"github.com/jezek/xgb/xproto"
	"github.com/stretchr/testify/require"
)

func TestClipReply(t *testing.T) {
	const incr xproto.Atom = 99
	big := strings.Repeat("x", hostutil.ClipMaxBytes+1)

	tests := []struct {
		name string
		r    *xproto.GetPropertyReply
		text string
		ok   bool
	}{
		{"nil", nil, "", false},
		{"text", &xproto.GetPropertyReply{Format: 8, Value: []byte("hi")}, "hi", true},
		{"empty", &xproto.GetPropertyReply{Format: 8}, "", true},
		{"incr", &xproto.GetPropertyReply{Format: 32, Type: incr, Value: []byte{1, 0, 0, 0}}, "", false},
		{"incr as bytes", &xproto.GetPropertyReply{Format: 8, Type: incr, Value: []byte("junk")}, "", false},
		{"truncated", &xproto.GetPropertyReply{Format: 8, BytesAfter: 5, Value: []byte("hi")}, "", false},
		{"oversize", &xproto.GetPropertyReply{Format: 8, Value: []byte(big)}, "", false},
		{"bad utf8", &xproto.GetPropertyReply{Format: 8, Value: []byte("a\xffb")}, "ab", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text, ok := clipReply(tt.r, incr)
			require.Equal(t, tt.ok, ok)
			require.Equal(t, tt.text, text)
		})
	}
}

func TestServable(t *testing.T) {
	require.True(t, servable("hi", true))
	require.False(t, servable("hi", false))
	require.True(t, servable(strings.Repeat("x", maxServeBytes), true))
	require.False(t, servable(strings.Repeat("x", maxServeBytes+1), true))
}

func TestWindow_ClipAwait(t *testing.T) {
	old := clipTimeout
	clipTimeout = 10 * time.Millisecond
	t.Cleanup(func() { clipTimeout = old })

	req := &clipRequest{done: make(chan struct{})}
	w := &Window{clipReq: req}
	w.clipAwait(req)
	require.Nil(t, w.clipReq)
	require.False(t, req.ok)
}
