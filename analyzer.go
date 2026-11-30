// Package constarr provides an analysis pass that treats top-level arrays as
// immutable, along with slices marked with a //constarr:immutable comment.
//
// Every top-level fixed-size array is protected automatically. The
// //constarr:immutable marker is only required for slices. It may appear in
// the doc comment of a top-level var declaration, in the doc comment of a spec
// inside a grouped var declaration, or in the trailing line comment of a spec.
// For example:
//
//	var digits = [...]int{0, 1, 2, 3}
//
//	//constarr:immutable
//	var names = []string{"alice", "bob"}
//
// Assignments to protected variables (including assignments to their elements)
// and appends to them are reported as diagnostics. Markers are exported as
// analysis facts, so assignments from other packages are reported too.
// Diagnostics can be suppressed with golangci-lint-style //nolint:constarr
// directives, including block-level and file-level use.
package constarr

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	// Marker is the comment marker used to annotate an array or slice.
	Marker       = "constarr:immutable"
	analyzerName = "constarr"
)

// Analyzer reports assignments and appends to top-level arrays and slices
// marked with //constarr:immutable.
var Analyzer = &analysis.Analyzer{
	Name:      analyzerName,
	Doc:       "report mutation of top-level arrays and marked slices",
	Run:       run,
	FactTypes: []analysis.Fact{new(constArrFact)},
}

// constArrFact records that a package-level variable is immutable so that
// assignments in other packages can be checked.
type constArrFact struct{}

func (*constArrFact) AFact() {}

func (*constArrFact) String() string { return Marker }

type target struct {
	name string
}

type resolver struct {
	pass    *analysis.Pass
	targets map[*types.Var]*target
	reportf func(token.Pos, string, ...any)
}

type nolintRange struct {
	from    int
	to      int
	column  int
	all     bool
	linters map[string]bool
}

type nolintFilter struct {
	fset   *token.FileSet
	ranges map[string][]nolintRange
}

func newNolintFilter(pass *analysis.Pass) *nolintFilter {
	filter := &nolintFilter{
		fset:   pass.Fset,
		ranges: make(map[string][]nolintRange),
	}
	for _, file := range pass.Files {
		filter.addFile(file)
	}
	return filter
}

func (f *nolintFilter) addFile(file *ast.File) {
	filename := f.fset.Position(file.Pos()).Filename

	var inline []nolintRange
	for _, group := range file.Comments {
		for _, comment := range group.List {
			all, linters, ok := parseNolint(comment.Text)
			if !ok {
				continue
			}
			start := f.fset.Position(group.Pos())
			end := f.fset.Position(group.End())
			inline = append(inline, nolintRange{
				from:    start.Line,
				to:      end.Line,
				column:  start.Column,
				all:     all,
				linters: linters,
			})
		}
	}
	if len(inline) == 0 {
		return
	}

	f.ranges[filename] = append(f.ranges[filename], inline...)

	// A standalone directive at the start of a line applies to the block of
	// code that follows it, matching golangci-lint's block-level nolint
	// behavior.
	ast.Inspect(file, func(node ast.Node) bool {
		if node == nil {
			return true
		}
		start := f.fset.Position(node.Pos())
		end := f.fset.Position(node.End())
		for _, r := range inline {
			if r.to != start.Line-1 || r.column != start.Column {
				continue
			}
			expanded := r
			if expanded.to < end.Line {
				expanded.to = end.Line
			}
			f.ranges[filename] = append(f.ranges[filename], expanded)
		}
		return true
	})
}

func (f *nolintFilter) suppressed(pos token.Pos) bool {
	position := f.fset.Position(pos)
	for _, r := range f.ranges[position.Filename] {
		if position.Line < r.from || position.Line > r.to {
			continue
		}
		if r.all || r.linters[analyzerName] {
			return true
		}
	}
	return false
}

func parseNolint(text string) (all bool, linters map[string]bool, ok bool) {
	switch {
	case strings.HasPrefix(text, "//"):
		text = text[2:]
	case strings.HasPrefix(text, "/*"):
		text = strings.TrimSuffix(text[2:], "*/")
	default:
		return false, nil, false
	}

	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "nolint") {
		return false, nil, false
	}

	rest := text[len("nolint"):]
	if rest == "" {
		return true, nil, true
	}
	if !strings.HasPrefix(rest, ":") {
		return false, nil, false
	}
	rest = rest[1:]

	// Allow an explanation after the directive, e.g.
	// //nolint:constarr // the table is initialized incrementally.
	if i := strings.Index(rest, "//"); i >= 0 {
		rest = rest[:i]
	}
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return false, nil, true
	}

	linters = make(map[string]bool)
	for _, item := range strings.Split(rest, ",") {
		name := strings.ToLower(strings.TrimSpace(item))
		if name == "all" {
			return true, nil, true
		}
		if name != "" {
			linters[name] = true
		}
	}
	return false, linters, true
}

