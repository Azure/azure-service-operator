/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package functions

import (
	"github.com/dave/dst"
	"github.com/rotisserie/eris"

	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astbuilder"
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astmodel"
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/comparisons"
)

type propertyComparison struct {
	property *astmodel.PropertyDefinition
	compare  comparisons.PropertyComparison
}

// PropertyComparisonFunction generates DiffWith for one generated object.
type PropertyComparisonFunction struct {
	receiver     astmodel.InternalTypeName
	receiverName string
	otherName    string
	resultName   string
	comparisons  []propertyComparison
}

var _ astmodel.Function = &PropertyComparisonFunction{}

// NewPropertyComparisonFunction creates comparisons for every property of an object.
func NewPropertyComparisonFunction(
	def astmodel.TypeDefinition,
	idFactory astmodel.IdentifierFactory,
	defs astmodel.TypeDefinitionSet,
) (*PropertyComparisonFunction, error) {
	object, ok := astmodel.AsObjectType(def.Type())
	if !ok {
		return nil, eris.Errorf("expected %s to be an object", def.Name())
	}

	if len(object.EmbeddedProperties()) != 0 {
		return nil, eris.Errorf("embedded properties are unsupported for comparisons on %s", def.Name())
	}

	fn := &PropertyComparisonFunction{
		receiver:     def.Name(),
		receiverName: idFactory.CreateIdentifier("self", astmodel.NotExported),
		otherName:    idFactory.CreateIdentifier("other", astmodel.NotExported),
		resultName:   idFactory.CreateIdentifier("result", astmodel.NotExported),
	}

	context := &comparisons.PropertyComparisonContext{
		Diffable:    fn.resultName,
		Definitions: defs,
	}
	for _, property := range object.Properties().AsSlice() {
		jsonName, ok := property.JSONName()
		if !ok || jsonName == "" || jsonName == "-" {
			return nil, eris.Errorf("property %s.%s has no usable JSON name",
				def.Name(), property.PropertyName())
		}

		compare, err := comparisons.CreatePropertyComparison(jsonName, property.PropertyType(), context)
		if err != nil {
			return nil, eris.Wrapf(err, "creating comparison for %s.%s",
				def.Name(), property.PropertyName())
		}

		fn.comparisons = append(fn.comparisons, propertyComparison{property, compare})
	}

	return fn, nil
}

// Name returns the generated method name.
func (fn *PropertyComparisonFunction) Name() string {
	return "DiffWith"
}

// RequiredPackageReferences returns the packages used by the generated method.
func (fn *PropertyComparisonFunction) RequiredPackageReferences() *astmodel.PackageReferenceSet {
	return astmodel.NewPackageReferenceSet(astmodel.GenRuntimeDiffReference)
}

// References returns the types used by the generated method.
func (fn *PropertyComparisonFunction) References() astmodel.TypeNameSet {
	return astmodel.NewTypeNameSet(astmodel.DiffResultType)
}

// Equals determines whether another function compares the same object properties.
func (fn *PropertyComparisonFunction) Equals(
	f astmodel.Function,
	overrides astmodel.EqualityOverrides,
) bool {
	other, ok := f.(*PropertyComparisonFunction)
	if !ok || !astmodel.TypeEquals(fn.receiver, other.receiver, overrides) ||
		len(fn.comparisons) != len(other.comparisons) {
		return false
	}

	for i, comparison := range fn.comparisons {
		if !comparison.property.Equals(other.comparisons[i].property, overrides) {
			return false
		}
	}

	return true
}

// AsFunc renders the comparison method.
func (fn *PropertyComparisonFunction) AsFunc(
	context *astmodel.CodeGenerationContext,
	receiver astmodel.InternalTypeName,
) (*dst.FuncDecl, error) {
	receiverType := astmodel.NewOptionalType(receiver)
	receiverExpr, err := receiverType.AsTypeExpr(context)
	if err != nil {
		return nil, eris.Wrapf(err, "creating comparison receiver for %s", receiver)
	}

	otherExpr, err := receiverType.AsTypeExpr(context)
	if err != nil {
		return nil, eris.Wrapf(err, "creating comparison parameter for %s", receiver)
	}

	resultExpr, err := astmodel.NewOptionalType(astmodel.DiffResultType).AsTypeExpr(context)
	if err != nil {
		return nil, eris.Wrap(err, "creating comparison result type")
	}

	diffPackage := context.MustGetImportedPackageName(astmodel.GenRuntimeDiffReference)

	declareResult := astbuilder.ShortDeclaration(
		fn.resultName,
		astbuilder.CallQualifiedFunc(diffPackage, "NewResult"),
	)

	var comparisons []dst.Stmt
	for _, comparison := range fn.comparisons {
		name := comparison.property.PropertyName().String()
		statements, err := comparison.compare(
			astbuilder.Selector(dst.NewIdent(fn.receiverName), name),
			astbuilder.Selector(dst.NewIdent(fn.otherName), name),
			context,
		)
		if err != nil {
			return nil, eris.Wrapf(err, "rendering comparison for %s.%s", receiver, name)
		}

		comparisons = append(comparisons, statements...)
	}

	nilReturn := astbuilder.SimpleIf(
		astbuilder.CallQualifiedFunc(fn.resultName, "Empty"),
		astbuilder.Returns(astbuilder.Nil()),
	)
	nilReturn.Decorations().Before = dst.EmptyLine

	resultReturn := astbuilder.Returns(dst.NewIdent(fn.resultName))
	resultReturn.Decorations().Before = dst.EmptyLine

	body := astbuilder.Statements(
		declareResult,
		comparisons,
		nilReturn,
		resultReturn,
	)

	details := &astbuilder.FuncDetails{
		ReceiverIdent: fn.receiverName,
		ReceiverType:  receiverExpr,
		Name:          fn.Name(),
		Body:          body,
	}

	details.AddParameter(fn.otherName, otherExpr)
	details.AddReturn(resultExpr)
	details.AddComments("compares properties with other; both operands must be non-nil.")

	return details.DefineFunc(), nil
}
