/*
* Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
*/

package comparisons

import (
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astbuilder"
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astmodel"
	"github.com/dave/dst"
)

func compareEnums(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	// Exclude optional types
	if _, ok := astmodel.AsOptionalType(propertyType); ok {
		return nil, nil
	}

	// Require an internal type name
	it, ok := astmodel.AsInternalTypeName(propertyType)
	if !ok {
		return nil, nil
	}

	// Look up the referenced type
	def, err := comparisonContext.Definitions.GetDefinition(it)
	if err != nil {
		return nil, err
	}

	// Require an enum
	et, ok := astmodel.AsEnumType(def.Type())
	if !ok {
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// result.AddPropertyf(propertyName, "expected <self>, got <other>", self, other)
		capture := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyf",
			astbuilder.StringLiteral(propertyName),
			astbuilder.StringLiteralf(
				"expected %s, got %s",
				formatForPrimitiveType(et.BaseType()),
				formatForPrimitiveType(et.BaseType()),
			),
			selfReader,
			otherReader,
		)

		// <self> != <other>
		var different dst.Expr = astbuilder.AreNotEqual(selfReader, otherReader)
		if et.BaseType() == astmodel.StringType {
			stringsPkg := context.MustGetImportedPackageName(astmodel.StringsReference)

			// !strings.EqualFold(string(<self>), string(<other>))
			different = astbuilder.NotExpr(
				astbuilder.CallQualifiedFunc(
					stringsPkg,
					"EqualFold",
					astbuilder.CallFunc("string", selfReader),
					astbuilder.CallFunc("string", otherReader),
				),
			)
		}

		// if different { capture }
		condition := astbuilder.SimpleIf(
			different,
			capture,
		)

		return astbuilder.Statements(condition), nil
	}, nil
}

func compareOptionalEnums(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	// Require optional types
	ot, ok := astmodel.AsOptionalType(propertyType)
	if !ok {
		return nil, nil
	}

	// Look for an internal type name
	tn, ok := astmodel.AsInternalTypeName(ot)
	if !ok {
		return nil, nil
	}

	// Look up the referenced type
	def, err := comparisonContext.Definitions.GetDefinition(tn)
	if err != nil {
		return nil, err
	}

	// Check for enum type within the definition
	et, ok := astmodel.AsEnumType(def.Type())
	if !ok {
		return nil, nil
	}

	// Create a comparison for the underlying primitive type of the optional property
	compareValues, err := CreatePropertyComparison(
		propertyName,
		et.BaseType(),
		comparisonContext,
	)
	if err != nil {
		// Failed to create comparison for underlying primitive type of optional property
		return nil, err
	}
	if compareValues == nil {
		// No comparison could be created for the underlying primitive type of the optional property
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// When other has an extra value
		// result.AddPropertyf(propertyName, "extra <other>", *other)
		extra := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyf",
			astbuilder.StringLiteral(propertyName),
			astbuilder.StringLiteralf("extra %s", formatForPrimitiveType(et.BaseType())),
			astbuilder.Dereference(otherReader),
		)

		// When other has a missing value
		// result.AddPropertyf(propertyName, "missing <self>", *self)
		missing := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyf",
			astbuilder.StringLiteral(propertyName),
			astbuilder.StringLiteralf("missing %s", formatForPrimitiveType(et.BaseType())),
			astbuilder.Dereference(selfReader),
		)

		// Detect if we have an extra value
		// if <self> == nil { extra }
		ifExtra := astbuilder.IfNil(
			selfReader,
			extra,
		)

		// Detect if we have a missing value
		// if <other> == nil { missing }
		ifMissing := astbuilder.IfNil(
			otherReader,
			missing,
		)

		// Generate statements for comparing the underlying values
		compareValuesStmts, err := compareValues(
			astbuilder.Dereference(selfReader),
			astbuilder.Dereference(otherReader),
			context,
		)
		if err != nil {
			return nil, err
		}

		// Build compound if statement for differences
		ifExtra.Else = ifMissing
		ifMissing.Else = astbuilder.StatementBlock(compareValuesStmts...)

		// Work out if we have a different to report
		condition := astbuilder.SimpleIf(
			astbuilder.AreNotEqual(selfReader, otherReader),
			ifExtra, // Pulls in ifMissing and compareValuesStmts too
		)

		return astbuilder.Statements(condition), nil
	}, nil
}
