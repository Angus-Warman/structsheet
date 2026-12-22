package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"go/format"
	"os"
	"text/template"

	"codeberg.org/tealeg/xlsx/v4"
)

//go:embed code.tmpl
var source string

func generate(in, out, pkg string) error {
	wb, err := xlsx.OpenFile(in)
	if err != nil {
		return err
	}
	var sheets []*Sheet
	types, usesTime := map[string]bool{}, false
	for _, sh := range wb.Sheets {
		s, err := inspect(sh, types)
		if err != nil {
			return err
		}
		if s == nil {
			continue
		}
		for _, c := range s.Columns {
			usesTime = usesTime || c.Type == "time.Time"
		}
		sheets = append(sheets, s)
	}
	if len(sheets) == 0 {
		return fmt.Errorf("no sheets with a header row")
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
