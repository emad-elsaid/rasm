// SPDX-License-Identifier: GPL-3.0-or-later

// Command docsexamples builds the assets behind the "::: example" blocks.
//
// It compiles docs/examples/<name> to
// docs/public/examples/<name>.wasm with GOOS=js GOARCH=wasm and copies the
// toolchain's wasm_exec.js beside it. The cmd/showcase tour is built the
// same way as showcase.wasm, so the guide can embed the full widget tour.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
)

// program is one wasm build: the output name and the package to compile.
type program struct {
	name string
	pkg  string
}

func main() {
	only := flag.String("only", "", "build one example by name")

	flag.Parse()

	root, err := moduleRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	progs, err := programs(root, *only)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := buildWasm(root, progs, *only == ""); err != nil {
		fmt.Fprintln(os.Stderr, "docsexamples:", err)
		os.Exit(1)
	}
}

// programs lists every wasm build, filtered by only (empty: all). A name that
// matches neither an example nor an extra program is an error.
func programs(root, only string) ([]program, error) {
	names, err := exampleNames(root, "")
	if err != nil {
		return nil, err
	}

	var out []program

	for _, name := range names {
		out = append(out, program{name: name, pkg: "./docs/examples/" + name})
	}

	out = append(out,
		program{name: "showcase", pkg: "./cmd/showcase"},
		program{name: "viewport", pkg: "./cmd/viewport"},
	)
	if only == "" {
		return out, nil
	}

	for _, p := range out {
		if p.name == only {
			return []program{p}, nil
		}
	}

	return nil, fmt.Errorf("no example or program named %q", only)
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

// buildWasm compiles every program and stages wasm_exec.js beside the wasm.
func buildWasm(root string, progs []program, full bool) error {
	outDir := filepath.Join(root, "docs", "public", "examples")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	cache := filepath.Join(root, "docs", ".vitepress", "cache")
	if err := os.MkdirAll(cache, 0o750); err != nil {
		return err
	}

	stage, err := os.MkdirTemp(cache, "build-")
	if err != nil {
		return err
	}

	defer func() { _ = os.RemoveAll(stage) }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cmd := exec.CommandContext(ctx, "go", "build", "-ldflags=-s -w", "-o", ".", "--")

	cmd.Dir = stage

	for _, p := range progs {
		if !filepath.IsLocal(p.pkg) {
			return fmt.Errorf("invalid package %q", p.pkg)
		}

		cmd.Args = append(cmd.Args, filepath.Join(root, p.pkg))
	}

	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr

	if runErr := cmd.Run(); runErr != nil {
		return fmt.Errorf("wasm build failed: %w", runErr)
	}

	runtime, err := wasmExec(ctx)
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return publishWasm(runtime, stage, outDir, progs, full)
}

func publishWasm(runtime, stage, outDir string, progs []program, full bool) error {
	if err := copyRuntime(runtime, outDir); err != nil {
		return fmt.Errorf("copy wasm_exec.js: %w", err)
	}

	for _, p := range progs {
		src := filepath.Join(stage, filepath.Base(p.pkg))
		if err := os.Rename(src, filepath.Join(outDir, p.name+".wasm")); err != nil {
			return err
		}
	}

	fmt.Printf("built %d WebAssembly examples\n", len(progs))

	if full {
		return pruneWasm(outDir, progs)
	}

	return nil
}

func pruneWasm(dir string, progs []program) error {
	keep := make(map[string]bool, len(progs))
	for _, p := range progs {
		keep[p.name+".wasm"] = true
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".wasm") || keep[e.Name()] {
			continue
		}

		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}

	return nil
}

// wasmExec finds wasm_exec.js in the active Go toolchain.
func wasmExec(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "go", "env", "GOROOT").Output()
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

func copyRuntime(src, dir string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, "wasm_exec.js"), b, 0o644)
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
			return "", errors.New("docsexamples: cannot find go.mod")
		}

		dir = parent
	}
}
