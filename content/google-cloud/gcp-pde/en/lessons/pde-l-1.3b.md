---
id: pde-l-1.3b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-1.3]
lang: en
title: "Portable pipelines: separating logic from platform and testing with local data"
summary: "['Portable models carry logic; runners still differ at the edges.', 'Adapters absorb platform facts so transforms stay neutral.', 'Shared deterministic tests travel with the logic to every runner.', 'Infrastructure as code makes the landing zone reproducible.', 'One logic codebase replaces a fork per client or platform.']"
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/dataflow/model/programming-model
    title: "Dataflow programming model (Google Cloud)"
    checked: 2026-12-10
    expect: ["programming model"]
  - url: https://cloud.google.com/docs/terraform/terraform-overview
    title: "Terraform on Google Cloud overview"
    checked: 2026-12-10
    expect: ["Terraform"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A consultancy runs the same reconciliation logic on Dataflow for one client and on a Spark cluster for another, with copies of the code diverging after a year of separate fixes. Bugs fixed in one copy reappear in the other, and a new client on a third platform waits while the team rewrites everything again. The practice lead asks for a rebuild around a portable programming model, shared test data, and infrastructure described in code, so logic is written once and only the runner configuration differs per client.

## What you need to know

### Portable programming models

Apache Beam is a portable programming model: pipeline logic is written against Beam concepts such as PCollection, ParDo, window, and trigger, and a runner executes that logic on a chosen backend. Dataflow is the Google Cloud runner for Beam, while other runners and Spark translation paths exist for other platforms. The portability benefit is real but bounded. Beam model concepts travel. Runner specific metrics, straggler handling, and sink implementations still differ, and a pipeline that leans on one runner exotic feature becomes portable in name only. SQL based transforms travel well because standard relational logic has the same meaning almost everywhere, which is why portable designs push business rules into SQL and keep platform calls at the edges. Exam scenarios that contrast rewriting logic per platform with keeping logic behind a model are testing this distinction. The correct answer usually keeps the model portable and confines platform specifics to source, sink, and runner configuration.

### Keep platform calls at the edges

A pipeline has three zones: sources, transforms, and sinks. Portability concentrates vendor specific code in the source and sink adapters and keeps transforms expressed in portable operations or SQL. Reading Pub/Sub in the adapter and writing a BigQuery table in the adapter are platform facts. Deduplication logic, window aggregation, and reconciliation rules are business logic and belong in the portable middle. When a team swaps platforms, it rewrites adapters and runner settings, reuses transforms, and reruns the same test suite. The failure mode is platform calls scattered through business code, such as vendor client calls inside a transform function, which forces a rewrite of logic to change a sink. In exam options, the design that isolates platform dependencies behind adapters and keeps transform code runner neutral is the flexible answer, even when a native feature would be marginally faster. Flexibility objectives reward replaceability over peak performance.

### Test logic with local and sample data

Portable logic still needs tests, and tests need data that is small, deterministic, and safe to share. Local execution with sample files, unit tests for transforms, and pipeline tests over bounded collections catch most logic errors before any cloud resource exists. Emulators and local runners let a developer exercise Google Cloud client code paths without touching production credentials. The test data must include the awkward cases: empty partitions, late records, duplicate keys, nulls in required fields, and a schema with a newly added column. A test suite that only covers the happy path certifies the easy half of the contract. For exam design questions, shared test fixtures and deterministic samples are the portable testing answer, ahead of testing only in production with real customer data. The same fixtures then serve every runner, so a logic fix is proven once and trusted everywhere.

### Infrastructure described in code

Portability includes the landing zone. Terraform descriptions of projects, buckets, datasets, topics, and IAM bindings let a platform be recreated in another account or reproduced for a new client by changing variables. The pipeline artifact and the infrastructure description version together, so a rollback restores both code and resources to a known pair. Manual console clicks create invisible state that nobody can rebuild, which is why flexibility stems often point at infrastructure as code even when the pipeline code is already portable. State files, module boundaries, and variable discipline are the engineering details behind that answer. Keep state in a remote backend with restricted access, split modules by capability such as storage, warehouse, and messaging, and pass environment values as variables. A design that can provision a fresh environment from version control has solved the portability problem at both layers, code and platform.

### Configuration management across runners and environments

Portable logic still needs disciplined configuration, because runner differences live in settings rather than transforms. Input paths, output tables, worker shapes, and secret references arrive as parameters with defaults for local tests and overrides per environment. Pipeline options objects in Beam and variable files in Terraform carry those values through deployment, so the same artifact interprets its surroundings without code edits. Secrets follow references to a manager rather than values in options, keeping repositories shareable. Configuration drift gets detected like infrastructure drift, by reviewing deployed parameters against version control. Exam stems that show a pipeline working on one client and failing on the next usually trace to hidden configuration assumptions inside code. The remedy is rarely new logic, it is making every environmental fact visible, typed, and overridable. Local runs then become honest simulations of production runs, which improves testing quality before any cloud resource exists. A configuration checklist reviewed at design time prevents an entire class of promotion failures.

## How it works in practice

The shared reconciliation logic keeps its deduplication and aggregation in Beam transforms, while source and sink settings arrive as pipeline options. The Python sketch below shows the portable core: a bounded read, a key based deduplication transform, and a windowed aggregation, with platform wiring left to the runner launch.

```python
import apache_beam as beam
import json

def to_keyed(line):
    record = json.loads(line)
    return (record["event_id"], record)

def first_only(values):
    for value in values:
        yield value
        break

with beam.Pipeline() as pipeline:
    events = (
        pipeline
        | "ReadEvents" >> beam.io.ReadFromText("gs://events-landing-01/input/*.json")
        | "ParseAndKey" >> beam.Map(to_keyed)
        | "GroupByEvent" >> beam.GroupByKey()
        | "KeepFirst" >> beam.FlatMap(lambda pair: first_only(pair[1]))
    )
```

The sketch is deliberately plain: parsing and keying stay in the portable core, and the runner receives input paths and output destinations as options. The same core runs under a local direct runner for tests, under Dataflow in production, and under a Spark runner for the second client, with only the launch configuration changing. Test fixtures with duplicate event identifiers prove the deduplication before any client data is touched. When the third client arrives, the team writes adapters and infrastructure, not new business logic.

Refactoring the consultancy pipelines, the team moves every project, path, and topic into option objects with local defaults pointing at fixture buckets. A test run now executes the identical code a client receives, changing only option values supplied by the deploy step. Reviewers catch a hardcoded region during the first pull request because the configuration surface is visible in one place. The third client onboarding becomes writing adapters, options, and Terraform variables over one weekend, with the shared test suite passing before production data is touched.

### Comparison

| Layer | Portable design | Platform locked design |
| --- | --- | --- |
| Transform logic | Beam model or standard SQL | Vendor calls inside transforms |
| Sources and sinks | Thin adapters swapped per platform | Business code wired to one sink |
| Tests | Shared fixtures run locally | Manual checks against production data |
| Infrastructure | Terraform modules with variables | Console clicks nobody recorded |

Portability fails at the seams. Audit sources, sinks, tests, and infrastructure, not only the transform code.

## Common pitfalls

- Calling vendor clients from inside transform functions.
- Testing only against production data with real customer records.
- Treating runner specific features as if they were portable model concepts.
- Provisioning environments by hand so they cannot be recreated.
- Cloning pipelines per client until fixes stop travelling between copies.

## Exam focus

- Separate portable transform logic from platform adapters at the edges.
- Use the Beam model or standard SQL where logic must move between runners.
- Prove logic with shared local fixtures, including awkward cases.
- Describe infrastructure in code so environments can be rebuilt.

## Summary

- Portable models carry logic; runners still differ at the edges.
- Adapters absorb platform facts so transforms stay neutral.
- Shared deterministic tests travel with the logic to every runner.
- Infrastructure as code makes the landing zone reproducible.
- One logic codebase replaces a fork per client or platform.
