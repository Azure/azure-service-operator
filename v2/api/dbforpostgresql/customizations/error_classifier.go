/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package customizations

import (
	"strings"

	"github.com/go-logr/logr"

	"github.com/Azure/azure-service-operator/v2/internal/genericarmclient"
	"github.com/Azure/azure-service-operator/v2/pkg/genruntime/core"
	"github.com/Azure/azure-service-operator/v2/pkg/genruntime/extensions"
	"github.com/Azure/azure-service-operator/v2/pkg/genruntime/retry"
)

var _ extensions.ErrorClassifier = &FlexibleServerExtension{}
var _ extensions.ErrorClassifier = &FlexibleServersAdministratorExtension{}

func (extension *FlexibleServerExtension) ClassifyError(
	cloudError *genericarmclient.CloudError,
	apiVersion string,
	log logr.Logger,
	next extensions.ErrorClassifierFunc,
) (core.CloudErrorDetails, error) {
	return classifyFlexibleServerError(cloudError, next)
}

func (extension *FlexibleServersAdministratorExtension) ClassifyError(
	cloudError *genericarmclient.CloudError,
	apiVersion string,
	log logr.Logger,
	next extensions.ErrorClassifierFunc,
) (core.CloudErrorDetails, error) {
	return classifyFlexibleServerError(cloudError, next)
}

func classifyFlexibleServerError(
	cloudError *genericarmclient.CloudError,
	next extensions.ErrorClassifierFunc,
) (core.CloudErrorDetails, error) {
	details, err := next(cloudError)
	if err != nil {
		return core.CloudErrorDetails{}, err
	}

	// Flexible Server serializes operations; retry once the competing operation completes.
	if cloudError != nil && strings.EqualFold(cloudError.Code(), "ServerIsBusy") {
		details.Classification = core.ErrorRetryable
		details.Retry = retry.Fast
	}

	return details, nil
}
