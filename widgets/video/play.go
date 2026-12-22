// SPDX-License-Identifier: GPL-3.0-or-later

package video

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/liqmix/govid"
	"github.com/liqmix/govid/h264"
	"github.com/liqmix/govid/mp4"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/internal/imagecache"
)

// movie decodes synchronously with one frame of lookahead.
type movie struct {
	demux      *mp4.Demuxer
	codec      *h264.Codec
	next       *govid.Frame
	rgba       []byte
	origin     time.Duration
	due, delay time.Duration
}

func (m *movie) read() (*govid.Frame, error) {
	for {
		packet, err := m.demux.NextPacket()
		if errors.Is(err, io.EOF) {
			return m.codec.Drain(), nil
		}

		if err != nil {
			return nil, err
		}

		f, err := m.codec.Decode(packet)
		if f != nil || err != nil {
			return f, err
		}
	}
}

func (m *movie) seek(target time.Duration) error {
	// Asking past EOF selects the last sync sample without rounding to N+1.
	last, err := m.demux.Seek(m.demux.Duration() + time.Second)
	if err != nil || last <= target {
		return err
	}

	for {
		actual, err := m.demux.Seek(target)
		if err != nil || actual <= target {
			return err
		}

		target = max(0, target-(actual-target)-1)
	}
}

func (v *Player) decode(seek bool) (err error) {
	// Malformed MP4 tables can panic inside the demuxer.
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("%w: %v", ErrUnsupported, p)
		}
	}()

	if !v.loaded {
		if err := v.openMovie(); err != nil {
			return err
		}
	}

	if seek && (v.loaded || v.seekT > 0) {
		v.seekT = min(v.seekT, v.duration)
		if err := v.seek(v.seekT); err != nil {
			return err
		}

		v.codec.Flush()

		v.next, err = v.read()
		if err != nil {
			return err
		}
	}

	if v.next == nil {
		return io.ErrUnexpectedEOF
	}

	var current *govid.Frame

	for {
		current = v.next

		v.next, err = v.read()
		if err != nil {
			return err
		}

		if !seek || v.next == nil || v.next.Timestamp-v.origin > v.seekT {
			break
		}
	}

	v.pts = current.Timestamp - v.origin
	v.delay = v.duration - v.pts

	if v.next != nil {
		v.delay = v.next.Timestamp - current.Timestamp
	}

	v.delay = max(time.Millisecond, v.delay)

	return v.setFrame(current)
}

func (v *Player) setFrame(current *govid.Frame) error {
	if !v.frameFits(current.Width, current.Height) {
		return ErrUnsupported
	}

	v.rgba = current.ConvertRGBA(v.rgba[:0])

	frame := imbuf.FromRGBA(v.rgba, current.Width, current.Height, 0)

	if frame == nil {
		return ErrUnsupported
	}

	v.image.Frame = frame

	return nil
}

func (v *Player) frameFits(w, h int) bool {
	budget := v.FrameBudget
	if budget <= 0 {
		budget = 64 << 20
	}

	return w > 0 && h > 0 && max(w, h) <= imbuf.ImBufMaxSide && w <= min(budget/4, imbuf.ImBufMaxPixels)/h
}

func (v *Player) movieSource() (io.ReadSeeker, error) {
	if v.reader == nil {
		data, err := imagecache.ReadFile(v.fsys, v.source)
		if err != nil {
			return nil, err
		}

		return bytes.NewReader(data), nil
	}

	size, err := v.reader.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, err
	}

	if size > imbuf.ImBufMaxFileBytes {
		return nil, fmt.Errorf("%w: video exceeds %d bytes", ErrUnsupported, imbuf.ImBufMaxFileBytes)
	}

	if _, err := v.reader.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	return v.reader, nil
}

func (v *Player) openMovie() error {
	src, err := v.movieSource()
	if err != nil {
		return err
	}

	d, err := mp4.NewDemuxer(src)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnsupported, err)
	}

	info := d.VideoInfo()
	if d.CodecType() != "h264" || d.Duration() <= 0 {
		return ErrUnsupported
	}

	if !v.frameFits(info.Width, info.Height) {
		return ErrUnsupported
	}

	v.demux, v.codec = d, h264.NewCodec()
	v.duration = d.Duration()

	v.next, err = v.read()
	if err != nil {
		return err
	}

	if v.next == nil {
		return io.ErrUnexpectedEOF
	}

	v.origin = v.next.Timestamp

	return nil
}

func (v *Player) step(seek bool) {
	if !seek && v.next == nil {
		if !v.loop {
			v.finished = true
			v.updateState()

			return
		}

		seek, v.seekT = true, 0
	} else if seek {
		v.due = 0
	}

	if err := v.decode(seek); err != nil {
		v.err, v.failed = err, true
		v.movie = movie{}
		v.image.Frame = nil
		v.setState(Error)

		return
	}

	v.loaded, v.seeking, v.seekT = true, false, 0
	v.updateState()
}

func (v *Player) updateState() {
	switch {
	case v.finished:
		v.setState(Ended)
	case v.paused:
		v.setState(Paused)
	default:
		v.setState(Playing)
	}
}

func (v *Player) prepare() {
	if v.state == Loading {
		v.step(true)
	}

	if v.state != Playing {
		return
	}

	if v.due == 0 {
		v.due = rasm.Now() + v.frameInterval()
	}

	v.image.Deadline = v.due
}

func (v *Player) frameInterval() time.Duration {
	return time.Duration(float64(v.delay) / v.rate)
}

func (v *Player) advance(now time.Duration) {
	if d := v.image.Deadline; d == 0 || now < d {
		return
	}

	v.image.Deadline = 0
	v.step(false)

	if v.due > 0 {
		if now-v.due > 250*time.Millisecond {
			v.due = now
		}

		v.due += v.frameInterval()
	}

	v.image.Invalidate()
}
