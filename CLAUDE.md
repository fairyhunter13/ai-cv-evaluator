# ai-cv-evaluator

`knowledge/` is an OKF v0.3 bundle. Read it with the `okf-consume` skill and write it with `okf-generate`. `.githooks/pre-push` gates it with upstream `validate.py --strict`. Write it back in the same commit as the code.
Gate: `.githooks/pre-push`, which calls the validator directly and has no way out. It is the only
hook left: `.githooks/pre-commit` was deleted on 2026-08-29. `make lint-knowledge` (blocking,
`--strict`) is the fast local loop, in `make lint-all` and CI.
