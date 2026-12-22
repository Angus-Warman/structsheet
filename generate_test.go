package main

import (
	"strings"
	"testing"

	"github.com/Angus-Warman/stf"
)

func TestGenerateSourceCodeExcel(t *testing.T) {
	got, err := generateSourceCode("testdata/sampleA.xlsx", "main")
	stf.Require(t, err, nil)

	s := string(got)
	stf.Assert(t, strings.Contains(s, "package main"), true, "package")
	stf.Assert(t, strings.Contains(s, "type Sheet1Row struct {"), true, "type")
	stf.Assert(t, strings.Contains(s, "func ParseSheet1Rows(wb *xlsx.File) ([]Sheet1Row, error) {"), true, "parser")
	stf.Assert(t, strings.Contains(s, "xlsxHeader(wb, \"Sheet1\""), true, "header call")
}

func TestGenerateSourceCodeCSV(t *testing.T) {
	got, err := generateSourceCode("testdata/sampleB.csv", "main")
	stf.Require(t, err, nil)

	s := string(got)
	stf.Assert(t, strings.Contains(s, "package main"), true, "package")
	stf.Assert(t, strings.Contains(s, "type SampleBRow struct {"), true, "type")
	stf.Assert(t, strings.Contains(s, "func ParseSampleBRows(r io.Reader) ([]SampleBRow, error) {"), true, "parser")
	stf.Assert(t, strings.Contains(s, "csvHeader(records[0], \"A\", \"B\", \"C\", \"D\", \"E\", \"F\")"), true, "header call")
	stf.Assert(t, strings.Contains(s, "csvInt(s)"), true, "int parser")
}
