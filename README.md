## structsheet

Relies on [tealeg/xlsx](https://codeberg.org/tealeg/xlsx) for excel parsing, both during code generation and at runtime.

### Installation

```
go install github.com/Angus-Warman/structsheet@latest
```

### Usage

1. Save one or more .xlsx/.csv files in your project
2. Run `structsheet` and `go mod tidy`
3. Generated code should be committed, structsheet is not required for compiling or running
4. If the sample data changes, run the tool again
