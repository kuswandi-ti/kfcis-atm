---
name: financial-calculation-validation
description: Validate KFCIS financial calculations for savings balances, savings mutations, loans, and installments against approved specifications and the relevant MS Access baseline. Use when checking formulas, aggregations, period boundaries, source data, sample cases, or discrepancies. Do not invent formulas, business rules, rounding policies, or tolerances.
---

# Financial Calculation Validation

## Authority and sources

Read the current task-specific functional/query specifications, approved business rules, database schema/Data Dictionary/Relationship Specification, and relevant MS Access query or form logic. Consult the Project Handover Summary and `CODING_STANDARDS.md`. Use the most specific approved specification for the calculation being validated.

Do not assume that a completed analysis task proves its calculations were validated. Check the documented evidence and current status of any Pending Investigation.

## Scope

Validate only calculations in the approved scope for:

- Savings types and savings balances.
- Savings transaction/mutation history.
- Loans and remaining principal, where the approved formula is available.
- Installments and payment history, where the approved mapping and calculation rules are available.

Do not infer loan status criteria, paid-installment counting, partial/early payment behavior, incomplete schedule treatment, or other unresolved semantics.

## Mandatory constraints

- Never invent or independently alter a financial formula, business rule, rounding rule, or acceptable tolerance.
- Do not use `float32` or `float64` for financial arithmetic. Follow the approved numeric representation and implementation standards; if the exact decimal library/representation is not settled, report it as unresolved.
- The five operational tables remain read-only: `dbo.dbAnggota`, `dbo.dbKoperasi`, `dbo.dbPinjaman`, `dbo.dbCicilan`, and `dbo.cbJenisTransaksi`.
- Do not write to production data or use live operational records in an unsafe test.
- MS Access is a comparison baseline when relevant, not permission to override a newer, explicitly approved task-specific specification.
- If a source query or formula is known to have an intentional difference from a general rule, preserve that documented behavior.
- Keep confirmed rules separate from assumptions and Pending Investigation.

## Procedure

1. Identify the calculation, task/query ID, expected output, period, and acceptance criteria.
2. Read the approved formula and trace each input to its source table/column. Confirm joins, filters, date boundaries, grouping, sign conventions, NULL handling, and numeric scale.
3. Prepare comparable test cases using the same source data, reporting period, and business conditions for both the application/query result and MS Access baseline.
4. Include representative cases from the approved specification, such as zero/no transactions, multiple transactions, boundary dates, NULL/missing values, and relevant loan/installment states. Do not invent a state transition or business scenario that has not been specified.
5. Calculate using an exact decimal/integer representation consistent with the approved design. Do not introduce an arbitrary tolerance. Apply only a documented rounding/precision rule.
6. Compare the source data, period, formula, intermediate values where useful, final result, and difference.
7. Investigate each discrepancy by tracing source rows, filters, joins, aggregation, date handling, and MS Access behavior. Do not change a formula solely to make the result match.
8. If a formula, tolerance, source mapping, or expected behavior is unresolved, stop validation of that item and record the exact decision needed.
9. If code changes are requested, add/update tests and run relevant checks. Never mutate operational tables to create test cases.

## Required validation report

Include:

- Calculation and task/query IDs.
- Approved formula and source fields/tables.
- Test data identity or safe fixture description and reporting period.
- MS Access baseline and method, if applicable.
- Application/query result, comparison result, and numerical difference.
- Precision/rounding rule used, with its approved source.
- Test cases passed/failed/not run.
- Discrepancies, root-cause analysis, limitations, and Pending Investigation.
- Files changed and commands/check results, if implementation was requested.

A calculation is validated only when reproducible comparison evidence exists and all required cases meet the approved criteria. Never mark unresolved calculations as validated.
