---
title: "ASO v2.23 Release Notes"
date: 2026-11-30
description: "Release notes for Azure Service Operator v2.23.0"
type: blog
draft: true
---

We're pleased to announce the release of Azure Service Operator v2.23.0! This release adds Microsoft Entra ID authentication and per-database privileges for PostgreSQL users, a sample Grafana dashboard, and support for Bot Service, Defender for Storage settings, and the Azure Red Hat OpenShift hosted control plane GA API.

We've abbreviated the v2.23 release cycle to accommodate the end-of-year holiday season.

## 🎇 Headline Features

### Passwordless PostgreSQL users

PostgreSQL [`User`]({{< relref "/reference/dbforpostgresql/v1" >}}#User) resources now support **Microsoft Entra ID authentication**. You can bind a database role to a managed identity, service principal, user, or group, allowing applications to sign in with an Entra token instead of a password.

Configure `spec.aadUser` with the server's Entra administrator username. You can also specify an object ID and principal type to bind the role to a particular principal without relying on its display name. The operator's identity must be configured as an Entra administrator of the PostgreSQL server. Existing password-based users remain supported through `spec.localUser`.

### Declarative PostgreSQL database privileges

The new `spec.databasePrivileges` field lets you manage database-level privileges alongside a PostgreSQL user. You can grant `CONNECT`, `CREATE`, and `TEMPORARY`, or use `ALL` for all three.

When you configure this field, ASO reconciles the user's directly granted database privileges to match it, including revoking grants on databases omitted from the configuration. **Leaving the field unset preserves existing manually granted privileges**, so upgrading does not take over grants you already manage elsewhere.

### A ready-to-import Grafana dashboard

The new sample dashboard brings together controller health, reconciliation activity, work queues, webhook metrics, and Azure Resource Manager traffic. You can filter by namespace and controller to investigate a particular workload.

See the [metrics guide]({{< relref "/guide/metrics#visualizing-metrics-with-grafana" >}}) for prerequisites and import instructions. The dashboard requires an existing Prometheus setup that scrapes ASO's metrics; it does not install monitoring infrastructure.

## ⚠️ Breaking changes

CEL expressions used to export ConfigMaps and Secrets now have **evaluation budgets**. Each expression is limited to 1,000,000 CPU cost units, while all expressions in one resource export attempt share a 10,000,000-unit CPU budget. There is also a 100,000 CEL memory-unit limit per expression and a shared 100,000-unit limit for retained results across ConfigMap and Secret expressions. These are CEL accounting units, not elapsed time or a process memory limit.

Numeric formatting precision is capped at 100. These limits are not configurable, and expressions that exceed them now fail instead of completing the export.

Before upgrading, simplify expensive expressions, reduce large exported results, and lower excessive formatting precision. Test the affected exports: an expression can pass compilation and type checks but still exceed a budget at runtime.

See the [breaking changes guide]({{< relref "/guide/breaking-changes" >}}) and [CEL expressions guide]({{< relref "/guide/expressions" >}}) for upgrade context.

## 🎉 New and improved resource support

This release adds support for:

- Bot Service [`BotService`]({{< relref "/reference/botservice/v20220915" >}}#BotService) resources using the stable `2022-09-15` API.
- Security [`DefenderForStorageSetting`]({{< relref "/reference/security/v20250601" >}}#DefenderForStorageSetting) resources, allowing individual storage accounts to override subscription-level malware scanning and sensitive data discovery settings.
- Azure Red Hat OpenShift [`HcpOpenShiftCluster`]({{< relref "/reference/redhatopenshift/v20261001" >}}#HcpOpenShiftCluster), [`HcpOpenShiftClustersExternalAuth`]({{< relref "/reference/redhatopenshift/v20261001" >}}#HcpOpenShiftClustersExternalAuth), and [`HcpOpenShiftClustersNodePool`]({{< relref "/reference/redhatopenshift/v20261001" >}}#HcpOpenShiftClustersNodePool) resources using the `2026-10-01` GA API. The existing preview API remains available.

## ✨ Other improvements

- Expanded guidance on strict Workload Identity mode and safer credential configuration.
- API reference tables now preserve lists, making field descriptions easier to read.
- Improved website loading performance and updated dependencies.

## 🐛 Bug fixes

- Autoscale profiles are preserved when converting between Container Service API versions, including versions that represent a profile as a single object rather than a list.
- Cyclic owner references now produce an error instead of exhausting the controller's stack or memory.
- PostgreSQL User deletion revokes directly granted database privileges before dropping the user, avoiding deletion failures caused by those grants.

## 🔭 Looking ahead

### PostgreSQL preview API retirement

Azure will retire older PostgreSQL APIs on **30 January 2027**. ASO plans to remove support for `2022-01-20-preview` and `2023-06-01-preview` in **v2.24.0**, not this release.

Before the Azure retirement date, migrate manifests using these APIs, including their legacy `v1api` versions, to a supported stable API such as `dbforpostgresql.azure.com/v20250801`. See the [PostgreSQL API retirement issue](https://github.com/Azure/azure-service-operator/issues/5824) for details.

### Standardising resource conditions

The planned move to Kubernetes `metav1.Condition`, including removal of the custom `Severity` field, has slipped to **v2.24.0**. It is not part of v2.23.0. Review automation that depends on condition severity and share migration concerns in the [conditions discussion](https://github.com/Azure/azure-service-operator/issues/4917).

### Global credential defaults

We are still considering a configuration option to **disable global credentials by default** in a future release. This remains a proposal, with no target release confirmed, and global credential behaviour is unchanged in v2.23.0.

Global credentials are already optional, and we recommend namespace-scoped or per-resource credentials instead. Please share your use cases and concerns in the [global credential discussion](https://github.com/Azure/azure-service-operator/issues/5719).

## 🙏 Thank You

Thank you to everyone who contributed code, tested changes, reported issues, and shared feedback. Your contributions make ASO more useful and reliable for the folks running it.

See the [**full release notes**](https://github.com/Azure/azure-service-operator/releases/tag/v2.23.0) on GitHub for the complete list of changes.
