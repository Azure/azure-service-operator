---
title: "v2.23.0 Breaking Changes"
linkTitle: "v2.23.0"
weight: -90  # This should be 5 lower than the previous breaking change document
---

## Breaking changes

### CEL expression evaluation budgets

CEL expressions used to export ConfigMaps and Secrets now have evaluation budgets. We don't expect these limits to have any effect on existing expressions as the limits are generous, but we're calling this out as a breaking change just in case.

| Budget | Per expression | Per resource export attempt |
| ------ | -------------: | --------------------------: |
| CPU cost units | 1,000,000 | 10,000,000 |
| CEL memory units | 100,000 | 100,000 for combined retained results |

CPU cost units measure CEL operations, not elapsed time. CEL memory units estimate the size of values; they are not bytes or a process memory limit. The per-resource budgets are shared across ConfigMap and Secret expressions in one export attempt. Numeric formatting precision is also capped at 100.

Before upgrading, review expressions that iterate over large collections, produce large outputs, or request numeric formatting precision above 100. Simplify expensive expressions, export only the data your application needs, and reduce formatting precision. These limits are not configurable.

Check resource conditions and controller logs for expression evaluation errors after upgrading. An expression can pass compilation and type checks but still exceed a budget at runtime, so exercise the affected exports in a test environment before upgrading production.

See [CEL expressions]({{< relref "expressions" >}}) and [#5855](https://github.com/Azure/azure-service-operator/pull/5855) for details.

## Future breaking changes

### PostgreSQL preview API retirement

Azure will retire older PostgreSQL APIs on 30 January 2027. ASO plans to remove support for the `2022-01-20-preview` and `2023-06-01-preview` APIs in v2.24.0. This removal is not part of v2.23.0.

Before the Azure retirement date, update manifests that use `dbforpostgresql.azure.com/v20220120preview` or `dbforpostgresql.azure.com/v20230601preview`, including their legacy `v1api20220120preview` and `v1api20230601preview` equivalents, to a supported stable API such as `dbforpostgresql.azure.com/v20250801`. Review the target schema and test the updated manifests before applying them to production.

See [supported PostgreSQL resources]({{< relref "/reference/dbforpostgresql" >}}) and [#5824](https://github.com/Azure/azure-service-operator/issues/5824) for details.

### Standardisation of conditions remains planned

The planned move to Kubernetes `metav1.Condition`, including removal of the custom `Severity` field, has not landed and is not included in v2.23.0. It will be included in a future release.

Review automation that depends on condition severity and share migration concerns in [#4917](https://github.com/Azure/azure-service-operator/issues/4917).

### Global credential defaults under consideration

Disabling global credentials by default remains a proposal for a future release, not a change in v2.23.0. No target release has been confirmed. Global credentials are already optional, and we recommend namespace-scoped or per-resource credentials instead.

Please share your use cases and concerns in [#5719](https://github.com/Azure/azure-service-operator/issues/5719). See [credential scopes]({{< relref "authentication#credential-scope" >}}) for alternatives.
