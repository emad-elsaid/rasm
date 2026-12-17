// Image format detection, probing and EXIF/TIFF orientation.
// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

import (
	"bytes"
	"image/jpeg"
	"image/png"
	"io"
	"os"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
)

func isPNG(d []byte) bool {
	return len(d) >= 8 && bytes.Equal(d[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A})
}

func isJPEG(d []byte) bool {
	return len(d) >= 3 && d[0] == 0xFF && d[1] == 0xD8 && d[2] == 0xFF
}

func isGIF(d []byte) bool {
	return len(d) >= 6 && (bytes.Equal(d[:6], []byte("GIF87a")) || bytes.Equal(d[:6], []byte("GIF89a")))
}

func isWebP(d []byte) bool {
	return len(d) >= 16 && bytes.Equal(d[:4], []byte("RIFF")) && bytes.Equal(d[8:12], []byte("WEBP"))
}

func isBMP(d []byte) bool {
	return len(d) >= 14 && d[0] == 'B' && d[1] == 'M'
}

func isTIFF(d []byte) bool {
	return len(d) >= 8 &&
		((d[0] == 'I' && d[1] == 'I' && (d[2] == 42 || d[2] == 43) && d[3] == 0) ||
			(d[0] == 'M' && d[1] == 'M' && d[2] == 0 && (d[3] == 42 || d[3] == 43)))
}

// DetectFormat returns the BK_IMAGE_* of a buffer's magic, or ImageNone.
// The order is BK_IMB_FILE_TYPES' (filetype.c): magic formats first, TGA
// (no signature) last.
func DetectFormat(d []byte) int {
	if len(d) < 4 { // imb_file_type's minimum
		return ImageNone
	}

	switch {
	case isPNG(d):
		return ImagePNG
	case isJPEG(d):
		return ImageJPEG
	case isWebP(d):
		return ImageWebP
	case isGIF(d):
		return ImageGIF
	case isBMP(d):
		return ImageBMP
	case isQOI(d):
		return ImageQOI
	case isHDR(d):
		return ImageHDR
	case isPNM(d):
		return ImagePNM
	case isTIFF(d):
		return ImageTIFF
	case svgDetect(d):
		return ImageSVG
	case isTGA(d):
		return ImageTGA
	}

	return ImageNone
}

// ImageFormatName is BK_image_format_name.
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
	}

	return ""
}

// Probe is BK_image_probe: header size and frame count.
func Probe(data []byte) (ImageInfo, bool) {
	format := DetectFormat(data)
	if format == ImageNone {
		return ImageInfo{}, false
	}

	info, ok := probeHeader(data, ImageInfo{Format: format, Frames: 1})
	if !ok {
		return ImageInfo{}, false
	}
	if info.Width <= 0 || info.Height <= 0 || info.Width > ImBufMaxSide || info.Height > ImBufMaxSide {
		return ImageInfo{}, false
	}

	return info, true
}

func probeHeader(data []byte, info ImageInfo) (ImageInfo, bool) {
	switch info.Format {
	case ImagePNG:
		c, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return ImageInfo{}, false
		}
		info.Width, info.Height = c.Width, c.Height

	case ImageJPEG:
		c, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return ImageInfo{}, false
		}
		info.Width, info.Height = c.Width, c.Height
		if JPEGOrientation(data) >= 5 {
			info.Width, info.Height = info.Height, info.Width
		}

	case ImageGIF:
		w, h, frames, _, ok := gifInfo(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height, info.Frames = w, h, max(1, frames)

	case ImageWebP:
		w, h, frames, _, animated, ok := webpInfo(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height, info.Frames = w, h, max(1, frames)
		if !animated {
			info.Frames = 1
		}

	case ImageBMP:
		c, err := bmp.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return ImageInfo{}, false
		}
		info.Width, info.Height = c.Width, c.Height

	case ImageTIFF:
		c, err := tiff.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return ImageInfo{}, false
		}
		info.Width, info.Height = c.Width, c.Height
		if TIFFOrientation(data) >= 5 {
			info.Width, info.Height = info.Height, info.Width
		}

	default:
		return probeOther(data, info)
	}

	return info, true
}

func probeOther(data []byte, info ImageInfo) (ImageInfo, bool) {
	switch info.Format {
	case ImageQOI:
		h, ok := qoiHeaderOf(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height = h.w, h.h

	case ImageHDR:
		w, h, _, ok := hdrHeader(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height = w, h

	case ImagePNM:
		_, w, h, _, _, ok := pnmHeader(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height = w, h

	case ImageSVG:
		svg, ok := probeSVG(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height, info.Flags = svg.Width, svg.Height, svg.Flags

	case ImageTGA:
		t, _, ok := tgaConfig(data)
		if !ok {
			return ImageInfo{}, false
		}
		info.Width, info.Height = t.w, t.h
	}

	return info, true
}

// ProbeFile is BK_image_probe_file: the header is at the start; a
// JPEG's EXIF may sit past 64 KiB, so a failed short read retries whole.
func ProbeFile(path string) (ImageInfo, bool) {
	if path == "" {
		return ImageInfo{}, false
	}
	data, err := readFileMax(path, 64*1024)
	if err == nil {
		if info, ok := Probe(data); ok {
			return info, true
		}
		if len(data) < 64*1024 {
			return ImageInfo{}, false
		}
	}
	data, err = readFileMax(path, ImBufMaxProbeBytes) // EXIF past 64 KiB, but never the whole file
	if err != nil {
		return ImageInfo{}, false
	}

	return Probe(data)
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

// TIFFOrientation is imb_tiff_orientation: the IFD0 Orientation tag (1..8).
func TIFFOrientation(tiff []byte) int {
	if len(tiff) < 8 || string(tiff[:2]) != "II" && string(tiff[:2]) != "MM" {
		return 1
	}
	le := tiff[0] == 'I'
	off := rd32(tiff[4:], le)
	if uint64(off) > uint64(len(tiff)-2) { // compare unsigned: int(off) wraps on 32-bit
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

// JPEGOrientation is imb_jpeg_orientation.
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
