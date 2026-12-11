// Image and Video: the Python binding's image and video components over
// kit's image cache (image.go) and API-only video player (media.go).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package media

import (
	"github.com/emad-elsaid/bui-go/kit"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/image"
	_ "github.com/emad-elsaid/bui-go/kit/widgets/video"
	. "github.com/emad-elsaid/bui-go/ui/core"
)

// fitNames is the Python binding's object-fit strings to kit's BK_FIT_*.
var fitNames = map[string]int{
	"fill":       kit.FitFill,
	"contain":    kit.FitContain,
	"cover":      kit.FitCover,
	"none":       kit.FitNone,
	"scale-down": kit.FitScaleDown,
}

func fitIndex(name string) int {
	if fit, ok := fitNames[name]; ok {
		return fit
	}
	return kit.FitContain
}

func fitName(index int) string {
	for name, fit := range fitNames {
		if fit == index {
			return name
		}
	}
	return "contain"
}

// ImageOpts is Image.
type ImageOpts struct {
	Opts
	Fit   string // fill, contain (default), cover, none, scale-down
	Frame *int   // nil plays animations; n holds frame n
}

// Image is an image file fitted into its rect; the kit decodes at the
// drawn size and keeps animated files moving.
func Image(src string, o ImageOpts) *kit.Node {
	n := newNode(o.Opts, "image")
	o.Opts.Apply(n)
	kit.SetNodeImageSource(n, src, fitIndex(o.Fit))
	SetImageFrame(n, o.Frame)
	return n
}

// SetImageSource changes the source, keeping the current fit.
func SetImageSource(n *kit.Node, src string) {
	if n != nil {
		kit.SetNodeImageSource(n, src, n.ImageFit)
	}
}

// ImageFrame is the held frame, or nil while an animation plays.
func ImageFrame(n *kit.Node) *int {
	if n == nil || n.ImageFrame == 0 {
		return nil
	}
	f := n.ImageFrame - 1
	return &f
}

// SetImageFrame holds frame (nil plays), as Python's Image.frame setter.
func SetImageFrame(n *kit.Node, frame *int) {
	if n == nil {
		return
	}
	if frame == nil || *frame < 0 {
		kit.SetNodeImageFrame(n, 0)
		return
	}
	kit.SetNodeImageFrame(n, *frame+1)
}

// ImageSize is the source's intrinsic size once its header is read.
func ImageSize(n *kit.Node) (w, h int, ok bool) {
	if n == nil {
		return 0, 0, false
	}
	return kit.NodeImageSize(n)
}

// videoMeta is what the kit does not get back from a node's Image slot:
// the player and the control values, for the facade's accessors.
type videoMeta struct {
	player       *kit.Video
	autoplay     bool
	loop         bool
	muted        bool
	volume       float64
	audioEffects bool
	controls     bool
	poster       string
	fit          string
}

// VideoOpts is Video.
type VideoOpts struct {
	Opts
	Autoplay     *bool // nil plays, Python's default
	Loop         bool
	Muted        bool
	Volume       *float64 // nil is 1
	AudioEffects bool
	Controls     bool
	Poster       string
	Fit          string // fill, contain (default), cover, none, scale-down
	OnState      func(state int)
	OnEnded      func()
}

// Video is a video player and its controls. This build has no decoder,
// so the player reports kit.VideoError and draws no frames.
func Video(src string, o VideoOpts) *kit.Node {
	n := newNode(o.Opts, "video")
	o.Opts.Apply(n)
	volume := 1.0
	if o.Volume != nil {
		volume = *o.Volume
	}
	autoplay := true
	if o.Autoplay != nil {
		autoplay = *o.Autoplay
	}
	meta := &videoMeta{
		autoplay: autoplay, loop: o.Loop, muted: o.Muted, volume: volume,
		audioEffects: o.AudioEffects, controls: o.Controls, poster: o.Poster,
		fit: fitName(fitIndex(o.Fit)), player: kit.NewVideo(src),
	}
	if meta.player != nil {
		if o.OnState != nil || o.OnEnded != nil {
			kit.VideoSetListener(meta.player, func(_ *kit.Video, state int, _ any) {
				if o.OnState != nil {
					o.OnState(state)
				}
				if state == kit.VideoEnded && o.OnEnded != nil {
					o.OnEnded()
				}
			}, nil)
		}
		// the first control request is the failed load; report it
		kit.VideoSetLoop(meta.player, meta.loop)
		kit.VideoSetMuted(meta.player, meta.muted)
		kit.VideoSetVolume(meta.player, meta.volume)
		kit.VideoSetAudioEffects(meta.player, meta.audioEffects)
		kit.VideoSetControls(meta.player, meta.controls)
		if meta.poster != "" {
			kit.VideoSetPoster(meta.player, meta.poster)
		}
		if !autoplay {
			kit.VideoPause(meta.player)
		}
	}
	kit.SetNodeVideo(n, meta.player, fitIndex(o.Fit))
	setVideoMeta(n, meta)
	return n
}

func setVideoMeta(n *kit.Node, m *videoMeta) {
	if n == nil {
		return
	}
	setLeaf(n, &leafState{video: m})
}

func metaOf(n *kit.Node) *videoMeta {
	if s := leafOf(n); s != nil {
		return s.video
	}
	return nil
}

// VideoPlayer is the node's player, or nil without a source.
func VideoPlayer(n *kit.Node) *kit.Video {
	if m := metaOf(n); m != nil {
		return m.player
	}
	return nil
}

// VideoState is the player's state (kit.VideoLoading/Playing/Paused/
// Ended/Error); an absent player is VideoError.
func VideoState(n *kit.Node) int { return kit.VideoState(VideoPlayer(n)) }

// VideoControls reports whether the player draws its controls.
func VideoControls(n *kit.Node) bool { return metaOf(n) != nil && metaOf(n).controls }

// VideoLoop reports the loop option.
func VideoLoop(n *kit.Node) bool { return metaOf(n) != nil && metaOf(n).loop }

// VideoMuted reports the player's mute state.
func VideoMuted(n *kit.Node) bool {
	if p := VideoPlayer(n); p != nil {
		return kit.VideoMuted(p)
	}
	return false
}

// VideoVolume is the player's volume (0..1).
func VideoVolume(n *kit.Node) float64 { return kit.VideoVolume(VideoPlayer(n)) }

// VideoPoster is the poster path.
func VideoPoster(n *kit.Node) string {
	if m := metaOf(n); m != nil {
		return m.poster
	}
	return ""
}

// VideoFit is the object-fit name the node draws with.
func VideoFit(n *kit.Node) string {
	if m := metaOf(n); m != nil {
		return m.fit
	}
	if n == nil {
		return "contain"
	}
	return fitName(n.ImageFit)
}

// VideoAutoplay reports whether the component asked to play on open.
func VideoAutoplay(n *kit.Node) bool { return metaOf(n) != nil && metaOf(n).autoplay }

// VideoAudioEffects reports the audio-effects option.
func VideoAudioEffects(n *kit.Node) bool {
	return metaOf(n) != nil && metaOf(n).audioEffects
}

// VideoPlay asks the player to play; unsupported builds stay in Error.
func VideoPlay(n *kit.Node) { kit.VideoPlay(VideoPlayer(n)) }

// VideoPause asks the player to pause.
func VideoPause(n *kit.Node) { kit.VideoPause(VideoPlayer(n)) }

// VideoSeek asks the player to seek, clamped by its duration.
func VideoSeek(n *kit.Node, seconds float64) { kit.VideoSeek(VideoPlayer(n), seconds) }
