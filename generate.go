package main

import (
	"bytes"
	_ "embed"
	"go/format"
	"os"
	"text/template"
)

//go:embed code.tmpl
var source string

func generate(in, out, pkg string) error {
	sheets, err := ParseExcel(in)
	if err != nil {
		return err
	}
	usesTime := false
	for _, s := range sheets {
		for _, c := range s.Columns {
			usesTime = usesTime || c.Type == "time.Time"
		}
	}
	var buf bytes.Buffer
	err = template.Must(template.New("code").Parse(source)).Execute(&buf,
		map[string]any{"Package": pkg, "Sheets": sheets, "Time": usesTime})
	if err != nil {
		return err
	}
	code, err := format.Source(buf.Bytes())
	if err != nil {
		return err
	}
	return os.WriteFile(out, code, 0o644)
}
