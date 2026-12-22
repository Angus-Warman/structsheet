package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"codeberg.org/tealeg/xlsx/v4"
)

type Column struct {
	Header, Field, Type string
	Optional            bool
}

type Sheet struct {
	Name, Type          string
	HeaderRow, StartCol int
	Columns             []Column
}

func Parse(path string) ([]Sheet, error) {
	switch filepath.Ext(path) {
	case ".xlsx":
		return ParseExcel(path)
	case ".csv":
		return ParseCSV(path)
	default:
		return nil, fmt.Errorf("ext %v not handled", filepath.Ext(path))
	}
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
		if s.Name == "" {
			continue
		}
		sheets = append(sheets, s)
	}
	if len(sheets) == 0 {
		return nil, fmt.Errorf("no sheets with a header row")
	}
	return sheets, nil
}

// ParseCSV reads a CSV file and returns the inferred sheet schema.
func ParseCSV(path string) ([]Sheet, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	s, err := processCSV(path, rows, map[string]bool{})
	if err != nil {
		return nil, err
	}
	if s.Name == "" {
		return nil, fmt.Errorf("no sheets with a header row")
	}
	return []Sheet{s}, nil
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

func isBoolCell(c *xlsx.Cell) bool {
	if c.Type() == xlsx.CellTypeBool {
		return true
	}
	if c.Type() != xlsx.CellTypeNumeric {
		return false
	}
	if strings.Contains(c.NumFmt, `"TRUE"`) && strings.Contains(c.NumFmt, `"FALSE"`) {
		return true
	}
	f := strings.ToUpper(strings.TrimSpace(c.Formula()))
	return f == "TRUE()" || f == "FALSE()"
}

func kind(c *xlsx.Cell) string {
	switch {
	case isBoolCell(c):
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

func kindString(v string) string {
	switch v {
	case "true", "false":
		return "bool"
	}
	if _, err := strconv.ParseInt(v, 10, 64); err == nil {
		if len(v) > 1 && strings.HasPrefix(v, "0") {
			return "string"
		}
		return "int"
	}
	if _, err := strconv.ParseFloat(v, 64); err == nil {
		return "float64"
	}
	for _, layout := range []string{"2006-01-02", time.RFC3339, "2006-01-02 15:04:05"} {
		if _, err := time.Parse(layout, v); err == nil {
			return "time.Time"
		}
	}
	return "string"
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

func filledCellsInRow(sh *xlsx.Sheet, row int) int {
	n := 0
	for col := 0; col < sh.MaxCol; col++ {
		cell, err := sh.Cell(row, col)
		if err != nil {
			continue
		}
		if strings.TrimSpace(cell.Value) != "" {
			n++
		}
	}
	return n
}

func findHeaderRow(sh *xlsx.Sheet) (int, int, bool) {
	for row := 0; row+1 < sh.MaxRow; row++ {
		cur := filledCellsInRow(sh, row)
		if cur == 0 || filledCellsInRow(sh, row+1) > cur {
			continue
		}
		for col := 0; col < sh.MaxCol; col++ {
			cell, err := sh.Cell(row, col)
			if err != nil {
				continue
			}
			if strings.TrimSpace(cell.Value) != "" {
				return row, col, true
			}
		}
	}
	return 0, 0, false
}

func processExcelSheet(sh *xlsx.Sheet, types map[string]bool) (Sheet, error) {
	var zero Sheet
	if sh.MaxRow == 0 {
		return zero, nil
	}
	headerRow, startCol, ok := findHeaderRow(sh)
	if !ok {
		return zero, nil
	}
	out := Sheet{Name: sh.Name, Type: ident(sh.Name+" Row", types), HeaderRow: headerRow, StartCol: startCol}
	fields, headers := map[string]bool{}, map[string]bool{}
	for col := startCol; col < sh.MaxCol; col++ {
		head, err := sh.Cell(headerRow, col)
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
		for row := headerRow + 1; row < sh.MaxRow; row++ {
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

func processCSV(path string, rows [][]string, types map[string]bool) (Sheet, error) {
	var zero Sheet
	if len(rows) == 0 {
		return zero, nil
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	out := Sheet{Name: name, Type: ident(name+" Row", types)}
	fields, headers := map[string]bool{}, map[string]bool{}
	maxCol := 0
	for _, row := range rows {
		if len(row) > maxCol {
			maxCol = len(row)
		}
	}
	for col := 0; col < maxCol; col++ {
		h := ""
		if col < len(rows[0]) {
			h = strings.TrimSpace(rows[0][col])
		}
		if h == "" {
			continue
		}
		if headers[h] {
			return zero, fmt.Errorf("sheet %q: duplicate header %q", name, h)
		}
		headers[h] = true
		c := Column{Header: h, Field: ident(h, fields)}
		for _, row := range rows[1:] {
			v := ""
			if col < len(row) {
				v = strings.TrimSpace(row[col])
			}
			if v == "" {
				c.Optional = true
				continue
			}
			c.Type = merge(c.Type, kindString(v))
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
