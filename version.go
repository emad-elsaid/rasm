// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Version is the library version in major.minor form.
const Version = "0.1"

// VersionParts returns the major, minor and patch numbers.
func VersionParts() (major, minor, patch int) {
	return 0, 1, 0
}

// VersionInt encodes the version as major*10000 + minor*100 + patch.
func VersionInt() int {
	major, minor, patch := VersionParts()

	return major*10000 + minor*100 + patch
}

// VersionAtLeast reports whether the library meets the requested minimum version.
func VersionAtLeast(major, minor, patch int) bool {
	return VersionInt() >= major*10000+minor*100+patch
}
