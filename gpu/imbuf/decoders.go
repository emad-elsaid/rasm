// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

import (
	"bytes"
	"fmt"
	"image"
)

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

	return set.decodeProbed(data, target, info)
}

// DecodeFitInfo also returns the resolved whole-image fit and original source header.
func (set *Decoders) DecodeFitInfo(data []byte, target ImageFit) (*ImBuf, ImageFit, ImageInfo, error) {
	info, ok := set.Probe(data)
	if !ok {
		return nil, target, info, ErrUnsupportedFormat
	}

	if target.Fit >= FitWhole {
		want := target

		want.Fit -= FitWhole

		target, ok = WholeFit(info, want)
		if !ok {
			return nil, target, info, ErrBadDimensions
		}
	}

	ib, err := set.decodeProbed(data, target, info)

	return ib, target, info, err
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

	ib, err := set.decodeProbed(cp, f, info)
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
	data, err := ReadFileLimit(nil, path, maxBytes)
	if err != nil {
		return nil, fmt.Errorf("load %q: %w", path, err)
	}

	return set.Decode(data, maxW, maxH)
}

func (set *Decoders) decodeProbed(data []byte, target ImageFit, info ImageInfo) (*ImBuf, error) {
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
