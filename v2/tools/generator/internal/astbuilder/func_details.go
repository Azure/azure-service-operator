/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package astbuilder

import (
	"fmt"
	"strings"

	"github.com/dave/dst"
)

type FuncDetails struct {
	ReceiverIdent string
	ReceiverType  dst.Expr
	Name          string
	Comments      []string
	Params        []*dst.Field
	Returns       []*dst.Field
	Body          []dst.Stmt
}

// NewTestFuncDetails returns a FuncDetails for a test method
// Tests require a particular signature, so this makes it simpler to create test functions
func NewTestFuncDetails(testingPackage string, testName string, body ...dst.Stmt) *FuncDetails {
	// Ensure the method name starts with `Test` as required
	var name string
	if strings.HasPrefix(testName, "Test") {
		name = testName
	} else {
		name = "Test_" + testName
	}

	result := &FuncDetails{
		Name: name,
		Body: body,
	}

	result.AddParameter("t", PointerTo(Selector(dst.NewIdent(testingPackage), "T")))

	return result
}

// DefineFunc defines a function (signature, body, etc), like:
//
//	<comment>
//	func <name>(<params...>) (<returns...>) {
//		<body...>
//	}
func (fn *FuncDetails) DefineFunc() (*dst.FuncDecl, error) {
	// Safety check that we are making something valid
	if err := fn.validateFunc(); err != nil {
		return nil, err
	}

	var comment dst.Decorations
	if len(fn.Comments) > 0 {
		fn.Comments[0] = fmt.Sprintf("// %s %s", fn.Name, fn.Comments[0])
		AddComments(&comment, fn.Comments)
	}

	result := &dst.FuncDecl{
		Name: dst.NewIdent(fn.Name),
		Decs: dst.FuncDeclDecorations{
			NodeDecs: dst.NodeDecs{
				Before: dst.EmptyLine,
				After:  dst.EmptyLine,
				Start:  comment,
			},
		},
		Type: &dst.FuncType{
			Params: &dst.FieldList{
				List: fn.Params,
			},
			Results: &dst.FieldList{
				List: fn.Returns,
			},
		},
		Body: &dst.BlockStmt{
			// Calling Statements will filter out any nil statements, helping creation of the fn go simpler
			List: Statements(fn.Body),
		},
	}

	return result, nil
}

func (fn *FuncDetails) validateFunc() error {
	if fn.ReceiverIdent != "" || fn.ReceiverType != nil {
		return fmt.Errorf("Cannot specify receiver for a function")
	}

	return nil
}

// DefineInline function literal, suitable for use in an expression, like:
//
//	func(<params...>) (<returns...>) {
//		<body...>
//	}
func (fn *FuncDetails) DefineInline() (*dst.FuncLit, error) {
	if err := fn.validateInline(); err != nil {
		return nil, err
	}

	result := &dst.FuncLit{
		Type: &dst.FuncType{
			Params: &dst.FieldList{
				List: fn.Params,
			},
			Results: &dst.FieldList{
				List: fn.Returns,
			},
		},
		Body: &dst.BlockStmt{
			List: Statements(fn.Body),
		},
	}

	return result, nil
}

func (fn *FuncDetails) validateInline() error {
	if fn.ReceiverIdent != "" || fn.ReceiverType != nil {
		return fmt.Errorf("Cannot specify receiver for an inline function")
	}

	return nil
}

// DefineLiteral defines a variable initialized with a function literal, like:
//
//	<comment>
//	<name> := func(<params...>) (<returns...>) {
//		<body...>
//	}
func (fn *FuncDetails) DefineLiteral() (*dst.AssignStmt, error) {
	if err := fn.validateLiteral(); err != nil {
		return nil, err
	}

	var comment dst.Decorations
	if len(fn.Comments) > 0 {
		fn.Comments[0] = fmt.Sprintf("// %s %s", fn.Name, fn.Comments[0])
		AddComments(&comment, fn.Comments)
	}

	literal := &dst.FuncLit{
		Type: &dst.FuncType{
			Params: &dst.FieldList{
				List: fn.Params,
			},
			Results: &dst.FieldList{
				List: fn.Returns,
			},
		},
		Body: &dst.BlockStmt{
			List: Statements(fn.Body),
		},
	}

	result := ShortDeclaration(fn.Name, literal)
	result.Decs.NodeDecs = dst.NodeDecs{
		Before: dst.EmptyLine,
		After:  dst.EmptyLine,
		Start:  comment,
	}

	return result, nil
}

