/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package functions

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astmodel"
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/test"
)

func TestGolden_PropertyComparisonFunction(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		properties []*astmodel.PropertyDefinition
	}{
		"empty": {},
		"primitive-and-optional": {[]*astmodel.PropertyDefinition{
			astmodel.NewPropertyDefinition("Zulu", "zulu", astmodel.BoolType),
			astmodel.NewPropertyDefinition("DisplayName", "display-name", astmodel.StringType),
			astmodel.NewPropertyDefinition("Count", "count", astmodel.IntType),
			astmodel.NewPropertyDefinition("OptionalCount", "optionalCount", astmodel.NewOptionalType(astmodel.IntType)),
			astmodel.NewPropertyDefinition("OptionalFlag", "optionalFlag", astmodel.NewOptionalType(astmodel.BoolType)),
			astmodel.NewPropertyDefinition("OptionalName", "optionalName", astmodel.OptionalStringType),
		}},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)
			def := test.CreateObjectDefinition(test.Pkg2020, "Example", tc.properties...)
			defs := astmodel.MakeTypeDefinitionSetFromDefinitions(def)
			fn, err := NewPropertyComparisonFunction(def, astmodel.NewIdentifierFactory(), defs)
			g.Expect(err).To(Succeed())
			modified, err := astmodel.NewFunctionInjector().Inject(def, fn)
			g.Expect(err).To(Succeed())
			test.AssertSingleTypeDefinitionGeneratesExpectedCode(t, "comparison", modified, test.CreateFolderForTest())
		})
	}
}

func TestPropertyComparisonFunction_RejectsUnsupportedProperty(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	def := test.CreateObjectDefinition(test.Pkg2020, "Example",
		astmodel.NewPropertyDefinition("Items", "items", astmodel.NewArrayType(astmodel.StringType)))
	defs := astmodel.MakeTypeDefinitionSetFromDefinitions(def)
	_, err := NewPropertyComparisonFunction(def, astmodel.NewIdentifierFactory(), defs)

	g.Expect(err).To(HaveOccurred())
	g.Expect(err.Error()).To(ContainSubstring("Example"))
	g.Expect(err.Error()).To(ContainSubstring("Items"))
}

func TestPropertyComparisonFunction_RejectsNonObject(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	def := astmodel.MakeTypeDefinition(astmodel.MakeInternalTypeName(test.Pkg2020, "Example"), astmodel.StringType)
	defs := astmodel.MakeTypeDefinitionSetFromDefinitions(def)
	_, err := NewPropertyComparisonFunction(def, astmodel.NewIdentifierFactory(), defs)

	g.Expect(err).To(HaveOccurred())
	g.Expect(err.Error()).To(ContainSubstring("Example"))
	g.Expect(err.Error()).To(ContainSubstring("object"))
}

func TestPropertyComparisonFunction_RejectsEmbeddedProperties(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)
	embedded := astmodel.MakeInternalTypeName(test.Pkg2020, "Embedded")
	object, err := astmodel.NewObjectType().WithEmbeddedProperty(astmodel.NewPropertyDefinition("", "", embedded))
	g.Expect(err).To(Succeed())
	def := astmodel.MakeTypeDefinition(astmodel.MakeInternalTypeName(test.Pkg2020, "Example"), object)
	defs := astmodel.MakeTypeDefinitionSetFromDefinitions(def)
	_, err = NewPropertyComparisonFunction(def, astmodel.NewIdentifierFactory(), defs)

	g.Expect(err).To(HaveOccurred())
	g.Expect(err.Error()).To(ContainSubstring("Example"))
	g.Expect(err.Error()).To(ContainSubstring("embedded"))
}

func TestPropertyComparisonFunction_RejectsUnusableJSONName(t *testing.T) {
	t.Parallel()

	cases := map[string]*astmodel.PropertyDefinition{
		"missing": astmodel.NewPropertyDefinition("Value", "value", astmodel.StringType).WithoutTag("json", ""),
		"empty":   astmodel.NewPropertyDefinition("Value", "", astmodel.StringType),
		"ignored": astmodel.NewPropertyDefinition("Value", "-", astmodel.StringType),
	}

	for name, property := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)
			def := test.CreateObjectDefinition(test.Pkg2020, "Example", property)
			defs := astmodel.MakeTypeDefinitionSetFromDefinitions(def)
			_, err := NewPropertyComparisonFunction(def, astmodel.NewIdentifierFactory(), defs)

			g.Expect(err).To(HaveOccurred())
			g.Expect(err.Error()).To(ContainSubstring("Example.Value"))
			g.Expect(err.Error()).To(ContainSubstring("JSON name"))
		})
	}
}
