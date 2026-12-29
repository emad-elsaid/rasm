// SPDX-License-Identifier: GPL-3.0-or-later

// Package video displays video frames from an io.ReadSeeker.
package video

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"runtime"
	"time"
	"weak"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/liqmix/govid"
	"github.com/liqmix/govid/h264"
	"github.com/liqmix/govid/mp4"
)

// Video displays frames without intercepting playback gestures.
type Video struct {
	rasm.Base
	rasm.ImageData

	Source         io.ReadSeeker // Init passes the reader to the player and clears this field.
	Paused, Repeat bool          // Initial playback settings for Source.
	PosterPath     string        // Initial fallback image for Source.
	OnState        func(int)
	OnEnded        func()

	player weak.Pointer[Player]
}

// movie decodes synchronously with one frame of lookahead.
type movie struct {
	demux  *mp4.Demuxer
	codec  *h264.Codec
	next   *govid.Frame
	rgba   []byte
	origin time.Duration
	due    time.Time
	delay  time.Duration
}

type sentinel string

// Player decodes silent H.264 MP4 frames on the owning UI goroutine.
type Player struct {
	movie

	FrameBudget int // RGBA bytes per decoded frame, set before loading; zero uses 64 MiB.
	texture     weak.Pointer[gpu.Texture]
	texGen      uint32
	texKey      gpu.PixmapKey
	err         error
	source      string
	reader      io.ReadSeeker
	fsys        fs.FS
	image       rasm.TimedImage
	loaded      bool
	failed      bool
	paused      bool
	finished    bool
	seeking     bool
	loop        bool

	pts      time.Duration
	duration time.Duration
	seekT    time.Duration
	rate     float64

	state    int
	listener func(*Player, int)
}

// Playback states.
const (
	Loading = iota
	Playing
	Paused
	Ended
	Error
)

// ErrUnsupported indicates a video the decoder cannot handle.
const ErrUnsupported sentinel = "rasm: unsupported video"

// Init binds the video at its final address.
func (v *Video) Init() {
	if v.Widget() != nil {
		return
	}

	rasm.InitBase(v, &v.ImageData)

	player := OpenReader(v.Source)

	v.Source = nil
	v.SetVideo(player, v.ImageFit)

	if player == nil {
		return
	}

	player.paused, player.loop = v.Paused, v.Repeat
	if v.PosterPath != "" {
		player.SetPoster(v.PosterPath)
	}

	owner := weak.Make(v)

	player.SetListener(func(p *Player, state int) {
		view := owner.Value()
		if view == nil || view.Video() != p {
			return
		}

		if view.OnState != nil {
			view.OnState(state)
		}

		if state == Ended && view.OnEnded != nil && view.Video() == p {
			view.OnEnded()
		}
	})
	player.changed()
	runtime.KeepAlive(v)
}

// Destroy releases the displayed player without interrupting other views.
func (v *Video) Destroy() {
	v.SetVideo(nil, v.ImageFit)
}

// SetVideo borrows a player and sets how its frames fit the widget.
func (v *Video) SetVideo(player *Player, fit int) {
	if v == nil {
		return
	}

	v.player = weak.Make(player)

	var src *rasm.TimedImage

	if player != nil {
		src = &player.image
		src.Prepare = player.prepare
		src.Advance = player.advance
	}

	v.SetTimedImage(src, fit)
}

// Video returns the player displayed by the widget, if any.
func (v *Video) Video() *Player {
	if v == nil {
		return nil
	}

	player := v.player.Value()
	if player == nil || v.TimedImage() != &player.image {
		return nil
	}

	return player
}

// Loop reports whether looping was requested.
func (v *Video) Loop() bool {
	return v != nil && v.Repeat
}

// Poster returns the configured poster path.
func (v *Video) Poster() string {
	if v == nil {
		return ""
	}

	return v.PosterPath
}

// Fit returns the object-fit name used for drawing.
func (v *Video) Fit() string {
	if v == nil {
		return "contain"
	}

	return image.FitName(v.ImageFit)
}

// Autoplay reports whether playback was requested on open.
func (v *Video) Autoplay() bool {
	return v != nil && !v.Paused
}

// LayoutWidget uses the source size or 300 by 150 pixels if unavailable.
func (v *Video) LayoutWidget(rd *rasm.Renderer, phase rasm.Phase, _ float32) (width, height float32) {
	if phase == rasm.PhaseArrange {
		rasm.AllowScrollTranslation(v)

		return 0, 0
	}

	if w, h, ok := v.ImageSize(); ok {
		return float32(w), float32(h)
	}

	return 300 * rd.Px(), 150 * rd.Px()
}

