// Command docsexamples builds the assets behind the "::: example" blocks.
//
// By default it compiles docs/examples/<name> to
// docs/public/examples/<name>.wasm with GOOS=js GOARCH=wasm and copies the
// toolchain's wasm_exec.js beside it. -png renders static PNGs instead.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	only := flag.String("only", "", "build one example by name")
	wasm := flag.Bool("wasm", true, "build interactive wasm players (default)")
	png := flag.Bool("png", false, "render PNGs instead of wasm players")
	flag.Parse()

	if !*wasm && !*png {
		fmt.Fprintln(os.Stderr, "docsexamples: nothing to build: pass -wasm (default) or -png")
		os.Exit(2)
	}

	root, err := moduleRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	names, err := exampleNames(root, *only)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *png {
		err = renderPNG(root, names)
	} else {
		err = buildWasm(root, names)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "docsexamples:", err)
		os.Exit(1)
	}
}

// exampleNames lists docs/examples/<name> dirs, minus the shared helper.
func exampleNames(root, only string) ([]string, error) {
	dir := filepath.Join(root, "docs", "examples")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || name == "example" {
			continue
		}
		if only != "" && name != only {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) == 0 {
		return nil, fmt.Errorf("no examples matched in %s", dir)
	}
	return names, nil
}

// buildWasm compiles every example and stages wasm_exec.js beside the wasm.
func buildWasm(root string, names []string) error {
	for _, rel := range []string{
		filepath.Join("kit", "host", "wasm"),
		filepath.Join("kit", "host", "host_js.go"),
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			return fmt.Errorf("wasm host is not available yet (missing %s): the docs player needs it before wasm examples can build", rel)
		}
	}
	outDir := filepath.Join(root, "docs", "public", "examples")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	runtime, err := wasmExec()
	if err != nil {
		return err
	}
	if err := copyFile(runtime, filepath.Join(outDir, "wasm_exec.js")); err != nil {
		return fmt.Errorf("copy wasm_exec.js: %w", err)
	}
	fmt.Println("staged docs/public/examples/wasm_exec.js")

	for _, name := range names {
		target := filepath.Join(outDir, name+".wasm")
		cmd := exec.Command("go", "build", "-ldflags=-s -w", "-o", target, "./docs/examples/"+name)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: wasm build failed (is the wasm host complete?): %w", name, err)
		}
		fmt.Println("built docs/public/examples/" + name + ".wasm")
	}
	return nil
}

// renderPNG runs each example headless and writes its PNG the old way.
func renderPNG(root string, names []string) error {
	for _, name := range names {
		cmd := exec.Command("go", "run", "./docs/examples/"+name)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "BUI_DOCS_RENDER=1")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fmt.Println("rendered", name)
	}
	return nil
}

// wasmExec finds wasm_exec.js in the active Go toolchain.
func wasmExec() (string, error) {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return "", fmt.Errorf("go env GOROOT: %w", err)
	}
	goroot := strings.TrimSpace(string(out))
	for _, rel := range []string{
		filepath.Join("lib", "wasm", "wasm_exec.js"),
		filepath.Join("misc", "wasm", "wasm_exec.js"),
	} {
		path := filepath.Join(goroot, rel)
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("wasm_exec.js not found in %s", goroot)
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir || strings.HasSuffix(dir, string(filepath.Separator)) {
			return "", fmt.Errorf("docsexamples: cannot find go.mod")
		}
		dir = parent
	}
}
