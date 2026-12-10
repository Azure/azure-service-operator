/*
* Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
*/

package comparisons

import (
	"github.com/Azure/azure-service-operator/v2/internal/set"
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astbuilder"
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astmodel"
	"github.com/dave/dst"
)

// knownDiffableValueTypes contains the set of external type names that are known to be diffable as values,
// that is their implementation of Diffable[T] is for the value type itself
var knownDiffableValueTypes = set.Make[astmodel.ExternalTypeName](
	astmodel.PropertyBagType,
	astmodel.ConfigMapReferenceType,
)

// knownDiffablePointerTypes contains the set of external type names that are known to be diffable as pointers,
// that is their implementation of Diffable[T] is for the pointer type
var knownDiffablePointerTypes = set.Make[astmodel.ExternalTypeName](
	astmodel.ResourceReferenceType,
	astmodel.SecretDestinationType,
	astmodel.ConfigMapDestinationType,
	astmodel.DestinationExpressionType,
	astmodel.KnownResourceReferenceType,
	astmodel.WellKnownResourceReferenceType,
)

func compareKnownDiffableValues(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	if _, ok := astmodel.AsOptionalType(propertyType); ok {
		// We don't handle optional types here
		return nil, nil
	}

	et, ok := astmodel.AsExternalTypeName(propertyType)
	if !ok {
		// Can't be a known diffable type if it's not an external type name
		return nil, nil
	}

	if !knownDiffableValueTypes.Contains(et) && !knownDiffablePointerTypes.Contains(et) {
		// Not an external type we know how to diff
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// Generated code:
		// result.AddPropertyDiff(<property, <selfReader>.DiffWith(<otherReader>))

		// If the underlying type requires a pointer parameter, take a reference
		reader := otherReader
		if knownDiffablePointerTypes.Contains(et) {
			reader = astbuilder.AddrOf(otherReader)
		}

		// Compute the difference
		diffWith := astbuilder.CallExpr(
			selfReader,
			"DiffWith",
			reader,
		)

		// Add the difference to the comparison context
		comparison := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyDiff",
			astbuilder.StringLiteral(propertyName),
			diffWith,
		)

		return astbuilder.Statements(comparison), nil
	}, nil
}

func compareOptionalKnownDiffableValues(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	// Require optional types
	ot, ok := astmodel.AsOptionalType(propertyType)
	if !ok {
		return nil, nil
	}

	// Require an external type name
	et, ok := astmodel.AsExternalTypeName(ot.Element())
	if !ok {
		return nil, nil
	}

	// Require a known diffable type
	if !knownDiffableValueTypes.Contains(et) && !knownDiffablePointerTypes.Contains(et) {
		return nil, nil
	}

	// Create a comparison for the underlying type of the optional property
	compareValues, err := CreatePropertyComparison(
		propertyName,
		ot.Element(),
		comparisonContext,
	)
	if err != nil {
		return nil, err
	}
	if compareValues == nil {
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// result.AddPropertyf(propertyName, "extra value")
		extra := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyf",
			astbuilder.StringLiteral(propertyName),
			astbuilder.StringLiteralf("extra %s", et.Name()),
		)

		// result.AddPropertyf(propertyName, "missing value")
		missing := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyf",
			astbuilder.StringLiteral(propertyName),
			astbuilder.StringLiteralf("missing %s", et.Name()),
		)

		// if <self> == nil { extra }
		ifExtra := astbuilder.IfNil(
			selfReader,
			extra,
		)

		// if <other> == nil { missing }
		ifMissing := astbuilder.IfNil(
			otherReader,
			missing,
		)

		// If the underlying type requires a value parameter, dereference the other reader
		reader := otherReader
		if knownDiffableValueTypes.Contains(et) {
			reader = astbuilder.Dereference(otherReader)
		}

		// result.AddPropertyDiff(propertyName, <self>.<property>.DiffWith(<other>.<property>))
		compareValuesStmts, err := compareValues(selfReader, reader, context)
		if err != nil {
			return nil, err
		}

		// if <self> == nil { extra } else if <other> == nil { missing }
		ifExtra.Else = ifMissing
		// else { compareValuesStmts }
		ifMissing.Else = astbuilder.StatementBlock(compareValuesStmts...)

		// if <self> != <other> { ifExtra }
		condition := astbuilder.SimpleIf(
			astbuilder.AreNotEqual(selfReader, otherReader),
			ifExtra,
		)

		return astbuilder.Statements(condition), nil
	}, nil
}

func compareArrayOfKnownDiffableValues(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	at, ok := astmodel.AsArrayType(propertyType)
	if !ok {
		return nil, nil
	}

	et, ok := astmodel.AsExternalTypeName(at.Element())
	if !ok {
		return nil, nil
	}

	if !knownDiffableValueTypes.Contains(et) && !knownDiffablePointerTypes.Contains(et) {
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		diffPkg := context.MustGetImportedPackageName(astmodel.GenRuntimeDiffReference)

		// diff.CompareSlices(<self>, <other>)
		diffCall := astbuilder.CallQualifiedFunc(
			diffPkg,
			"CompareSlices",
			selfReader,
			otherReader,
		)

		// result.AddPropertyDiff(propertyName, diffCall)
		comparison := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyDiff",
			astbuilder.StringLiteral(propertyName),
			diffCall,
		)

		return astbuilder.Statements(comparison), nil
	}, nil
}
