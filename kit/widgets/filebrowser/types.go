// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
)

// FBMode selects which paths the browser accepts.
type FBMode = filemodel.FBMode

const (
	// FBModeOpen selects existing files.
	FBModeOpen = filemodel.FBModeOpen
	// FBModeSave accepts a new filename or confirms an overwrite.
	FBModeSave = filemodel.FBModeSave
	// FBModeDirectory selects a folder.
	FBModeDirectory = filemodel.FBModeDirectory
)

// FBState tracks whether the user is browsing, has chosen paths or has cancelled.
type FBState = filemodel.FBState

const (
	// FBStateCancelled marks cancellation without accepting paths.
	FBStateCancelled = filemodel.FBStateCancelled
	// FBStateBrowsing keeps the dialog open for input.
	FBStateBrowsing = filemodel.FBStateBrowsing
	// FBStateChosen makes the result paths available to the caller.
	FBStateChosen = filemodel.FBStateChosen
)

// FBKind distinguishes files, directories and the parent entry.
type FBKind = filemodel.FBKind

const (
	// FBKindFile marks a file subject to filename filters.
	FBKindFile = filemodel.FBKindFile
	// FBKindDir marks a directory the user can enter.
	FBKindDir = filemodel.FBKindDir
	// FBKindParent navigates up one directory and bypasses filtering.
	FBKindParent = filemodel.FBKindParent
)

// FBSort selects the name, modification time or size column for sorting.
type FBSort = filemodel.FBSort

const (
	// FBSortAlpha orders entries by name.
	FBSortAlpha = filemodel.FBSortAlpha
	// FBSortTime orders entries by modification time.
	FBSortTime = filemodel.FBSortTime
	// FBSortSize orders entries by byte count.
	FBSortSize = filemodel.FBSortSize
)

// FBCategory identifies a places panel in display order.
type FBCategory = filemodel.FBCategory

const (
	// FBCatVolumes lists drives and mount points.
	FBCatVolumes = filemodel.FBCatVolumes
	// FBCatSystem lists home and standard user directories.
	FBCatSystem = filemodel.FBCatSystem
	// FBCatBookmarks lists user-saved directories.
	FBCatBookmarks = filemodel.FBCatBookmarks
	// FBCatRecent lists recent directories, newest first.
	FBCatRecent = filemodel.FBCatRecent
)

// FBCatNum counts the places panels.
const FBCatNum = filemodel.FBCatNum

// FBEntry describes one file, directory or parent row.
type FBEntry = filemodel.FBEntry

// FBPlace describes a directory shortcut in the places menu.
type FBPlace = filemodel.FBPlace

// FBFilter is one dropdown entry.
type FBFilter = filemodel.FBFilter
