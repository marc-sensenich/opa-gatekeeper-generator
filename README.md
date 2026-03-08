# Open Policy Agent (OPA) Gatekeeper Generators

Proof of concept implementations of generators for OPA Gatekeeper resources,
currently supporting ConstraintTemplate generation from external Rego files.
The following mechanisms for generation are implemented in this repository
- [Helm chart](./chart/)
- [Kustomize KRM Function](./function/)

## Running the Examples

Running the examples requires the following tooling to be available
- `helm`
- `kustomize`
- `Go` >= 1.25.0

### Helm Chart

To generate an example ConstraintTemplate using the Helm chart, the following
command can be used

```sh
helm template chart \
    --set kind=k8spspautomountserviceaccounttokenpod \
    --set kind=K8sPSPAutomountServiceAccountTokenPod \
    --set-file rego=example/rego-policy-library/k8spspautomountserviceaccounttokenpod.rego \
    --set-file libraries.example=example/rego-policy-library/lib/exclude_update.rego \
    --set-json 'schema={"type": "object", "description": "Controls the ability of any Pod to enable automountServiceAccountToken."}' \
    --set-json 'annotations={"metadata.gatekeeper.sh/title": "Automount Service Account Token for Pod", "description": "Controls the ability of any Pod to enable automountServiceAccountToken."}'
```

### Kustomize KRM Function

To generate example ConstraintTemplates using the Kustomize KRM Function, the following
command can be used to run it as an exec function

```sh
kustomize build --enable-alpha-plugins --enable-exec ./example
```
