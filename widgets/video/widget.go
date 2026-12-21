// SPDX-License-Identifier: GPL-3.0-or-later

// Package video displays video frames from an io.ReadSeeker.
package video

import (
	"io"
	"weak"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/internal/objectfit"
)

// Video displays frames without intercepting playback gestures.
type Video struct {
	rasm.Base
	rasm.ImageData
	player weak.Pointer[Player]
	meta   videoMeta
}

// videoMeta retains playback options even when no source is available.
type videoMeta struct {
	autoplay     bool
	loop         bool
	muted        bool
	volume       float64
	audioEffects bool
	poster       string
}

// New displays a seekable H.264 MP4; keep src open until playback is no longer needed.
func New(src io.ReadSeeker, o Opt) *Video {
	widget := &Video{}
	rasm.InitBase(widget, &widget.ImageData)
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
		audioEffects: o.AudioEffects, poster: o.Poster,
	}
	player := OpenReader(src)

	if player != nil {
		meta.configure(player, o)
	}

	widget.SetVideo(player, objectfit.Index(o.Fit))

	widget.meta = meta

	return widget
}

func (meta *videoMeta) configure(player *Player, o Opt) {
	if o.OnState != nil || o.OnEnded != nil {
		player.SetListener(func(_ *Player, state int, _ any) {
			if o.OnState != nil {
				o.OnState(state)
			}

			if state == Ended && o.OnEnded != nil {
				o.OnEnded()
			}
		}, nil)
	}

	if meta.autoplay {
		player.Play()
	} else {
		player.Pause()
	}

	player.SetLoop(meta.loop)
	player.SetMuted(meta.muted)
	player.SetVolume(meta.volume)
	player.SetAudioEffects(meta.audioEffects)

	if meta.poster != "" {
		player.SetPoster(meta.poster)
	}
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

	return objectfit.Name(v.ImageFit)
}

// Autoplay reports whether playback was requested on open.
func (v *Video) Autoplay() bool {
	return v != nil && v.meta.autoplay
}

// AudioEffects reports whether audio effects were requested.
func (v *Video) AudioEffects() bool {
	return v != nil && v.meta.audioEffects
}

// Measure uses the source size or 300 by 150 pixels if unavailable.
func (w *Video) Measure(rd *rasm.Renderer) (int, int) {
	if w, h, ok := w.ImageSize(); ok {
		return w, h
	}

	return rasm.IRound(300 * rd.Px()), rasm.IRound(150 * rd.Px())
}

// Draw paints only the current frame or poster inside the widget bounds.
func (w *Video) Draw(rd *rasm.Renderer) {
	box := [4]float32{float32(w.X), float32(w.Y), float32(w.W), float32(w.H)}
	rd.DrawNodeImageFit(&w.Base, w.ImageFit, 0, box, rasm.AlphaOr(w, 1, 0.5))
}

// WidgetInfo identifies a passive video surface.
func (*Video) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "video", A11yRole: rasm.RoleVideo}
}
