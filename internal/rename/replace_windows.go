// SPDX-License-Identifier: GPL-3.0-or-later

package rename

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

// Replace serializes competing replacements because MoveFileEx can deny concurrent writes.
func Replace(from, to string) error {
	path, err := filepath.Abs(to)
	if err != nil {
		return err
	}

	key := sha256.Sum256([]byte(strings.ToLower(path)))

	name, err := windows.UTF16PtrFromString(fmt.Sprintf(`Local\rasm-rename-%x`, key))
	if err != nil {
		return err
	}

	mutex, err := windows.CreateMutex(nil, false, name)
	if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return err
	}

	defer func() { _ = windows.CloseHandle(mutex) }()

	// A Windows mutex belongs to the thread that acquired it.
	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	// Waiting behind other writers must not consume this writer's retry budget.
	const wait = 2 * time.Second

	status, err := windows.WaitForSingleObject(mutex, uint32(wait/time.Millisecond))
	if err != nil {
		return err
	}

	if status != windows.WAIT_OBJECT_0 && status != windows.WAIT_ABANDONED {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: os.ErrDeadlineExceeded}
	}

	defer func() { _ = windows.ReleaseMutex(mutex) }()

	// Readers outside the mutex may still hold the destination open.
	err = os.Rename(from, to)
	for delay := time.Millisecond; delay <= 32*time.Millisecond; delay *= 2 {
		if !errors.Is(err, windows.ERROR_ACCESS_DENIED) && !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
			break
		}

		time.Sleep(delay)

		err = os.Rename(from, to)
	}

	return err
}
