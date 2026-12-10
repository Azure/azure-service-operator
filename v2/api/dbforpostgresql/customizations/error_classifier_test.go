/*
 * Copyright (c) Microsoft Corporation.
 * Licensed under the MIT license.
 */

package customizations_test

import (
	"errors"
	"net/http"
	"testing"

	. "github.com/onsi/gomega"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/go-logr/logr"

	"github.com/Azure/azure-service-operator/v2/api/dbforpostgresql/customizations"
	"github.com/Azure/azure-service-operator/v2/internal/genericarmclient"
	"github.com/Azure/azure-service-operator/v2/internal/reconcilers/arm/errorclassification"
	"github.com/Azure/azure-service-operator/v2/pkg/genruntime/core"
	"github.com/Azure/azure-service-operator/v2/pkg/genruntime/extensions"
	"github.com/Azure/azure-service-operator/v2/pkg/genruntime/retry"
)

func Test_FlexibleServerExtensions_ClassifyError(t *testing.T) {
	t.Parallel()

	classifiers := map[string]extensions.ErrorClassifier{
		"FlexibleServer":               &customizations.FlexibleServerExtension{},
		"FlexibleServersAdministrator": &customizations.FlexibleServersAdministratorExtension{},
	}
	cases := map[string]struct {
		code          string
		expectedRetry retry.Classification
	}{
		"busy server":       {"ServerIsBusy", retry.Fast},
		"lowercase":         {"serverisbusy", retry.Fast},
		"uppercase":         {"SERVERISBUSY", retry.Fast},
		"unrelated error":   {"InvalidParameter", retry.VerySlow},
		"exact match only":  {"ServerIsBusyOther", retry.VerySlow},
		"existing conflict": {"Conflict", ""},
	}

	for resource, classifier := range classifiers {
		t.Run(resource, func(t *testing.T) {
			t.Parallel()

			for name, c := range cases {
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					g := NewGomegaWithT(t)
					cloudError := genericarmclient.NewTestCloudError(
						c.code,
						"Operation could not complete.",
						genericarmclient.WithTestInnerError(&azcore.ResponseError{StatusCode: http.StatusBadRequest}),
					)
					called := false
					details, err := classifier.ClassifyError(
						cloudError, "2025-08-01", logr.Discard(),
						func(received *genericarmclient.CloudError) (core.CloudErrorDetails, error) {
							called = true
							g.Expect(received).To(BeIdenticalTo(cloudError))
							return errorclassification.ClassifyCloudError(received)
						},
					)
					g.Expect(err).ToNot(HaveOccurred())
					g.Expect(called).To(BeTrue())
					g.Expect(details).To(Equal(core.CloudErrorDetails{
						Classification: core.ErrorRetryable,
						Retry:          c.expectedRetry,
						Code:           cloudError.Code(),
						Message:        cloudError.Message(),
					}))
				})
			}

			t.Run("nil error preserves default", func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				expected, err := errorclassification.ClassifyCloudError(nil)
				g.Expect(err).ToNot(HaveOccurred())
				details, err := classifier.ClassifyError(
					nil, "2025-08-01", logr.Discard(), errorclassification.ClassifyCloudError)
				g.Expect(err).ToNot(HaveOccurred())
				g.Expect(details).To(Equal(expected))
			})

			t.Run("classifier failure propagates", func(t *testing.T) {
				t.Parallel()
				g := NewGomegaWithT(t)
				expected := errors.New("classification failed")
				details, err := classifier.ClassifyError(
					genericarmclient.NewTestCloudError("ServerIsBusy", ""),
					"2025-08-01", logr.Discard(),
					func(*genericarmclient.CloudError) (core.CloudErrorDetails, error) {
						return core.CloudErrorDetails{}, expected
					},
				)
				g.Expect(err).To(BeIdenticalTo(expected))
				g.Expect(details).To(Equal(core.CloudErrorDetails{}))
			})
		})
	}
}
