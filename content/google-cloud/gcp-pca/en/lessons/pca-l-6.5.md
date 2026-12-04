---
id: pca-l-6.5
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-6.5]
lang: en
title: "Evaluating quality control measures"
summary: "How to evaluate and improve solution quality on Google Cloud: quality gates in pipelines, code review and testing coverage, architecture and security reviews, configuration and policy validation, SLO-based quality, and measuring defects."
origin: ai-draft
sources:
  - url: https://cloud.google.com/build/docs/overview
    title: "Cloud Build overview"
    checked: 2026-11-24
    expect: ["cloud build"]
  - url: https://cloud.google.com/binary-authorization/docs/overview
    title: "Binary Authorization overview"
    checked: 2026-11-24
    expect: ["binary authorization"]
  - url: https://cloud.google.com/architecture/framework/operational-excellence
    title: "Well-Architected Framework: operational excellence pillar"
    checked: 2026-11-24
    expect: ["operational excellence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A healthcare software provider's customers complain that each release brings new bugs. The company has tests, but coverage is uneven, code reviews are a quick approval, infrastructure changes skip review, and nobody measures how many defects reach production. The quality director asks the architect to evaluate the current quality controls and propose measures that catch problems earlier without slowing delivery to a crawl.

## What you need to know

### Quality across the lifecycle

Quality controls exist at every stage:

| Stage | Control |
|---|---|
| Design | Architecture reviews against requirements and the Well-Architected Framework; threat modeling |
| Code | Code review with checklists; static analysis; linting; secure coding standards |
| Build | Unit tests with coverage thresholds; dependency scanning; reproducible builds |
| Test | Integration, contract, end-to-end, performance and accessibility tests |
| Infrastructure | Terraform plan review; policy validation; drift detection |
| Release | Canary with SLO verification; Binary Authorization attestations |
| Production | SLO monitoring; error tracking; user feedback; postmortems |

### Quality gates

A **quality gate** is an automated check that must pass before a change moves on: tests pass, coverage does not drop below a threshold, no high-severity vulnerabilities, policy checks pass, required reviewers approved. Gates in Cloud Build or other CI tools, and **Binary Authorization** policies at deploy time, enforce them. Gates should be fast and reliable; flaky tests erode trust and get bypassed.

### Measuring quality

Useful measures:

- **Escaped defects**: bugs found in production per release or per month.
- **Change failure rate**: share of deployments causing incidents or rollbacks.
- **Mean time to detect and to restore**.
- **SLO attainment** for key user flows.
- **Test effectiveness**: share of defects caught before production, flaky test rate.
- **Review quality**: review time and comments per change (to spot rubber-stamping).

### Reviews

- **Architecture reviews** for significant changes, with decision records.
- **Security reviews** and threat models for new features handling sensitive data.
- **Code reviews** with a short checklist (correctness, tests, security, observability, performance).
- **Infrastructure reviews** of Terraform plans, especially for deletions and IAM changes.

### Policy and configuration validation

Validate configuration against rules before deployment: organization policy constraints, custom Terraform policy checks in the pipeline, GKE Policy Controller constraints (for example no privileged containers, required labels). This catches misconfigurations that tests do not.

### Continuous improvement of quality

Use postmortems and defect analysis to find where defects come from (requirements, design, code, configuration) and strengthen the control at that stage. A defect that could have been caught by a test becomes a new test.

### Building quality into requirements

Many defects start as unclear requirements. Write acceptance criteria for each feature in testable terms (inputs, expected results, error behavior, performance limits), and agree them with the product owner before development. Automated tests can then check them directly, and reviewers know what "done" means. For non-functional requirements, such as latency or accessibility, define them as part of the SLO and test suites, not as notes in a document.

### Quality of data and models

For data and AI features, quality also means data quality and model quality: schema checks and freshness checks on pipelines, data validation before training, evaluation sets for models, and monitoring for drift after deployment. Treat a failed data quality check like a failed unit test: it stops the pipeline until someone looks at it.

## How it works in practice

The architect's evaluation and proposals:

1. **Baseline**: over three months, 41 escaped defects, change failure rate 18 percent, 60 percent of defects from configuration and integration rather than code logic.
2. **Gates**:
   - Unit test coverage threshold of 75 percent on changed code, no decrease allowed.
   - Contract tests between the 12 services that exchange patient data.
   - Terraform plans reviewed by a second engineer, plus automated policy checks (no public buckets, CMEK required, labels present).
   - Binary Authorization requiring "tests passed" and "vulnerability scan passed" attestations.
3. **Reviews**: a code review checklist; security review for any change touching patient data; architecture review for new services.
4. **Release**: canary with automatic SLO verification.
5. **Measurement**: a monthly quality report with escaped defects, change failure rate, SLO attainment and flaky test count.

A Cloud Build step that fails the build on coverage drop (simplified):

```yaml
steps:
- name: python:3.13
  entrypoint: bash
  args: ["-c", "pip install -r requirements-dev.txt && pytest --cov=app --cov-fail-under=75"]
- name: gcr.io/cloud-builders/gcloud
  entrypoint: bash
  args: ["-c", "gcloud artifacts docker images describe $_IMAGE --show-package-vulnerability --format=json > vulns.json && python check_vulns.py vulns.json --max-severity=HIGH"]
```

After two quarters, escaped defects fall to 14 per quarter and change failure rate to 7 percent, while deployment frequency stays the same.

### Balancing speed and control

Quality gates should make the safe path fast, not make every change slow. Keep the fastest checks (linting, unit tests) first so feedback arrives in minutes, run heavier tests in parallel, and reserve manual reviews for changes with real risk (security-sensitive code, IAM, data deletion). Measure pipeline duration as a quality metric too: if gates take hours, engineers batch changes, which increases risk.

## Common pitfalls

- **Coverage as the only measure.** High coverage with weak assertions catches little. Combine with defect data.
- **Flaky tests left in place.** Teams learn to ignore failures. Fix or quarantine them.
- **Rubber-stamp reviews.** Reviews become a formality. Use checklists and limit review size.
- **No checks for infrastructure.** Configuration causes many incidents. Review and validate Terraform.
- **Gates that take hours.** Teams bypass them. Keep gates fast and parallel.
- **Not measuring escaped defects.** You cannot tell if quality improves. Track and report them.

- **Quality reports nobody acts on.** Metrics change nothing without owners. Review them monthly and pick improvement actions.
- **Ignoring data quality.** Bad data passes code tests. Add data checks to pipelines.

## Exam focus

- Identify quality controls for design, code, build, test, infrastructure, release and production.
- Design quality gates in CI/CD and enforce them with Binary Authorization.
- Use policy validation and configuration checks.
- Measure quality with escaped defects, change failure rate and SLO attainment, and improve from postmortems.

## Summary

- Quality controls belong at every stage, not only in testing.
- Automated gates enforce tests, scans and policies before release.
- Reviews catch design and security problems that tools miss.
- Measure escaped defects and change failure rate to judge improvement.
- Keep gates fast so they help delivery instead of blocking it.
- Write testable acceptance criteria, and treat data quality checks like unit tests that stop the pipeline.
- Measure pipeline duration and keep the fast checks first.
