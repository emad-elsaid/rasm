// SPDX-License-Identifier: GPL-3.0-or-later

package coretest

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/emad-elsaid/rasm/input"
)

// Step holds one action's inputs, with durations in nanoseconds and positions in pixels.
type Step struct {
	Kind          string        `json:"kind"`
	Duration      time.Duration `json:"duration,omitempty"`
	Width         int           `json:"width,omitempty"`
	Height        int           `json:"height,omitempty"`
	X             int           `json:"x,omitempty"`
	Y             int           `json:"y,omitempty"`
	Mods          int           `json:"mods,omitempty"`
	Button        int           `json:"button,omitempty"`
	Release       bool          `json:"release,omitempty"`
	Text          string        `json:"text,omitempty"`
	Keysym        string        `json:"keysym,omitempty"`
	ID            int           `json:"id,omitempty"`
	Phase         int           `json:"phase,omitempty"`
	TouchX        float32       `json:"touchX,omitempty"`
	TouchY        float32       `json:"touchY,omitempty"`
	Delta         int           `json:"delta,omitempty"`
	DX            float32       `json:"dx,omitempty"`
	DY            float32       `json:"dy,omitempty"`
	Magnification float32       `json:"magnification,omitempty"`
	Degrees       float32       `json:"degrees,omitempty"`
}

func (a Step) play(s *Session) error {
	switch a.Kind {
	case "resize":
		if !validSize(a.Width, a.Height) {
			return fmt.Errorf("invalid size %dx%d", a.Width, a.Height)
		}

		s.Resize(a.Width, a.Height)
	case "advance":
		if a.Duration < 0 || a.Duration > math.MaxInt64-s.elapsed {
			return fmt.Errorf("invalid time advance %s", a.Duration)
		}

		s.Advance(a.Duration)
	case "frame":
		s.Frame()
	case "clipboard":
		s.SetClipboard(a.Text)
	case "key":
		s.Key(a.Text, a.Keysym, a.Mods)
	case "keyRelease":
		s.KeyRelease(a.Keysym, a.Mods)
	case "motion":
		s.Motion(a.X, a.Y, a.Mods)
	case "press":
		s.Press(a.X, a.Y, a.Mods)
	case "release":
		s.Release(a.X, a.Y, a.Mods)
	case "button":
		s.Button(a.X, a.Y, a.Button, a.Release, a.Mods)
	case "cancel":
		s.Cancel(a.Mods)
	default:
		return a.gesture(s)
	}

	return nil
}

func (a Step) gesture(s *Session) error {
	switch a.Kind {
	case "touch":
		if a.Phase < input.TouchDown || a.Phase > input.TouchCancel {
			return fmt.Errorf("invalid touch phase %d", a.Phase)
		}

		s.Touch(a.ID, a.Phase, a.TouchX, a.TouchY, a.Mods)
	case "cancelTouches":
		s.CancelTouches()
	case "wheel":
		s.Wheel(a.X, a.Y, a.Delta, a.Mods)
	case "scrollPhase":
		s.SetScrollPhase(a.Phase)
	case "scroll":
		s.Scroll(a.X, a.Y, a.DX, a.DY, a.Mods)
	case "scrollPx":
		s.ScrollPx(a.X, a.Y, a.DX, a.DY, a.Mods)
	case "magnify":
		s.Magnify(a.X, a.Y, a.Magnification, a.Mods)
	case "rotate":
		s.Rotate(a.X, a.Y, a.Degrees, a.Mods)
	default:
		return errors.New("unknown action")
	}

	return nil
}
