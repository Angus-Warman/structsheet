package main

import (
	"testing"

	"github.com/Angus-Warman/stf"
)

func TestGenerateSourceCodeExcel(t *testing.T) {
	_, err := generateSourceCode("testdata/sampleA.xlsx", "main")
	stf.Require(t, err, nil)
}

func TestGenerateSourceCodeCSV(t *testing.T) {
	_, err := generateSourceCode("testdata/sampleB.csv", "main")
	stf.Require(t, err, nil)
}
