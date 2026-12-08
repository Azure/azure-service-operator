/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package pipeline

import (
	"context"

	"github.com/rotisserie/eris"

	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/astmodel"
	"github.com/Azure/azure-service-operator/v2/tools/generator/internal/functions"
)

// InjectPropertyComparisonFunctionsStageID is the unique identifier for this pipeline stage.
const InjectPropertyComparisonFunctionsStageID = "injectPropertyComparisonFunctions"

var propertyComparisonDeniedGroups = map[string]struct{}{
	"alertsmanagement": {}, "apimanagement": {}, "app": {}, "appconfiguration": {},
	"authorization": {}, "batch": {}, "botservice": {}, "cache": {}, "cdn": {},
	"cognitiveservices": {}, "communication": {}, "compute": {},
	"containerinstance": {}, "containerregistry": {}, "containerservice": {},
	"databasewatcher": {}, "datafactory": {}, "dataprotection": {},
	"dbformysql": {}, "dbforpostgresql": {}, "devices": {}, "documentdb": {},
	"entra": {}, "eventgrid": {}, "eventhub": {}, "insights": {}, "keyvault": {},
	"kubernetesconfiguration": {}, "kusto": {}, "machinelearningservices": {},
	"managedidentity": {}, "monitor": {}, "network": {}, "network.frontdoor": {},
	"notificationhubs": {}, "operationalinsights": {}, "portal": {}, "quota": {},
	"redhatopenshift": {}, "resources": {}, "search": {}, "security": {},
	"servicebus": {}, "servicelinker": {}, "signalrservice": {}, "sql": {},
	"storage": {}, "subscription": {}, "synapse": {}, "web": {},
}

func propertyComparisonPackageEnabled(ref astmodel.InternalPackageReference) bool {
	_, denied := propertyComparisonDeniedGroups[ref.Group()]
	return !denied && !astmodel.IsARMPackageReference(ref)
}

func findPropertyComparisonDefinitions(
	defs astmodel.TypeDefinitionSet,
) (astmodel.TypeDefinitionSet, error) {
	// Retain objects for reference resolution while excluding ineligible resource roots.
	rootsFiltered := defs.Where(func(def astmodel.TypeDefinition) bool {
		_, resource := astmodel.AsResourceType(def.Type())
		return !resource || propertyComparisonPackageEnabled(def.Name().InternalPackageReference())
	})
	specs, err := astmodel.FindSpecConnectedDefinitions(rootsFiltered)
	if err != nil {
		return nil, eris.Wrap(err, "finding comparison spec definitions")
	}
	statuses, err := astmodel.FindStatusConnectedDefinitions(rootsFiltered)
	if err != nil {
		return nil, eris.Wrap(err, "finding comparison status definitions")
	}
	return specs.OverlayWith(statuses).Where(func(def astmodel.TypeDefinition) bool {
		_, object := astmodel.AsObjectType(def.Type())
		return object && propertyComparisonPackageEnabled(def.Name().InternalPackageReference())
	}), nil
}

// InjectPropertyComparisonFunctions injects DiffWith into eligible spec, status, and nested objects.
func InjectPropertyComparisonFunctions(idFactory astmodel.IdentifierFactory) *Stage {
	stage := NewStage(
		InjectPropertyComparisonFunctionsStageID,
		"Inject property comparison functions into spec, status and nested objects",
		func(_ context.Context, state *State) (*State, error) {
			selected, err := findPropertyComparisonDefinitions(state.Definitions())
			if err != nil {
				return nil, err
			}
			modified := make(astmodel.TypeDefinitionSet, len(selected))
			injector := astmodel.NewFunctionInjector()
			for _, def := range selected {
				fn, err := functions.NewPropertyComparisonFunction(def, idFactory)
				if err != nil {
					return nil, eris.Wrapf(err, "preparing property comparison for %s", def.Name())
				}
				updated, err := injector.Inject(def, fn)
				if err != nil {
					return nil, eris.Wrapf(err, "injecting property comparison into %s", def.Name())
				}
				modified.Add(updated)
			}
			return state.WithOverlaidDefinitions(modified), nil
		},
	)
	stage.RequiresPrerequisiteStages(
		CreateStorageTypesStageID,
		RepairSkippingPropertiesStageID,
		InjectAzureNameFromConfigMethodStageID,
	)
	return stage
}
