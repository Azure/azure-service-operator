/*
* Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
*/

package comparisons

import (
	"fmt"

	"github.com/dave/dst"
	"github.com/rotisserie/eris"

	"github.com/Azure/azure-service-operator/v2/internal/set"
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astbuilder"
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astmodel"
)

// PropertyComparison generates the AST for a given property comparison.
type PropertyComparison func(
	selfReader dst.Expr,
	otherReader dst.Expr,
	context *astmodel.CodeGenerationContext,
) ([]dst.Stmt, error)

// PropertyComparisonFactory represents factory methods that can be used to generate a comparison for a given property.
// propertyName is the name of the property being compared.
// propertyType is the type of the property being compared.
// comparisonContext provides additional context for the comparison.
type PropertyComparisonFactory func(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error)

// A list of all known type comparison factory methods
var propertyComparisonFactories []PropertyComparisonFactory

func init() {
	propertyComparisonFactories = []PropertyComparisonFactory{
		comparePrimitiveValues,
		compareEnums,
		compareOptionalPrimitiveValues,
		compareKnownTypesViaHelpers,
		compareKnownDiffableValues,
		compareOptionalKnownDiffableValues,
		compareObjects,
		compareOptionalInternalTypes,
		compareArrayOfPrimitiveValues,
		compareArrayOfKnownDiffables,
		compareArrayOfObjects,
		compareMapOfPrimitiveValues,
	}
}

func CreatePropertyComparison(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	pc, err := runPropertyComparisonFactories(propertyName, propertyType, comparisonContext)
	if pc != nil {
		return prefixWithPropertyName(propertyName, pc), nil
	}

	// No comparison found, we need to generate a useful error message, wrapping any existing error.
	msg := fmt.Sprintf(
		"no handler found to compare %q values",
		astmodel.DebugDescription(propertyType),
	)

	if err != nil {
		err = eris.Wrap(err, msg)
	} else {
		err = eris.New(msg)
	}

	return nil, err
}

func runPropertyComparisonFactories(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	for _, factory := range propertyComparisonFactories {
		comparison, err := factory(propertyName, propertyType, comparisonContext)
		if err == nil && comparison != nil {
			return comparison, nil
		}
	}

	return nil, fmt.Errorf("no suitable property comparison found for property %s", propertyName)
}

func prefixWithPropertyName(
	propertyName string,
	comparison PropertyComparison,
) PropertyComparison {
	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		statements, err := comparison(selfReader, otherReader, context)
		if err != nil {
			return nil, err
		}

		if len(statements) > 0 {
			stmt := statements[0]
			stmt.Decorations().Before = dst.EmptyLine
			astbuilder.AddComment(&stmt.Decorations().Start, propertyName)
		}

		return statements, nil
	}
}

func comparePrimitiveValues(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	// Exclude optional types
	if _, ok := astmodel.AsOptionalType(propertyType); ok {
		return nil, nil
	}

	// Check for primitive type we support
	pt, ok := astmodel.AsPrimitiveType(propertyType)
	if !ok {
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// result.AddPropertyf(propertyName, "expected <self> got <other>", self, other)
		capture := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyf",
			astbuilder.StringLiteral(propertyName),
			astbuilder.StringLiteralf("expected %s, got %s", formatForPrimitiveType(pt), formatForPrimitiveType(pt)),
			selfReader,
			otherReader,
		)

		// if self != other { capture }
		condition := astbuilder.SimpleIf(
			astbuilder.AreNotEqual(selfReader, otherReader),
			capture,
		)

		return astbuilder.Statements(condition), nil
	}, nil
}

