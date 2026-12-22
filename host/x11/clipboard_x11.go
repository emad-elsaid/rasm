//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// CLIPBOARD selection: reading from other owners and serving ours.

package x11

import (
	"encoding/binary"
	"math"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/hostutil"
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

func (w *Window) servable() bool {
	return w.ownsClip && len(w.clipText) <= clipBudget(w.ClipboardBudget())
}

// ClipImage requests PNG data via the X11 selection, including incremental transfers.
func (w *Window) ClipImage() (rasm.ClipboardImage, bool) {
	data, ok := w.readTarget(w.atoms.png)
	if !ok || len(data) == 0 {
		return rasm.ClipboardImage{}, false
	}

	return rasm.ClipboardImage{MIME: "image/png", Data: []byte(data)}, true
}

func (w *Window) readClipboard() (string, bool) {
	return w.readTarget(w.atoms.utf8)
}

func (w *Window) readTarget(target xproto.Atom) (string, bool) {
	w.mu.Lock()

	xid := w.xid
	w.mu.Unlock()

	if xid == 0 {
		return "", false
	}

	reply, err := xproto.GetSelectionOwner(w.conn, w.atoms.clipboard).Reply()
	if err != nil || reply == nil || reply.Owner == 0 {
		return "", false
	}

	if reply.Owner == xid {
		if target != w.atoms.utf8 {
			return "", false
		}

		w.mu.Lock()

		text := w.clipText
		w.mu.Unlock()

		return text, true
	}

	// The reader completes the request when SelectionNotify arrives.
	req, fresh := w.clipRequest(target)
	if req == nil {
		return "", false
	}

	if fresh {
		// Timed-out transfers must never share a property with a new request.
		xproto.CreateWindow(w.conn, 0, req.requestor, w.screen.Root, 0, 0, 1, 1, 0,
			xproto.WindowClassInputOnly, 0, xproto.CwEventMask, []uint32{xproto.EventMaskPropertyChange})
		defer xproto.DestroyWindow(w.conn, req.requestor)

		xproto.ConvertSelection(w.conn, req.requestor, w.atoms.clipboard, target,
			w.atoms.rasmSel, xproto.TimeCurrentTime)
	}

	w.clipAwait(req)
	w.mu.Lock()
	defer w.mu.Unlock()

	return req.text, req.ok
}

func (w *Window) clipRequest(target xproto.Atom) (*clipRequest, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if req := w.clipReq; req != nil {
		if req.target != target {
			return nil, false
		}

		return req, false
	}

	id, err := xproto.NewWindowId(w.conn)
	if err != nil {
		return nil, false
	}

	w.clipReq = &clipRequest{
		target:    target,
		image:     target == w.atoms.png,
		requestor: id,
		done:      make(chan struct{}),
		deadline:  time.Now().Add(w.ClipboardTimeout()),
		budget:    clipBudget(w.ClipboardBudget()),
	}

	return w.clipReq, true
}

// clipAwait waits for the reader's answer; on timeout the request is dropped.
func (w *Window) clipAwait(req *clipRequest) {
	timer := time.NewTimer(time.Until(req.deadline))
	defer timer.Stop()

	select {
	case <-req.done:
	case <-timer.C:
		w.mu.Lock()

		if w.clipReq == req {
			w.clipReq = nil

			close(req.done)
		}

		w.mu.Unlock()
	}
}

func (w *Window) clipNotify(e *xproto.SelectionNotifyEvent) {
	if e.Selection != w.atoms.clipboard || (e.Target != w.atoms.utf8 && e.Target != w.atoms.png) {
		return
	}

	if e.Property == w.atoms.rasmSel || e.Property == xproto.AtomNone {
		w.receiveSelection(e.Requestor, e.Property, false)
	}
}

func (w *Window) clipProperty(e xproto.PropertyNotifyEvent) {
	if e.State == xproto.PropertyDelete {
		w.sendChunk(selectionProperty{e.Window, e.Atom})
	} else if e.Atom == w.atoms.rasmSel {
		w.receiveSelection(e.Window, e.Atom, true)
	}
}

func (w *Window) receiveSelection(xid xproto.Window, property xproto.Atom, chunk bool) {
	w.mu.Lock()

	req := w.clipReq
	if req == nil || xid == 0 || req.requestor != xid || req.incremental != chunk {
		w.mu.Unlock()

		return
	}

	remaining := req.budget - len(req.data)
	w.mu.Unlock()

	var reply *xproto.GetPropertyReply

	if property != xproto.AtomNone {
		words := uint32(min(max((int64(remaining)-1)/4+1, 1), math.MaxUint32))

		reply, _ = xproto.GetProperty(w.conn, true, xid, property, xproto.AtomAny, 0, words).Reply()
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	if w.clipReq != req {
		return
	}

	if time.Now().Before(req.deadline) && req.accept(reply, w.atoms.incr) {
		return
	}

	w.clipReq = nil

	close(req.done)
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
	if rq.Property == xproto.AtomNone || rq.Selection != w.atoms.clipboard || !w.sendSelection(rq) {
		notify.Property = xproto.AtomNone
	}

	xproto.SendEvent(w.conn, false, rq.Requestor, 0, string(notify.Bytes()))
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

func (w *Window) sendSelection(rq *xproto.SelectionRequestEvent) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	key := selectionProperty{rq.Requestor, rq.Property}
	if w.closed || rq.Requestor == w.xid || w.transfers[key] != nil {
		return false
	}

	if rq.Target == w.atoms.targets {
		data := make([]byte, 12)
		binary.LittleEndian.PutUint32(data[0:], uint32(w.atoms.targets))
		binary.LittleEndian.PutUint32(data[4:], uint32(w.atoms.utf8))
		binary.LittleEndian.PutUint32(data[8:], uint32(xproto.AtomString))
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, key.window, key.atom,
			xproto.AtomAtom, 32, 3, data)

		return true
	}

	if rq.Target != w.atoms.utf8 && rq.Target != xproto.AtomString {
		return false
	}

	if !w.servable() || w.requestBytes() < 4 {
		return false
	}

	text := w.clipText

	n := len(text)
	if int64(n) > math.MaxUint32 {
		return false
	}

	if n <= w.requestBytes() {
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, key.window, key.atom,
			rq.Target, 8, uint32(n), []byte(text))

		return true
	}

	if w.transfers == nil {
		w.transfers = make(map[selectionProperty]*clipTransfer)
	}

	xproto.ChangeWindowAttributes(w.conn, key.window, xproto.CwEventMask, []uint32{xproto.EventMaskPropertyChange})

	tr := &clipTransfer{target: rq.Target, text: text}

	w.transfers[key] = tr
	w.armExpiry(key, tr)

	size := binary.LittleEndian.AppendUint32(nil, uint32(n))
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, key.window, key.atom, w.atoms.incr, 32, 1, size)

	return true
}

