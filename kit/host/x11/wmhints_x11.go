//go:build linux

// Window manager requests: EWMH state, Motif hints, size hints, WM keys.
// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"encoding/binary"
	"os"
	"strconv"
	"sync"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// wmMessage is wm_message: an EWMH client message about the window, to the root.
func (w *Window) wmMessage(typ string, l0, l1, l2, l3, l4 int64) {
	atom, err := internAtom(w.conn, typ)
	if err != nil {
		return
	}
	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: w.xid,
		Type:   atom,
		Data: xproto.ClientMessageDataUnionData32New(
			[]uint32{uint32(l0), uint32(l1), uint32(l2), uint32(l3), uint32(l4)},
		),
	}
	xproto.SendEvent(w.conn, false, w.screen.Root,
		xproto.EventMaskSubstructureRedirect|xproto.EventMaskSubstructureNotify, string(ev.Bytes()))
}

// netWmState is net_wm_state: add/remove up to two _NET_WM_STATE properties. A
// window still unmapped has them set directly (EWMH), so an add is appended.
func (w *Window) netWmState(add bool, prop1, prop2 string) {
	attrs, err := xproto.GetWindowAttributes(w.conn, w.xid).Reply()
	if err == nil && attrs != nil && attrs.MapState == xproto.MapStateUnmapped {
		if add {
			w.appendState(prop1, prop2)
		}

		return
	}
	mode := int64(0) // _NET_WM_STATE_REMOVE
	if add {
		mode = 1 // _NET_WM_STATE_ADD
	}
	first, _ := internAtom(w.conn, prop1)
	second := int64(0)
	if prop2 != "" {
		if atom, err := internAtom(w.conn, prop2); err == nil {
			second = int64(atom)
		}
	}
	w.wmMessage("_NET_WM_STATE", mode, int64(first), second, 0, 0)
}

func (w *Window) appendState(prop1, prop2 string) {
	atoms := make([]byte, 4)
	first, err := internAtom(w.conn, prop1)
	if err != nil {
		return
	}
	binary.LittleEndian.PutUint32(atoms[0:], uint32(first))
	if prop2 != "" {
		second, err := internAtom(w.conn, prop2)
		if err != nil {
			return
		}
		atoms = append(atoms, 0, 0, 0, 0)
		binary.LittleEndian.PutUint32(atoms[4:], uint32(second))
	}
	xproto.ChangeProperty(w.conn, xproto.PropModeAppend, w.xid, w.atoms.netWmState,
		xproto.AtomAtom, 32, uint32(len(atoms)/4), atoms)
}

// motifFrame is motif_frame: _MOTIF_WM_HINTS decorations on or off.
func (w *Window) motifFrame(show bool) {
	if w.xid == 0 {
		return
	}
	data := motifHintBytes(show)
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, w.xid, w.atoms.motifHints,
		w.atoms.motifHints, 32, 4, data)
}

// motifHintBytes is the four-long _MOTIF_WM_HINTS decorations word.
func motifHintBytes(show bool) []byte {
	decorations := int32(0)
	if show {
		decorations = 1
	}
	data := make([]byte, 16)
	binary.LittleEndian.PutUint32(data[0:], 1<<1) // MWM_HINTS_DECORATIONS
	binary.LittleEndian.PutUint32(data[8:], uint32(decorations))

	return data
}

// wmState is BK_CLAMP((int)a, 0, 3) for the "state" request.
func wmState(a float64) int {
	state := int(a)
	if state < 0 {
		return 0
	}
	if state > 3 {
		return 3
	}

	return state
}

// opacityValue is the _NET_WM_WINDOW_OPACITY word; ok is false at full opacity.
func opacityValue(a float64) (uint32, bool) {
	if a < 0 {
		a = 0
	}
	if a >= 1 {
		return 0, false
	}

	return uint32(a*float64(0xffffffff) + 0.5), true
}

// sizeHints is XGetWMNormalHints: the 18 WM_SIZE_HINTS words, zero when absent.
func sizeHints(conn *xgb.Conn, xid xproto.Window) []int32 {
	hints := make([]int32, 18)
	reply, err := xproto.GetProperty(conn, false, xid, xproto.AtomWmNormalHints,
		xproto.AtomWmSizeHints, 0, 18).Reply()
	if err != nil || reply == nil || reply.Format != 32 {
		return hints
	}

	for i := 0; i < 18 && (i+1)*4 <= len(reply.Value); i++ {
		hints[i] = int32(binary.LittleEndian.Uint32(reply.Value[i*4:]))
	}

	return hints
}

