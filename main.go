// Command xlsxgen generates typed parsers from an example workbook.
package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"go/format"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"text/template"
	"unicode"

	"codeberg.org/tealeg/xlsx/v4"
)

type Column struct {
	Header, Field, Type string
	Optional            bool
}

type Sheet struct {
	Name, Type string
	Columns    []Column
}

// ident turns arbitrary text into a unique exported Go identifier.
func ident(s string, used map[string]bool) string {
	var b strings.Builder
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		b.WriteString(string(r))
	}
	name := b.String()
	if name == "" || !unicode.IsUpper([]rune(name)[0]) {
		name = "X" + name
	}
	base := name
	for i := 2; used[name]; i++ {
		name = base + strconv.Itoa(i)
	}
	used[name] = true
	return name
}

func kind(c *xlsx.Cell) string {
	switch {
	case c.Type() == xlsx.CellTypeBool:
		return "bool"
	case c.Type() == xlsx.CellTypeNumeric && c.IsTime():
		return "time.Time"
	case c.Type() == xlsx.CellTypeNumeric:
		f, err := c.Float()
		if err == nil && f == math.Trunc(f) && math.Abs(f) < 1<<53 {
			return "int64"
		}
		return "float64"
	}
	return "string" // text stays text, so "00123" keeps its zeros
}

func merge(a, b string) string {
	switch {
	case a == "" || a == b:
		return b
	case a == "int64" && b == "float64", a == "float64" && b == "int64":
		return "float64"
	}
	return "string"
}

func inspect(sh *xlsx.Sheet, types map[string]bool) (*Sheet, error) {
	if sh.MaxRow == 0 {
		return nil, nil
	}
	out := &Sheet{Name: sh.Name, Type: ident(sh.Name+" Row", types)}
	fields, headers := map[string]bool{}, map[string]bool{}
	for col := 0; col < sh.MaxCol; col++ {
		head, err := sh.Cell(0, col)
		if err != nil {
			return nil, err
		}
		h := strings.TrimSpace(head.Value)
		if h == "" {
			continue
		}
		if headers[h] {
			return nil, fmt.Errorf("sheet %q: duplicate header %q", sh.Name, h)
		}
		headers[h] = true
		c := Column{Header: h, Field: ident(h, fields)}
		for row := 1; row < sh.MaxRow; row++ {
			cell, err := sh.Cell(row, col)
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(cell.Value) == "" {
				c.Optional = true
				continue
			}
			c.Type = merge(c.Type, kind(cell))
		}
		if c.Type == "" {
			c.Type = "string"
		}
		out.Columns = append(out.Columns, c)
	}
	if len(out.Columns) == 0 {
		return nil, nil
	}
	return out, nil
}

//go:embed code.tmpl
var source string

func main() {
	in := flag.String("in", "", "example .xlsx file")
	out := flag.String("out", "xlsx_gen.go", "output Go file")
	pkg := flag.String("pkg", "main", "package name")
	flag.Parse()

	wb, err := xlsx.OpenFile(*in)
	if err != nil {
		log.Fatal(err)
	}
	var sheets []*Sheet
	types, usesTime := map[string]bool{}, false
	for _, sh := range wb.Sheets {
		s, err := inspect(sh, types)
		if err != nil {
			log.Fatal(err)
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
		log.Fatal("no sheets with a header row")
	}
	var buf bytes.Buffer
	err = template.Must(template.New("code").Parse(source)).Execute(&buf,
		map[string]any{"Package": *pkg, "Sheets": sheets, "Time": usesTime})
	if err != nil {
		log.Fatal(err)
	}
	code, err := format.Source(buf.Bytes())
	if err != nil {
		log.Fatalf("%v\n%s", err, buf.Bytes())
	}
	if err := os.WriteFile(*out, code, 0o644); err != nil {
		log.Fatal(err)
	}
}
