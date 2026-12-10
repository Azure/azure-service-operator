/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package comparisons

import (
	"go/token"
	"strconv"
	"testing"

	. "github.com/onsi/gomega"

	"github.com/dave/dst"

	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astmodel"
)

func TestFormatForPrimitiveType_ReturnsTypeSpecificFormat(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		typ    *astmodel.PrimitiveType
		format string
	}{
		"string":  {astmodel.StringType, "%s"},
		"integer": {astmodel.IntType, "%d"},
		"uint32":  {astmodel.UInt32Type, "%d"},
		"uint64":  {astmodel.UInt64Type, "%d"},
		"float":   {astmodel.FloatType, "%g"},
		"boolean": {astmodel.BoolType, "%t"},
		"error":   {astmodel.ErrorType, "%s"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)

			g.Expect(formatForPrimitiveType(tc.typ)).To(Equal(tc.format))
		})
	}
}

func TestFormatForPrimitiveType_RejectsUnsupportedTypes(t *testing.T) {
	t.Parallel()

	cases := map[string]struct{ typ *astmodel.PrimitiveType }{
		"ARM ID": {astmodel.ARMIDType},
		"any":    {astmodel.AnyType},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)

			g.Expect(func() {
				formatForPrimitiveType(tc.typ)
			}).To(PanicWith("unsupported primitive type: " + tc.typ.Name()))
		})
	}
}

func TestPrimitiveComparison_ReportsOnlyUnequalValues(t *testing.T) {
	t.Parallel()

	cases := map[string]struct{ typ astmodel.Type }{
		"string":  {astmodel.StringType},
		"integer": {astmodel.IntType},
		"boolean": {astmodel.BoolType},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)

			compare, err := CreatePropertyComparison(
				"display-name", tc.typ, &PropertyComparisonContext{Diffable: "result"},
			)
			g.Expect(err).To(Succeed())
			statements, err := compare(dst.NewIdent("left"), dst.NewIdent("right"))
			g.Expect(err).To(Succeed())
			g.Expect(statements).To(HaveLen(1))
			condition, ok := statements[0].(*dst.IfStmt)
			g.Expect(ok).To(BeTrue())
			binary, ok := condition.Cond.(*dst.BinaryExpr)
			g.Expect(ok).To(BeTrue())
			g.Expect(binary.Op).To(Equal(token.NEQ))
		})
	}
}

func TestPropertyComparison_UsesLiteralDifferencePaths(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		typ      astmodel.Type
		captures int
	}{
		"primitive":          {astmodel.StringType, 1},
		"optional primitive": {astmodel.OptionalStringType, 3},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)

			compare, err := CreatePropertyComparison(
				"display-name", tc.typ, &PropertyComparisonContext{Diffable: "result"},
			)
			g.Expect(err).To(Succeed())
			statements, err := compare(dst.NewIdent("left"), dst.NewIdent("right"))
			g.Expect(err).To(Succeed())
			captures := 0
			for _, statement := range statements {
				dst.Inspect(statement, func(node dst.Node) bool {
					call, ok := node.(*dst.CallExpr)
					if !ok {
						return true
					}
					selector, ok := call.Fun.(*dst.SelectorExpr)
					if !ok || selector.Sel.Name != "AddPropertyf" {
						return true
					}
					captures++
					literal, ok := call.Args[0].(*dst.BasicLit)
					g.Expect(ok).To(BeTrue())
					g.Expect(literal.Kind).To(Equal(token.STRING))
					path, err := strconv.Unquote(literal.Value)
					g.Expect(err).To(Succeed())
					g.Expect(path).To(Equal("display-name"))
					return true
				})
			}
			g.Expect(captures).To(Equal(tc.captures))
		})
	}
}
