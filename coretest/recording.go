// SPDX-License-Identifier: GPL-3.0-or-later

package coretest

import (
	"errors"
	"fmt"
	"math"

	"github.com/emad-elsaid/rasm"
)

// Recording is a JSON-serializable sequence of headless actions.
type Recording []Step

// Replay repeats the recording on a fresh tree and returns a session the caller must close.
func (r Recording) Replay(root rasm.Widget) (*Session, error) {
	if len(r) == 0 || r[0].Kind != "resize" || !validSize(r[0].Width, r[0].Height) {
		return nil, errors.New("coretest: expected a valid initial resize")
	}

	s := New(root, r[0].Width, r[0].Height)

	for i, step := range r[1:] {
		if err := step.play(s); err != nil {
			s.Close()

			return nil, fmt.Errorf("coretest: step %d (%s): %w", i+1, step.Kind, err)
		}
	}

	return s, nil
}

func validSize(w, h int) bool {
	return w > 0 && h > 0 && w <= math.MaxInt/4/h
}
