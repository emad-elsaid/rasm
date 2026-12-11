// Context identity, shared by the live backend and the stub.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package gl

import "fmt"

// Info describes the context for diagnostics and the parity report.
type Info struct {
	Platform      string
	EGLVendor     string
	EGLVersion    string
	EGLClientAPIs string
	GLVersion     string
	GLRenderer    string
	MaxTexture    int
}

// String is the one-line diagnostic the parity test logs.
func (i Info) String() string {
	return fmt.Sprintf("platform=%s egl=%q %s apis=%q gl=%q renderer=%q maxTex=%d",
		i.Platform, i.EGLVersion, i.EGLVendor, i.EGLClientAPIs,
		i.GLVersion, i.GLRenderer, i.MaxTexture)
}
