//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

// Pointer shapes and warping.

package x11

import (
	"errors"
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/hostutil"
	"github.com/jezek/xgb/xproto"
)

func (w *Window) applyCursor(cursor int) {
	cursor = rasm.ClampI(cursor, 0, rasm.CursorProgress)

	w.mu.Lock()

	xid := w.xid
	cur := w.cursors[cursor]
	w.mu.Unlock()

	if xid == 0 {
		return
	}

	if cur == 0 {
		var err error

		cur, err = w.createCursor(cursor)
		if err != nil {
			return
		}

		w.mu.Lock()

		if w.cursors == nil {
			w.mu.Unlock()
			xproto.FreeCursor(w.conn, cur)

			return
		}

		w.cursors[cursor] = cur
		w.mu.Unlock()
	}

	xproto.ChangeWindowAttributes(w.conn, xid, xproto.CwCursor, []uint32{uint32(cur)})
}

func (w *Window) createCursor(shape int) (xproto.Cursor, error) {
	if shape == rasm.CursorNone {
		return w.emptyCursor()
	}

	font, err := w.cursorFontID()
	if err != nil {
		return 0, err
	}

	cid, err := xproto.NewCursorId(w.conn)
	if err != nil {
		return 0, err
	}

	glyph := hostutil.CursorFor(shape).X11Glyph
	xproto.CreateGlyphCursor(w.conn, cid, font, font, glyph, glyph, 0, 0, 0, 0xffff, 0xffff, 0xffff)

	return cid, nil
}

func (w *Window) emptyCursor() (xproto.Cursor, error) {
	w.mu.Lock()

	xid := w.xid
	w.mu.Unlock()

	if xid == 0 {
		return 0, errors.New("x11: cursor on a closed window")
	}

	pix, err := xproto.NewPixmapId(w.conn)
	if err != nil {
		return 0, err
	}

	xproto.CreatePixmap(w.conn, 1, pix, xproto.Drawable(xid), 1, 1)

	pgc, err := xproto.NewGcontextId(w.conn)
	if err != nil {
		return 0, err
	}

	xproto.CreateGC(w.conn, pgc, xproto.Drawable(pix), 0, nil)
	xproto.PutImage(w.conn, xproto.ImageFormatZPixmap, xproto.Drawable(pix), pgc,
		1, 1, 0, 0, 0, 1, []byte{0, 0, 0, 0})
	xproto.FreeGC(w.conn, pgc)

	cid, err := xproto.NewCursorId(w.conn)
	if err != nil {
		return 0, err
	}

	xproto.CreateCursor(w.conn, cid, pix, pix, 0, 0, 0, 0, 0, 0, 0, 0)
	xproto.FreePixmap(w.conn, pix)

	return cid, nil
}

func (w *Window) cursorFontID() (xproto.Font, error) {
	w.mu.Lock()

	if w.cursorFont != 0 {
		font := w.cursorFont
		w.mu.Unlock()

		return font, nil
	}

	w.mu.Unlock()

	fid, err := xproto.NewFontId(w.conn)
	if err != nil {
		return 0, err
	}

	xproto.OpenFont(w.conn, fid, uint16(len("cursor")), "cursor")
	w.mu.Lock()

	if w.cursors == nil {
		w.mu.Unlock()
		xproto.CloseFont(w.conn, fid)

		return 0, errors.New("x11: cursor font on a freed window")
	}

	w.cursorFont = fid
	w.mu.Unlock()

	return fid, nil
}

func (w *Window) warpPointer(x, y int) {
	w.mu.Lock()

	xid := w.xid
	w.mu.Unlock()

	if xid == 0 {
		return
	}

	if x < math.MinInt16 || x > math.MaxInt16 || y < math.MinInt16 || y > math.MaxInt16 {
		return
	}

	xproto.WarpPointer(w.conn, xproto.WindowNone, xid, 0, 0, 0, 0, int16(x), int16(y))
}
