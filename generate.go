package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"text/template"
)

//go:embed excelCode.tmpl
var excelTmplSrc string
var excelTmpl = template.Must(template.New("excel").Parse(excelTmplSrc))

//go:embed csvCode.tmpl
var csvTmplSrc string
var csvTmpl = template.Must(template.New("csv").Parse(csvTmplSrc))

func generateSourceCode(sourceFile, pkg string) ([]byte, error) {
	sheets, err := Parse(sourceFile)
	if err != nil {
		return nil, err
	}

	data := map[string]any{"Package": pkg, "Sheets": sheets}

	var tmpl *template.Template
	switch filepath.Ext(sourceFile) {
	case ".xlsx":
		tmpl = excelTmpl
	case ".csv":
		tmpl = csvTmpl
	default:
		return nil, fmt.Errorf("ext %v not handled", filepath.Ext(sourceFile))
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, err
	}

	sourceCode, err := format.Source(buf.Bytes())
	if err != nil {
		return nil, err
	}

	return sourceCode, nil
}

func generate(sourceFile, out, pkg string) error {
	sourceCode, err := generateSourceCode(sourceFile, pkg)
	if err != nil {
		return err
	}
	return os.WriteFile(out, sourceCode, 0o644)
}