// applySizeHints is the minsize / maxsize / resizable branch of BK_window_wm.
func applySizeHints(key string, a, b float64, scale float32, curW, curH int, hints []int32) {
	switch key {
	case "minsize":
		hints[0] |= sizeHintPMinSize
		hints[5] = int32(int(a * float64(scale)))
		hints[6] = int32(int(b * float64(scale)))
	case "maxsize":
		hints[0] |= sizeHintPMaxSize
		hints[7] = int32(int(a * float64(scale)))
		hints[8] = int32(int(b * float64(scale)))
	case "resizable":
		if a != 0 && b != 0 {
			return
		}
		hints[0] |= sizeHintPMinSize | sizeHintPMaxSize
		minW, minH := int32(1), int32(1)
		if a == 0 {
			minW = int32(curW)
		}
		if b == 0 {
			minH = int32(curH)
		}
		hints[5], hints[7] = minW, minW
		hints[6], hints[8] = minH, minH
		if a != 0 {
			hints[7] = 1 << 15
		}
		if b != 0 {
			hints[8] = 1 << 15
		}
	}
}

// WM is BK_window_wm: "pos", "minsize", "maxsize", "resizable", "topmost",
// "alpha", "override", "state", "lift", "lower", "focus", "move",
// "transparent". alpha uses the _NET_WM_WINDOW_OPACITY hint (the C X11 host
// ignores it); transparent makes the window again on a 32-bit ARGB visual.
func (w *Window) WM(key string, a, b float64) {
	if w == nil {
		return
	}
	w.mu.Lock()
	xid := w.xid
	w.mu.Unlock()
	if xid == 0 {
		return
	}

	switch key {
	case "pos":
		xproto.ConfigureWindow(w.conn, xid, xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{uint32(int32(a)), uint32(int32(b))})
	case "override":
		frameless := a != 0 // no frame (not override_redirect: that gets no keys)
		w.mu.Lock()
		w.frameless = frameless
		w.mu.Unlock()
		w.motifFrame(!frameless)
	case "move":
		if !w.beginMove(xid) {
			return
		}
	case "topmost":
		above := a != 0
		w.mu.Lock()
		w.above = above
		w.mu.Unlock()
		w.netWmState(above, "_NET_WM_STATE_ABOVE", "")
	case "alpha":
		w.setOpacity(xid, a)
	case "transparent":
		if !w.setTransparent(xid, a != 0) {
			return
		}

	case "minsize", "maxsize", "resizable":
		w.setSizeHints(xid, key, a, b)
	case "lift", "lower":
		w.stackWindow(xid, key == "lift")
	case "focus":
		xproto.SetInputFocus(w.conn, revertToParent, xid, xproto.TimeCurrentTime)
	case "state":
		w.setState(xid, a)
	}
	w.sync()
}

func (w *Window) stackWindow(xid xproto.Window, lift bool) {
	mode := uint32(xproto.StackModeBelow)
	if lift {
		mode = xproto.StackModeAbove
	}
	xproto.ConfigureWindow(w.conn, xid, xproto.ConfigWindowStackMode, []uint32{mode})
}

func (w *Window) setOpacity(xid xproto.Window, a float64) {
	if value, ok := opacityValue(a); ok {
		data := make([]byte, 4)
		binary.LittleEndian.PutUint32(data, value)
		xproto.ChangeProperty(w.conn, xproto.PropModeReplace, xid, w.atoms.netWmOpacity,
			xproto.AtomCardinal, 32, 1, data)
	} else {
		xproto.DeleteProperty(w.conn, xid, w.atoms.netWmOpacity)
	}
}

func (w *Window) setState(xid xproto.Window, a float64) {
	switch state := wmState(a); state {
	case 1: // XIconifyWindow
		w.wmMessage("WM_CHANGE_STATE", 3, 0, 0, 0, 0) // IconicState
	case 2: // XWithdrawWindow: unmap, then tell the root
		xproto.UnmapWindow(w.conn, xid)
		ev := xproto.UnmapNotifyEvent{Event: w.screen.Root, Window: xid}
		xproto.SendEvent(w.conn, false, w.screen.Root,
			xproto.EventMaskSubstructureRedirect|xproto.EventMaskSubstructureNotify,
			string(ev.Bytes()))
	default:
		xproto.MapWindow(w.conn, xid)
		w.netWmState(state == 3, "_NET_WM_STATE_MAXIMIZED_HORZ", "_NET_WM_STATE_MAXIMIZED_VERT")
	}
}

func (w *Window) setSizeHints(xid xproto.Window, key string, a, b float64) {
	hints := sizeHints(w.conn, xid)
	w.mu.Lock()
	curW, curH := w.w, w.h
	w.mu.Unlock()
	applySizeHints(key, a, b, w.scale, curW, curH, hints)

	data := make([]byte, 18*4)
	for i, v := range hints {
		binary.LittleEndian.PutUint32(data[i*4:], uint32(v))
	}
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, xid, xproto.AtomWmNormalHints,
		xproto.AtomWmSizeHints, 32, 18, data)
}

