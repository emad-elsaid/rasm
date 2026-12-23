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

	deadline := time.Now().Add(64 * time.Millisecond)

	status, err := windows.WaitForSingleObject(mutex, 64)
	if err != nil {
		return err
	}

	if status != windows.WAIT_OBJECT_0 && status != windows.WAIT_ABANDONED {
		return &os.LinkError{Op: "rename", Old: from, New: to, Err: os.ErrDeadlineExceeded}
	}

	defer func() { _ = windows.ReleaseMutex(mutex) }()

	// Readers outside the mutex may still hold the destination open.
	err = os.Rename(from, to)
	for delay := time.Millisecond; time.Now().Add(delay).Before(deadline); delay *= 2 {
		if !errors.Is(err, windows.ERROR_ACCESS_DENIED) && !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
			break
		}

		time.Sleep(delay)

		err = os.Rename(from, to)
	}

	return err
}
