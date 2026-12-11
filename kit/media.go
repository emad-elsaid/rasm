// Video and sound: API-only state machines; no decoder or audio device.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"errors"
	"math"
)

// Video states, BK_VIDEO_*.
const (
	VideoLoading = iota
	VideoPlaying
	VideoPaused
	VideoEnded
	VideoError
)

// Sound states, BK_SOUND_*.
const (
	SoundLoading = iota
	SoundPlaying
	SoundPaused
	SoundEnded
	SoundError
	SoundNoOutput
)

var (
	// ErrVideoUnsupported: no platform video decoder in this build.
	ErrVideoUnsupported = errors.New("bui: no video decoder in this build")
	// ErrSoundUnsupported: no platform audio output in this build.
	ErrSoundUnsupported = errors.New("bui: no audio output in this build")
)

// Video is BKVideo: one player, its clock and its controls.
type Video struct {
	source    string
	poster    string
	loaded    bool
	failed    bool
	paused    bool
	finished  bool
	seeking   bool
	loop      bool
	controls  bool
	muted     bool
	effects   bool
	scrubbing bool
	resume    bool

	pts      float64
	dur      float64
	duration float64
	seekT    float64
	rate     float64
	volume   float64

	state    int
	listener func(*Video, int, any)
	data     any
}

// NewVideo is BK_video_new: nil for an empty source, otherwise VideoLoading.
func NewVideo(src string) *Video {
	if src == "" {
		return nil
	}
	return &Video{
		source: src,
		rate:   1,
		volume: 1,
		state:  VideoLoading,
	}
}

// VideoBackends is BK_video_backends: none are compiled in.
func VideoBackends() string { return "" }

// VideoSupported reports whether a video decoder exists (BK_video_backends non-empty).
func VideoSupported() bool { return VideoBackends() != "" }

// Err is the unsupported error for a player in VideoError, else nil.
func (v *Video) Err() error {
	if v != nil && v.state == VideoError {
		return ErrVideoUnsupported
	}
	return nil
}

// videoAttempt is the C's first load request: no decoder, so it fails.
func videoAttempt(v *Video) {
	if v == nil || v.loaded || v.failed {
		return
	}
	v.failed = true
	v.setState(VideoError)
}

// videoChanged is the C's Changed(): a control asked for a frame.
func videoChanged(v *Video) { videoAttempt(v) }

func (v *Video) setState(state int) {
	if v == nil || v.state == state {
		return
	}
	v.state = state
	if v.listener != nil {
		v.listener(v, state, v.data)
	}
}

// VideoPlay is BK_video_play: an ended video starts over.
func VideoPlay(v *Video) {
	if v == nil {
		return
	}
	if v.state == VideoEnded {
		v.seeking = true
		v.seekT = 0
		v.finished = false
	}
	v.paused = false
	videoChanged(v)
}

// VideoPause is BK_video_pause.
func VideoPause(v *Video) {
	if v == nil {
		return
	}
	v.paused = true
	videoChanged(v)
}

// VideoSeek is BK_video_seek: clamped to the duration when it is known.
func VideoSeek(v *Video, seconds float64) {
	if v == nil || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return
	}
	t := seconds
	if v.duration > 0 && t > v.duration {
		t = v.duration
	}
	if t < 0 {
		t = 0
	}
	v.seekT = t
	v.seeking = true
	v.finished = false
	videoChanged(v)
}

// VideoSetRate is BK_video_set_rate: 1/16 .. 16.
func VideoSetRate(v *Video, rate float64) {
	if v == nil || !(rate > 0) || math.IsInf(rate, 0) {
		return
	}
	v.rate = ClampD(rate, 1.0/16.0, 16.0)
}

// VideoSetLoop is BK_video_set_loop.
func VideoSetLoop(v *Video, loop bool) {
	if v == nil {
		return
	}
	v.loop = loop
	videoChanged(v)
}

// VideoSetPoster is BK_video_set_poster: stored, never decoded here.
func VideoSetPoster(v *Video, src string) {
	if v != nil {
		v.poster = src
	}
}

// VideoSetControls is BK_video_set_controls.
func VideoSetControls(v *Video, on bool) {
	if v == nil {
		return
	}
	v.controls = on
	videoChanged(v)
}

// VideoState is BK_video_state. nil is VideoError.
func VideoState(v *Video) int {
	if v == nil {
		return VideoError
	}
	return v.state
}

// VideoTime is BK_video_time: the shown frame, or the seek's time.
func VideoTime(v *Video) float64 {
	if v == nil {
		return 0
	}
	if v.seeking {
		return v.seekT
	}
	return v.pts
}

// VideoDuration is BK_video_duration: 0 until loaded or unknown.
func VideoDuration(v *Video) float64 {
	if v == nil {
		return 0
	}
	return v.duration
}

// VideoSize is BK_video_size: intrinsic size, 0 until loaded.
func VideoSize(v *Video) (w, h int, ok bool) {
	return videoSize(v)
}

func videoSize(v *Video) (int, int, bool) {
	if v == nil {
		return 0, 0, false
	}
	// no decoder here: the intrinsic size comes from the poster still
	if v.poster != "" {
		if info, ok := ImageInfo(v.poster); ok {
			return info.Width, info.Height, true
		}
	}
	return 0, 0, false
}

