---
title: Developer Dependencies
linktitle: Dependencies
---
Development of Azure Service Operator depends on a number of development tools and libraries that need to be installed.

If you prefer to install those dependencies manually (instead of using the `.devcontainer/install-dependencies.sh` script), here is a list of what's required.

| Dependency | Version | Reference |
| :---------- | :-------: | :--------- |
| AZ | latest | <https://docs.microsoft.com/en-us/cli/azure/install-azure-cli> |
| AZWI | v1.6.3 | <https://github.com/Azure/azure-workload-identity> |
| BuildX | v0.39.1 | <https://github.com/docker/buildx> |
| cmctl | latest | <https://cert-manager.io/docs/reference/cmctl> |
| controller-gen | v0.23.0 | <https://book.kubebuilder.io/reference/controller-gen> |
| conversion-gen | v0.37.3 | <https://pkg.go.dev/k8s.io/code-generator/cmd/conversion-gen> |
| crddoc | latest | <https://github.com/theunrepentantgeek/crddoc> |
| Dart Sass | v1.108.2 | <https://sass-lang.com/dart-sass/> |
| Go | 1.27 | <https://golang.org/doc/install> #
| go-vcr-tidy | latest | <https://github.com/theunrepentantgeek/go-vcr-tidy> |
| gofumpt | v0.12.0 | <https://github.com/mvdan/gofumpt> |
| golangci-lint | 2.15.0 | <https://github.com/golangci/golangci-lint> |
| Helm | v3.22.1 | <https://helm.sh/> |
| htmltest | latest | <https://github.com/wjdp/htmltest> (but see <https://github.com/theunrepentantgeek/htmltest> for our custom build )
| hugo | v0.171.0 | <https://gohugo.io/> |
| kind | v0.33.0 | <https://kind.sigs.k8s.io/> |
| kustomize | v4.5.7 | <https://kustomize.io/> |
| Node.js | v24.23.0 | <https://nodejs.org/> |
| Pip3 | latest | <https://pip.pypa.io/en/stable/installation/> |
| PostCSS | latest | <https://postcss.org/> |
| setup-envtest | v0.25.3 | <https://book.kubebuilder.io/reference/envtest.html> |
| Task | v3.55.0 | <https://taskfile.dev/> |
| Trivy | v0.77.0 | <https://trivy.dev/> |
| YQ | v4.54.3 | <https://github.com/mikefarah/yq/> |

Dependencies are listed alphabetically. Refer to `install-dependencies.sh` for a recommended order of installation.

To update this file:

* Modify the file header content in `docs/v2/dependencies-header.md`;
* Modify the file footer in `docs/v2/dependencies-footer.md`; or
* Modify the dependencies installed by `.devcontainer/install-dependencies.sh`.

Regenerate the file using task:

``` bash
task doc:dependencies
```

Finally, submit the update as a PR.