func (w *Window) setTransparent(xid xproto.Window, want bool) bool {
	if want != (w.depth == 32) {
		wasViewable := false
		if attrs, err := xproto.GetWindowAttributes(w.conn, xid).Reply(); err == nil && attrs != nil {
			wasViewable = attrs.MapState == xproto.MapStateViewable
		}
		w.destroyXID()
		if !w.createXID(want) {
			return false // no window: closed
		}
		if wasViewable {
			xproto.MapWindow(w.conn, w.xid)
			w.sync()
		}
		w.mu.Lock()
		w.full = true
		w.renderPending = true
		w.mu.Unlock()
		w.wakeLoop()
	}

	return true
}

func (w *Window) beginMove(xid xproto.Window) bool {
	reply, err := xproto.QueryPointer(w.conn, xid).Reply()
	if err != nil || reply == nil {
		return false
	}
	xproto.UngrabPointer(w.conn, xproto.TimeCurrentTime) // the manager takes the press's grab
	if w.ctx != nil {
		kit.CancelPress(w.ctx, 0) // and its release clicks nothing
	}
	w.mu.Lock()
	w.moving = true
	w.mu.Unlock()
	w.wmMessage("_NET_WM_MOVERESIZE", int64(reply.RootX), int64(reply.RootY),
		8, 1, 1) // _NET_WM_MOVERESIZE_MOVE, X11 button 1, normal application

	return true
}

// ensureHostDisplay answers screen queries before any window exists.
var hostDisplayOnce sync.Once

func ensureHostDisplay() {
	hostMu.Lock()
	need := hostScreenW == 0
	hostMu.Unlock()
	if !need {
		return
	}
	hostDisplayOnce.Do(func() {
		conn, err := xgb.NewConn()
		if err != nil {
			return
		}
		setup := xproto.Setup(conn)
		screen := setup.DefaultScreen(conn)
		scale := float32(1)
		if v := os.Getenv("BUI_UI_SCALE"); v != "" {
			if f, err := strconv.ParseFloat(v, 32); err == nil && f > 0 {
				scale = float32(f)
			}
		}
		hostMu.Lock()
		if hostScreenW == 0 {
			hostScreenW, hostScreenH, hostScale = int(screen.WidthInPixels), int(screen.HeightInPixels), scale
		}
		hostMu.Unlock()
		conn.Close()
	})
}

// WMGet is BK_window_wm_get: "pos", "state", "screen", "pointer", "scale".
func (w *Window) WMGet(key string) (float64, float64, bool) {
	if w == nil {
		return displayInfo(key)
	}

	switch key {
	case "screen":
		return float64(w.screen.WidthInPixels), float64(w.screen.HeightInPixels), true
	case "scale":
		w.mu.Lock()
		scale := w.scale
		w.mu.Unlock()

		return float64(scale), float64(scale), true
	}
	w.mu.Lock()
	xid := w.xid
	w.mu.Unlock()
	if xid == 0 {
		return 0, 0, false
	}

	switch key {
	case "pointer", "pos":
		reply, err := xproto.QueryPointer(w.conn, xid).Reply()
		if err != nil || reply == nil {
			return 0, 0, false
		}
		if key == "pointer" {
			return float64(reply.RootX), float64(reply.RootY), true
		}

		return float64(reply.RootX - reply.WinX), float64(reply.RootY - reply.WinY), true
	case "state":
		return w.windowState(xid), 0, true
	}

	return 0, 0, false
}

func (w *Window) windowState(xid xproto.Window) float64 {
	found := 0
	reply, err := xproto.GetProperty(w.conn, false, xid, w.atoms.netWmState,
		xproto.AtomAtom, 0, 64).Reply()
	if err == nil && reply != nil && reply.Format == 32 {
		for i := 0; (i+1)*4 <= len(reply.Value); i++ {
			atom := xproto.Atom(binary.LittleEndian.Uint32(reply.Value[i*4:]))
			if atom == w.atoms.stateMaxHorz {
				found |= 1
			}
			if atom == w.atoms.stateMaxVert {
				found |= 2
			}
		}
	}
	if found == 3 {
		return 3
	}

	return 0
}

func displayInfo(key string) (float64, float64, bool) {
	ensureHostDisplay()
	hostMu.Lock()
	sw, sh, scale := hostScreenW, hostScreenH, hostScale
	hostMu.Unlock()

	switch key {
	case "screen":
		if sw == 0 {
			return 0, 0, false
		}

		return float64(sw), float64(sh), true
	case "scale":
		if sw == 0 {
			return 0, 0, false
		}

		return float64(scale), float64(scale), true
	}

	return 0, 0, false
}

// WM size hint flags (ICCCM WM_NORMAL_HINTS).
const (
	sizeHintPMinSize = 1 << 4
	sizeHintPMaxSize = 1 << 5
)
