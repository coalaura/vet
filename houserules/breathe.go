package houserules

import (
	"go/ast"
	"go/token"
	"go/types"
	"sort"

	"golang.org/x/tools/go/analysis"
)

var Breathe = &analysis.Analyzer{
	Name: "breathe",
	Doc:  "reports spacing violations around declarations, error checks, control flow, function literals, multiline struct and map literals, multiline calls, returns, branches and mutex operations",
	Run:  runBreathe,
}

func runBreathe(pass *analysis.Pass) (any, error) {
	pass, err := sourcePass(pass)
	if err != nil {
		return nil, err
	}

	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}

		checkFunctionDeclarationSpacing(pass, file)

		ast.Inspect(file, func(current ast.Node) bool {
			switch node := current.(type) {
			case *ast.BlockStmt:
				checkSpacing(pass, file, node.List)
			case *ast.CaseClause:
				checkSpacing(pass, file, node.Body)
			case *ast.CommClause:
				checkSpacing(pass, file, node.Body)
			case *ast.FuncDecl:
				checkFunctionBody(pass, node.Body, node.Pos())
			case *ast.FuncLit:
				checkFunctionBody(pass, node.Body, node.Pos())
			case *ast.IfStmt:
				checkConditionFunctionLiterals(pass, node.Cond)
			case *ast.ForStmt:
				checkConditionFunctionLiterals(pass, node.Cond)
			}

			return true
		})
	}

	return nil, nil
}

func checkFunctionDeclarationSpacing(pass *analysis.Pass, file *ast.File) {
	for index := 1; index < len(file.Decls); index++ {
		previous, previousOK := file.Decls[index-1].(*ast.FuncDecl)
		current, currentOK := file.Decls[index].(*ast.FuncDecl)

		if !previousOK || !currentOK {
			continue
		}

		position := spacingPosition(pass, file, previous, current)
		if position.IsValid() {
			pass.Reportf(position, "missing blank line between function declarations")
		}
	}
}

func checkSpacing(pass *analysis.Pass, file *ast.File, statements []ast.Stmt) {
	for index := 1; index < len(statements); index++ {
		previous := statements[index-1]
		current := statements[index]

		position := spacingPosition(pass, file, previous, current)
		if position.IsValid() {
			reason := statementSpacingReason(pass, file, statements, index)
			if reason != "" {
				pass.Reportf(position, "missing blank line %s", reason)
			}
		} else if isSimpleErrorCheck(pass, previous, current) {
			pass.Reportf(current.Pos(), "blank line before simple error check")
		}

		checkIntroductionBoundary(pass, file, statements, index, position.IsValid())
	}
}

func isSimpleErrorCheck(pass *analysis.Pass, previous, next ast.Stmt) bool {
	return isErrorCheck(pass, previous, next) && !isMultiline(pass, previous)
}

func isMultiline(pass *analysis.Pass, node ast.Node) bool {
	return pass.Fset.PositionFor(node.Pos(), false).Line < pass.Fset.PositionFor(node.End(), false).Line
}

func isErrorCheck(pass *analysis.Pass, previous, next ast.Stmt) bool {
	assignment, ok := unlabel(previous).(*ast.AssignStmt)
	if !ok {
		return false
	}

	ifStatement, ok := unlabel(next).(*ast.IfStmt)
	if !ok || ifStatement.Init != nil {
		return false
	}

	condition, ok := unparen(ifStatement.Cond).(*ast.BinaryExpr)
	if !ok || condition.Op != token.NEQ {
		return false
	}

	checked := condition.X
	if isNilExpression(checked) {
		checked = condition.Y
	} else if !isNilExpression(condition.Y) {
		return false
	}

	errorObject := types.Universe.Lookup("error")
	checkedType := pass.TypesInfo.TypeOf(checked)

	if errorObject == nil || checkedType == nil || !types.AssignableTo(checkedType, errorObject.Type()) {
		return false
	}

	for _, target := range assignment.Lhs {
		if sameExpression(pass, target, checked) {
			return true
		}
	}

	return false
}

func isNilExpression(expression ast.Expr) bool {
	identifier, ok := unparen(expression).(*ast.Ident)

	return ok && identifier.Name == "nil"
}

