package main

import (
	"bytes"
	_ "embed"
	"go/format"
	"os"
	"text/template"
)

//go:embed code.tmpl
var templateSource string
var codeTemplate = template.Must(template.New("code").Parse(templateSource))

func generate(sourceFile, out, pkg string) error {
	sheets, err := Parse(sourceFile)

	if err != nil {
		return err
	}

	data := map[string]any{"Package": pkg, "Sheets": sheets}

	var buf bytes.Buffer
	err = codeTemplate.Execute(&buf, data)

	if err != nil {
		return err
	}

	sourceCode, err := format.Source(buf.Bytes())

	if err != nil {
		return err
	}

	return os.WriteFile(out, sourceCode, 0o644)
}
