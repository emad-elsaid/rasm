// SPDX-License-Identifier: GPL-3.0-or-later

package imagecache

import "github.com/emad-elsaid/rasm/gpu/imbuf"

func decodeBytes(set *imbuf.Decoders, data []byte, target imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
	if target.Fit < imbuf.FitWhole {
		ib, _ := set.DecodeFit(data, target)

		return ib, target
	}

	want := target

	want.Fit -= imbuf.FitWhole

	info, ok := set.Probe(data)

	if !ok {
		return nil, target
	}

	whole, ok := imbuf.WholeFit(info, want)
	if !ok {
		return nil, target
	}

	ib, _ := set.DecodeFit(data, whole)

	return ib, whole
}
