// SPDX-License-Identifier: GPL-3.0-or-later

// Package all enables every imbuf decoder.
package all

import (
	_ "image/jpeg"
	_ "image/png"

	_ "github.com/emad-elsaid/rasm/gpu/imbuf/gif"
	_ "github.com/emad-elsaid/rasm/gpu/imbuf/hdr"
	_ "github.com/emad-elsaid/rasm/gpu/imbuf/pnm"
	_ "github.com/emad-elsaid/rasm/gpu/imbuf/qoi"
	_ "github.com/emad-elsaid/rasm/gpu/imbuf/svg"
	_ "github.com/emad-elsaid/rasm/gpu/imbuf/tga"
	_ "github.com/emad-elsaid/rasm/gpu/imbuf/webp"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
)
