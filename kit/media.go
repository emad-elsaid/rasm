// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"errors"
	"io/fs"
	"math"
	"sync"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/gpu/imbuf"
)

// Video playback states.
const (
	VideoLoading = iota
	VideoPlaying
	VideoPaused
	VideoEnded
	VideoError
)

// Sound playback states.
const (
	SoundLoading = iota
	SoundPlaying
	SoundPaused
	SoundEnded
	SoundError
	SoundNoOutput
)

var (
	// ErrVideoUnsupported indicates a video the decoder cannot handle.
	ErrVideoUnsupported = errors.New("bui: unsupported video")
	// ErrSoundUnsupported indicates that this build lacks audio output.
	ErrSoundUnsupported = errors.New("bui: no audio output in this build")
)

// Video is a player owned by one UI goroutine, like the nodes displaying it.
type Video struct {
	movie
	FrameBudget int // RGBA bytes per decoded frame, set before loading; zero uses 64 MiB.
	texture     int
	texKey      uint64
	err         error
	source      string
	fsys        fs.FS
	poster      imageFile
	viewMu      sync.Mutex
	caches      map[*ImageCache]struct{}
	loaded      bool
	failed      bool
	paused      bool
	finished    bool
	seeking     bool
	loop        bool
	controls    bool
	muted       bool
	effects     bool
	scrubbing   bool
	resume      bool

	pts      time.Duration
	duration time.Duration
	seekT    time.Duration
	rate     float64
	volume   float64

	state    int
	listener func(*Video, int, any)
	data     any
}

// NewVideo starts in VideoLoading and returns nil for an empty source.
func NewVideo(src string) *Video {
	return NewVideoFS(nil, src)
}

// NewVideoFS reads the video and its poster from fsys, or disk if nil.
func NewVideoFS(fsys fs.FS, src string) *Video {
	if src == "" {
		return nil
	}

	return &Video{
		source: src,
		fsys:   fsys,
		rate:   1,
		volume: 1,
		state:  VideoLoading,
	}
}

// VideoBackends lists the available video decoders and formats.
func VideoBackends() string {
	return "govid (MP4/H.264)"
}

// VideoSupported reports whether a video decoder is available.
func VideoSupported() bool {
	return VideoBackends() != ""
}

// Err returns the error that prevented playback, if any.
func (v *Video) Err() error {
	if v != nil {
		return v.err
	}

	return nil
}