// Draw paints only the current frame or poster inside the widget bounds.
func (v *Video) Draw(rd *rasm.Renderer) {
	box := [4]float32{float32(v.X), float32(v.Y), float32(v.W), float32(v.H)}
	rd.DrawNodeImageFit(&v.ImageData, v.ImageFit, 0, box, rasm.AlphaOr(v, 1, 0.5))
}

// WidgetInfo identifies a passive video surface.
func (*Video) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "video", A11yRole: a11y.RoleVideo}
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

func (e sentinel) Error() string {
	return string(e)
}

// Open starts in Loading and returns nil for an empty source.
func Open(src string) *Player {
	return OpenFS(nil, src)
}

// OpenFS reads the video and its poster from fsys, or disk if nil.
func OpenFS(fsys fs.FS, src string) *Player {
	if src == "" {
		return nil
	}

	return newPlayer(fsys, src, nil)
}

// OpenReader borrows a seekable MP4 source for the player's lifetime without closing it.
func OpenReader(src io.ReadSeeker) *Player {
	if src == nil {
		return nil
	}

	return newPlayer(nil, "", src)
}

func newPlayer(fsys fs.FS, path string, reader io.ReadSeeker) *Player {
	return &Player{
		source: path,
		fsys:   fsys,
		reader: reader,
		rate:   1,
		state:  Loading,
	}
}

// Err returns the error that prevented playback, if any.
func (v *Player) Err() error {
	if v != nil {
		return v.err
	}

	return nil
}

// Play resumes playback or restarts a finished video.
func (v *Player) Play() {
	if v == nil {
		return
	}

	if v.state == Ended {
		v.seeking = true
		v.seekT = 0
		v.finished = false
	}

	if v.paused {
		v.due = time.Time{}
	}

	v.paused = false
	v.changed()
}

// Pause stops playback at the current position.
func (v *Player) Pause() {
	if v == nil {
		return
	}

	v.paused = true
	v.changed()
}

// Seek requests a position for the next draw, replacing any pending seek.
func (v *Player) Seek(t time.Duration) {
	if v == nil {
		return
	}

	if v.duration > 0 {
		t = min(t, v.duration)
	}

	v.seekT = max(0, t)
	v.seeking = true
	v.next = nil
	v.due = time.Time{}
	v.finished = false
	v.changed()
}

// SetRate clamps positive finite playback speeds to [1/16, 16].
func (v *Player) SetRate(rate float64) {
	if v == nil || !(rate > 0) || math.IsInf(rate, 0) {
		return
	}

	v.rate = scalar.Clamp(rate, 1.0/16.0, 16.0)
}

// SetLoop controls whether playback repeats at the end.
func (v *Player) SetLoop(loop bool) {
	if v == nil {
		return
	}

	v.loop = loop
	if loop && v.finished {
		v.Seek(0)

		return
	}

	v.changed()
}

// SetPoster sets the fallback image path in the video's filesystem.
func (v *Player) SetPoster(src string) {
	if v != nil {
		v.image.SetFallbackFS(v.fsys, src)
	}
}

// State returns the playback state or Error for a nil player.
func (v *Player) State() int {
	if v == nil {
		return Error
	}

	return v.state
}

// Time returns the displayed frame time or pending seek position.
func (v *Player) Time() time.Duration {
	if v == nil {
		return 0
	}

	if v.seeking {
		return v.seekT
	}

	return v.pts
}

// Duration returns the video length or zero if unknown.
func (v *Player) Duration() time.Duration {
	if v == nil {
		return 0
	}

	return v.duration
}

// Size returns the frame dimensions or the poster size before playback.
func (v *Player) Size() (width, height int, ok bool) {
	if v == nil {
		return 0, 0, false
	}

	return v.image.Size()
}

// SetListener registers a callback for playback state changes.
func (v *Player) SetListener(fn func(*Player, int)) {
	if v != nil {
		v.listener = fn
	}
}

