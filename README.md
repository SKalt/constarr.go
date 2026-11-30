# constarr

`constarr` is a Go analysis pass that makes top-level fixed-size arrays
read-only automatically. Slices are made read-only when annotated with a
`//constarr:immutable` comment.

```go
var digits = [...]int{0, 1, 2, 3} // protected automatically

//constarr:immutable
var names = []string{"alice", "bob"}
```

The analyzer reports:

- assignments to a protected variable or its elements, including `++`, `+=`,
  and range assignment;
- calls to `append` whose first argument is a protected variable or a slice of
  one.

```go
digits[0] = 1                // assignment to digits
names = append(names, "eve") // assignment to names
_ = append(names, "eve")     // appending to names
```

For slices, the marker may be placed on a top-level `var` declaration, on an
individual spec in a grouped `var` block, or in a trailing comment. Markers
are exported as analysis facts, so assignments to exported protected variables
from other packages are reported as well. Annotating anything other than a
top-level array or slice is itself reported as an error.

## Opting out

Diagnostics can be suppressed with golangci-lint-style `//nolint` directives:

```go
names[0] = "override" //nolint:constarr
```

A standalone directive at the start of a line suppresses the following block
or declaration:

```go
//nolint:constarr
func loadTable() {
	digits[0] = 1
}
```

`//nolint` and `//nolint:all` suppress all linters, and comma-separated lists
such as `//nolint:constarr,unused` are supported. A directive can include an
explanation, for example
`//nolint:constarr // initialized incrementally by init`.

## Usage

Run the bundled single-analyzer command:

```sh
go run github.com/skalt/constarr.go/cmd/constarr ./...
```

Or use `constarr.Analyzer` with your preferred `go/analysis` driver.