// spacingPosition returns the insertion point before any leading comments,
// or token.NoPos if a blank line already separates the nodes.
func spacingPosition(pass *analysis.Pass, file *ast.File, previous, current ast.Node) token.Pos {
	end := previous.End()
	start := current.Pos()

	lastLine := pass.Fset.PositionFor(end, false).Line
	currentLine := pass.Fset.PositionFor(start, false).Line

	if currentLine <= lastLine+1 {
		return start
	}

	first := sort.Search(len(file.Comments), func(index int) bool {
		return file.Comments[index].Pos() >= end
	})

	position := start

	for _, group := range file.Comments[first:] {
		if group.Pos() >= start {
			break
		}

		line := pass.Fset.PositionFor(group.Pos(), false).Line
		if line > lastLine+1 {
			return token.NoPos
		}

		// Leave trailing comments on the preceding line.
		if line > lastLine && position == start {
			position = group.Pos()
		}

		lastLine = pass.Fset.PositionFor(group.End(), false).Line
	}

	if currentLine > lastLine+1 {
		return token.NoPos
	}

	return position
}

// statementSpacingReason selects one diagnostic for the boundary. Feeder
// lookbacks consult the same decision so they cannot report it a second time.
func statementSpacingReason(pass *analysis.Pass, file *ast.File, statements []ast.Stmt, index int) string {
	previous := statements[index-1]
	next := statements[index]

	if canGroupVarStatements(pass, previous, next) {
		return ""
	}

	if containsFunctionLiteral(previous) {
		return "after function literal"
	}

	if containsFunctionLiteral(next) {
		return "before function literal"
	}

	multiline := isMultiline(pass, previous)

	if isControlFlow(previous) && (!isIf(previous) || multiline) {
		return "after control-flow block"
	}

	if isVarDeclaration(previous) {
		return "after var declaration"
	}

	if isVarDeclaration(next) {
		return "before var declaration"
	}

	mutexBoundary := mutexSpacingBoundary(pass, file, statements, index)
	if mutexBoundary != "" {
		return mutexBoundary
	}

	branchToken, _ := separatedBranchToken(next)

	switch branchToken {
	case token.BREAK:
		return "before break"
	case token.CONTINUE:
		return "before continue"
	}

	returnStatement, isReturn := unlabel(next).(*ast.ReturnStmt)
	if isReturn && !introducesReturn(pass, previous, returnStatement) {
		return "before return: only a statement feeding its result may sit directly above"
	}

	if isControlFlow(next) {
		if !introduces(pass, previous, next) {
			return "before control-flow block: only a statement feeding its condition may sit directly above"
		}

		if multiline && isErrorCheck(pass, previous, next) {
			return "before error check with multiline assignment"
		}

		introductionStart := introductionGroupStart(pass, file, statements, index)
		if index-introductionStart > 1 {
			return "before control-flow block: multiple statements feed its condition"
		}
	}

	if multiline {
		return multilineSpacingReason(pass, previous)
	}

	return ""
}

func multilineSpacingReason(pass *analysis.Pass, statement ast.Stmt) string {
	statement = unlabel(statement)

	var reason string

	ast.Inspect(statement, func(current ast.Node) bool {
		if reason != "" {
			return false
		}

		switch node := current.(type) {
		case ast.Stmt:
			return node == statement
		case *ast.CallExpr:
			// A conversion can wrap a multiline call, so inspect its argument.
			if isMultiline(pass, node) && !pass.TypesInfo.Types[unparen(node.Fun)].IsType() {
				reason = "after multiline function call"
			}
		case *ast.CompositeLit:
			if !isMultiline(pass, node) {
				return false
			}

			literalType := pass.TypesInfo.TypeOf(node)
			if literalType == nil {
				return true
			}

			switch literalType.Underlying().(type) {
			case *types.Struct:
				reason = "after multiline struct literal"
			case *types.Map:
				reason = "after multiline map literal"
			}
		}

		return reason == ""
	})

	return reason
}

func checkFunctionBody(pass *analysis.Pass, body *ast.BlockStmt, position token.Pos) {
	if body == nil || len(body.List) == 0 {
		return
	}

	openingLine := pass.Fset.Position(body.Lbrace).Line
	closingLine := pass.Fset.Position(body.Rbrace).Line
	firstLine := pass.Fset.Position(body.List[0].Pos()).Line
	lastLine := pass.Fset.Position(body.List[len(body.List)-1].End()).Line

	if openingLine == firstLine || lastLine == closingLine {
		pass.Reportf(position, "function literal body must start and end on separate lines")
	}
}

func checkConditionFunctionLiterals(pass *analysis.Pass, condition ast.Expr) {
	if condition == nil {
		return
	}

	ast.Inspect(condition, func(current ast.Node) bool {
		function, ok := current.(*ast.FuncLit)
		if !ok {
			return true
		}

		pass.Reportf(function.Pos(), "function literal in condition must be assigned before use")

		return false
	})
}

