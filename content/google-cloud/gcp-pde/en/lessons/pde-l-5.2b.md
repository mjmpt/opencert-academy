---
id: pde-l-5.2b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-5.2]
lang: en
title: "Repeatable operations: DAG standards, testing and deployment automation"
summary: "DAG standards make fleets reviewable instead of artisanal. Import and contract tests catch failures before production. Automated promotion replaces incident time file uploads. Recorded versions make rollback a redeploy, not a rescue. Operational defaults are part of the template, not afterthoughts."
origin: ai-draft
sources:
  - url: https://cloud.google.com/composer/docs/composer-3/composer-overview
    title: "Cloud Composer overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Composer"]
  - url: https://cloud.google.com/build/docs/overview
    title: "Cloud Build overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Build"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Twenty Composer DAGs grow organically: naming varies, retries are copy pasted, tests run only in production, and deploys happen by uploading files to the environment bucket during incidents. Every release is a small gamble and every rollback is manual. The platform lead must standardise DAG structure, add automated tests for parsing, contracts, and scheduling rules, and automate deployment through versioned promotion so a DAG change reaches production through the same gate as application code.
:::

## What you need to know

### Standards make DAGs reviewable at scale

A DAG standard is a template every pipeline follows: naming by domain and purpose, default arguments for retries and timeouts, owners and alert contacts in metadata, sensor patterns for inputs, and partition overwrite discipline for tasks. Standards live in shared code helpers and templates, so a new DAG starts correct instead of being fixed after its first incident. Reviewers then check deviations from the standard rather than rediscovering basics. Cloud Composer environments host DAGs from a synced bucket or deployment path, which makes the deployment mechanism itself part of the standard. Exam stems describe organic DAG sprawl and incident file uploads. The remedy they expect is templated standards with automated promotion, not exhortations to write tidier code.

### Tests cover parsing, contracts, and schedules

DAG tests operate at three levels. Unit tests import DAG files without a scheduler, asserting structure, task dependencies, and default arguments. Data contract tests run transforms over fixtures checking schema, counts, and key uniqueness. Schedule tests validate cron expressions, sensor timeouts, and backfill parameters against the logical date rules. Running these tests in continuous integration on every pull request catches most deployment failures before any environment is touched. Test environments with sample buckets and datasets execute the full chain for high risk changes. The exam pattern values executed tests over review opinions for the same reason deployment gates do. A DAG that parses in the editor and fails in the scheduler is a production incident scheduled for month end.

### Deployment automation replaces bucket uploads

Automated deployment promotes DAG code from version control through test to production environments with recorded versions. Cloud Build pipelines can run tests, package artifacts, and sync DAG folders per environment, with approvals for production promotion. Rollback redeploys the previous recorded version through the same path. Manual uploads during incidents bypass tests, skip records, and often deploy the wrong file under time pressure. Environment separation keeps test DAGs from scheduling production tasks, extending the deployment lesson from pipelines into orchestration. Exam options that upload files by hand during incidents are describing the failure, not the fix. Choose the automated path with test gates and a recorded rollback version.

### Operational defaults are part of repeatability

Repeatable operations include defaults that behave the same across DAGs: alerting on failed tasks to the owning team, SLA miss definitions for deadline DAGs, runbook links in metadata, and retry policies matched to transient failures. Dependency and version pinning prevents a library upgrade in the shared environment from changing every DAG overnight without a test record, which connects to Composer environment lifecycle management. Observability walks for zombie tasks, sensor timeouts, and backfill storms complete the picture. The exam checks whether automation includes the boring defaults. A deployment pipeline that ships untested DAGs with no alerts merely automates surprise. Standards, tests, promotion, and defaults form one repeatability system.

### Dependency pinning for orchestrated fleets

Repeatable DAG operations include the libraries DAGs import. Unpinned dependencies turn a routine environment upgrade into fleet wide behaviour change, with failures surfacing task by task during month end. Pinning provider and library versions in tested requirements, upgrading through the same continuous integration gates as DAG code, and recording the environment version per deployment contain the blast radius. Airflow version upgrades in managed Composer environments follow maintenance windows with test DAGs exercising sensors and operators before production promotion. Exam options that upgrade shared environments casually during incidents fail the repeatability test. Configuration as code extends to the execution environment itself. Fleet operators should be able to answer which DAG version ran on which environment build for any logical date. That provenance joins artifact versioning from deployment lessons into one operational record per run.

DAG ownership needs a living roster tied to alert routing. Each DAG template requires an owning team, a secondary responder, and an escalation path to the platform group, stored in metadata that deployment automation validates before promotion. Orphaned DAGs discovered during quarterly reviews get adopted or retired, because unowned schedules still consume environment capacity and can publish stale outputs nobody monitors. Ownership also covers dependency choices: the owning team approves library changes affecting its DAGs through the standard gates. Incident reviews check whether the roster reached a human who recognised the failure shape, and routing fixes follow misses. Exam patterns about alerts nobody saw often trace to ownership blanks rather than detection gaps. Template standards that enforce owners at creation prevent the accumulation. Fleet health metrics should report DAG count by owner, failure rate by owner, and mean acknowledgement time, turning orchestration governance into the same evidence discipline the platform applies to pipelines.