func (fn *FuncDetails) validateLiteral() error {
	if fn.ReceiverIdent != "" || fn.ReceiverType != nil {
		return fmt.Errorf("Cannot specify receiver for an inline function literal")
	}

	return nil
}

// DefineMethod defines a method (receiver, signature, body, etc), like:
//
//	<comment>
//	func (<receiverIdent> <receiverType>) <name>(<params...>) (<returns...>) {
//		<body...>
//	}
func (fn *FuncDetails) DefineMethod() (*dst.FuncDecl, error) {
	// Safety check that we are making something valid
	if err := fn.validateMethod(); err != nil {
		return nil, err
	}

	var comment dst.Decorations
	if len(fn.Comments) > 0 {
		fn.Comments[0] = fmt.Sprintf("// %s %s", fn.Name, fn.Comments[0])
		AddComments(&comment, fn.Comments)
	}

	result := &dst.FuncDecl{
		Name: dst.NewIdent(fn.Name),
		Decs: dst.FuncDeclDecorations{
			NodeDecs: dst.NodeDecs{
				Before: dst.EmptyLine,
				After:  dst.EmptyLine,
				Start:  comment,
			},
		},
		Type: &dst.FuncType{
			Params: &dst.FieldList{
				List: fn.Params,
			},
			Results: &dst.FieldList{
				List: fn.Returns,
			},
		},
		Body: &dst.BlockStmt{
			// Calling Statements will filter out any nil statements, helping creation of the fn go simpler
			List: Statements(fn.Body),
		},
	}

	field := &dst.Field{
		Names: []*dst.Ident{
			dst.NewIdent(fn.ReceiverIdent),
		},
		Type: fn.ReceiverType,
	}

	recv := dst.FieldList{
		List: []*dst.Field{field},
	}

	result.Recv = &recv

	return result, nil
}

func (fn *FuncDetails) validateMethod() error {
	if fn.ReceiverIdent == "" || fn.ReceiverType == nil {
		return fmt.Errorf("Must specify receiver for a method")
	}

	return nil
}

// DefineFuncHeader defines a function header like:
//
//	<comment>
//	func (<receiverIdent> <receiverType>) <name>(<params...>) (<returns...>)
func (fn *FuncDetails) DefineFuncHeader() (*dst.FuncDecl, error) {
	// Safety check that we are making something valid
	if err := fn.validateFuncHeader(); err != nil {
		return nil, err
	}

	var comment dst.Decorations
	if len(fn.Comments) > 0 {
		fn.Comments[0] = fmt.Sprintf("// %s %s", fn.Name, fn.Comments[0])
		AddComments(&comment, fn.Comments)
	}

	result := &dst.FuncDecl{
		Name: dst.NewIdent(fn.Name),
		Decs: dst.FuncDeclDecorations{
			NodeDecs: dst.NodeDecs{
				Before: dst.EmptyLine,
				After:  dst.EmptyLine,
				Start:  comment,
			},
		},
		Type: &dst.FuncType{
			Params: &dst.FieldList{
				List: fn.Params,
			},
			Results: &dst.FieldList{
				List: fn.Returns,
			},
		},
	}

	return result, nil
}

func (fn *FuncDetails) validateFuncHeader() error {
	if fn.ReceiverIdent != "" || fn.ReceiverType != nil {
		return fmt.Errorf("Cannot specify receiver for a function header")
	}

	if len(fn.Body) > 0 {
		return fmt.Errorf("Cannot specify body for a function header")
	}

	return nil
}

// AddStatements adds additional statements to the function
func (fn *FuncDetails) AddStatements(statements ...dst.Stmt) {
	fn.Body = append(fn.Body, statements...)
}

// AddParameter adds another parameter to the function definition
func (fn *FuncDetails) AddParameter(id string, parameterType dst.Expr) {
	field := &dst.Field{
		Names: []*dst.Ident{dst.NewIdent(id)},
		Type:  parameterType,
	}
	fn.Params = append(fn.Params, field)
}

// AddReturns adds (possibly many) return values to the function definition
func (fn *FuncDetails) AddReturns(types ...string) {
	for _, t := range types {
		fn.AddReturn(dst.NewIdent(t))
	}
}

// AddReturn adds a single return value to the function definition
func (fn *FuncDetails) AddReturn(expr dst.Expr) {
	field := &dst.Field{
		Type: expr,
	}
	fn.Returns = append(fn.Returns, field)
}

// AddComments adds multiple comments to the function declaration
func (fn *FuncDetails) AddComments(comment ...string) {
	fn.Comments = append(fn.Comments, comment...)
}