// VideoSetMuted is BK_video_set_muted.
func VideoSetMuted(v *Video, muted bool) {
	if v == nil {
		return
	}
	v.muted = muted
	videoChanged(v)
}

// VideoMuted is BK_video_muted.
func VideoMuted(v *Video) bool { return v != nil && v.muted }

// VideoSetAudioEffects is BK_video_set_audio_effects.
func VideoSetAudioEffects(v *Video, on bool) {
	if v != nil {
		v.effects = on
	}
}

// VideoAudioEffects is BK_video_audio_effects.
func VideoAudioEffects(v *Video) bool { return v != nil && v.effects }

// VideoSetVolume is BK_video_set_volume: clamped to 0 .. 1.
func VideoSetVolume(v *Video, volume float64) {
	if v == nil || math.IsNaN(volume) || math.IsInf(volume, 0) {
		return
	}
	v.volume = float64(ClampF(float32(volume), 0, 1))
}

// VideoVolume is BK_video_volume.
func VideoVolume(v *Video) float64 {
	if v == nil {
		return 0
	}
	return v.volume
}

// VideoHasAudio is BK_video_has_audio: no track is ever decoded here.
func VideoHasAudio(v *Video) bool { return false }

// VideoSetListener is BK_video_set_listener, called on state changes.
func VideoSetListener(v *Video, fn func(*Video, int, any), data any) {
	if v != nil {
		v.listener = fn
		v.data = data
	}
}

// VideoTexture is BK_video_texture: no frame exists, so tex comes back unchanged.
func VideoTexture(v *Video, tex, maxW, maxH int) int {
	if v == nil {
		return 0
	}
	videoChanged(v)
	return tex
}

// SetNodeVideo is BK_node_set_video: the node borrows the player.
func SetNodeVideo(n *Node, v *Video, fit int) {
	if n == nil {
		return
	}
	if v == nil {
		n.Image = nil
	} else {
		n.Image = &imageRef{kind: imageRefVideo, video: v}
	}
	n.ImageFit = fit
	Relayout(n)
	Invalidate(n)
}

// NodeVideo is the player a node borrows, if any.
func NodeVideo(n *Node) *Video {
	r := nodeImageRef(n)
	if r == nil || r.kind != imageRefVideo {
		return nil
	}
	return r.video
}

// VideoControlsOn is the player's controls flag.
func VideoControlsOn(v *Video) bool { return v != nil && v.controls }

// VideoScrubbing is the scrub-drag state: dragging and whether it resumes.
func VideoScrubbing(v *Video) (scrubbing, resume bool) {
	if v == nil {
		return false, false
	}
	return v.scrubbing, v.resume
}

// VideoSetScrubbing starts (resume) or ends a scrub drag.
func VideoSetScrubbing(v *Video, scrubbing, resume bool) {
	if v != nil {
		v.scrubbing = scrubbing
		v.resume = resume
	}
}

// Sound is BKSound: one track on the default output, without a picture.
type Sound struct {
	source   string
	volume   float64
	at       float64
	playing  bool
	ended    bool
	failed   bool
	duration float64
}

// NewSound is BK_sound_new: nil for an empty source, otherwise SoundError.
func NewSound(src string) *Sound {
	if src == "" {
		return nil
	}
	return &Sound{source: src, volume: 1, playing: true, failed: true}
}

// SoundSupported reports whether an audio output backend exists.
func SoundSupported() bool { return false }

// Err is the unsupported error for a sound in SoundError, else nil.
func (s *Sound) Err() error {
	if s != nil && s.failed {
		return ErrSoundUnsupported
	}
	return nil
}

// SoundPlay is BK_sound_play: an ended sound starts over.
func SoundPlay(s *Sound) {
	if s == nil {
		return
	}
	if s.ended {
		s.at = 0
		s.ended = false
	}
	s.playing = true
}

// SoundPause is BK_sound_pause.
func SoundPause(s *Sound) {
	if s == nil || !s.playing {
		return
	}
	s.at = SoundTime(s)
	s.playing = false
}

// SoundSeek is BK_sound_seek: clamped to the duration when it is known.
func SoundSeek(s *Sound, seconds float64) {
	if s == nil || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return
	}
	t := 0.0
	if seconds > 0 { // NaN and negatives go to 0, as the C ternary
		t = seconds
		if s.duration > 0 && seconds > s.duration {
			t = s.duration
		}
	}
	s.at = t
	s.ended = false
}

// SoundSetVolume is BK_sound_set_volume: 0 .. 1, NaN is silence
// (bk_audio_clamp_gain).
func SoundSetVolume(s *Sound, volume float64) {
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

// SoundVolume is BK_sound_volume.
func SoundVolume(s *Sound) float64 {
	if s == nil {
		return 0
	}
	return s.volume
}

// SoundState is BK_sound_state. nil is SoundError.
func SoundState(s *Sound) int {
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

// SoundTime is BK_sound_time.
func SoundTime(s *Sound) float64 {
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

// SoundDuration is BK_sound_duration: 0 until opened or when unknown.
func SoundDuration(s *Sound) float64 {
	if s == nil {
		return 0
	}
	return s.duration
}
