# <Feature name>

<!-- Copy to <feature-name>-spec.md. Replace placeholders and remove unused sections. Keep the
entire specification self-contained. Cite only external documentation or standards in any section.
Do not refer to files or directories in this repository, including guides, deployment manifests, and
examples, by path or URL. Include the configuration, prerequisites, and observations needed to
verify the feature. -->

## Summary

<What problem does this feature solve, and for whom?>

## Motivation

<Describe the current behavior and why it falls short.>

- **Goals** — <Observable outcomes>
- **Non-Goals** — <Related behavior outside the scope of this feature>

## User Stories

- As a <role>, I want <capability> so that <benefit>.

## Functional Requirements

<!-- Write each requirement from the user's perspective. Describe what the user does or what
condition they encounter and what they can observe, including defaults and errors. Leave internal
components, algorithms and call sequences out of the requirements. -->

- FR-01 — When <role> performs <action> under <condition>, they must see <observable outcome>.
- FR-02 — When <role> provides <invalid input>, they must see <specific error or fallback outcome>.

## Workflow and Key APIs

<!-- Trace a user or API client's workflow from an action to an observable outcome. Describe only
the public contracts needed to use the feature, including relevant configuration fields, options,
API inputs and outputs, constraints, and visible errors. Keep internal components, call sequences,
algorithms, and implementation-specific recovery logic in a separate design document. -->

<User action or API request> → <Observable response or state change>

## Acceptance Criteria

<!-- Cover each requirement with scenarios a user can reproduce through public interfaces. State the
starting conditions, the action to take and where to check the exact result. A user must be able to
determine pass or fail without inspecting source code, internal state or method calls. Example:
Given a node with two healthy devices, when an operator configures the plugin to advertise both as
example.com/accel, then kubectl describe node shows 2 for example.com/accel under Allocatable. -->

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-01 | <Setup the user can verify> | <User action or command> | <Where to check and what value or behavior to expect> |
| FR-02 | <Setup the user can verify> | <Action with invalid input> | <Where the error appears or how to verify the fallback> |

## Limitations

- <Known limitation of the current design and its impact>

## History

- <YYYY-MM-DD> — <What changed in the specification and why>

## References

<!-- Link only to external sources, such as upstream documentation or standards. Exclude files in
this repository, even when linked through GitHub. -->

- [Source title](https://example.org/specification)
