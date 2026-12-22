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
		if path == "" {
			return nil, &os.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
		}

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
