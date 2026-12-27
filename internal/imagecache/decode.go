// SPDX-License-Identifier: GPL-3.0-or-later

package imagecache

import "github.com/emad-elsaid/rasm/gpu/imbuf"

func decodeBytes(
	set *imbuf.Decoders,
	data []byte,
	target imbuf.ImageFit,
) (*imbuf.ImBuf, imbuf.ImageFit, imbuf.ImageInfo) {
	var info imbuf.ImageInfo

	if target.Fit >= imbuf.FitWhole || target.Frame > 0 {
		var ok bool

		info, ok = set.Probe(data)

		if !ok {
			return nil, target, info
		}
	}

	if target.Fit >= imbuf.FitWhole {
		want := target

		want.Fit -= imbuf.FitWhole

		whole, ok := imbuf.WholeFit(info, want)
		if !ok {
			return nil, target, info
		}

		target = whole
	}

	ib, _ := set.DecodeFit(data, target)
	if ib != nil && info.Width == 0 {
		info = imbuf.ImageInfo{
			Format: ib.FType, Width: ib.SrcX, Height: ib.SrcY,
			Frames: ib.Frames, Flags: ib.SrcFlags,
		}
	}

	return ib, target, info
}
