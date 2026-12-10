/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package pipeline

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astmodel"
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/test"
)

func TestGolden_InjectPropertyComparisonFunctions(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	defs := make(astmodel.TypeDefinitionSet)
	for _, pkg := range []astmodel.InternalPackageReference{test.Pkg2020, test.Pkg2020s} {
		spec := test.CreateSpec(pkg, "Example",
			astmodel.NewPropertyDefinition("Name", "display-name", astmodel.StringType),
			astmodel.NewPropertyDefinition("Count", "count", astmodel.IntType),
			astmodel.NewPropertyDefinition("Enabled", "enabled", astmodel.OptionalBoolType))
		status := test.CreateStatus(pkg, "Example", test.OptionalStringProperty)
		resource := test.CreateResource(pkg, "Example", spec, status)
		unrelated := test.CreateObjectDefinition(pkg, "Unrelated")
		arm := test.CreateObjectDefinition(
			astmodel.MakeSubPackageReference(astmodel.ARMPackageName, pkg), "Payload",
		)
		defs.AddAll(resource, spec, status, unrelated, arm)
	}

	idFactory := astmodel.NewIdentifierFactory()
	state := NewState(defs).
		WithSeenStage(CreateStorageTypesStageID).
		WithSeenStage(RepairSkippingPropertiesStageID).
		WithSeenStage(InjectAzureNameFromConfigMethodStageID)

	final, err := RunTestPipeline(
		state,
		InjectPropertyComparisonFunctions(idFactory),
	)
	g.Expect(err).To(Succeed())

	test.AssertPackagesGenerateExpectedCode(t, final.Definitions())
}

func TestPropertyComparisonStage_SelectsNestedAndSharedObjects(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		wrap func(astmodel.Type) astmodel.Type
	}{
		"direct":   {func(typ astmodel.Type) astmodel.Type { return typ }},
		"optional": {func(typ astmodel.Type) astmodel.Type { return astmodel.NewOptionalType(typ) }},
		"array":    {func(typ astmodel.Type) astmodel.Type { return astmodel.NewArrayType(typ) }},
		"map":      {func(typ astmodel.Type) astmodel.Type { return astmodel.NewMapType(astmodel.StringType, typ) }},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := NewGomegaWithT(t)

			nested := test.CreateObjectDefinition(test.Pkg2020, "Nested", test.FullNameProperty)
			property := astmodel.NewPropertyDefinition("Child", "child", tc.wrap(nested.Name()))
			spec := test.CreateSpec(test.Pkg2020, "Example", property)
			status := test.CreateStatus(test.Pkg2020, "Example", property)
			resource := test.CreateResource(test.Pkg2020, "Example", spec, status)
			unrelated := test.CreateObjectDefinition(test.Pkg2020, "Unrelated")
			defs := astmodel.MakeTypeDefinitionSetFromDefinitions(resource, spec, status, nested, unrelated)

			selected, err := findPropertyComparisonDefinitions(defs)
			g.Expect(err).To(Succeed())

			g.Expect(selected).To(HaveLen(2))
			g.Expect(selected).To(HaveKey(nested.Name()))
			g.Expect(selected).NotTo(HaveKey(resource.Name()))
			g.Expect(selected).NotTo(HaveKey(unrelated.Name()))
		})
	}
}

func TestPropertyComparisonStage_ReportsUnsupportedProperty(t *testing.T) {
	t.Parallel()
	g := NewGomegaWithT(t)

	unsupportedType := astmodel.NewArrayType(astmodel.ContextType)
	spec := test.CreateSpec(test.Pkg2020, "Example",
		astmodel.NewPropertyDefinition("Items", "items", unsupportedType))
	status := test.CreateStatus(test.Pkg2020, "Example")
	resource := test.CreateResource(test.Pkg2020, "Example", spec, status)

	defs := astmodel.MakeTypeDefinitionSetFromDefinitions(resource, spec, status)

	idFactory := astmodel.NewIdentifierFactory()
	state := NewState(defs).
		WithSeenStage(CreateStorageTypesStageID).
		WithSeenStage(RepairSkippingPropertiesStageID).
		WithSeenStage(InjectAzureNameFromConfigMethodStageID)

	_, err := RunTestPipeline(
		state,
		InjectPropertyComparisonFunctions(idFactory),
	)

	g.Expect(err).To(HaveOccurred())
	g.Expect(err.Error()).To(ContainSubstring("Example_Spec"))
	g.Expect(err.Error()).To(ContainSubstring("Items"))
}