// Texture uploads the current frame, reusing a matching texture.
func (v *Player) Texture(tex *gpu.Texture, maxW, maxH int) *gpu.Texture {
	if v == nil {
		return nil
	}

	v.advance(time.Now())
	v.prepare()

	ib := v.image.Frame
	if ib == nil {
		return tex
	}

	w, h := ib.X, ib.Y

	var plan imbuf.ImagePlan

	if maxW > 0 && w > maxW || maxH > 0 && h > maxH {
		var ok bool

		plan, ok = imbuf.ImagePlanFor(imbuf.FitWithin(maxW, maxH), w, h, 1, false)

		if !ok {
			return tex
		}

		w, h = plan.FW, plan.FH
	}

	if tex != nil && tex == v.texture.Value() && v.texKey == ib.Key {
		if tw, th, _, gen, ok := tex.Data(); ok && tw == w && th == h && gen == v.texGen {
			return tex
		}
	}

	if w != ib.X || h != ib.Y {
		ib = imbuf.Finish(ib, &plan)
	}

	if !ib.TextureUpdate(0, tex) {
		tex.Free()

		tex = ib.Texture(0)
	}

	v.texture, v.texKey = weak.Make(tex), v.image.Frame.Key
	_, _, _, v.texGen, _ = tex.Data()

	return tex
}

func (v *Player) decode(seek bool) (err error) {
	// Malformed MP4 tables can panic inside the demuxer.
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("%w: %v", ErrUnsupported, p)
		}
	}()

	start := time.Now()
	reads := 0

	if !v.loaded {
		if openErr := v.openMovie(); openErr != nil {
			return openErr
		}

		// Ordinary startup publishes the first frame synchronously.
		seek = v.seeking
		reads++
	}

	for ; ; reads++ {
		if seek && reads > 0 && (reads >= 8 || time.Since(start) >= 4*time.Millisecond) {
			v.seeking = true

			return nil
		}

		if v.next == nil {
			if seekErr := v.seek(v.seekT); seekErr != nil {
				return seekErr
			}

			v.codec.Flush()

			if err = v.readKeyframe(); err != nil {
				return err
			}

			continue
		}

		current := v.next

		v.next, err = v.read()
		if err != nil {
			return err
		}

		if !seek || v.next == nil || v.next.Timestamp-v.origin > v.seekT {
			return v.setFrame(current)
		}
	}
}

func (v *Player) setFrame(current *govid.Frame) error {
	if !v.frameFits(current.Width, current.Height) {
		return ErrUnsupported
	}

	v.seeking = false
	v.pts = current.Timestamp - v.origin
	v.delay = v.duration - v.pts

	if v.next != nil {
		v.delay = v.next.Timestamp - current.Timestamp
	}

	v.delay = max(time.Millisecond, v.delay)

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
		data, err := imbuf.ReadFileLimit(v.fsys, v.source, 0)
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

	if err = v.readKeyframe(); err != nil {
		return err
	}

	v.origin = v.next.Timestamp

	v.seekT = min(v.seekT, v.duration)
	if v.seekT > 0 {
		v.next = nil
	}

	return nil
}

func (m *movie) readKeyframe() error {
	frame, err := m.read()
	if err != nil {
		return err
	}

	if frame == nil {
		return io.ErrUnexpectedEOF
	}

	m.next = frame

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
		v.due = time.Time{}
	}

	if err := v.decode(seek); err != nil {
		v.err, v.failed = err, true
		v.movie = movie{}
		v.image.Frame = nil
		v.setState(Error)

		return
	}

	v.loaded = true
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

func (v *Player) prepare() bool {
	if v.state == Loading || v.seeking && !v.failed {
		v.step(true)

		if v.seeking {
			return !v.failed
		}
	}

	if v.state != Playing {
		return false
	}

	if v.due.IsZero() {
		v.due = time.Now().Add(v.frameInterval())
	}

	v.image.Deadline = v.due

	return false
}

func (v *Player) frameInterval() time.Duration {
	return time.Duration(float64(v.delay) / v.rate)
}

func (v *Player) advance(now time.Time) {
	if d := v.image.Deadline; d.IsZero() || now.Before(d) {
		return
	}

	v.image.Deadline = time.Time{}
	v.step(false)

	if !v.due.IsZero() {
		if now.Sub(v.due) > 250*time.Millisecond {
			v.due = now
		}

		v.due = v.due.Add(v.frameInterval())
	}

	v.image.Invalidate()
}

func (v *Player) changed() {
	if v == nil || v.failed {
		return
	}

	if v.loaded {
		v.updateState()
	} else if !v.seeking {
		v.step(true)
	}

	if v.state != Playing || v.due.IsZero() {
		v.image.Deadline = time.Time{}
	}

	v.image.Invalidate()
}

func (v *Player) setState(state int) {
	if v == nil || v.state == state {
		return
	}

	v.state = state
	if v.listener != nil {
		v.listener(v, state)
	}
}
