package main

import (
	"testing"

	"github.com/Angus-Warman/stf"
)

func TestParseSample(t *testing.T) {
	expected := []Sheet{
		{
			Name: "Sheet1",
			Type: "Sheet1Row",
			Columns: []Column{
				{Header: "A", Field: "A", Type: "int", Optional: false},
				{Header: "B", Field: "B", Type: "string", Optional: false},
				{Header: "C", Field: "C", Type: "float64", Optional: false},
				{Header: "D", Field: "D", Type: "time.Time", Optional: false},
				{Header: "E", Field: "E", Type: "string", Optional: true},
				{Header: "F", Field: "F", Type: "int", Optional: true},
			},
		},
	}

	actual, err := Parse("testdata/sampleA.xlsx")
	stf.Require(t, err, nil)
	stf.Require(t, len(actual), 1)

	for i, expectedCol := range expected[0].Columns {
		actualCol := actual[0].Columns[i]

		stf.Assert(t, actualCol.Field, expectedCol.Field, "field")
		stf.Assert(t, actualCol.Type, expectedCol.Type, "type")
		stf.Assert(t, actualCol.Optional, expectedCol.Optional, "optional")
	}
}

func TestParseCSV(t *testing.T) {
	expected := []Sheet{
		{
			Name: "sampleB",
			Type: "SampleBRow",
			Columns: []Column{
				{Header: "A", Field: "A", Type: "int", Optional: false},
				{Header: "B", Field: "B", Type: "string", Optional: false},
				{Header: "C", Field: "C", Type: "float64", Optional: false},
				{Header: "D", Field: "D", Type: "time.Time", Optional: false},
				{Header: "E", Field: "E", Type: "string", Optional: true},
				{Header: "F", Field: "F", Type: "int", Optional: true},
			},
		},
	}

	actual, err := Parse("testdata/sampleB.csv")
	stf.Require(t, err, nil)
	stf.Require(t, len(actual), 1)

	stf.Assert(t, actual[0].Name, expected[0].Name, "name")
	stf.Assert(t, actual[0].Type, expected[0].Type, "type")
	for i, expectedCol := range expected[0].Columns {
		actualCol := actual[0].Columns[i]

		stf.Assert(t, actualCol.Header, expectedCol.Header, "header")
		stf.Assert(t, actualCol.Field, expectedCol.Field, "field")
		stf.Assert(t, actualCol.Type, expectedCol.Type, "type")
		stf.Assert(t, actualCol.Optional, expectedCol.Optional, "optional")
	}
}
