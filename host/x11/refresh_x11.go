//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"image"
	"strconv"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/randr"
	"github.com/jezek/xgb/xproto"
)

// xgb drops unknown extension errors without completing reply cookies, including hot-unplugged CRTCs.
func init() {
	for code := 128; code <= 255; code++ {
		if xgb.NewErrorFuncs[code] == nil {
			xgb.NewErrorFuncs[code] = extensionError
		}
	}
}

func extensionError(buf []byte) xgb.Error {
	raw := xproto.RequestErrorNew(buf)

	e, ok := raw.(xproto.RequestError)
	if !ok {
		return raw
	}

	e.NiceName = "Extension error " + strconv.Itoa(int(buf[1]))

	return e
}

type output struct {
	bounds image.Rectangle
	period time.Duration
}

func (w *Window) watchOutputs() {
	c := w.conn
	ext, err := xproto.QueryExtension(c, 5, "RANDR").Reply()

	if err != nil || ext == nil || !ext.Present {
		return
	}

	// Reply-only queries need the opcode, not randr.Init's global decoder writes.
	c.ExtLock.Lock()

	c.Extensions["RANDR"] = ext.MajorOpcode
	c.ExtLock.Unlock()

	v, err := randr.QueryVersion(c, 1, 3).Reply()
	if err != nil || v == nil {
		return
	}

	if v.MajorVersion < 1 || (v.MajorVersion == 1 && v.MinorVersion < 3) {
		return
	}

	w.loadOutputs()
}

func (w *Window) loadOutputs() {
	w.nextOutputCheck = time.Now().Add(time.Second)

	res, err := randr.GetScreenResourcesCurrent(w.conn, w.screen.Root).Reply()

	if err != nil || res == nil {
		return
	}

	periods := make(map[randr.Mode]time.Duration, len(res.Modes))
	for _, mode := range res.Modes {
		periods[randr.Mode(mode.Id)] = modePeriod(mode)
	}

	w.outputs = w.outputs[:0]
	for _, id := range res.Crtcs {
		crtc, err := randr.GetCrtcInfo(w.conn, id, res.ConfigTimestamp).Reply()
		if err != nil || crtc == nil || crtc.Mode == 0 {
			continue
		}

		x, y := int(crtc.X), int(crtc.Y)
		bounds := image.Rect(x, y, x+int(crtc.Width), y+int(crtc.Height))

		w.outputs = append(w.outputs, output{bounds, periods[crtc.Mode]})
	}

	w.updateRefresh()
}

func modePeriod(mode randr.ModeInfo) time.Duration {
	if mode.DotClock == 0 {
		return 0
	}

	ticks := int64(mode.Htotal) * int64(mode.Vtotal)
	clock := int64(mode.DotClock)

	if mode.ModeFlags&randr.ModeFlagInterlace != 0 {
		clock *= 2
	}

	if mode.ModeFlags&randr.ModeFlagDoubleScan != 0 {
		ticks *= 2
	}

	return time.Duration(ticks * int64(time.Second) / clock)
}

func (w *Window) updateRefresh() {
	var origin image.Point

	if len(w.outputs) > 1 {
		pos, err := xproto.TranslateCoordinates(w.conn, xproto.Window(w.Handle()), w.screen.Root, 0, 0).Reply()
		if err != nil || pos == nil {
			return
		}

		origin = image.Pt(int(pos.DstX), int(pos.DstY))
	} else if len(w.outputs) == 1 {
		origin = w.outputs[0].bounds.Min
	}

	w.selectOutput(origin)
}

func (w *Window) selectOutput(origin image.Point) {
	w.mu.Lock()
	defer w.mu.Unlock()

	window := image.Rect(0, 0, w.w, w.h).Add(origin)
	old := w.refreshInterval()

	w.refresh = 0

	best := int64(0)

	for _, out := range w.outputs {
		r := window.Intersect(out.bounds)
		area := int64(r.Dx()) * int64(r.Dy())

		if area > best {
			best, w.refresh = area, out.period
		}
	}

	if !w.frameDue.IsZero() {
		w.frameDue = w.frameDue.Add(w.refreshInterval() - old)
	}
}
