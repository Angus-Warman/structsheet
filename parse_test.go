package main

import (
	"reflect"
	"testing"
)

func TestParseSample(t *testing.T) {
	sheets, err := Parse("testdata/sample.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	want := []*Sheet{
		{
			Name: "Sheet1",
			Type: "Sheet1Row",
			Columns: []Column{
				{Header: "A", Field: "A", Type: "int64", Optional: true},
				{Header: "B", Field: "B", Type: "string", Optional: true},
				{Header: "C", Field: "C", Type: "float64", Optional: true},
				{Header: "D", Field: "D", Type: "time.Time", Optional: true},
			},
		},
	}
	if !reflect.DeepEqual(sheets, want) {
		t.Fatalf("got %#v\nwant %#v", sheets, want)
	}
}
