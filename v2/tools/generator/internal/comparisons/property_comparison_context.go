/*
* Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
*/

package comparisons

import "github.com/Azure/azure-service-operator/v2/tools/generator/internal/astmodel"

type PropertyComparisonContext struct {
	// Diffable is the name of the result variable to use to record differences
	Diffable string
	// Definitions is the full set of type definitions available for comparison
	// Used for lookups of TypeNames to determine the underlying type.
	Definitions astmodel.TypeDefinitionSet
}
