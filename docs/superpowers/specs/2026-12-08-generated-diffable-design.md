# Generated Diffable implementations

## Why this matters

Future ASO features need structured differences between resource properties.
The runtime already defines `diff.Diffable[T]`, and the generator's comparisons
package provides `CreatePropertyComparison()` as the entry point for emitting
property comparisons. This work connects those pieces without changing any
currently generated API code.

Add a directly constructed `PropertyComparisonFunction` and a pipeline stage
that injects `DiffWith()` into Kubernetes spec/status objects and their nested
objects. Deny-list every existing API group before creating comparisons.
Enabling a group and adding comparison handlers are separate follow-up work.

## Scope

Include:

- The diff package and result type references in
  `v2/tools/generator/internal/astmodel/std_references.go`.
- `PropertyComparisonFunction` and focused tests under
  `v2/tools/generator/internal/functions`.
- The new stage, its static group deny-list, golden fixtures, and focused tests
  under `v2/tools/generator/internal/codegen/pipeline`.
- Stage registration in
  `v2/tools/generator/internal/codegen/code_generator.go`.
- The ARM and test pipeline-list snapshots under
  `v2/tools/generator/internal/codegen/testdata`, approved after integration
  checks identified their dependency on stage registration.
- Focused corrections to existing emitters under
  `v2/tools/generator/internal/comparisons` where needed for valid, correct
  generated comparisons. Do not add property handlers.
- This design document.

The stage registration, this document, and focused emitter corrections are
approved exceptions to the originally listed change locations. Consult the
user before changing any other location.

Do not enable a production group, modify runtime behaviour, add generic-interface
AST machinery, or hand-edit generated files. No changes under `v2/api` are
expected.

## Construction approach

Use a dedicated `PropertyComparisonFunction` with a constructor that prepares
property comparisons through `CreatePropertyComparison()`. Its `AsFunc()` method
renders the enclosing method. The pipeline stage selects definitions and
injects functions; it does not generate comparison statements itself.

This follows the separation used by `PropertyAssignmentFunction` without
copying its conversion-specific machinery.

Two alternatives were considered:

- A separate builder would accommodate additional configuration, but there is
  no current need for that state or abstraction. Introduce one later only if
  construction becomes complex enough to justify it.
- An `ObjectFunction` wrapper would require less initial structure, but would
  hide preparation and errors in a rendering callback and fit the requested
  dedicated function pattern less well.

## Pipeline and eligible types

Register the stage for the ARM target after storage creation, skipping-property
repair, and spec-shaping changes, immediately before property-assignment
injection. Declare the prerequisites needed for that placement using the
existing stage mechanism.

Use `FindSpecConnectedDefinitions()` and
`FindStatusConnectedDefinitions()` to discover the spec/status definitions and
their referenced types. Reuse these existing helpers rather than implementing
a new traversal. Apply the group gate before comparison creation; filter
denied resource roots before discovery where practical.

Select generated object definitions from both public API and storage packages.
Include nested objects reached through property types, including optional and
collection wrappers. Shared definitions receive one function. Use the existing
discovery mechanism's cycle handling rather than adding a second traversal.

Exclude:

- Resource wrappers themselves.
- ARM payload objects.
- Non-object definitions, such as primitive aliases and enums.
- Objects unrelated to resource spec/status properties.
- Definitions in denied groups.

Selection is based on property structure, not references introduced by method
signatures.

### Group gate

Maintain an explicit, static deny-list containing every current directory under
`v2/api`. Files in that directory are not groups. Match the directory-level group
identity, including dotted names such as `network.frontdoor`, consistently
across public API and storage versions.

Do not discover and deny groups dynamically during generation: a new group must
not become denied simply because its directory exists. A newly introduced group
is eligible unless explicitly added to the list.

The gate must prevent comparison creation for denied groups. This ensures that
unsupported properties in existing groups cannot break generation while the
framework is dormant. Golden tests use synthetic groups outside the deny-list.

## Generated method contract

For each selected object `T`, generate:

```go
func (self *T) DiffWith(other *T) *diff.Result
```

The method:

1. Creates a result with `diff.NewResult()`.
2. Emits property comparisons in deterministic order.
3. Returns nil when the result is empty; otherwise returns the result.

Use Go property names for field access and JSON property names for difference
paths. Keep these separate when invoking the comparison factory and emitting
field selectors.

Both top-level operands must be non-nil, matching the existing handwritten
runtime implementations. Optional-property nil handling belongs to the property
comparison emitter. Do not add a separate root-level nil-comparison policy.

