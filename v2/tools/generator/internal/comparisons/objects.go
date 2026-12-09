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

func compareObjects(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	// Exclude optional types
	if _, ok := astmodel.AsOptionalType(propertyType); ok {
		return nil, nil
	}

	// Exclude external types
	it, ok := astmodel.AsInternalTypeName(propertyType)
	if !ok {
		return nil, nil
	}

	// Look up the referenced type
	def, err := comparisonContext.Definitions.GetDefinition(it)
	if err != nil {
		return nil, err
	}

	// Check to see whether it's an object or something else
	if _, ok := astmodel.AsObjectType(def.Type()); !ok {
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// <self>.<property>
		selfObject := astbuilder.Selector(selfReader, propertyName)
		// <other>.<property>
		otherObject := astbuilder.Selector(otherReader, propertyName)

		// <self>.<property>.DiffWith(<other>.<property>)
		diffWith := astbuilder.CallExpr(
			selfObject,
			"DiffWith",
			otherObject,
		)

		// result.AddPropertyDiff(propertyName, <self>.<property>.DiffWith(<other>.<property>))
		comparison := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyDiff",
			astbuilder.StringLiteral(propertyName),
			diffWith,
		)

		return astbuilder.Statements(comparison), nil
	}, nil
}

func compareArrayOfObjects(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	at, ok := astmodel.AsArrayType(propertyType)
	if !ok {
		// Not an array, not supported here
		return nil, nil
	}

	it, ok := astmodel.AsInternalTypeName(at.Element())
	if !ok {
		return nil, nil
	}

	// Look up the referenced type
	def, err := comparisonContext.Definitions.GetDefinition(it)
	if err != nil {
		return nil, err
	}

	// Check to see whether it's an object or something else
	if _, ok := astmodel.AsObjectType(def.Type()); !ok {
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// <self>.<property>
		selfArray := astbuilder.Selector(selfReader, propertyName)
		// <other>.<property>
		otherArray := astbuilder.Selector(otherReader, propertyName)

		diffPkg := context.MustGetImportedPackageName(astmodel.GenRuntimeDiffReference)

		// diff.CompareSlices(<self>.<property>, <other>.<property>)
		diffCall := astbuilder.CallQualifiedFunc(
			diffPkg,
			"CompareSlices",
			selfArray,
			otherArray,
		)

		// result.AddPropertyDiff(propertyName, diff.CompareSlices(<self>.<property>, <other>.<property>))
		comparison := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyDiff",
			astbuilder.StringLiteral(propertyName),
			diffCall,
		)

		return astbuilder.Statements(comparison), nil
	}, nil
}

func compareMapOfObjects(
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

	it, ok := astmodel.AsInternalTypeName(mt.ValueType())
	if !ok {
		return nil, nil
	}

	// Look up the referenced type
	def, err := comparisonContext.Definitions.GetDefinition(it)
	if err != nil {
		return nil, err
	}

	// Check to see whether it's an object or something else
	if _, ok := astmodel.AsObjectType(def.Type()); !ok {
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// <self>.<property>
		selfMap := astbuilder.Selector(selfReader, propertyName)
		// <other>.<property>
		otherMap := astbuilder.Selector(otherReader, propertyName)

		diffPkg := context.MustGetImportedPackageName(astmodel.GenRuntimeDiffReference)

		// diff.CompareMapsOfDiffable(<self>.<property>, <other>.<property>)
		diffCall := astbuilder.CallQualifiedFunc(
			diffPkg,
			"CompareMapsOfDiffable",
			selfMap,
			otherMap,
		)

		// result.AddPropertyDiff(propertyName, diff.CompareMapsOfDiffable(<self>.<property>, <other>.<property>))
		comparison := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyDiff",
			astbuilder.StringLiteral(propertyName),
			diffCall,
		)

		return astbuilder.Statements(comparison), nil
	}, nil
}
