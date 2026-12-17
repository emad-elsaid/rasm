// SPDX-License-Identifier: GPL-3.0-or-later

package media

import (
	"io/fs"

	"github.com/emad-elsaid/bui-go/kit"
)

// fitNames is the upstream object-fit strings to kit's BK_FIT_*.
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
	kit.Opts
	FS    fs.FS
	Fit   string // fill, contain (default), cover, none, scale-down
	Frame *int   // nil plays animations; n holds frame n
}

// NewImageWith is an image file fitted into its rect; the kit decodes at the drawn size and keeps animated files moving.
func NewImageWith(src string, o ImageOpts) *Image {
	widget := NewImage()
	o.Apply(widget)
	widget.SetImageSourceFS(o.FS, src, fitIndex(o.Fit))
	widget.SetHeldFrame(o.Frame)

	return widget
}

// SetSource changes the path, keeping the filesystem and fit.
func (n *Image) SetSource(src string) {
	if n != nil {
		n.SetImageSourceFS(n.ImageFS(), src, n.ImageFit)
	}
}

// HeldFrame returns the zero-based frame, or nil while an animation plays.
func (n *Image) HeldFrame() *int {
	if n == nil || n.ImageFrame == 0 {
		return nil
	}
	f := n.ImageFrame - 1

	return &f
}

// SetHeldFrame holds a zero-based frame or resumes animation for nil or negative values.
func (n *Image) SetHeldFrame(frame *int) {
	if n == nil {
		return
	}
	index := 0
	if frame != nil && *frame >= 0 {
		index = *frame + 1
	}
	n.SetImageFrame(index)
}

// videoMeta retains playback options even when no source is available.
type videoMeta struct {
	autoplay     bool
	loop         bool
	muted        bool
	volume       float64
	audioEffects bool
	controls     bool
	poster       string
}

// VideoOpts is Video.
type VideoOpts struct {
	kit.Opts
	FS           fs.FS
	Autoplay     *bool // nil plays, upstream's default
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

// NewVideoWith plays H.264 MP4 sources with optional transport controls.
func NewVideoWith(src string, o VideoOpts) *Video {
	widget := NewVideo()
	o.Apply(widget)
	volume := 1.0
	if o.Volume != nil {
		volume = *o.Volume
	}
	autoplay := true
	if o.Autoplay != nil {
		autoplay = *o.Autoplay
	}
	meta := videoMeta{
		autoplay: autoplay, loop: o.Loop, muted: o.Muted, volume: volume,
		audioEffects: o.AudioEffects, controls: o.Controls, poster: o.Poster,
	}
	player := kit.NewVideoFS(o.FS, src)
	if player != nil {
		meta.configure(player, o)
	}
	widget.SetVideo(player, fitIndex(o.Fit))
	widget.meta = meta

	return widget
}

func (meta *videoMeta) configure(player *kit.Video, o VideoOpts) {
	if o.OnState != nil || o.OnEnded != nil {
		player.SetListener(func(_ *kit.Video, state int, _ any) {
			if o.OnState != nil {
				o.OnState(state)
			}
			if state == kit.VideoEnded && o.OnEnded != nil {
				o.OnEnded()
			}
		}, nil)
	}
	if !meta.autoplay {
		player.Pause()
	}
	player.SetLoop(meta.loop)
	player.SetMuted(meta.muted)
	player.SetVolume(meta.volume)
	player.SetAudioEffects(meta.audioEffects)
	player.SetControls(meta.controls)
	if meta.poster != "" {
		player.SetPoster(meta.poster)
	}
}

// Controls reports whether transport controls were requested.
func (v *Video) Controls() bool {
	return v != nil && v.meta.controls
}

// Loop reports whether looping was requested.
func (v *Video) Loop() bool {
	return v != nil && v.meta.loop
}

// Poster returns the configured poster path.
func (v *Video) Poster() string {
	if v == nil {
		return ""
	}

	return v.meta.poster
}

// Fit returns the object-fit name used for drawing.
func (v *Video) Fit() string {
	if v == nil {
		return "contain"
	}

	return fitName(v.ImageFit)
}

// Autoplay reports whether playback was requested on open.
func (v *Video) Autoplay() bool {
	return v != nil && v.meta.autoplay
}

// AudioEffects reports whether audio effects were requested.
func (v *Video) AudioEffects() bool {
	return v != nil && v.meta.audioEffects
}
