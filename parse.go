package main

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"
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

func Parse(path string) ([]Sheet, error) {
	ext := filepath.Ext(path)

	switch ext {
	case ".xlsx":
		return ParseExcel(path)
	}

	return nil, fmt.Errorf("ext %v not handled", ext)
}

// ParseExcel reads an Excel workbook and returns the inferred sheet schemas.
func ParseExcel(path string) ([]Sheet, error) {
	wb, err := xlsx.OpenFile(path)
	if err != nil {
		return nil, err
	}
	var sheets []Sheet
	types := map[string]bool{}
	for _, sh := range wb.Sheets {
		s, err := processExcelSheet(sh, types)
		if err != nil {
			return nil, err
		}

		sheets = append(sheets, s)
	}
	if len(sheets) == 0 {
		return nil, fmt.Errorf("no sheets with a header row")
	}
	return sheets, nil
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
			return "int"
		}
		return "float64"
	}
	return "string" // text stays text, so "00123" keeps its zeros
}

func merge(a, b string) string {
	switch {
	case a == "" || a == b:
		return b
	case a == "int" && b == "float64", a == "float64" && b == "int":
		return "float64"
	}
	return "string"
}

func processExcelSheet(sh *xlsx.Sheet, types map[string]bool) (Sheet, error) {
	var zero Sheet
	if sh.MaxRow == 0 {
		return zero, nil
	}
	out := Sheet{Name: sh.Name, Type: ident(sh.Name+" Row", types)}
	fields, headers := map[string]bool{}, map[string]bool{}
	for col := 0; col < sh.MaxCol; col++ {
		head, err := sh.Cell(0, col)
		if err != nil {
			return zero, err
		}
		h := strings.TrimSpace(head.Value)
		if h == "" {
			continue
		}
		if headers[h] {
			return zero, fmt.Errorf("sheet %q: duplicate header %q", sh.Name, h)
		}
		headers[h] = true
		c := Column{Header: h, Field: ident(h, fields)}
		for row := 1; row < sh.MaxRow; row++ {
			cell, err := sh.Cell(row, col)
			if err != nil {
				return zero, err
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
		return zero, nil
	}
	return out, nil
}