func (w *Window) sendChunk(key selectionProperty) {
	w.mu.Lock()
	defer w.mu.Unlock()

	tr := w.transfers[key]
	if tr == nil {
		return
	}

	tr.expiry.Stop()

	n := min(len(tr.text), w.requestBytes())
	if n < 0 || int64(n) > math.MaxUint32 {
		w.endTransfer(key)

		return
	}

	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, key.window, key.atom,
		tr.target, 8, uint32(n), []byte(tr.text[:n]))

	if n == 0 {
		w.endTransfer(key)

		return
	}

	tr.text = tr.text[n:]
	w.armExpiry(key, tr)
}

func (w *Window) armExpiry(key selectionProperty, tr *clipTransfer) {
	var timer *time.Timer

	timer = time.AfterFunc(5*time.Second, func() {
		w.mu.Lock()
		defer w.mu.Unlock()

		if w.transfers[key] == tr && tr.expiry == timer {
			w.endTransfer(key)
		}
	})
	tr.expiry = timer
}

func (w *Window) endTransfer(key selectionProperty) {
	delete(w.transfers, key)

	for other := range w.transfers {
		if other.window == key.window {
			return
		}
	}

	xproto.ChangeWindowAttributes(w.conn, key.window, xproto.CwEventMask, []uint32{0})
}