func compareOptionalPrimitiveValues(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	// Require optional types
	if _, ok := astmodel.AsOptionalType(propertyType); !ok {
		return nil, nil
	}

	// Check for primitive type
	pt, ok := astmodel.AsPrimitiveType(propertyType)
	if !ok {
		return nil, nil
	}

	// Create a comparison for the underlying primitive type of the optional property
	compareValues, err := CreatePropertyComparison(
		propertyName,
		pt,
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
			astbuilder.StringLiteralf("extra %s", formatForPrimitiveType(pt)),
			astbuilder.Dereference(otherReader),
		)

		// When other has a missing value
		// result.AddPropertyf(propertyName, "missing <self>", *self)
		missing := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyf",
			astbuilder.StringLiteral(propertyName),
			astbuilder.StringLiteralf("missing %s", formatForPrimitiveType(pt)),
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

func formatForPrimitiveType(pt *astmodel.PrimitiveType) string {
	switch pt {
	case astmodel.StringType,
		astmodel.ErrorType:
		return "%s"
	case astmodel.IntType,
		astmodel.UInt32Type,
		astmodel.UInt64Type:
		return "%d"
	case astmodel.FloatType:
		return "%g"
	case astmodel.BoolType:
		return "%t"
	default:
		panic(fmt.Sprintf("unsupported primitive type: %s", pt))
	}
}

var knownDiffableTypes = set.Make[astmodel.ExternalTypeName](
	astmodel.PropertyBagType,
	astmodel.ResourceReferenceType,
	astmodel.SecretDestinationType,
	astmodel.DestinationExpressionType,
	astmodel.KnownResourceReferenceType,
	astmodel.WellKnownResourceReferenceType,
)

func compareKnownDiffableValues(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	et, ok := astmodel.AsExternalTypeName(propertyType)
	if !ok {
		// Can't be a known diffable type if it's not an external type name
		return nil, nil
	}

	if !knownDiffableTypes.Contains(et) {
		// Not an external type we know how to diff
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// Generated code:
		// result.AddPropertyDiff(<property, <self>.<property>.DiffWith(<other>.<property>))

		// Property readers
		selfDiffable := astbuilder.Selector(selfReader, propertyName)
		otherDiffable := astbuilder.Selector(otherReader, propertyName)

		// Compute the difference
		diffWith := astbuilder.CallExpr(
			selfDiffable,
			"DiffWith",
			otherDiffable,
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
	if !knownDiffableTypes.Contains(et) {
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

		// result.AddPropertyDiff(propertyName, <self>.<property>.DiffWith(<other>.<property>))
		compareValuesStmts, err := compareValues(
			astbuilder.Dereference(selfReader),
			astbuilder.Dereference(otherReader),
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

func compareOptionalInternalTypes(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	// Require optional types
	ot, ok := astmodel.AsOptionalType(propertyType)
	if !ok {
		return nil, nil
	}

	// Require an internal type name
	it, ok := astmodel.AsInternalTypeName(ot.Element())
	if !ok {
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
		compareValuesStmts, err := compareValues(
			astbuilder.Dereference(selfReader),
			astbuilder.Dereference(otherReader),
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

func compareArrayOfPrimitiveValues(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	// If not an array, not supported here
	at, ok := astmodel.AsArrayType(propertyType)
	if !ok {
		return nil, nil
	}

	// If the array element is a primitive type, we have helpers for that
	et, ok := astmodel.AsPrimitiveType(at.Element())
	if !ok {
		return nil, nil
	}

	var methodName string
	switch et {
	case astmodel.StringType:
		methodName = "CompareStringSlices"
	case astmodel.IntType,
		astmodel.UInt32Type,
		astmodel.UInt64Type:
		methodName = "CompareIntSlices"
	// case astmodel.FloatType:
	// 	methodName = "CompareFloatSlices"
	// case astmodel.BoolType:
	// 	methodName = "CompareBoolSlices"
	default:
		return nil, fmt.Errorf("unsupported array element type: %s", et)
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// Generated code:
		// result.AddPropertyDiff(<property, diff.CompareStringSlices(<self>.<property>, <other>.<property>))
		selfArray := astbuilder.Selector(selfReader, propertyName)
		otherArray := astbuilder.Selector(otherReader, propertyName)

		diffPkg := context.MustGetImportedPackageName(astmodel.DiffReference)

		diffCall := astbuilder.CallQualifiedFunc(
			diffPkg,
			methodName,
			selfArray,
			otherArray,
		)

		comparison := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyDiff",
			astbuilder.StringLiteral(propertyName),
			diffCall,
		)

		return astbuilder.Statements(comparison), nil
	}, nil
}

func compareArrayOfKnownDiffables(
	propertyName string,
	propertyType astmodel.Type,
	comparisonContext *PropertyComparisonContext,
) (PropertyComparison, error) {
	at, ok := astmodel.AsArrayType(propertyType)
	if !ok {
		// Not an array, not supported here
		return nil, nil
	}

	et, ok := astmodel.AsExternalTypeName(at.Element())
	if !ok {
		// Not an external type name, cannot be a known diffable type
		return nil, nil
	}

	if !knownDiffableTypes.Contains(et) {
		// External type name does not correspond to a known diffable type
		return nil, nil
	}

	return func(
		selfReader dst.Expr,
		otherReader dst.Expr,
		context *astmodel.CodeGenerationContext,
	) ([]dst.Stmt, error) {
		// Generated code:
		// result.AddPropertyDiff(<property, diff.CompareSlices(<self>.<property>, <other>.<property>))
		selfArray := astbuilder.Selector(selfReader, propertyName)
		otherArray := astbuilder.Selector(otherReader, propertyName)

		diffPkg := context.MustGetImportedPackageName(astmodel.DiffReference)

		diffCall := astbuilder.CallQualifiedFunc(
			diffPkg,
			"CompareSlices",
			selfArray,
			otherArray,
		)

		comparison := astbuilder.CallQualifiedFuncAsStmt(
			comparisonContext.Diffable,
			"AddPropertyDiff",
			astbuilder.StringLiteral(propertyName),
			diffCall,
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

		diffPkg := context.MustGetImportedPackageName(astmodel.DiffReference)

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

func compareMapOfPrimitiveValues(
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

	pt, ok := astmodel.AsPrimitiveType(mt.ValueType())
	if !ok {
		return nil, nil
	}

	var methodName string
	switch pt {
	case astmodel.StringType:
		methodName = "CompareMapsOfStrings"
	case astmodel.IntType:
		methodName = "CompareMapsOfInts"
	default:
		return nil, fmt.Errorf("unsupported map value type: %s", pt)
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

		diffPkg := context.MustGetImportedPackageName(astmodel.DiffReference)

		// diff.CompareMapsOfStrings(<self>.<property>, <other>.<property>)
		// or diff.CompareMapsOfInts(<self>.<property>, <other>.<property>)
		diffCall := astbuilder.CallQualifiedFunc(
			diffPkg,
			methodName,
			selfMap,
			otherMap,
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
