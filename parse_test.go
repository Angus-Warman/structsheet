package main

import (
	"testing"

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
	stf.Require(t, len(actual), 1)
	compareColumns(t, actual)
}

func compareColumns(t *testing.T, actual []Sheet) {
	t.Helper()

	for _, sheet := range actual {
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
