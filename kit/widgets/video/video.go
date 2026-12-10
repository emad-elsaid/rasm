// Video widget plugin: the "video" class and its transport controls.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package video

import (
	"strconv"

	"github.com/emad-elsaid/bui-go/kit"
)

func init() { kit.RegisterClass(videoClass) }

// videoMeasure is video_measure: the source's size, else 300x150.
func videoMeasure(rd *kit.Renderer, n *kit.Node) (int, int) {
	if w, h, ok := kit.NodeImageSize(n); ok {
		return w, h
	}
	return kit.IRound(300 * kit.Px()), kit.IRound(150 * kit.Px())
}

// videoControlsRects is video_controls_rects.
func videoControlsRects(n *kit.Node) (button, scrub, sound kit.Rect, ok bool) {
	v := kit.NodeVideo(n)
	uu, pad := kit.Unit(), max(2, kit.Unit()/5)
	if v == nil || !kit.VideoControlsOn(v) || n.H < uu+2*pad || n.W < 3*uu {
		return button, scrub, sound, false
	}
	y := n.Y + n.H - uu - pad
	sw := 0
	if kit.VideoHasAudio(v) && n.W >= 4*uu {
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

// videoFormatTime is video_format_time.
func videoFormatTime(t float64) string {
	s := max(0, int(t))
	sec := s % 60
	if sec < 10 {
		return strconv.Itoa(s/60) + ":0" + strconv.Itoa(sec)
	}
	return strconv.Itoa(s/60) + ":" + strconv.Itoa(sec)
}

// videoDraw is video_draw.
func videoDraw(rd *kit.Renderer, n *kit.Node) {
	box := [4]float32{float32(n.X), float32(n.Y), float32(n.W), float32(n.H)}
	rd.DrawNodeImageFit(n, n.ImageFit, 0, box, kit.AlphaOr(n, 1, 0.5))
	rb, rs, ra, ok := videoControlsRects(n)
	if !ok {
		return
	}
	v := kit.NodeVideo(n)
	state := kit.VideoState(v)
	st := 0
	if !n.Enabled() {
		st = kit.STDisabled
	}
	var w kit.WCol
	kit.WidgetState(&w, &rd.Theme.Regular, st)
	rd.WidgetBut(&w, rb, 0, kit.CnrAll)
	scrubbing, resume := kit.VideoScrubbing(v)
	playing := state == kit.VideoPlaying || (scrubbing && resume)
	name := "PLAY"
	if playing {
		name = "PAUSE"
	}
	rd.Icon(kit.IconsLookup(name), float32(rb.Xmin)+float32(rb.W())*0.5,
		float32(rb.Ymin)+float32(rb.H())*0.5, &w.Text, 1, 0)
	dur, t := kit.VideoDuration(v), kit.VideoTime(v)
	sel := 0
	if scrubbing {
		sel = kit.STSelect
	}
	kit.WidgetState(&w, &rd.Theme.Numslider, sel)
	factor := float32(0)
	if dur > 0 {
		factor = float32(kit.ClampD(t/dur, 0, 1))
	}
	rd.WidgetNumslider(&w, &rs, 0, kit.CnrAll, factor)
	rd.TextIn(rs, videoFormatTime(t)+" / "+videoFormatTime(dur), w.Text, kit.AlignCenter, false)
	if ra.W() > 0 {
		kit.WidgetState(&w, &rd.Theme.Regular, st)
		rd.WidgetBut(&w, ra, 0, kit.CnrAll)
		icon := "PLAY_SOUND"
		if kit.VideoMuted(v) {
			icon = "MUTE_IPO_ON"
		}
		rd.Icon(kit.IconsLookup(icon), float32(ra.Xmin)+float32(ra.W())*0.5,
			float32(ra.Ymin)+float32(ra.H())*0.5, &w.Text, 1, 0)
	}
}

// videoScrubTo is video_scrub_to.
func videoScrubTo(n *kit.Node, x int) {
	_, rs, _, ok := videoControlsRects(n)
	v := kit.NodeVideo(n)
	dur := kit.VideoDuration(v)
	if ok && dur > 0 {
		f := float64(x-rs.Xmin) / float64(max(1, rs.W()))
		kit.VideoSeek(v, kit.ClampD(f, 0, 1)*dur)
	}
}

// videoPress is video_press.
func videoPress(n *kit.Node, e *kit.InputEvent) int {
	v := kit.NodeVideo(n)
	rb, rs, ra, ok := videoControlsRects(n)
	if v == nil || !ok || !n.Enabled() {
		return 0
	}
	if ra.W() > 0 && ra.Inside(e.X, e.Y) {
		kit.VideoSetMuted(v, !kit.VideoMuted(v))
		return 1
	}
	if rb.Inside(e.X, e.Y) {
		if kit.VideoState(v) == kit.VideoPlaying {
			kit.VideoPause(v)
		} else {
			kit.VideoPlay(v)
		}
		return 1
	}
	if rs.Inside(e.X, e.Y) {
		kit.VideoSetScrubbing(v, true, kit.VideoState(v) == kit.VideoPlaying)
		kit.VideoPause(v)
		videoScrubTo(n, e.X)
		return 1
	}
	return 0
}

// videoDrag is video_drag.
func videoDrag(n *kit.Node, e *kit.InputEvent) int {
	v := kit.NodeVideo(n)
	if scrubbing, _ := kit.VideoScrubbing(v); v != nil && scrubbing {
		videoScrubTo(n, e.X)
	}
	return 1
}

// videoRelease is video_release.
func videoRelease(n *kit.Node, _ *kit.InputEvent) int {
	v := kit.NodeVideo(n)
	if scrubbing, resume := kit.VideoScrubbing(v); v != nil && scrubbing {
		kit.VideoSetScrubbing(v, false, resume)
		if resume {
			kit.VideoPlay(v)
		}
	}
	return 1
}

// videoKey is video_key: Space toggles playback.
func videoKey(n *kit.Node, e *kit.InputEvent) int {
	v := kit.NodeVideo(n)
	if v == nil || !kit.VideoControlsOn(v) || !kit.KeysymIs(e.Keysym, "space") {
		return 0
	}
	if kit.VideoState(v) == kit.VideoPlaying {
		kit.VideoPause(v)
	} else {
		kit.VideoPlay(v)
	}
	return 1
}

// videoBehaviour is the video class.
type videoBehaviour struct{}

func (videoBehaviour) ClassName() string { return "video" }
func (videoBehaviour) Measure(rd *kit.Renderer, n *kit.Node) (int, int) {
	return videoMeasure(rd, n)
}
func (videoBehaviour) Draw(rd *kit.Renderer, n *kit.Node) { videoDraw(rd, n) }
func (videoBehaviour) Press(n *kit.Node, e *kit.InputEvent) int {
	return videoPress(n, e)
}
func (videoBehaviour) Drag(n *kit.Node, e *kit.InputEvent) int {
	return videoDrag(n, e)
}
func (videoBehaviour) Release(n *kit.Node, e *kit.InputEvent) int {
	return videoRelease(n, e)
}
func (videoBehaviour) Key(n *kit.Node, e *kit.InputEvent) int { return videoKey(n, e) }

var videoClass = kit.NewClass(videoBehaviour{}, kit.ClassMeta{
	A11yRole: kit.RoleVideo,
	Flags:    kit.ClsInteractive,
	Caps:     kit.CapMediaSource,
})
