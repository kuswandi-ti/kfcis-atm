---
name: api-contract-implementation
description: Implement, review, or verify KFCIS REST API endpoints and their Go/Flutter integration against the canonical OpenAPI contract. Use when a task maps API operations, request/response schemas, authentication, authorization, validation, error codes, pagination, or backend-mobile contract conformance. Do not change the API contract or resolve Pending Investigation without explicit approval.
---

# API Contract Implementation

## Authority and sources

Treat the repository `openapi.yaml` as the canonical machine-readable API contract. Read it and the relevant specifications before implementation:

- T-02.22 API Endpoint Mapping: logical operation and endpoint mapping.
- T-02.23 API Request & Response Specification: HTTP method/path, request, response, formats, pagination, HTTP status, error code, and retry behavior.
- T-02.24 API Security & Validation Specification: authentication scheme, authorization, resource ownership, validation, rate limiting, SQL restrictions, and secure error behavior.
- T-02.25 OpenAPI Documentation: OpenAPI structure and reusable components.
- T-02.17/T-02.18 architecture and `CODING_STANDARDS.md` for Go/Flutter implementation boundaries.
- Relevant FRD, query specifications, and business rules for operation semantics.

Do not assume that an operation documented in OpenAPI has already been implemented or integration-tested.

## Mandatory contract rules

- Preserve `openapi.yaml` as the source of truth for API shape. Do not modify paths, methods, schemas, field names/types/requiredness, status codes, security schemes, or semantics without explicit user approval.
- Keep Go backend and Flutter DTO/client behavior consistent with the approved contract.
- Apply the endpoint's specified authentication scheme; do not treat all endpoints as bearer-authenticated by default.
- Enforce owner-only authorization and resource ownership using validated server-side identity. Do not trust client-supplied member identifiers as authority.
- Apply the approved input validation, rate limiting, error response, request ID, and retry semantics. Do not invent missing numeric limits or mappings.
- Keep credentials, tokens, OTPs, passwords, and sensitive personal data out of URLs and logs.
- Use parameterized SQL and preserve the five operational tables as read-only.
- Do not infer unresolved serviceCode mappings, operation call conditions, identifier formats, payment/installment collection mappings, or endpoint-specific error semantics. Treat them as Pending Investigation.
- Do not add a new API operation or client-side field as a workaround for a missing contract decision.

## Procedure

1. Identify task ID, logical operation, endpoint, acceptance criteria, and dependencies.
2. Inspect the actual `openapi.yaml`, relevant Handover sections, endpoint mapping, request/response specification, security specification, Go handler/service/repository code, Flutter API client/services/DTOs, and tests.
3. Trace the contract end to end: method/path, authentication, authorization/ownership, path/query/header/body parameters, validation, success schema, data formats, pagination, error schema/status/code, retry behavior, and request ID.
4. Create a conformance checklist before implementation. Mark each item Confirmed, Not Applicable with reason, or Pending Investigation.
5. Implement the endpoint in Go using approved layer boundaries. Implement or update Flutter integration only where the task scope requires it. Do not change contract shape to accommodate an implementation shortcut.
6. Add/update contract, handler/service/repository, serialization, and integration tests as relevant. Include unauthorized/forbidden/ownership, validation, rate-limit, error, pagination, and partial/network failure cases where specified.
7. Run available OpenAPI/YAML structural validation and relevant Go/Flutter checks. Distinguish syntax/structural validation from full OpenAPI conformance; report tool and version if used.
8. Compare actual backend responses and Flutter parsing against the contract. Record unimplemented operations, deviations, and unresolved mappings; do not silently normalize discrepancies.
9. Update the canonical OpenAPI or specification only after explicit approval of a contract change. Synchronize impacted Go/Flutter code and documentation under the approved workflow.
10. Report results and wait for developer review. Do not commit, push, merge, or change repository settings without explicit approval.

## Required output

Provide:

- Task ID and logical operation/endpoint.
- Contract version/source and relevant specification references.
- Conformance matrix for method/path, security, request, response, formats, pagination, errors, and retry.
- Backend and Flutter files changed, if any.
- Tests/validators and exact commands/results; identify skipped checks.
- Contract deviations, implementation gaps, security findings, and Pending Investigation items.
- Any proposed contract change separately, with rationale, impact, and explicit approval required.
