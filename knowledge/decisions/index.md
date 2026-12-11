# Decision

* [Observability was deprecated in production, and the docs still advertise
  it](observability-was-deprecated-in-production.md) - In June 2026 the observability stack moved
  behind a compose profile and trace export was removed. But README and docs/observability.md
  still publish live Grafana, Prometheus and Jaeger URLs.
* [The bundle follows upstream OKF v0.3](the-bundle-follows-upstream-okf-v0-3.md) - This bundle is written to OKF v0.3 with the upstream okf-generate skill and gated by upstream validate.py --strict.
* [The lint gate had never run](the-lint-gate-had-never-run.md) - A v2 version key sat over v1 directives, and a pinned binary was installed and then not invoked. So golangci-lint never executed on this module until 2026-08-15.
* [The security badge could not go red for a finding](the-security-badge-could-not-go-red.md) -
  Every one of security.yml's eleven steps carried continue-on-error, so the Security Scans badge
  was green by construction. Govulncheck is now strict and the remaining ten are fail-open by
  decision.