// Play resumes playback or restarts a finished video.
func (v *Video) Play() {
	if v == nil {
		return
	}
	if v.state == VideoEnded {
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
func (v *Video) Pause() {
	if v == nil {
		return
	}
	v.paused = true
	v.changed()
}

// Seek requests a position, clamped to the duration when known.
func (v *Video) Seek(t time.Duration) {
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
func (v *Video) SetRate(rate float64) {
	if v == nil || !(rate > 0) || math.IsInf(rate, 0) {
		return
	}
	v.rate = ClampD(rate, 1.0/16.0, 16.0)
}

// SetLoop controls whether playback repeats at the end.
func (v *Video) SetLoop(loop bool) {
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
func (v *Video) SetPoster(src string) {
	if v != nil {
		v.poster = newImageFile(v.fsys, src)
		v.damage()
	}
}

// SetControls sets the visibility of the playback controls.
func (v *Video) SetControls(on bool) {
	if v == nil {
		return
	}
	v.controls = on
	v.changed()
}

// State returns the playback state or VideoError for a nil player.
func (v *Video) State() int {
	if v == nil {
		return VideoError
	}

	return v.state
}

// Time returns the displayed frame time or pending seek position.
func (v *Video) Time() time.Duration {
	if v == nil {
		return 0
	}
	if v.seeking {
		return v.seekT
	}

	return v.pts
}

// Duration returns the video length or zero if unknown.
func (v *Video) Duration() time.Duration {
	if v == nil {
		return 0
	}

	return v.duration
}

// Size returns the frame dimensions or the poster size before playback.
func (v *Video) Size() (int, int, bool) {
	return v.frameSize(imageCache)
}

// SetMuted controls muting independently of the volume level.
func (v *Video) SetMuted(muted bool) {
	if v == nil {
		return
	}
	v.muted = muted
	v.changed()
}

// Muted reports whether the player is muted regardless of volume.
func (v *Video) Muted() bool {
	return v != nil && v.muted
}

// SetAudioEffects records whether playback should use audio effects.
func (v *Video) SetAudioEffects(on bool) {
	if v != nil {
		v.effects = on
	}
}

// AudioEffects reports whether audio effects were requested.
func (v *Video) AudioEffects() bool {
	return v != nil && v.effects
}

// SetVolume clamps the playback volume to [0, 1].
func (v *Video) SetVolume(volume float64) {
	if v == nil || math.IsNaN(volume) || math.IsInf(volume, 0) {
		return
	}
	v.volume = float64(ClampF(float32(volume), 0, 1))
}

// Volume returns the gain from 0 to 1 before muting.
func (v *Video) Volume() float64 {
	if v == nil {
		return 0
	}

	return v.volume
}

// HasAudio reports whether playback includes audio; this decoder is video-only.
func (v *Video) HasAudio() bool {
	return false
}

// SetListener registers a callback for playback state changes.
func (v *Video) SetListener(fn func(*Video, int, any), data any) {
	if v != nil {
		v.listener = fn
		v.data = data
	}
}

// Texture uploads the current frame, reusing a matching texture.
func (v *Video) Texture(tex, maxW, maxH int) int {
	if v == nil {
		return 0
	}
	v.advance(Now())
	ib := v.draw()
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
	if tex != 0 && tex == v.texture && v.texKey == ib.Key {
		if tw, th, ok := gpu.TextureSize(tex); ok && tw == w && th == h {
			return tex
		}
	}
	if w != ib.X || h != ib.Y {
		ib = imbuf.Finish(ib, &plan)
	}
	if !ib.TextureUpdate(0, tex) {
		if tex > 0 {
			gpu.TextureFree(tex)
		}
		tex = ib.Texture(0)
	}
	v.texture, v.texKey = tex, v.frame.Key

	return tex
}

// VideoData lets a widget display a borrowed video player in its image slot.
type VideoData struct {
	ImageData
}

// SetVideo attaches a borrowed player and sets how its frames fit the widget.
func (n *VideoData) SetVideo(v *Video, fit int) {
	if n == nil {
		return
	}
	if v == nil {
		n.ref = nil
	} else {
		n.ref = &imageRef{kind: imageRefVideo, video: v}
	}
	n.ImageFit = fit
	Relayout(n.owner)
	Invalidate(n.owner)
}

// Video is the player a node borrows, if any.
func (n *VideoData) Video() *Video {
	if n == nil || n.ref == nil || n.ref.kind != imageRefVideo {
		return nil
	}

	return n.ref.video
}

// ControlsOn reports whether playback controls are enabled.
func (v *Video) ControlsOn() bool {
	return v != nil && v.controls
}

// Scrubbing reports whether a seek drag is active and playback should resume afterward.
func (v *Video) Scrubbing() (scrubbing, resume bool) {
	if v == nil {
		return false, false
	}

	return v.scrubbing, v.resume
}

// SetScrubbing records the seek drag state and whether to resume playback on release.
func (v *Video) SetScrubbing(scrubbing, resume bool) {
	if v != nil {
		v.scrubbing = scrubbing
		v.resume = resume
	}
}

func (v *Video) frameSize(c *ImageCache) (int, int, bool) {
	if v == nil {
		return 0, 0, false
	}
	if v.frame != nil {
		return v.frame.X, v.frame.Y, true
	}
	if v.poster.path != "" {
		if info, ok := c.probe(v.poster.resolve(c)); ok {
			return info.Width, info.Height, true
		}
	}

	return 0, 0, false
}

func (v *Video) changed() {
	if v == nil || v.failed {
		return
	}
	if !v.loaded || v.seeking {
		v.step(true)
	} else {
		v.updateState()
	}
	v.damage()
}

func (v *Video) setState(state int) {
	if v == nil || v.state == state {
		return
	}
	v.state = state
	if v.listener != nil {
		v.listener(v, state, v.data)
	}
}

// Sound represents one audio track on the default output.
type Sound struct {
	source   string
	volume   float64
	at       time.Duration
	playing  bool
	ended    bool
	failed   bool
	duration time.Duration
}

// NewSound returns nil for an empty source and a player in SoundError otherwise.
func NewSound(src string) *Sound {
	if src == "" {
		return nil
	}

	return &Sound{source: src, volume: 1, playing: true, failed: true}
}

// SoundSupported reports whether an audio output backend exists.
func SoundSupported() bool {
	return false
}

// Err is the unsupported error for a sound in SoundError, else nil.
func (s *Sound) Err() error {
	if s != nil && s.failed {
		return ErrSoundUnsupported
	}

	return nil
}

// Play resumes playback or restarts a finished sound.
func (s *Sound) Play() {
	if s == nil {
		return
	}
	if s.ended {
		s.at = 0
		s.ended = false
	}
	s.playing = true
}

// Pause stops playback at the current position.
func (s *Sound) Pause() {
	if s == nil || !s.playing {
		return
	}
	s.at = s.Time()
	s.playing = false
}

// Seek moves to a position, clamped to the known track bounds.
func (s *Sound) Seek(t time.Duration) {
	if s == nil {
		return
	}
	if s.duration > 0 {
		t = min(t, s.duration)
	}
	s.at = max(0, t)
	s.ended = false
}

// SetVolume clamps the gain to [0, 1] and treats NaN as silence.
func (s *Sound) SetVolume(volume float64) {
	if s == nil {
		return
	}

	g := float32(volume)
	switch {
	case !(g > 0):
		g = 0
	case g > 1:
		g = 1
	}
	s.volume = float64(g)
}

// Volume returns the playback gain from 0 to 1.
func (s *Sound) Volume() float64 {
	if s == nil {
		return 0
	}

	return s.volume
}

// State returns the playback state or SoundError for a nil player.
func (s *Sound) State() int {
	if s == nil || s.failed {
		return SoundError
	}
	if s.ended {
		return SoundEnded
	}
	if !s.playing {
		return SoundPaused
	}

	return SoundPlaying
}

// Time returns the playback position.
func (s *Sound) Time() time.Duration {
	if s == nil {
		return 0
	}
	if s.ended {
		if s.duration > 0 {
			return s.duration
		}

		return s.at
	}

	return s.at
}

// Duration returns the track length, or zero if unknown.
func (s *Sound) Duration() time.Duration {
	if s == nil {
		return 0
	}

	return s.duration
}
