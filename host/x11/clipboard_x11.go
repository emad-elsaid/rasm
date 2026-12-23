//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// CLIPBOARD selection: reading from other owners and serving ours.

package x11

import (
	"encoding/binary"
	"math"
	"time"

	"github.com/emad-elsaid/rasm/host/internal/hostutil"
	"github.com/jezek/xgb/xproto"
)

// xgb counts the 32-byte reply and its padded payload in a uint32.
func clipBudget(bytes int) int {
	const maxReply = min(int64(math.MaxInt), int64(math.MaxUint32))

	return int(min(int64(max(0, bytes)), (maxReply-32)&^3))
}

// clipRequest is one in-flight ConvertSelection owned by its waiters.
type clipRequest struct {
	target      xproto.Atom
	image       bool
	requestor   xproto.Window
	done        chan struct{}
	text        string
	ok          bool
	incremental bool
	data        []byte
	deadline    time.Time
	budget      int
}

// clipReply is the text of a converted selection property, or false for INCR, oversize and non-text replies.
func clipReply(r *xproto.GetPropertyReply, incr xproto.Atom, budget int) (string, bool) {
	if r == nil || r.Format != 8 || r.Type == incr {
		return "", false
	}

	if r.BytesAfter > 0 || len(r.Value) > budget {
		return "", false
	}

	return hostutil.ClipSanitize(string(r.Value)), true
}

// accept returns true while the owner owes another property.
func (req *clipRequest) accept(r *xproto.GetPropertyReply, incr xproto.Atom) bool {
	if r == nil || r.BytesAfter != 0 {
		return false
	}

	if r.Type == incr {
		if req.incremental || r.Format != 32 {
			return false
		}

		// Some owners omit the optional size estimate.
		req.incremental = len(r.Value) == 0 ||
			(len(r.Value) == 4 && int64(binary.LittleEndian.Uint32(r.Value)) <= int64(req.budget))

		return req.incremental
	}

	if req.image && r.Type != req.target {
		return false
	}

	if !req.incremental && !req.image {
		req.text, req.ok = clipReply(r, incr, req.budget)

		return false
	}

	if r.Format != 8 || len(r.Value) > req.budget-len(req.data) {
		return false
	}

	if req.image && (!req.incremental || len(r.Value) == 0) {
		req.text, req.ok = string(append(req.data, r.Value...)), true

		return false
	}

	if len(r.Value) == 0 {
		req.text, req.ok = hostutil.ClipSanitize(string(req.data)), true

		return false
	}

	req.data = append(req.data, r.Value...)

	return true
}

type selectionProperty struct {
	window xproto.Window
	atom   xproto.Atom
}

type clipTransfer struct {
	target xproto.Atom
	text   string
	expiry *time.Timer
}
