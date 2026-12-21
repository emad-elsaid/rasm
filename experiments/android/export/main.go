// SPDX-License-Identifier: GPL-3.0-or-later

// Package main turns the internal linker's ARM64 PIE into a NativeActivity library.
package main

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
	"os"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	data, err := os.ReadFile(os.Args[1])
	check(err)

	f, err := elf.NewFile(bytes.NewReader(data))
	check(err)

	syms, err := f.DynamicSymbols()
	check(err)

	text := f.Section(".text")
	if f.Machine != elf.EM_AARCH64 || f.Type != elf.ET_DYN || f.Entry < text.Addr || f.Entry >= text.Addr+text.Size {
		panic("expected ARM64 PIE with activity entry")
	}

	var exported, cleared bool

	for i, sym := range syms {
		if sym.Name != "ANativeActivity_onCreate" || sym.Section != elf.SHN_UNDEF {
			continue
		}

		slot := data[f.Section(".dynsym").Offset+uint64(i+1)*elf.Sym64Size:]

		slot[4] = elf.ST_INFO(elf.STB_GLOBAL, elf.STT_FUNC)

		for j, section := range f.Sections {
			if section == text {
				binary.LittleEndian.PutUint16(slot[6:], uint16(j))
			}
		}

		binary.LittleEndian.PutUint64(slot[8:], f.Entry)

		exported = true
	}

	dyn := f.Section(".dynamic")
	for p := dyn.Offset; p < dyn.Offset+dyn.Size; p += dyn.Entsize {
		if binary.LittleEndian.Uint64(data[p:]) == uint64(elf.DT_FLAGS_1) {
			flags := binary.LittleEndian.Uint64(data[p+8:])
			binary.LittleEndian.PutUint64(data[p+8:], flags&^uint64(elf.DF_1_PIE))

			cleared = true
		}
	}

	if !exported || !cleared {
		panic("unexpected Go linker output")
	}

	check(os.WriteFile(os.Args[2], data, 0o644))
}
