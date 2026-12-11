# Issue Scenarios

Assess all applicable scenarios; a single issue can match several. These are
assessment criteria, not authorisation to execute recommended actions.

Scenario checks produce investigation findings for the maintainer briefing, not
a mandatory public-comment outline. Draft comments using the
[contribution guidance](SKILL.md#3-present-one-issue-and-solicit-feedback).

## Bug already fixed

Match the reported symptoms, affected versions, and triggering conditions to
the actual fix. Link the fixing PR and verify the first containing release.
Draft an explanation of what changed, when it became available, and any upgrade
or configuration steps. If merged but unreleased, say so. If the match is only
plausible, recommend a targeted retest rather than declaring the bug fixed.

## New resources or API versions

Build a complete checklist from the issue and discussion, including dependencies
and child resources. For each entry, identify:

- The exact ARM provider/resource type and requested API version, or the Entra
  entity, API surface, and version.
- A link to the authoritative REST API documentation or REST specification.
  ARM/Bicep template docs can help identify a resource but do not replace the
  REST link. For Entra, use the actual API involved; do not assume it is ARM or
  that an unrelated Microsoft Graph entity is equivalent.
- Current ASO support and any missing property, version, dependency, generator
  capability, or custom behaviour.

If the requested list is ambiguous, draft a complete proposed list with links
and ask the reporter to confirm specific uncertainties. If REST links are
missing, draft a comment supplying verified links; do not ask the reporter to
find documentation already established by the investigation. Do not silently
choose a different resource or API version.

When every outstanding requested resource is concretely defined with REST
links and version requirements, propose adding `good-for-copilot` if that label
exists and is absent. If the issue is fully delivered, use the delivered-feature
scenario instead. Distinguish label eligibility from implementation readiness:
call out remaining blockers and do not recommend assignment while they prevent
a bounded implementation. Ambiguous entries prevent a whole-issue readiness
recommendation even when other entries are clear.

Recommend the repository's
[new-resource process](../../../docs/hugo/content/contributing/add-a-new-code-generated-resource/_index.md)
when appropriate; do not invoke it during triage.

## Bug not yet fixed

Assess whether the report supplies the relevant ASO version, resource GVK and
Azure API version, minimal redacted manifests, reproduction steps, expected and
actual behaviour, and diagnostic errors or conditions. Request only information
needed for this particular bug that cannot already be established from the
discussion; do not turn this into a mandatory questionnaire.

If information is missing, draft precise questions and explain what they will
help distinguish. Never ask for secrets or an entire unredacted environment.
If reproduction is sufficiently specified, recommend a concrete process:
for example, reduce the manifest, add a failing controller or generator
regression test, investigate reconciliation conditions, or diagnose an Azure API
failure. Say which process fits the evidence; do not run it during triage.

Recommend assignment to Copilot only when the issue has a bounded intended
behaviour, sufficient implementation context, and checkable acceptance criteria
without unresolved product decisions. Explain what makes it ready or what
blocks readiness. Assignment remains a maintainer action.

## Feature already delivered

Verify every requested capability against implementation, usage documentation,
and release evidence. Draft how to use it and the first released version, or
state that it is not yet released. Separate partial delivery from full delivery;
link remaining requirements instead of implying the whole issue is resolved.

## Duplicate or overlapping issues

Read both discussions. Identify the strongest existing tracking issue, explain
the overlap, and preserve requirements or reproduction details unique to this
issue. Recommend consolidation to the maintainer; do not close issues or change
their relationships.

## Upstream blocker changed

Inspect the linked Azure API, SDK, Kubernetes, or dependency blocker and its
actual resolution. Explain whether it is available in a version ASO uses and
what ASO work remains. An upstream issue being closed is not enough to conclude
that ASO is unblocked.

## Existing configuration or workaround

Supply concrete instructions, authoritative links, applicable versions, and
limitations. Distinguish a supported solution from a mitigation and preserve
the original requirement where the workaround does not meet it. Do not repeat
a workaround already rejected without new evidence.

## Documentation or sample gap

Identify the missing explanation or example, its audience, and the appropriate
source location. Include a bounded change and validation criteria when assessing
Copilot readiness. ASO's reference docs may be generated: recommend changing
the source or generator rather than manually editing generated documentation.

## Abandoned or incomplete implementation

Inspect linked PRs, review feedback, failing checks, and work already merged.
List the remaining work and recommend resuming or replacing the implementation.
Do not assume an inactive contributor remains responsible or post a generic
request for an update.

## Maintainer decision required

Summarise the unresolved product or architectural choice, relevant prior
decisions, alternatives, and consequences. Recommend a specific decision or
discussion process. Do not ask the reporter for implementation details that
cannot settle the maintainer's choice.

## Broad or partially completed request

Account for each requirement as delivered, actionable, blocked, or unclear.
Propose bounded follow-up tasks and their dependencies for the maintainer to
create, without opening new issues. Avoid losing requirements when suggesting
consolidation or decomposition.

## Obsolete premise or unsupported version

Verify the changed premise, supported-version policy, or migration path.
Recommend a specific upgrade or targeted retest and explain what it would
establish. Unsupported does not mean fixed, and silence does not mean resolved.

## Technical debt or test infrastructure

Check whether the original motivation still holds in the current code, whether
the relevant code or tests still exist, and whether newer work supersedes the
proposal. Recommend a bounded next step with validation criteria; distinguish
mechanical cleanup from changes needing architectural judgement.

## Label drift

Compare current labels with the findings and repository label definitions.
Propose exact additions/removals only where supported, including removing
readiness labels when prerequisites are missing. Preserve unrelated labels.
Treat labels as hints, not proof of an issue's category or current status.
