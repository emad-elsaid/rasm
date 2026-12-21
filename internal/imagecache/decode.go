// SPDX-License-Identifier: GPL-3.0-or-later

package imagecache

import (
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/emad-elsaid/rasm/gpu/imbuf"
)

// ReadFile bounds disk and virtual reads by the decoder's input budget.
func ReadFile(fsys fs.FS, path string) ([]byte, error) {
	var (
		f   fs.File
		err error
	)

	if fsys == nil {
		f, err = os.Open(path)
	} else {
		f, err = fsys.Open(path)
	}

	if err != nil {
		return nil, err
	}

	defer func() { _ = f.Close() }()

	st, err := f.Stat()
	if err != nil {
		return nil, err
	}

	if st.Size() > imbuf.ImBufMaxFileBytes {
		return nil, fmt.Errorf("image %s is too large", path)
	}

	data, err := io.ReadAll(io.LimitReader(f, imbuf.ImBufMaxFileBytes+1))
	if len(data) > imbuf.ImBufMaxFileBytes {
		return nil, fmt.Errorf("image %s is too large", path)
	}

	return data, err
}

// DecodeFile decodes a file and resolves deferred whole-image sizing.
func DecodeFile(source string, target imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
	data, err := ReadFile(nil, source)
	if err != nil {
		return nil, target
	}

	return decodeBytes(data, target)
}

func decodeBytes(data []byte, target imbuf.ImageFit) (*imbuf.ImBuf, imbuf.ImageFit) {
	if target.Fit < imbuf.FitWhole {
		ib, _ := imbuf.DecodeFit(data, target)

		return ib, target
	}

	want := target

	want.Fit -= imbuf.FitWhole

	info, ok := imbuf.Probe(data)

	if !ok {
		return nil, target
	}

	whole, ok := imbuf.WholeFit(info, want)
	if !ok {
		return nil, target
	}

	ib, _ := imbuf.DecodeFit(data, whole)

	return ib, whole
}
