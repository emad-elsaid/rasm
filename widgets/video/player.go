// SPDX-License-Identifier: GPL-3.0-or-later

package video

import (
	"io"
	"io/fs"
	"math"
	"time"
	"weak"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf"
)

// Playback states.
const (
	Loading = iota
	Playing
	Paused
	Ended
	Error
)

type sentinel string

func (e sentinel) Error() string {
	return string(e)
}

// ErrUnsupported indicates a video the decoder cannot handle.
const ErrUnsupported sentinel = "rasm: unsupported video"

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
	muted       bool
	effects     bool

	pts      time.Duration
	duration time.Duration
	seekT    time.Duration
	rate     float64
	volume   float64

	state    int
	listener func(*Player, int, any)
	data     any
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
		volume: 1,
		state:  Loading,
	}
}

// Backends lists the available video decoders and formats.
func Backends() string {
	return "govid (MP4/H.264)"
}

// Supported reports whether a video decoder is available.
func Supported() bool {
	return Backends() != ""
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
		v.due = 0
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

// Seek requests a position, clamped to the duration when known.
func (v *Player) Seek(t time.Duration) {
	if v == nil {
		return
	}

	if v.duration > 0 {
		t = min(t, v.duration)
	}

	v.seekT = max(0, t)
	v.seeking = true
	v.finished = false
	v.changed()
}

// SetRate clamps positive finite playback speeds to [1/16, 16].
func (v *Player) SetRate(rate float64) {
	if v == nil || !(rate > 0) || math.IsInf(rate, 0) {
		return
	}

	v.rate = rasm.ClampD(rate, 1.0/16.0, 16.0)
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
func (v *Player) Size() (int, int, bool) {
	if v == nil {
		return 0, 0, false
	}

	return v.image.Size()
}

// SetMuted controls muting independently of the volume level.
func (v *Player) SetMuted(muted bool) {
	if v == nil {
		return
	}

	v.muted = muted
	v.changed()
}

// Muted reports whether the player is muted regardless of volume.
func (v *Player) Muted() bool {
	return v != nil && v.muted
}

// SetAudioEffects records whether playback should use audio effects.
func (v *Player) SetAudioEffects(on bool) {
	if v != nil {
		v.effects = on
	}
}

// AudioEffects reports whether audio effects were requested.
func (v *Player) AudioEffects() bool {
	return v != nil && v.effects
}

// SetVolume clamps the playback volume to [0, 1].
func (v *Player) SetVolume(volume float64) {
	if v == nil || math.IsNaN(volume) || math.IsInf(volume, 0) {
		return
	}

	v.volume = float64(rasm.ClampF(float32(volume), 0, 1))
}

// Volume returns the gain from 0 to 1 before muting.
func (v *Player) Volume() float64 {
	if v == nil {
		return 0
	}

	return v.volume
}

// HasAudio reports whether playback includes audio; this decoder is video-only.
func (v *Player) HasAudio() bool {
	return false
}

// SetListener registers a callback for playback state changes.
func (v *Player) SetListener(fn func(*Player, int, any), data any) {
	if v != nil {
		v.listener = fn
		v.data = data
	}
}

// Texture uploads the current frame, reusing a matching texture.
func (v *Player) Texture(tex *gpu.Texture, maxW, maxH int) *gpu.Texture {
	if v == nil {
		return nil
	}

	v.advance(rasm.Now())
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

func (v *Player) changed() {
	if v == nil || v.failed {
		return
	}

	if !v.loaded || v.seeking {
		v.step(true)
	} else {
		v.updateState()
	}

	if v.state != Playing || v.due == 0 {
		v.image.Deadline = 0
	}

	v.image.Invalidate()
}

func (v *Player) setState(state int) {
	if v == nil || v.state == state {
		return
	}

	v.state = state
	if v.listener != nil {
		v.listener(v, state, v.data)
	}
}
