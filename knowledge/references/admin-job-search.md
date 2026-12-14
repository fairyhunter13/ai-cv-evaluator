---
type: Reference
resource: ../../internal/adapter/repo/postgres/jobs_repo.go
title: Admin Jobs search matches whole words as substrings
description: The admin Jobs list filters by words, each a case-insensitive substring of the job, CV or project ID, and every word must match.
tags: [admin, search, jobs]
generated: {by: claude-code/claude-sonnet-5-5, at: "2026-12-15T00:00:00Z"}
sources:
  - id: handler
    resource: ../../internal/adapter/httpserver/admin_handlers.go
    title: AdminJobsHandler, line 158
  - id: validation
    resource: ../../internal/adapter/httpserver/validation.go
    title: ValidateSearchQuery, lines 135-150
  - id: repo
    resource: ../../internal/adapter/repo/postgres/jobs_repo.go
    title: jobSearchClause, lines 22-33
  - id: validation-test
    resource: ../../internal/adapter/httpserver/validation_test.go
    title: TestValidateSearchQuery, line 33
  - id: repo-test
    resource: ../../internal/adapter/repo/postgres/jobs_repo_test.go
    title: Search tests, lines 568, 600 and 644
  - id: repo-pg-test
    resource: ../../internal/adapter/repo/postgres/jobs_repo_search_pg_test.go
    title: TestJobRepo_SearchRealPostgres, line 50
  - id: e2e-test
    resource: ../../test/e2e/admin_search_e2e_test.go
    title: TestE2E_Core_AdminJobSearch, line 16
---

# The rule

`GET /admin/api/jobs?search=` is handled by `AdminJobsHandler`.[^handler] The handler sanitizes the
`search` value, then validates it before it queries the repository.

The query must match `^[a-zA-Z0-9\s_-]+$`. Any other character returns `INVALID_FORMAT`.
A query of more than 10 words returns `TOO_MANY_TERMS` with the message "Search query has too many
words (max 10)".[^validation]

The repository splits the query into words. Each word is a case-insensitive contiguous substring
(`ILIKE '%word%'`) of `id`, `cv_id` or `project_id`. The characters `\`, `%` and `_` in a word are
escaped, so they match themselves. Every word must match, in any order. Letters scattered across an
ID do not match.[^repo]

# Tests

* Validation: `TestValidateSearchQuery`.[^validation-test]
* SQL built by the repository: three tests for list and count.[^repo-test]
* Real Postgres: `TestJobRepo_SearchRealPostgres`.[^repo-pg-test]
* End to end: `TestE2E_Core_AdminJobSearch`.[^e2e-test]

[^handler]: AdminJobsHandler, line 158
[^validation]: ValidateSearchQuery, lines 135-150
[^repo]: jobSearchClause, lines 22-33
[^validation-test]: TestValidateSearchQuery, line 33
[^repo-test]: Search tests, lines 568, 600 and 644
[^repo-pg-test]: TestJobRepo_SearchRealPostgres, line 50
[^e2e-test]: TestE2E_Core_AdminJobSearch, line 16
