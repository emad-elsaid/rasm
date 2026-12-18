// SPDX-License-Identifier: GPL-3.0-or-later

// Package video plays videos with optional transport controls.
package video

import (
	"strconv"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/objectfit"
)

// Video shows video frames with optional playback controls.
type Video struct {
	kit.Base
	kit.VideoData
	meta videoMeta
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

// New plays H.264 MP4 sources with optional transport controls.
func New(src string, o Opt) *Video {
	widget := &Video{}
	kit.InitBase(widget, &widget.VideoData)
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
	widget.SetVideo(player, objectfit.Index(o.Fit))
	widget.meta = meta

	return widget
}

func (meta *videoMeta) configure(player *kit.Video, o Opt) {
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
func (w *Video) Measure(rd *kit.Renderer) (int, int) {
	if w, h, ok := w.ImageSize(); ok {
		return w, h
	}

	return kit.IRound(300 * rd.Px()), kit.IRound(150 * rd.Px())
}

func videoControlsRects(n *Video) (button, scrub, sound kit.Rect, ok bool) {
	v := n.Video()
	rd := kit.RendererOf(n)
	uu, pad := rd.Unit(), max(2, rd.Unit()/5)
	if v == nil || !v.ControlsOn() || n.H < uu+2*pad || n.W < 3*uu {
		return button, scrub, sound, false
	}

	y := n.Y + n.H - uu - pad
	sw := 0
	if v.HasAudio() && n.W >= 4*uu {
		sw = uu + pad
	}

	button = kit.R(n.X+pad, y, uu, uu)
	scrub = kit.R(n.X+2*pad+uu, y, n.W-3*pad-uu-sw, uu)
	sound = kit.R(n.X+n.W-pad-uu, y, 0, uu)
	if sw != 0 {
		sound = kit.R(n.X+n.W-pad-uu, y, uu, uu)
	}

	return button, scrub, sound, true
}

func videoFormatTime(t time.Duration) string {
	s := max(0, int(t/time.Second))
	sec := s % 60
	if sec < 10 {
		return strconv.Itoa(s/60) + ":0" + strconv.Itoa(sec)
	}

	return strconv.Itoa(s/60) + ":" + strconv.Itoa(sec)
}

// Draw paints the video frame and any visible playback controls.
func (video *Video) Draw(rd *kit.Renderer) {
	box := [4]float32{float32(video.X), float32(video.Y), float32(video.W), float32(video.H)}
	rd.DrawNodeImageFit(&video.Base, video.ImageFit, 0, box, kit.AlphaOr(video, 1, 0.5))
	rb, rs, ra, ok := videoControlsRects(video)
	if !ok {
		return
	}
	v := video.Video()
	state := v.State()
	st := 0
	if !video.Enabled() {
		st = kit.STDisabled
	}
	col := kit.WidgetState(&rd.Theme.Regular, st)
	rd.WidgetBut(&col, rb, 0, kit.CnrAll)
	scrubbing, resume := v.Scrubbing()
	playing := state == kit.VideoPlaying || (scrubbing && resume)
	name := "PLAY"
	if playing {
		name = "PAUSE"
	}
	rd.Icon(kit.IconsLookup(name), float32(rb.Xmin)+float32(rb.W())*0.5,
		float32(rb.Ymin)+float32(rb.H())*0.5, &col.Text, 1, 0)
	dur, t := v.Duration(), v.Time()
	sel := 0
	if scrubbing {
		sel = kit.STSelect
	}
	col = kit.WidgetState(&rd.Theme.Numslider, sel)
	factor := float32(0)
	if dur > 0 {
		factor = float32(kit.ClampD(float64(t)/float64(dur), 0, 1))
	}
	rd.WidgetNumslider(&col, &rs, 0, kit.CnrAll, factor)
	rd.TextIn(rs, videoFormatTime(t)+" / "+videoFormatTime(dur), col.Text, kit.AlignCenter, false)
	if ra.W() > 0 {
		col = kit.WidgetState(&rd.Theme.Regular, st)
		rd.WidgetBut(&col, ra, 0, kit.CnrAll)
		icon := "PLAY_SOUND"
		if v.Muted() {
			icon = "MUTE_IPO_ON"
		}
		rd.Icon(kit.IconsLookup(icon), float32(ra.Xmin)+float32(ra.W())*0.5,
			float32(ra.Ymin)+float32(ra.H())*0.5, &col.Text, 1, 0)
	}
}

func videoScrubTo(n *Video, x int) {
	_, rs, _, ok := videoControlsRects(n)
	v := n.Video()
	dur := v.Duration()
	if ok && dur > 0 {
		f := float64(x-rs.Xmin) / float64(max(1, rs.W()))
		v.Seek(time.Duration(kit.ClampD(f, 0, 1) * float64(dur)))
	}
}

// Press handles play, pause, seek and mute on enabled controls.
func (n *Video) Press(e *kit.InputEvent) int {
	v := n.Video()
	rb, rs, ra, ok := videoControlsRects(n)
	if v == nil || !ok || !n.Enabled() {
		return 0
	}
	if ra.W() > 0 && ra.Inside(e.X, e.Y) {
		v.SetMuted(!v.Muted())

		return 1
	}
	if rb.Inside(e.X, e.Y) {
		if v.State() == kit.VideoPlaying {
			v.Pause()
		} else {
			v.Play()
		}

		return 1
	}
	if rs.Inside(e.X, e.Y) {
		v.SetScrubbing(true, v.State() == kit.VideoPlaying)
		v.Pause()
		videoScrubTo(n, e.X)

		return 1
	}

	return 0
}

// Drag seeks to the pointer position while scrubbing.
func (n *Video) Drag(e *kit.InputEvent) int {
	v := n.Video()
	if scrubbing, _ := v.Scrubbing(); v != nil && scrubbing {
		videoScrubTo(n, e.X)
	}

	return 1
}

// Release ends scrubbing and resumes playback if it was playing before the drag.
func (n *Video) Release(_ *kit.InputEvent) int {
	v := n.Video()
	if scrubbing, resume := v.Scrubbing(); v != nil && scrubbing {
		v.SetScrubbing(false, resume)
		if resume {
			v.Play()
		}
	}

	return 1
}

// Key toggles playback on Space when controls are shown.
func (n *Video) Key(e *kit.InputEvent) int {
	v := n.Video()
	if v == nil || !v.ControlsOn() || !kit.KeysymIs(e.Keysym, "space") {
		return 0
	}
	if v.State() == kit.VideoPlaying {
		v.Pause()
	} else {
		v.Play()
	}

	return 1
}

// WidgetInfo exposes the player as interactive video content.
func (*Video) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "video", A11yRole: kit.RoleVideo, Flags: kit.ClsInteractive}
}
