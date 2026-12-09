/*
* Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
*/

package comparisons

import (
	"github.com/dave/dst"

	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astbuilder"
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astmodel"
)

// knownHelpers is a set of helper functions for comparing specific types.
// When we own the type, they'll implement the `diff.Diffable` interface, but we can't apply that to external types.
// For those, we create helpers that know how to compare them, and list them here.
var knownHelpers = map[astmodel.TypeName]struct {
	pkg  astmodel.ExternalPackageReference
	name string
}{
	astmodel.ConditionType: {
		pkg:  astmodel.GenRuntimeDiffReference,
		name: "CompareConditions",
	},
	astmodel.JSONType: {
		pkg:  astmodel.GenRuntimeDiffReference,
		name: "CompareJSON",
	},
	astmodel.PropertyBagType: {
		pkg:  astmodel.GenRuntimeDiffReference,
		name: "CompareMapsOfStrings",
	},
}

func compareKnownTypesViaHelpers(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	// Exclude optional types
	if _, ok := astmodel.AsOptionalType(propertyType); ok {
		return nil, nil
	}

	tn, ok := astmodel.AsTypeName(propertyType)
	if !ok {
		return nil, nil
	}

	helper, ok := knownHelpers[tn]
	if !ok {
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		helperPkg := context.MustGetImportedPackageName(helper.pkg)

		// <package>.<helper>(<self>, <other>)
		diffCall := astbuilder.CallQualifiedFunc(
			helperPkg,
			helper.name,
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

func compareArrayOfKnownTypesViaHelpers(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	at, ok := astmodel.AsArrayType(propertyType)
	if !ok {
		return nil, nil
	}

	tn, ok := astmodel.AsTypeName(at.Element())
	if !ok {
		return nil, nil
	}

	helper, ok := knownHelpers[tn]
	if !ok {
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		diffPkg := context.MustGetImportedPackageName(astmodel.GenRuntimeDiffReference)
		helperPkg := context.MustGetImportedPackageName(helper.pkg)

		// diff.CompareSlicesByFunc(<self>, <other>, <package>.<helper>)
		diffCall := astbuilder.CallQualifiedFunc(
			diffPkg,
			"CompareSlicesByFunc",
			selfReader,
			otherReader,
			astbuilder.Selector(dst.NewIdent(helperPkg), helper.name),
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

func compareMapOfKnownTypesViaHelpers(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	mt, ok := astmodel.AsMapType(propertyType)
	if !ok {
		return nil, nil
	}

	if !astmodel.TypeEquals(mt.KeyType(), astmodel.StringType) {
		return nil, nil
	}

	tn, ok := astmodel.AsTypeName(mt.ValueType())
	if !ok {
		return nil, nil
	}

	helper, ok := knownHelpers[tn]
	if !ok {
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		diffPkg := context.MustGetImportedPackageName(astmodel.GenRuntimeDiffReference)
		helperPkg := context.MustGetImportedPackageName(helper.pkg)

		// diff.CompareMapsByFunc(<self>, <other>, <package>.<helper>)
		diffCall := astbuilder.CallQualifiedFunc(
			diffPkg,
			"CompareMapsByFunc",
			selfReader,
			otherReader,
			astbuilder.Selector(dst.NewIdent(helperPkg), helper.name),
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
