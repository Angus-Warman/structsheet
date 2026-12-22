package main

import (
	"testing"

	"codeberg.org/tealeg/xlsx/v4"
	"github.com/Angus-Warman/stf"
)

var expectedColumns = []Column{
	{Header: "A", Field: "A", Type: "int", Optional: false},
	{Header: "B", Field: "B", Type: "string", Optional: false},
	{Header: "C", Field: "C", Type: "float64", Optional: false},
	{Header: "D", Field: "D", Type: "time.Time", Optional: false},
	{Header: "E", Field: "E", Type: "string", Optional: true},
	{Header: "F", Field: "F", Type: "int", Optional: true},
	{Header: "G", Field: "G", Type: "bool", Optional: false},
}

func TestParseExcel(t *testing.T) {
	actual, err := Parse("testdata/sampleA.xlsx")
	stf.Require(t, err, nil)
	stf.Require(t, len(actual), 2, "sheets")
	stf.Assert(t, actual[0].Name, "Clean", "sheet name")
	stf.Assert(t, actual[0].HeaderRow, 0, "header row")
	stf.Assert(t, actual[0].StartCol, 0, "start col")
	stf.Assert(t, actual[1].Name, "Noisy", "sheet name")
	stf.Assert(t, actual[1].HeaderRow, 2, "header row")
	stf.Assert(t, actual[1].StartCol, 2, "start col")
	compareColumns(t, actual)
}

func compareColumns(t *testing.T, actual []Sheet) {
	t.Helper()

	for _, sheet := range actual {
		stf.Require(t, len(sheet.Columns), len(expectedColumns), "columns")
		for i, expectedCol := range expectedColumns {
			actualCol := sheet.Columns[i]

			stf.Assert(t, actualCol.Field, expectedCol.Field, "field")
			stf.Assert(t, actualCol.Type, expectedCol.Type, "type")
			stf.Assert(t, actualCol.Optional, expectedCol.Optional, "optional")
		}
	}
}

func TestParseCSV(t *testing.T) {
	actual, err := Parse("testdata/sampleB.csv")
	stf.Require(t, err, nil)
	stf.Require(t, len(actual), 1)
	compareColumns(t, actual)
}

func TestFindHeaderRow(t *testing.T) {
	cases := []struct {
		name             string
		rows             map[int]map[int]string
		ok               bool
		wantRow, wantCol int
	}{
		{
			name: "equal counts",
			rows: map[int]map[int]string{0: {0: "A", 1: "B"}, 1: {0: "1", 1: "2"}},
			ok:   true, wantRow: 0, wantCol: 0,
		},
		{
			name: "offset title and empty top rows",
			rows: map[int]map[int]string{
				1: {2: "TITLE"},
				2: {2: "A", 3: "B", 4: "C"},
				3: {2: "1", 3: "x"},
			},
			ok: true, wantRow: 2, wantCol: 2,
		},
		{
			name: "single row",
			rows: map[int]map[int]string{0: {0: "A", 1: "B"}},
			ok:   false, wantRow: 0, wantCol: 0,
		},
	}
	for _, tc := range cases {
		sh, err := xlsx.NewSheet(tc.name)
		stf.Require(t, err, nil)
		for r, cells := range tc.rows {
			for c, v := range cells {
				cell, err := sh.Cell(r, c)
				stf.Require(t, err, nil)
				cell.Value = v
				if c+1 > sh.MaxCol {
					sh.MaxCol = c + 1
				}
			}
		}
		row, col, ok := findHeaderRow(sh)
		stf.Assert(t, ok, tc.ok, tc.name+" ok")
		stf.Assert(t, row, tc.wantRow, tc.name+" row")
		stf.Assert(t, col, tc.wantCol, tc.name+" col")
	}
}
