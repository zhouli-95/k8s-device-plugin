# <Feature name>

<!-- Copy to <feature-name>-spec.md. Replace placeholders and remove unused sections. -->

## Summary

<What problem does this feature solve, and for whom?>

## Motivation

<Describe the current behavior and why it falls short.>

- **Goals** — <Observable outcomes>
- **Non-Goals** — <Related behavior outside the scope of this feature>

## User Stories

- As a <role>, I want <capability> so that <benefit>.

## Functional Requirements

<!-- Describe observable behavior, including relevant defaults and error cases. -->

- FR-01 — When <condition>, the plugin must <behavior>.
- FR-02 — If <invalid input>, the plugin must <error or fallback behavior>.

## Workflow and Key APIs

<!-- Trace one request from input to outcome. Identify who makes each decision.
Define relevant configuration fields or API inputs, outputs and constraints. -->

<Configuration or request> → <Interaction> → <Observable result>

## Acceptance Criteria

| Requirement | Given | When | Then |
| --- | --- | --- | --- |
| FR-01 | <Initial state> | <Action> | <Expected result> |
| FR-02 | <Initial state> | <Invalid action> | <Expected error or fallback> |

## Limitations

- <Known limitation of the current design and its impact>

## History

- <YYYY-MM-DD> — <What changed in the specification and why>

## References

<!-- Link only to external sources, such as upstream documentation or standards.
Exclude files in this repository, even when linked through GitHub. -->

- [Source title](https://example.org/specification)
