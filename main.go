// Command xlsxgen generates typed parsers from an example workbook.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	search := flag.String("search", ".", "start searching from this folder")
	pkg := flag.String("pkg", "data", "package name")
	flag.Parse()

	if err := run(*search, *pkg); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