func checkIntroductionBoundary(pass *analysis.Pass, file *ast.File, statements []ast.Stmt, index int, adjacent bool) {
	if !isIf(statements[index]) {
		return
	}

	introductionStart := introductionGroupStart(pass, file, statements, index)
	if introductionStart == index || introductionStart == 0 {
		return
	}

	introductionCount := index - introductionStart

	// An isolated feeder separated from its if need not start a new section.
	if introductionCount == 1 && !adjacent {
		return
	}

	beforeIntroduction := statements[introductionStart-1]
	firstIntroduction := statements[introductionStart]

	position := spacingPosition(pass, file, beforeIntroduction, firstIntroduction)
	if !position.IsValid() {
		return
	}

	// Ordinary boundary rules take precedence over feeder-specific spacing.
	if statementSpacingReason(pass, file, statements, introductionStart) != "" {
		return
	}

	// Keep declarations groupable and a single lock attached to protected work.
	if canGroupVarStatements(pass, beforeIntroduction, firstIntroduction) || mutexOperation(pass, beforeIntroduction) != mutexNone {
		return
	}

	if introductionCount == 1 {
		pass.Reportf(position, "missing blank line before statement feeding control-flow block")

		return
	}

	pass.Reportf(position, "missing blank line before statements feeding control-flow block")
}

func introductionGroupStart(pass *analysis.Pass, file *ast.File, statements []ast.Stmt, index int) int {
	next := statements[index]
	start := index - 1

	if !introduces(pass, statements[start], next) {
		return index
	}

	for start > 0 {
		candidate := statements[start-1]
		if !introduces(pass, candidate, next) {
			break
		}

		if !spacingPosition(pass, file, candidate, statements[start]).IsValid() {
			break
		}

		start--
	}

	return start
}

// introduces reports whether previous updates a value that appears in the
// header of the control-flow statement next.
func introduces(pass *analysis.Pass, previous, next ast.Stmt) bool {
	if !isIf(next) {
		return false
	}

	switch statement := unlabel(previous).(type) {
	case *ast.AssignStmt:
		for _, target := range statement.Lhs {
			if headerUsesExpression(pass, next, target) {
				return true
			}
		}
	case *ast.IncDecStmt:
		return headerUsesExpression(pass, next, statement.X)
	}

	return false
}

func introducesReturn(pass *analysis.Pass, previous ast.Stmt, returnStatement *ast.ReturnStmt) bool {
	assignment, ok := unlabel(previous).(*ast.AssignStmt)
	if !ok {
		return false
	}

	for _, result := range returnStatement.Results {
		for _, target := range assignment.Lhs {
			if nodeUsesExpression(pass, result, target, false) {
				return true
			}
		}
	}

	return false
}

func headerUsesExpression(pass *analysis.Pass, statement ast.Stmt, target ast.Expr) bool {
	header, ok := unlabel(statement).(*ast.IfStmt)
	if !ok {
		return false
	}

	initializer, isAssignment := header.Init.(*ast.AssignStmt)
	if isAssignment {
		// Initializer targets are writes, not reads of the preceding value.
		for _, value := range initializer.Rhs {
			if nodeUsesExpression(pass, value, target, true) {
				return true
			}
		}

		for _, destination := range initializer.Lhs {
			if assignmentTargetUsesExpression(pass, destination, target) {
				return true
			}
		}

		for _, destination := range initializer.Lhs {
			// Replacing the target or any part of its address invalidates the
			// previous result, e.g. changing the index in values[index].
			if nodeUsesExpression(pass, target, destination, false) {
				return false
			}
		}
	} else if nodeUsesExpression(pass, header.Init, target, true) {
		return true
	}

	return nodeUsesExpression(pass, header.Cond, target, true)
}

func containsFunctionLiteral(statement ast.Stmt) bool {
	statement = unlabel(statement)
	if isControlFlow(statement) {
		return false
	}

	found := false
	root := ast.Node(statement)

	ast.Inspect(root, func(current ast.Node) bool {
		if found {
			return false
		}

		if current != root {
			_, isNestedStatement := current.(ast.Stmt)
			if isNestedStatement {
				return false
			}
		}

		_, found = current.(*ast.FuncLit)

		return !found
	})

	return found
}

func isControlFlow(statement ast.Stmt) bool {
	switch unlabel(statement).(type) {
	case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
		return true
	}

	return false
}

func isIf(statement ast.Stmt) bool {
	_, ok := unlabel(statement).(*ast.IfStmt)

	return ok
}

func separatedBranchToken(statement ast.Stmt) (token.Token, bool) {
	branch, ok := unlabel(statement).(*ast.BranchStmt)
	if !ok {
		return token.ILLEGAL, false
	}

	return branch.Tok, branch.Tok == token.BREAK || branch.Tok == token.CONTINUE
}

func unlabel(statement ast.Stmt) ast.Stmt {
	labeled, ok := statement.(*ast.LabeledStmt)
	if ok {
		return labeled.Stmt
	}

	return statement
}
