// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

func extractFrame(ib *ImBuf, frame int) *ImBuf {
	src := ib.frameSlice(frame)
	if src == nil {
		return nil
	}

	out := NewImBuf(ib.X, ib.Y, 1)
	if out == nil {
		return nil
	}

	copy(out.Rect, src)

	out.FType = ib.FType
	out.SrcFlags = ib.SrcFlags
	out.Crop = ib.Crop
	out.SrcX, out.SrcY = ib.SrcX, ib.SrcY

	return out
}
