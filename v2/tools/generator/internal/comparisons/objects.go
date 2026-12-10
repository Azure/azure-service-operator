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

	// Require the name of an internal type (one we generate)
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
		// <selfReader>.DiffWith(<otherReader>)
		diffWith := astbuilder.CallExpr(
			selfReader,
			"DiffWith",
			otherReader,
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

func compareOptionalObjectTypes(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	// Require optional types
	ot, ok := astmodel.AsOptionalType(propertyType)
	if !ok {
		return nil, nil
	}

	// Require the name of an internal type (one we generate)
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

	// Create a comparison for the underlying type of the optional property
	compareValues, err := CreatePropertyComparison(
		propertyName,
		ot.Element(),
		comparisonContext,
	)
	if err != nil {
		// Something went wrong, we can't create the conversion
		return nil, err
	}
	if compareValues == nil {
		// No conversion is available for the underlying type
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// result.AddPropertyf(propertyName, "extra <type>")
		extra := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyf",
			astbuilder.StringLiteral(propertyName),
			astbuilder.StringLiteralf("extra %s", it.Name()),
		)

		// result.AddPropertyf(propertyName, "missing <type>")
		missing := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyf",
			astbuilder.StringLiteral(propertyName),
			astbuilder.StringLiteralf("missing %s", it.Name()),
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

		// Compare the underlying values: *<self> and *<other>
		// We have optional object types, we don't need to dereference for the DiffWith call
		compareValuesStmts, err := compareValues(
			selfReader,
			otherReader,
			context,
		)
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