## How it works in practice

The platform template sets retries, owners, and sensor patterns once, and Cloud Build promotes tested DAG folders per environment. The shell sketch below shows the continuous integration test step for DAG imports before promotion.

```bash
python -m py_compile dags/finance_daily.py
python -m pytest tests/dag_contracts/ -q
echo "DAG import and contract tests passed"
```

A pull request that breaks a dependency edge or removes the reconciliation task fails in continuous integration with the exact assertion, long before the production scheduler sees it. Promotion syncs the tested DAG folder into the production environment bucket and records the source revision beside the deploy. Rollback during an incident redeploys the previous revision through the same tested path. Night operators stop receiving surprise DAG behaviour because every change arrived through gates with evidence attached.

Pinning dependencies after an upgrade incident, the platform records Airflow and provider versions with each DAG deployment and tests upgrades in the test environment through a full close simulation. A sensor behaviour change in the new provider version fails its contract test before promotion. Production upgrades during the maintenance window with the previous environment retained for rollback. Month end runs all DAGs on the recorded build without surprises.

### Comparison

| Repeatability layer | Standard artifact | Failure it prevents |
| --- | --- | --- |
| DAG structure | Shared template and defaults | Copy pasted retry chaos |
| Testing | Import, contract, and schedule tests in CI | Scheduler only failures at month end |
| Deployment | Versioned promotion per environment | Incident uploads of wrong files |
| Operations | Alerting, SLA, and runbook defaults | Silent failures nobody owns |

Automate the path and standardise what travels along it. Speed without standards manufactures incidents faster.

:::predict A DAG passed unit tests, but production skipped the 05:00 task because the deployed image resolved a newer provider package than the tested image; the source commit is unchanged. What should the team correct first?
Pin providers and dependencies, deploy the same immutable environment tested in CI, then verify the rendered schedule and task execution. A source commit alone does not ensure repeatability when package resolution changes. Inspect the schedule value too, since it is a competing explanation.
:::

```oca-lab
{
  "id": "pde52b-dag-environment-promotion",
  "type": "branch",
  "title": "Promote a repeatable DAG environment",
  "prompt": "A DAG passes unit tests, but production skips its 05:00 task. The deployed image resolved a newer provider package than the tested image, while the source commit is unchanged.",
  "start": "compare",
  "nodes": {
    "compare": {
      "prompt": "What should the team correct before the next promotion?",
      "choices": [
        {
          "label": "Pin provider dependencies and promote the same immutable environment build that passed CI.",
          "verdict": "best",
          "outcome": "Production receives the tested dependency set, making the result reproducible.",
          "explain": "The package resolution changed despite an unchanged source commit, so the tested and deployed environments differ.",
          "next": "verify"
        },
        {
          "label": "Re-run tests against the latest provider and deploy by manually copying the DAG file.",
          "verdict": "avoid",
          "outcome": "The environment can still change between test and production promotion.",
          "explain": "Manual file copying does not preserve the tested dependency build or provide a gated promotion record."
        }
      ]
    },
    "verify": {
      "prompt": "After pinning and rebuilding, what evidence should gate promotion?",
      "choices": [
        {
          "label": "Run import, contract, and schedule checks in the pinned build, then promote that build and record its version.",
          "verdict": "best",
          "outcome": "The promoted artifact has a recorded test result and environment identity.",
          "explain": "CI checks cover DAG behaviour, while recording the build ties production execution to the tested dependencies."
        },
        {
          "label": "Promote when the source commit matches, then investigate if the task skips again.",
          "verdict": "avoid",
          "outcome": "A matching commit can still run with different provider packages.",
          "explain": "Source revision alone does not identify the resolved execution environment or prove its schedule behaviour."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Uploading DAG files by hand during incidents with no test record.
- Copying retry and timeout settings until every DAG differs.
- Testing DAGs only against the production scheduler.
- Promoting untested dependency upgrades to shared environments.
- Shipping DAGs with no owner, alerts, or runbook metadata.
:::

:::exam-lens Exam focus
- Template DAG structure with shared defaults and owners.
- Test imports, contracts, and schedules in continuous integration.
- Promote DAG versions through automated gated deployment.
- Standardise alerting, SLA, and rollback defaults per DAG.
:::

## Summary

- DAG standards make fleets reviewable instead of artisanal.
- Import and contract tests catch failures before production.
- Automated promotion replaces incident time file uploads.
- Recorded versions make rollback a redeploy, not a rescue.
- Operational defaults are part of the template, not afterthoughts.
