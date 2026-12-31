package houserules

import (
	"bytes"
	"go/ast"
	"go/format"
	"os"

	"golang.org/x/tools/go/analysis"
)

const structFragmentPrefix = "type _ "

func checkStructDeclaration(pass *analysis.Pass, file *ast.File, declaration *ast.StructType) {
	if !structFieldsShareLine(pass, declaration.Fields) {
		return
	}

	diagnostic := analysis.Diagnostic{
		Pos:     declaration.Pos(),
		Message: "struct declaration has fields on the same line as a brace or another field: put each field declaration on its own line",
	}

	if !hasComments(file, declaration.Pos(), declaration.End()) {
		replacement, err := formatStructDeclaration(pass, declaration)
		if err == nil {
			diagnostic.SuggestedFixes = []analysis.SuggestedFix{
				{
					Message: "put struct fields and braces on separate lines",
					TextEdits: []analysis.TextEdit{
						{Pos: declaration.Pos(), End: declaration.End(), NewText: replacement},
					},
				},
			}
		}
	}

	pass.Report(diagnostic)
}

func structFieldsShareLine(pass *analysis.Pass, fields *ast.FieldList) bool {
	if len(fields.List) == 0 {
		return false
	}

	previousEnd := pass.Fset.PositionFor(fields.Opening, false).Line

	for _, field := range fields.List {
		if pass.Fset.PositionFor(field.Pos(), false).Line == previousEnd {
			return true
		}

		previousEnd = pass.Fset.PositionFor(field.End(), false).Line
	}

	return pass.Fset.PositionFor(fields.Closing, false).Line == previousEnd
}

func formatStructDeclaration(pass *analysis.Pass, declaration *ast.StructType) ([]byte, error) {
	// Staticcheck's runner leaves the optional ReadFile callback unset.
	readFile := pass.ReadFile
	if readFile == nil {
		readFile = os.ReadFile
	}

	file := pass.Fset.File(declaration.Pos())

	source, err := readFile(file.Name())
	if err != nil {
		return nil, err
	}

	start := file.PositionFor(declaration.Pos(), false)
	opening := file.PositionFor(declaration.Fields.Opening, false)
	closing := file.PositionFor(declaration.Fields.Closing, false)
	prefix := source[file.Offset(file.LineStart(start.Line)):start.Offset]
	indentation := prefix[:len(prefix)-len(bytes.TrimLeft(prefix, " \t"))]

	// Format a declaration fragment to preserve the original indentation and align fields.
	snippet := make([]byte, 0, len(indentation)+len(structFragmentPrefix)+closing.Offset-start.Offset+2)
	snippet = append(snippet, indentation...)
	snippet = append(snippet, structFragmentPrefix...)
	snippet = append(snippet, source[start.Offset:closing.Offset]...)

	if opening.Line == closing.Line {
		snippet = append(snippet, '\n')
	}

	snippet = append(snippet, '}')

	formatted, err := format.Source(snippet)
	if err != nil {
		return nil, err
	}

	formatted = bytes.TrimLeft(formatted, " \t")

	return formatted[len(structFragmentPrefix):], nil
}
