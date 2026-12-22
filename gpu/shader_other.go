// SPDX-License-Identifier: GPL-3.0-or-later

//go:build (!linux || android) && !(js && wasm)

package gpu

func openShaderDriver(*Runtime) (shaderDriver, error) {
	return nil, ErrShaderUnavailable
}
