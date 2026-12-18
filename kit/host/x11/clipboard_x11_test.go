//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later
package x11

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit/host/hostutil"
	"github.com/jezek/xgb/xproto"
	"github.com/stretchr/testify/require"
)

func TestClipReply(t *testing.T) {
	const incr xproto.Atom = 99
	big := strings.Repeat("x", 5)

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
			text, ok := clipReply(tt.r, incr, 4)
			require.Equal(t, tt.ok, ok)
			require.Equal(t, tt.text, text)
		})
	}
}

func TestServable(t *testing.T) {
	defer hostutil.SetClipboardBudget(hostutil.ClipboardBudget())
	hostutil.SetClipboardBudget(2)
	require.True(t, servable("hi", true))
	require.False(t, servable("hi", false))
	require.False(t, servable("hey", true))
}

func TestClipBudget(t *testing.T) {
	require.Zero(t, clipBudget(-1))
	require.Equal(t, 5, clipBudget(5))
	limit := clipBudget(math.MaxInt)
	require.Positive(t, limit)
	require.Equal(t, min(int64(math.MaxInt), int64(math.MaxUint32))-35, int64(limit))
}

func TestClipRequest_Accept(t *testing.T) {
	const incr = 99
	header := &xproto.GetPropertyReply{Type: incr, Format: 32, Value: []byte{3, 0, 0, 0}}
	t.Run("unknown size", func(t *testing.T) {
		req := &clipRequest{budget: 3}
		require.True(t, req.accept(&xproto.GetPropertyReply{Type: incr, Format: 32}, incr))
		require.False(t, req.accept(header, incr))
		require.False(t, req.ok)
	})
	t.Run("split rune", func(t *testing.T) {
		req := &clipRequest{budget: 3}
		require.True(t, req.accept(header, incr))

		for _, b := range []byte("界") {
			require.True(t, req.accept(&xproto.GetPropertyReply{Format: 8, Value: []byte{b}}, incr))
		}
		require.False(t, req.ok)
		require.False(t, req.accept(&xproto.GetPropertyReply{Format: 8}, incr))
		require.True(t, req.ok)
		require.Equal(t, "界", req.text)
	})
	t.Run("oversized total", func(t *testing.T) {
		req := &clipRequest{budget: 3, incremental: true, data: []byte("abc")}
		require.False(t, req.accept(&xproto.GetPropertyReply{Format: 8, Value: []byte{1}}, incr))
		require.False(t, req.ok)
	})
}

func TestWindow_ClipAwait(t *testing.T) {
	t.Run("progress does not extend the deadline", func(t *testing.T) {
		deadline := time.Now().Add(-time.Millisecond)
		req := &clipRequest{done: make(chan struct{}), deadline: deadline, budget: 10, incremental: true}
		w := &Window{clipReq: req}
		require.True(t, req.accept(&xproto.GetPropertyReply{Format: 8, Value: []byte("x")}, 99))
		require.Equal(t, deadline, req.deadline)
		w.clipAwait(req)
		require.Nil(t, w.clipReq)
		require.False(t, req.ok)
	})
}

func TestWindow_SendSelection(t *testing.T) {
	owner := newCursorWindow(t)
	defer owner.ctx.Free()
	defer owner.Free()
	reader := newCursorWindow(t)
	defer reader.ctx.Free()
	defer reader.Free()
	rq := &xproto.SelectionRequestEvent{
		Requestor: reader.xid, Property: reader.atoms.buiSel, Target: reader.atoms.utf8,
	}
	owner.ClipSet(strings.Repeat("a", owner.requestBytes()+1))
	require.True(t, owner.sendSelection(rq))
	owner.ClipSet("replacement")
	require.False(t, owner.sendSelection(rq))
	rq.Target = reader.atoms.targets
	require.False(t, owner.sendSelection(rq))
	rq.Property = reader.atoms.targets
	require.True(t, owner.sendSelection(rq))
}
