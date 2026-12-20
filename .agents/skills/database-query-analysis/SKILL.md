---
name: database-query-analysis
description: Analyze, design, review, or troubleshoot SQL queries for the KFCIS Mobile App ATM project, including member, savings, savings mutations, loans, and installment data. Use when a task requires tracing source tables, columns, joins, filters, aggregation, query behavior, or comparing SQL results with the approved MS Access baseline. Do not use this skill to invent business rules, modify operational data, or implement unrelated backend features.
---

# Database Query Analysis

## Authority and sources

Follow the repository `AGENTS.md`, `WORKFLOW.md`, and `CODING_STANDARDS.md` when present. Treat the relevant approved KFCIS documents as authoritative, in this order for the relevant domain:

1. Task-specific Query Specification and approved task decisions.
2. Database schema, Data Dictionary, Relationship Specification, and query-analysis/validation documents.
3. Project Handover Summary and other canonical project documents.
4. MS Access query/formula behavior as a comparison baseline when relevant and documented.

Read the actual relevant files before analysis. Locate the latest canonical versions under `docs/`; do not assume a path or that a file exists merely because a roadmap describes it. If documents conflict, stop the affected analysis and report the conflict with document/task references.

## Mandatory constraints

- Treat these five operational tables as read-only: `dbo.dbAnggota`, `dbo.dbKoperasi`, `dbo.dbPinjaman`, `dbo.dbCicilan`, and `dbo.cbJenisTransaksi`.
- Never issue or recommend `INSERT`, `UPDATE`, `DELETE`, `MERGE`, DDL, or stored-procedure side effects against operational data. Do not use a write path indirectly.
- Use only approved tables, columns, relationships, filters, and formulas. Do not infer missing status rules, payment semantics, or financial formulas.
- Follow the specific Query Specification. Do not apply a general filter mechanically when the task-specific query intentionally differs. For example, preserve the documented `TanggalPosting` behavior of `QRY-SAVINGS-001`; do not add a blanket `TanggalPosting IS NOT NULL` filter unless that specific query specification requires it.
- Bind SQL parameters. Never concatenate user-controlled values into SQL.
- Distinguish confirmed facts from assumptions and Pending Investigation. Do not promote an unresolved item to Confirmed.
- Use synthetic, sanitized, or approved test data. Never alter production operational data to test a query.

## Procedure

1. Identify the task, requested output, relevant query ID, and acceptance criteria.
2. Inspect the current workspace and Git state before making changes. Find the authoritative schema, Data Dictionary, Relationship Specification, Query Specification, business rules, and relevant MS Access query/formula.
3. Trace every selected field to its source table and column. Document join keys, cardinality, filters, date boundaries, grouping, aggregation, sorting, pagination, NULL behavior, and duplicate-row risks.
4. Build the query from the approved specification. Explain each join and predicate. Use explicit column lists; avoid `SELECT *` in application queries.
5. Check financial aggregation carefully: transaction rows may represent individual transaction amounts, not accumulated balances. Use the approved grouping and aggregation rules; do not sum master/template fields as if they were transaction rows.
6. Compare with MS Access only when the corresponding query, source data, period, and semantics are comparable. Explain expected differences rather than silently changing SQL to force a match.
7. If implementing Go repository code, use `database/sql`, context-aware operations, parameter binding, explicit NULL handling, close result rows, and check `rows.Err()`. Keep SQL/data access in the Repository layer.
8. Run only relevant, non-destructive checks. Do not execute a query against production if it may cause writes, excessive load, or expose member data without authorization.
9. Record unresolved items and stop the affected implementation when the specification is insufficient or contradictory.

## Required output

Report:

- Task/query ID and source documents consulted.
- Proposed or reviewed SQL/query logic.
- Tables, columns, joins, filters, aggregation, ordering, pagination, and NULL handling.
- Validation method and MS Access comparison result, if applicable.
- Differences, risks, assumptions, and Pending Investigation items.
- Files changed and relevant checks run, including commands and results, if implementation was requested.

Do not claim a query is validated merely because it is syntactically plausible or because documentation says validation was planned.
