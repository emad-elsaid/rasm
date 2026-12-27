// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
)

// stream batches a simulated token source on the UI loop and returns a stop function.
func stream(host rasm.Host, reply string, produce func(string, chan<- string, <-chan struct{}),
	paused func() bool, update func(string, bool),
) func() {
	tokens := make(chan string, 32)
	stop := make(chan struct{})

	go produce(reply, tokens, stop)

	var (
		timer rasm.Timer
		drain func()
	)

	drain = func() {
		if timer == nil {
			return
		}

		if paused != nil && paused() {
			timer = host.After(time.Second/60, drain)

			return
		}

		text, done := readBatch(tokens)
		if !done {
			timer = host.After(time.Second/60, drain)
		}

		if text != "" || done {
			update(text, done)
		}
	}
	timer = host.After(time.Second/60, drain)

	return func() {
		if timer == nil {
			return
		}

		timer.Stop()

		timer = nil

		close(stop)

		for range tokens {
		}
	}
}

func readBatch(tokens <-chan string) (string, bool) {
	var batch strings.Builder

	for range cap(tokens) {
		select {
		case token, ok := <-tokens:
			if !ok {
				return batch.String(), true
			}

			batch.WriteString(token)
		default:
			return batch.String(), false
		}
	}

	return batch.String(), false
}

func generate(reply string, tokens chan<- string, stop <-chan struct{}) {
	defer close(tokens)

	tick := time.NewTicker(6 * time.Millisecond)

	defer tick.Stop()

	for token := range strings.SplitAfterSeq(reply, " ") {
		select {
		case <-stop:
			return
		case <-tick.C:
		}

		select {
		case <-stop:
			return
		case tokens <- token:
		}
	}
}