The method structurally satisfies `diff.Diffable[*T]`. Adding support for generic
interface assertions to the AST model is not part of this work.

`PropertyComparisonFunction` implements the existing `astmodel.Function`
contract, including package/type references and equality. Use the existing
identifier factory and comparison context for generated identifiers. The
comparison context identifies the result variable.

## Errors and existing emitter corrections

Unsupported property comparisons fail generation with the containing type and
property identified. Propagate comparison preparation and rendering errors with
context; never silently omit a property or substitute an empty result.

Nested objects are eligible for method injection, but a containing property of
a nested object type may remain unsupported by the comparisons package.
Discovery support does not imply a new nested-object comparison handler. Such
properties must produce the explicit failure described above.

The initial inspection found two existing emitter issues:

- Primitive comparisons emit equality checks where inequality checks are needed.
- Property paths are emitted as Go identifiers rather than string literals.

Correct these and any directly coupled defects in the existing primitive and
optional-primitive emitters needed for valid, correct output. Add focused
regression tests. Do not use this integration to add enum, object, collection,
or other new comparison handlers.

## Verification

### Golden tests

Use synthetic non-denied groups and the existing golden-test helpers to cover:

- Primitive and optional-primitive spec/status methods.
- Public API and storage versions.
- Deterministic property ordering, JSON difference paths, correct field access,
  imports, method signatures, and nil-on-empty returns.
- Exclusion of resource wrappers, ARM payload objects, and unrelated objects.

### Focused behavioural and selection tests

- Give a denied group unsupported properties and verify that the stage succeeds
  without altering definitions or attempting comparisons.
- Verify that the static deny-list covers every current API group directory.
- Cover nested/shared object selection using the existing discovery helpers.
  Selection tests must not require adding nested-object comparison handlers;
  contextual unsupported-property errors can demonstrate that an eligible
  nested definition was reached.
- Verify explicit type/property errors for unsupported comparisons.
- Cover inequality conditions, quoted difference paths, and optional-property
  branches in the existing emitters.

Use `map[string]struct{...}` for table-driven cases, with descriptions as keys.
Keep each test focused on one logical characteristic.

### Implementation validation

Run commands through the development shell. Format the changes, run targeted
tests for affected generator packages, then run applicable generator checks in
the repository's documented order. Inspect the chosen task definitions before
execution and avoid unrelated or unexpectedly expensive checks.

Regenerate through the existing generator tooling and verify that there are no
changes under `v2/api`. Do not hand-edit golden output or production generated
files; use their existing update mechanisms.

Controller/runtime validation and whole-branch review are outside this
generator-only change unless implementation reveals a directly relevant need.

## Acceptance and next step

The framework is registered, synthetic eligible objects generate correct
`DiffWith()` methods, unsupported comparisons fail explicitly, every existing
group remains denied, and production generated API code remains unchanged.

Review this specification before implementation planning. After approval, create
the implementation plan. Selecting the first production group and learning
which additional comparison handlers it needs remain follow-up work.

## Agreed integration checkpoint

The user approved committing the framework with the new stage still active in
the existing golden-test pipeline. Do not remove the stage from that test
pipeline or add synthetic test groups to the production deny-list to make
unsupported comparisons disappear.

At this checkpoint, the dedicated comparisons/functions/pipeline tests and all
three pipeline-list snapshot tests pass. A compiled emitted fixture satisfies
`diff.Diffable[*Example]`, and its ten runtime comparison cases pass. Generator
lint passes. Full production type regeneration succeeds without changing
`v2/api` or other production generated output.

`task generator:quick-checks` remains red in these Azure golden cases:

- `TestGolden/EmbeddedTypes/Embedded_type_simple_resource/azure`
- `TestGolden/EnumNames/Single_valued_enum_name/azure`
- `TestGolden/EnumNames/Multi_valued_enum_name/azure`

These fixtures expose missing support for embedded properties, named enum
properties, nested objects, and collections such as
`[]*core.DestinationExpression`. The first unsupported property reported can
vary with definition iteration order. Implement the missing comparison support
incrementally in follow-up work; these failures are not bypassed or re-recorded
as successful output.

Because quick-checks stops at its unit-test failure, the generator basic checks
and lint were also run separately. Copyright headers pass, but the
format-specifier check rejects the pre-existing generic formatting fallback in
`internal/comparisons/property_comparisons.go`. That fallback was present in the
comparison basis before this integration and remains unchanged. It needs a
separate focused decision about supported primitive formatting.
