//go:build linux

// CLIPBOARD selection: reading from other owners and serving ours.
// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"encoding/binary"
	"time"

	"github.com/emad-elsaid/bui-go/kit/host/hostutil"
	"github.com/jezek/xgb/xproto"
)

var clipTimeout = hostutil.ClipTimeout

// maxServeBytes keeps one ChangeProperty under the core request size limit.
const maxServeBytes = 1<<18 - 1024

// clipRequest is one in-flight ConvertSelection owned by its waiters.
type clipRequest struct {
	done chan struct{}
	text string
	ok   bool
}

// clipReply is the text of a converted selection property, or false for INCR, oversize and non-text replies.
func clipReply(r *xproto.GetPropertyReply, incr xproto.Atom) (string, bool) {
	if r == nil || r.Format != 8 || r.Type == incr {
		return "", false
	}
	if r.BytesAfter > 0 || len(r.Value) > hostutil.ClipMaxBytes {
		return "", false
	}

	return hostutil.ClipSanitize(string(r.Value)), true
}

// servable reports whether our text can be sent as one property.
func servable(text string, owns bool) bool {
	return owns && len(text) <= maxServeBytes
}

func (w *Window) readClipboard() (string, bool) {
	w.mu.Lock()
	xid := w.xid
	w.mu.Unlock()
	if xid == 0 {
		return "", false
	}
	reply, err := xproto.GetSelectionOwner(w.conn, w.atoms.clipboard).Reply()
	if err == nil && reply != nil {
		if reply.Owner == xid {
			w.mu.Lock()
			text := w.clipText
			w.mu.Unlock()

			return text, true
		}
		if reply.Owner == 0 {
			return "", false
		}
	}
	// host_clipboard_get asks; the reader's SelectionNotify fills the request.
	w.mu.Lock()
	req := w.clipReq
	fresh := req == nil
	if fresh {
		req = &clipRequest{done: make(chan struct{})}
		w.clipReq = req
	}
	w.mu.Unlock()
	if fresh {
		xproto.ConvertSelection(w.conn, xid, w.atoms.clipboard, w.atoms.utf8,
			w.atoms.buiSel, xproto.TimeCurrentTime)
		w.sync()
	}
	w.clipAwait(req)
	w.mu.Lock()
	defer w.mu.Unlock()

	return req.text, req.ok
}

// clipAwait waits for the reader's answer; on timeout the request is dropped.
func (w *Window) clipAwait(req *clipRequest) {
	timer := time.NewTimer(clipTimeout)
	defer timer.Stop()
	select {
	case <-req.done:
	case <-timer.C:
		w.mu.Lock()
		if w.clipReq == req {
			w.clipReq = nil
		}
		w.mu.Unlock()
	}
}

// clipIsOurs reports a SelectionNotify for the pending CLIPBOARD conversion.
func (w *Window) clipIsOurs(e *xproto.SelectionNotifyEvent) bool {
	w.mu.Lock()
	xid := w.xid
	pending := w.clipReq != nil
	w.mu.Unlock()

	return pending && xid != 0 && e.Requestor == xid && e.Selection == w.atoms.clipboard &&
		(e.Property == w.atoms.buiSel || e.Property == xproto.AtomNone)
}

// clipNotify takes the owner's text from our BUI_SELECTION property and wakes the waiting clipboard reader.
func (w *Window) clipNotify(e *xproto.SelectionNotifyEvent) {
	if !w.clipIsOurs(e) {
		return
	}
	w.mu.Lock()
	xid := w.xid
	req := w.clipReq
	w.mu.Unlock()
	text, ok := "", false
	if e.Property != xproto.AtomNone {
		reply, err := xproto.GetProperty(w.conn, true, xid, e.Property, xproto.AtomAny, 0, 1<<18).Reply()
		if err == nil {
			text, ok = clipReply(reply, w.atoms.incr)
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.clipReq == req {
		req.text, req.ok = text, ok
		w.clipReq = nil
		close(req.done)
	}
}

func (w *Window) writeClipboard(text string) {
	w.mu.Lock()
	w.clipText = text
	xid := w.xid
	w.ownsClip = xid != 0
	w.mu.Unlock()
	if xid != 0 {
		xproto.SetSelectionOwner(w.conn, xid, w.atoms.clipboard, xproto.TimeCurrentTime)
	}
}

func (w *Window) serveSelection(rq *xproto.SelectionRequestEvent) {
	notify := xproto.SelectionNotifyEvent{
		Time: rq.Time, Requestor: rq.Requestor, Selection: rq.Selection,
		Target: rq.Target, Property: rq.Property,
	}
	if rq.Property == xproto.AtomNone {
		notify.Property = xproto.AtomNone
		xproto.SendEvent(w.conn, false, rq.Requestor, 0, string(notify.Bytes()))

		return
	}

	switch rq.Target {
	case w.atoms.targets:
		data := make([]byte, 12)
		binary.LittleEndian.PutUint32(data[0:], uint32(w.atoms.targets))
		binary.LittleEndian.PutUint32(data[4:], uint32(w.atoms.utf8))
		binary.LittleEndian.PutUint32(data[8:], uint32(xproto.AtomString))
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, rq.Requestor, rq.Property,
			xproto.AtomAtom, 32, 3, data)
	case w.atoms.utf8, xproto.AtomString:
		w.mu.Lock()
		text, owns := w.clipText, w.ownsClip
		w.mu.Unlock()
		if !servable(text, owns) {
			notify.Property = xproto.AtomNone
			break
		}
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, rq.Requestor, rq.Property,
			rq.Target, 8, uint32(len(text)), []byte(text))
	default:
		notify.Property = xproto.AtomNone
	}
	xproto.SendEvent(w.conn, false, rq.Requestor, 0, string(notify.Bytes()))
}
