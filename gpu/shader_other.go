// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !linux && !(js && wasm)

package gpu

func openShaderDriver() (shaderDriver, error) {
	return nil, ErrShaderUnavailable
}