func run(pass *analysis.Pass) (any, error) {
	targets := make(map[*types.Var]*target)

	nolint := newNolintFilter(pass)
	reportf := func(pos token.Pos, format string, args ...any) {
		if nolint.suppressed(pos) {
			return
		}
		pass.Reportf(pos, format, args...)
	}

	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}

			groupMarked := hasMarker(gen.Doc)
			for _, spec := range gen.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				marked := groupMarked || hasMarker(valueSpec.Doc) || hasMarker(valueSpec.Comment)

				for _, name := range valueSpec.Names {
					if name.Name == "_" {
						continue
					}
					obj, ok := pass.TypesInfo.Defs[name].(*types.Var)
					if !ok || obj == nil {
						continue
					}

					switch obj.Type().Underlying().(type) {
					case *types.Array:
						// Top-level fixed-size arrays are immutable without
						// requiring an explicit marker.
						targets[obj] = &target{name: name.Name}
						pass.ExportObjectFact(obj, new(constArrFact))
					case *types.Slice:
						if !marked {
							continue
						}
						targets[obj] = &target{name: name.Name}
						pass.ExportObjectFact(obj, new(constArrFact))
					default:
						if marked {
							reportf(name.Pos(), "//constarr:immutable may only annotate top-level array or slice variables; %s has type %s", name.Name, obj.Type())
						}
					}
				}
			}
		}
	}

	resolver := &resolver{pass: pass, targets: targets, reportf: reportf}
	for _, file := range pass.Files {
		resolver.inspectFile(file)
	}
	return nil, nil
}

func (r *resolver) inspectFile(file *ast.File) {
	// Calls to append that are the direct right-hand side of an assignment to
	// the same target are reported as assignments only, to avoid duplicate
	// diagnostics for a = append(a, ...).
	suppressed := make(map[*ast.CallExpr]bool)

	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.AssignStmt:
			lhsTargets := make(map[*target]bool)
			seen := make(map[*target]bool)
			for _, lhs := range node.Lhs {
				t, ident := r.rootTarget(lhs)
				if t == nil {
					continue
				}
				lhsTargets[t] = true
				if seen[t] {
					continue
				}
				seen[t] = true
				r.reportf(ident.Pos(), "assignment to %s, which is protected by constarr", t.name)
			}

			for _, rhs := range node.Rhs {
				call, ok := ast.Unparen(rhs).(*ast.CallExpr)
				if !ok || !isAppend(r.pass.TypesInfo, call) || len(call.Args) == 0 {
					continue
				}
				if t, _ := r.rootTarget(call.Args[0]); t != nil && lhsTargets[t] {
					suppressed[call] = true
				}
			}

		case *ast.IncDecStmt:
			if t, ident := r.rootTarget(node.X); t != nil {
				r.reportf(ident.Pos(), "assignment to %s, which is protected by constarr", t.name)
			}

		case *ast.RangeStmt:
			if node.Tok == token.DEFINE {
				break
			}
			seen := make(map[*target]bool)
			for _, expr := range []ast.Expr{node.Key, node.Value} {
				if expr == nil {
					continue
				}
				t, ident := r.rootTarget(expr)
				if t == nil || seen[t] {
					continue
				}
				seen[t] = true
				r.reportf(ident.Pos(), "assignment to %s, which is protected by constarr", t.name)
			}

		case *ast.CallExpr:
			if suppressed[node] || !isAppend(r.pass.TypesInfo, node) || len(node.Args) == 0 {
				break
			}
			if t, _ := r.rootTarget(node.Args[0]); t != nil {
				r.reportf(node.Pos(), "appending to %s, which is protected by constarr", t.name)
			}
		}
		return true
	})
}

// rootTarget returns the marked variable at the root of expr, along with the
// identifier that refers to it. Descent through indexing, slicing, pointer
// dereference, field selection, and address-taking lets the analyzer catch
// writes such as arr[0] = 1 and append(arr[:0], 1). Selector expressions also
// handle references to marked variables declared in other packages.
func (r *resolver) rootTarget(expr ast.Expr) (*target, *ast.Ident) {
	switch expr := expr.(type) {
	case *ast.Ident:
		obj, ok := r.pass.TypesInfo.ObjectOf(expr).(*types.Var)
		if !ok {
			return nil, nil
		}
		if t := r.targetFor(obj); t != nil {
			return t, expr
		}

	case *ast.ParenExpr:
		return r.rootTarget(expr.X)

	case *ast.IndexExpr:
		return r.rootTarget(expr.X)

	case *ast.IndexListExpr:
		return r.rootTarget(expr.X)

	case *ast.SliceExpr:
		return r.rootTarget(expr.X)

	case *ast.StarExpr:
		return r.rootTarget(expr.X)

	case *ast.SelectorExpr:
		if obj, ok := r.pass.TypesInfo.ObjectOf(expr.Sel).(*types.Var); ok {
			if t := r.targetFor(obj); t != nil {
				return t, expr.Sel
			}
		}
		return r.rootTarget(expr.X)

	case *ast.UnaryExpr:
		if expr.Op == token.AND {
			return r.rootTarget(expr.X)
		}
	}
	return nil, nil
}

func (r *resolver) targetFor(obj *types.Var) *target {
	if t := r.targets[obj]; t != nil {
		return t
	}
	var fact constArrFact
	if r.pass.ImportObjectFact(obj, &fact) {
		return &target{name: obj.Name()}
	}
	return nil
}
func isAppend(info *types.Info, call *ast.CallExpr) bool {
	ident, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || ident.Name != "append" {
		return false
	}
	builtin, ok := info.ObjectOf(ident).(*types.Builtin)
	return ok && builtin.Name() == "append"
}

func hasMarker(group *ast.CommentGroup) bool {
	if group == nil {
		return false
	}
	for _, comment := range group.List {
		text := comment.Text
		switch {
		case strings.HasPrefix(text, "//"):
			text = text[2:]
		case strings.HasPrefix(text, "/*"):
			text = strings.TrimSuffix(text[2:], "*/")
		}
		for _, field := range strings.Fields(text) {
			if field == Marker {
				return true
			}
		}
	}
	return false
}
