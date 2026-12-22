package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Angus-Warman/stf"
)

// run searches searchFolder and everything below it for .xlsx and .csv
// files, and writes a Go source file for each one. Nothing is written if
// collecting, generating or naming fails.
func run(searchFolder, pkg string) error {
	files, err := collectFiles(searchFolder)
	if err != nil {
		return err
	}

	sources, err := generateSources(files, pkg)
	if err != nil {
		return err
	}

	outputs, err := outputNames(files, pkg)
	if err != nil {
		return err
	}

	return writeSources(outputs, sources)
}

// collectFiles returns every .xlsx and .csv file in or below searchFolder.
func collectFiles(searchFolder string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(searchFolder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and the "~$name.xlsx" lock files Excel creates.
		if d.IsDir() || strings.HasPrefix(d.Name(), "~$") {
			return nil
		}

		switch strings.ToLower(filepath.Ext(path)) {
		case ".xlsx", ".csv":
			files = append(files, path)
		}
		return nil
	})

	return files, err
}

// generateSources returns the source code for each file, in the same order.
func generateSources(files []string, pkg string) ([][]byte, error) {
	sources := make([][]byte, len(files))

	for i, file := range files {
		source, err := generateSourceCode(file, pkg)
		if err != nil {
			return nil, fmt.Errorf("generating from %s: %w", file, err)
		}
		sources[i] = source
	}

	return sources, nil
}

// outputNames returns the output path for each file, in the same order. The
// name comes from the original file (prices.csv -> prices.go). If pkg is "main"
// it goes next to the original, otherwise into a sub-folder named pkg.
func outputNames(files []string, pkg string) ([]string, error) {
	outputs := make([]string, len(files))
	seen := map[string]string{} // output path -> source file

	rootOutputDir := stf.Ternary(pkg == "main", ".", "./"+pkg)

	for i, file := range files {
		name := filepath.Base(file)
		out := filepath.Join(rootOutputDir, strings.TrimSuffix(name, filepath.Ext(name))+".go")

		if other, ok := seen[out]; ok {
			return nil, fmt.Errorf("%s and %s would both generate %s", other, file, out)
		}

		seen[out] = file
		outputs[i] = out
	}

	return outputs, nil
}

// writeSources writes sources[i] to outputs[i], creating folders as needed.
func writeSources(outputs []string, sources [][]byte) error {
	for i, out := range outputs {
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(out, sources[i], 0o644); err != nil {
			return err
		}
	}
	return nil
}
