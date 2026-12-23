// SPDX-License-Identifier: GPL-3.0-or-later

// Image format detection, probing and EXIF/TIFF orientation.

package imbuf

import (
	"bytes"
	"io"
	"os"
)

// NewDecoders copies the selected codecs, panicking on invalid or duplicate formats.
func NewDecoders(codecs ...Decoder) Decoders {
	var set Decoders

	for _, d := range codecs {
		if d.Format <= ImageNone || d.Format >= ImageRaster || set.byFormat[d.Format].Detect != nil {
			panic("imbuf: invalid or duplicate decoder")
		}

		if d.Detect == nil || d.Probe == nil || d.Decode == nil {
			panic("imbuf: incomplete decoder")
		}

		set.byFormat[d.Format] = d
	}

	return set
}

func orientation(format int, data []byte) int {
	switch format {
	case ImageJPEG:
		return JPEGOrientation(data)
	case ImageTIFF:
		return TIFFOrientation(data)
	}

	return 1
}

// ImageFormatName returns the display name of an image format.
func ImageFormatName(format int) string {
	switch format {
	case ImagePNG:
		return "png"
	case ImageJPEG:
		return "jpeg"
	case ImageWebP:
		return "webp"
	case ImageGIF:
		return "gif"
	case ImageBMP:
		return "bmp"
	case ImageTGA:
		return "tga"
	case ImageQOI:
		return "qoi"
	case ImageHDR:
		return "hdr"
	case ImagePNM:
		return "pnm"
	case ImageSVG:
		return "svg"
	case ImageTIFF:
		return "tiff"
	case ImageEXR:
		return "exr"
	case ImageAVIF:
		return "avif"
	case ImageJXL:
		return "jxl"
	case ImageHEIC:
		return "heic"
	case ImageRaster:
		return "raster"
	}

	return ""
}

func readFileMax(path string, limit int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer func() { _ = f.Close() }()

	if limit <= 0 {
		return io.ReadAll(f)
	}

	return io.ReadAll(io.LimitReader(f, int64(limit)))
}

func rd16(d []byte, le bool) int {
	if le {
		return int(d[0]) | int(d[1])<<8
	}

	return int(d[0])<<8 | int(d[1])
}

func rd32(d []byte, le bool) uint32 {
	if le {
		return uint32(d[0]) | uint32(d[1])<<8 | uint32(d[2])<<16 | uint32(d[3])<<24
	}

	return uint32(d[0])<<24 | uint32(d[1])<<16 | uint32(d[2])<<8 | uint32(d[3])
}

// TIFFOrientation reads the orientation tag (1 through 8) from the first TIFF directory.
func TIFFOrientation(tiff []byte) int {
	if len(tiff) < 8 || string(tiff[:2]) != "II" && string(tiff[:2]) != "MM" {
		return 1
	}

	le := tiff[0] == 'I'
	off := rd32(tiff[4:], le)

	if uint64(off)+2 > uint64(len(tiff)) { // compare unsigned: int(off) wraps on 32-bit
		return 1
	}

	ifd := int(off)

	count := rd16(tiff[ifd:], le)
	for i := range count {
		e := ifd + 2 + i*12
		if e+12 > len(tiff) {
			break
		}

		if rd16(tiff[e:], le) == 0x0112 {
			v := rd16(tiff[e+8:], le)
			if v >= 1 && v <= 8 {
				return v
			}

			return 1
		}
	}

	return 1
}

// JPEGOrientation reads the orientation from JPEG EXIF metadata.
func JPEGOrientation(mem []byte) int {
	p := 2
	for p+4 <= len(mem) && mem[p] == 0xFF {
		marker := mem[p+1]
		if marker == 0xD8 || (marker >= 0xD0 && marker <= 0xD7) || marker == 0x01 {
			p += 2

			continue
		}

		if marker == 0xDA || marker == 0xD9 {
			break
		}

		ln := int(mem[p+2])<<8 | int(mem[p+3])
		if ln < 2 || p+2+ln > len(mem) {
			break
		}

		if marker == 0xE1 && ln >= 8 && bytes.Equal(mem[p+4:p+10], []byte("Exif\x00\x00")) {
			return TIFFOrientation(mem[p+10 : p+2+ln])
		}

		p += 2 + ln
	}

	return 1
}
