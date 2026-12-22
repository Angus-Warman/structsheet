// Command xlsxgen generates typed parsers from an example workbook.
package main

import (
	"flag"
	"log"
)

func main() {
	in := flag.String("in", "", "example .xlsx file")
	out := flag.String("out", "xlsx_gen.go", "output Go file")
	pkg := flag.String("pkg", "main", "package name")
	flag.Parse()

	if err := generate(*in, *out, *pkg); err != nil {
		log.Fatal(err)
	}
}
