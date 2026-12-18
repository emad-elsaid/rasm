// SPDX-License-Identifier: GPL-3.0-or-later

package imagecache

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/emad-elsaid/bui-go/gpu/imbuf"
)

const imageMaxFileBytes = 256 << 20

// ReadFile checks the file size before reading from disk or fsys.
func ReadFile(fsys fs.FS, path string) ([]byte, error) {
	var st fs.FileInfo
	var err error
	if fsys == nil {
		st, err = os.Stat(path)
	} else {
		st, err = fs.Stat(fsys, path)
	}
	if err != nil {
		return nil, err
	}
	if st.Size() > imageMaxFileBytes {
		return nil, fmt.Errorf("image %s is too large", path)
	}
	if fsys != nil {
		return fs.ReadFile(fsys, path)
	}

	return os.ReadFile(path)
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
