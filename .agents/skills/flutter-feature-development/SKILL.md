---
name: flutter-feature-development
description: Implement, modify, review, or test a feature in the KFCIS Flutter mobile application. Use when work concerns Flutter screens, widgets, state/providers, navigation, API integration, DTO/domain mapping, or mobile tests. Follow approved UI/UX and UI Behavior specifications, feature-first architecture, Riverpod, go_router, and the centralized Dio API Client; do not invent UI behavior or product scope.
---

# Flutter Feature Development

## Authority and sources

Read the repository `AGENTS.md`, `WORKFLOW.md`, and `CODING_STANDARDS.md` before editing. Consult the relevant canonical documents:

- UI/UX designs, Screen Inventory/Mapping, Design System, and UI Behavior Specification (T-02.26–T-02.28).
- Flutter Architecture (T-02.18).
- Authentication & Security Design (T-02.19).
- API Endpoint Mapping (T-02.22), API Request & Response Specification (T-02.23), API Security & Validation Specification (T-02.24), and `openapi.yaml`.
- Relevant FRD and task-specific business rules.

Use the latest approved version and inspect the actual repository. If a screen, interaction, validation, state, or error behavior is unspecified or contradictory, stop that affected implementation and ask for a decision.

## Architecture and implementation rules

- Use the approved feature-first pragmatic layered structure: `app/`, `core/`, `shared/`, and `features/<feature>/{presentation,application,domain,data}`.
- Use Riverpod for state management and dependency injection. Use `setState` only for simple local widget state.
- Use `go_router` with centralized route definitions. Do not introduce a second routing system.
- Use Dio only through the centralized API Client. Do not create ad hoc Dio clients or bypass shared interceptors/security handling.
- Keep DTOs in Data and Domain Entities in Domain. Map DTO ↔ Entity in the Data layer. Follow the OpenAPI/API response contract; do not invent JSON fields.
- Keep Repository contracts in Domain and implementations in Data. Keep API services/remote data sources feature-scoped as specified.
- Follow approved secure storage, session, authentication, cache-isolation, and logout behavior. Do not introduce an alternative token/session store.
- Follow UI design tokens, components, navigation, and behavior from approved UI/UX and UI Behavior documents. Do not improvise layout, copy, validation, loading/empty/error states, or interaction semantics where the specification is silent.
- Render partial API success/failure according to approved behavior. Do not present stale/offline cache as current data.
- Flutter communicates only with the Go Backend API over HTTPS/REST + JSON. Never connect Flutter directly to SQL Server.
- Do not add packages, state-management frameworks, routing libraries, global abstractions, or architecture layers without approval.
- Do not add or expand features that are Proposed, Pending Investigation, or Out of Scope.

## Procedure

1. Identify task ID, feature, screen/flow, acceptance criteria, dependencies, and relevant specification IDs.
2. Inspect Git branch/status and existing implementation. Read related widgets, providers, routes, API client, DTOs/entities, repositories, and tests before editing.
3. Map the required behavior to presentation, application, domain, and data responsibilities. Identify API contract and security/session implications.
4. Implement only the approved behavior. Reuse existing design-system components and shared infrastructure where appropriate.
5. Add/update unit and widget tests with `flutter_test`; add `integration_test` coverage for critical authentication/API flows or where the task requires it.
6. Run relevant checks from `CODING_STANDARDS.md`, including `dart format`, `flutter analyze`, unit/widget tests, and applicable integration tests. Report commands that could not be run.
7. Review accessibility/usability against the design, route behavior, loading/empty/error states, session transitions, DTO mapping, and API contract conformance.
8. Update affected canonical documentation when behavior or integration contracts change. Do not create duplicate documents.
9. Report results and wait for developer review. Do not commit, push, merge, or change repository settings without explicit approval.

## Required output

Report task/feature, specification references, behavior implemented, files created/changed/deleted, architecture layers affected, API/security/session implications, tests and exact commands/results, skipped or failed checks, documentation updates, risks, and Pending Investigation items.
