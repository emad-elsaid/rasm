// Command docsexamples renders every documentation example to PNG.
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
	only := flag.String("only", "", "render one example by name")
	flag.Parse()

	root, err := moduleRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dir := filepath.Join(root, "docs", "examples")
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || name == "example" {
			continue
		}
		if *only != "" && name != *only {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) == 0 {
		fmt.Fprintln(os.Stderr, "docsexamples: no examples")
		os.Exit(1)
	}
	for _, name := range names {
		cmd := exec.Command("go", "run", "./docs/examples/"+name)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "BUI_DOCS_RENDER=1")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "docsexamples: %s: %v\n", name, err)
			os.Exit(1)
		}
		fmt.Println("rendered", name)
	}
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
