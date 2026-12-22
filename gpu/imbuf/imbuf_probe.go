// SPDX-License-Identifier: GPL-3.0-or-later

// Image format detection, probing and EXIF/TIFF orientation.

package imbuf

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"os"
)

// Decoder handles one encoded format; Animated is optional for still formats.
type Decoder struct {
	Format   int
	Detect   func([]byte) bool
	Probe    func([]byte) (ImageInfo, bool)
	Decode   func([]byte, ImagePlan) (*ImBuf, error)
	Animated func([]byte) bool
}

// Decoders selects specialized formats; the zero value uses Go's image registry.
type Decoders struct {
	byFormat [ImageRaster + 1]Decoder
}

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

// DetectFormat checks enabled signatures before the less specific TGA header.
func (set *Decoders) DetectFormat(data []byte) int {
	format, _ := set.detect(data)

	return format
}

// Probe reads dimensions and frame count using the enabled decoders.
func (set *Decoders) Probe(data []byte) (ImageInfo, bool) {
	format, config := set.detect(data)
	if format == ImageNone {
		return ImageInfo{}, false
	}

	info := ImageInfo{Width: config.Width, Height: config.Height}

	if probe := set.byFormat[format].Probe; probe != nil {
		var ok bool

		info, ok = probe(data)

		if !ok {
			return ImageInfo{}, false
		}
	}

	if !ValidDimensions(info.Width, info.Height) {
		return ImageInfo{}, false
	}

	info.Format = format
	info.Frames = max(1, info.Frames)

	if orientation(format, data) >= 5 {
		info.Width, info.Height = info.Height, info.Width
	}

	return info, true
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

// ProbeFile reads the image header, retrying beyond 64 KiB when metadata requires it.
func (set *Decoders) ProbeFile(path string) (ImageInfo, bool) {
	if path == "" {
		return ImageInfo{}, false
	}

	data, err := readFileMax(path, 64*1024)
	if err == nil {
		if info, ok := set.Probe(data); ok {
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

	return set.Probe(data)
}

// DecodeFit decodes, scales, crops and orients an image to fit the target.
func (set *Decoders) DecodeFit(data []byte, target ImageFit) (*ImBuf, error) {
	info, ok := set.Probe(data)
	if !ok {
		return nil, ErrUnsupportedFormat
	}

	decoder := set.byFormat[info.Format]
	animated := decoder.Animated != nil && decoder.Animated(data)
	vector := info.Flags&ImageInfoVector != 0 && target.Fit == FitFill
	plan, ok := ImagePlanFor(target, info.Width, info.Height, orientation(info.Format, data), vector)

	if !ok && !animated {
		return nil, ErrBadDimensions
	}

	decode := decoder.Decode
	if decode == nil {
		decode = decodeRaster
	}

	ib, err := decode(data, plan)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, ImageFormatName(info.Format))
	}

	if ib == nil {
		return nil, fmt.Errorf("%w: %s", ErrDecode, ImageFormatName(info.Format))
	}

	if animated && target.Frame > 0 {
		ib = extractFrame(ib, target.Frame-1)
		if ib == nil {
			return nil, ErrNoFrame
		}
	}

	if !ok {
		return nil, ErrBadDimensions
	}

	ib.FType = info.Format
	ib = Finish(ib, &plan)
	ib.SrcFlags = info.Flags

	return ib, nil
}

// Decode fits an image within the maximum dimensions without upscaling.
func (set *Decoders) Decode(data []byte, maxW, maxH int) (*ImBuf, error) {
	return set.DecodeFit(data, FitWithin(maxW, maxH))
}

// DecodeFrame decodes a zero-based animation frame or the still image.
func (set *Decoders) DecodeFrame(data []byte, frame, maxW, maxH int) (*ImBuf, error) {
	if frame < 0 {
		return nil, ErrNoFrame
	}

	f := FitWithin(maxW, maxH)

	f.Frame = frame + 1

	return set.DecodeFit(data, f)
}

// OpenAnim copies the encoded data and decodes the animation within the requested size limits.
func (set *Decoders) OpenAnim(data []byte, maxW, maxH int) (*Anim, error) {
	if len(data) == 0 {
		return nil, ErrDecode
	}

	cp := bytes.Clone(data)
	info, ok := set.Probe(cp)
	animated := set.byFormat[info.Format].Animated

	if !ok || animated == nil || !animated(cp) {
		return nil, ErrNotAnimation
	}

	f := FitWithin(maxW, maxH)

	ib, err := set.DecodeFit(cp, f)
	if err != nil {
		return nil, err
	}

	return &Anim{ib: ib, iw: info.Width, ih: info.Height, frames: info.Frames}, nil
}

// LoadFile reads and decodes an image, rejecting files larger than ImBufMaxFileBytes.
func (set *Decoders) LoadFile(path string, maxW, maxH int) (*ImBuf, error) {
	return set.LoadFileLimit(path, maxW, maxH, ImBufMaxFileBytes)
}

// LoadFileLimit is LoadFile with an explicit byte ceiling: maxBytes <= 0
// means ImBufMaxFileBytes.
func (set *Decoders) LoadFileLimit(path string, maxW, maxH, maxBytes int) (*ImBuf, error) {
	data, err := readFileBounded(path, maxBytes)
	if err != nil {
		return nil, fmt.Errorf("load %q: %w", path, err)
	}

	return set.Decode(data, maxW, maxH)
}

func (set *Decoders) detect(data []byte) (int, image.Config) {
	for format, d := range &set.byFormat {
		if format != ImageTGA && d.Detect != nil && d.Detect(data) {
			return format, image.Config{}
		}
	}

	config, name, err := image.DecodeConfig(bytes.NewReader(data))
	if name != "" {
		if err != nil {
			config = image.Config{}
		}

		return rasterFormat(name), config
	}

	if d := set.byFormat[ImageTGA]; d.Detect != nil && d.Detect(data) {
		return ImageTGA, image.Config{}
	}

	return ImageNone, image.Config{}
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
