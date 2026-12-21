// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "errors"

// ErrNoHost is returned when no window host is available.
var ErrNoHost = errors.New("no window host") // shared: callers match missing hosts across window factories.
