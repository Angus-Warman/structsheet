package main

import (
	"bytes"
	_ "embed"
	"go/format"
	"os"
	"text/template"
)

//go:embed excelCode.tmpl
var excelTmplSrc string
var excelTmpl = template.Must(template.New("code").Parse(excelTmplSrc))

func generateSourceCode(sourceFile, pkg string) ([]byte, error) {
	sheets, err := Parse(sourceFile)

	if err != nil {
		return nil, err
	}

	data := map[string]any{"Package": pkg, "Sheets": sheets}

	var buf bytes.Buffer
	err = excelTmpl.Execute(&buf, data)

	if err != nil {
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
