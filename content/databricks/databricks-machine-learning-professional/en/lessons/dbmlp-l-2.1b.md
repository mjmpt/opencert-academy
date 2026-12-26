---
id: dbmlp-l-2.1b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.1]
lang: en
title: Promote model code through governed lifecycle stages
summary: Separate development, staging, and production responsibilities, and use model versions and validation gates to control promotion.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
    title: MLOps workflows on Databricks
    checked: '2026-12-19'
    expect: [development, staging, production]
  - url: https://docs.databricks.com/aws/en/machine-learning/manage-model-lifecycle/
    title: Manage model lifecycle in Unity Catalog
    checked: '2026-12-19'
    expect: [model version, Unity Catalog]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A payments company has a new fraud model that passed offline evaluation. Engineers want to move it to production without losing the ability to identify which code, features, and model version were approved. The current process copies a notebook and edits a production endpoint by hand. The ML lead must define lifecycle stages and a promotion flow that can be audited and repeated.
:::

## What you need to know

### Keep development, staging, and production distinct

Development is where data scientists explore features and train candidate models. It is not necessarily a controlled environment, and experiments can use development or approved production data according to permissions. The output should be reviewable code and candidate evidence, not an informal promise that a notebook will be rerun later.

Staging tests the project code and its interactions in an environment that resembles production. It should have its own Unity Catalog assets for temporary models and tables. Unit tests check focused functions. Integration tests exercise the connected feature, training, inference, monitoring, and serving components. Staging assets can be removed after testing, but the test result and release evidence should remain available.

Production has stricter access and change controls. Production jobs should use approved code, known dependencies, and governed data. A deployment process should make the source version, target workspace, and relevant resource configuration clear. Manual edits outside the normal release path can make the live environment differ from the source definition, so subsequent deployments may overwrite them or fail to reproduce them.

### Decide whether the pipeline promotes code or model artifacts

Databricks describes both code and model lifecycle responsibilities. In many MLOps workflows, code is promoted between environments and the model is trained in the target environment using production data and configuration. This gives production a model created by reviewed code and can simplify data access. Another pattern promotes a validated model artifact between environments. That can be appropriate when training is expensive or when strict reproducibility requires the exact tested artifact.

These patterns answer different operational questions. Promoting code means the final production training run can differ in data and timing from the staging model. Promoting an artifact preserves the tested model bytes, but the artifact must be compatible with production dependencies, permissions, and data. A team should define which invariant matters: identical artifact, production data retraining, or a governed balance. Do not mix the patterns without recording which model was actually deployed.

The model registry in Unity Catalog provides governed model versions and lifecycle metadata. A registered model version identifies a concrete artifact and its associated information. Aliases such as `Champion` and `Challenger` can express a team’s selection state, but an alias is not a quality evaluation by itself. A validation pipeline should assign or move an alias only after the candidate passes required checks.

### Build explicit validation and deployment gates

Model validation can check required metadata, signature, input format, permissions, evaluation metrics, and selected slices. The precise checks depend on the risk of the use case. A regulated decision may require compliance checks and performance by demographic or product slice. A consumer recommendation may emphasize quality and endpoint cost. Define the criteria before running a candidate so a poor result cannot be excused by changing the acceptance rule after the fact.

The deployment step can promote a validated candidate, compare it with the current model, or create the serving infrastructure. The pipeline should receive an unambiguous model URI or version from the training stage. Avoid relying on mutable notebook state or an implicit “latest” model name. If the registration API returns a model version, pass that version into validation and deployment so every stage acts on the same candidate.

Deployment and inference are separate lifecycle responsibilities. A deployment pipeline configures the endpoint and traffic. An inference pipeline sends inputs and records predictions. A model version can be deployed while a batch job still scores with an older one. Record versions per path and plan how to synchronize releases. If a rollback is needed, know which previous version, traffic configuration, and feature definition belong together.

### Preserve evidence through each transition

Attach the source commit, training data period, feature definitions, metrics, and validation status to the model version or its producing run. Keep an audit trail of who approved the release and when. The CI/CD pipeline can notify reviewers when validation fails or when manual approval is required. A failed gate should stop promotion and produce actionable evidence, rather than silently choose the next candidate.

Use separate catalogs or schemas for development, staging, and production as appropriate to the organization. Resource names and access controls should reinforce those boundaries. A service principal used by production workflows should have only the grants required to read features, register or load models, and update the endpoint. Testing with a user account that has broader access can conceal missing production permissions.

| Lifecycle step | Primary responsibility | Typical evidence |
|---|---|---|
| Development | Experiment and build pipeline code | MLflow runs, source commit, candidate metrics |
| Staging | Test the integrated release in a production-like environment | Unit and integration test results, temporary assets |
| Validation | Decide whether a specific candidate may proceed | Version URI, schema checks, metrics, slice results |
| Production deployment | Configure jobs, endpoints, and approved version | Deployment record, model version, traffic setup |
| Monitoring | Detect quality, drift, and service problems | Inference tables, monitor metrics, alerts |

## How it works in practice

The fraud team creates a candidate in the development catalog and produces a version URI. A staging pipeline loads that exact URI, checks its input signature, scores a representative holdout, and verifies that the serving identity can read its feature dependencies. The release step promotes the candidate only after those checks pass. Production deployment records the selected version and endpoint configuration.

```text
development training
  -> candidate model URI
  -> staging validation of that URI
  -> approval and production registration or promotion
  -> deployment of the recorded model version
  -> monitoring of inference and endpoint behavior
```

If the team chooses code promotion instead, it still records the staging candidate for comparison and validation, then runs the production training code against the approved production inputs. It records the new production artifact version separately. The release record states that production retrained the model, so auditors do not assume the deployed bytes are identical to the staging artifact.

:::predict Development and staging both pass, but the staging job validated model URI `models:/risk/42`; the production task resolves the alias `Champion` after another run changed it. Which control should block accidental substitution?
Pass the tested model URI or explicit version through the release workflow and verify that the production action resolves to that same approved candidate. Record any intentional retraining as a separate production artifact with its own lineage and validation evidence.
:::

### Case review: preserve candidate identity across stages

The release record should distinguish the reviewed code from the model artifact produced by that code. A pipeline that passes only an alias can silently substitute a different version between staging and production. Capture the exact URI, catalog and model name, version, producing run, and commit as inputs to the promotion decision. At each stage, report the resolved identity so reviewers can compare the candidate that passed validation with the candidate that is registered or deployed.

If the selected strategy promotes the artifact, stage validation must apply to the exact artifact later deployed. If the strategy promotes code, production may train a new artifact, but the team should label it as a new version and evaluate it under the production policy before serving. In either pattern, keep environment configuration and permissions explicit. Staging should exercise the relevant integration behavior without granting broad production write access. A successful staging endpoint does not authorize an arbitrary production version; it demonstrates evidence for the recorded candidate and contract. When the evidence does not match, pause the transition, resolve the identity discrepancy, and rerun the gate instead of interpreting a convenient alias as proof of equivalence.

```oca-lab
{
  "id": "dbmlp-21b-promotion-identity",
  "type": "branch",
  "title": "Keep the approved model identity through promotion",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "Staging validated `models:/risk/42`, but the production task accepts only the alias `Champion`. What should the release owner do before allowing deployment?",
      "choices": [
        {
          "label": "Pass the tested URI or explicit version through the workflow and verify the resolved production candidate.",
          "verdict": "best",
          "outcome": "The release gate can compare the deployed candidate with the one that passed staging.",
          "explain": "An explicit identity makes the validation evidence applicable to the deployment.",
          "next": "gate"
        },
        {
          "label": "Resolve the alias once during staging and assume it cannot change before production.",
          "verdict": "avoid",
          "outcome": "A later alias update could point production at an untested model.",
          "explain": "Aliases are mutable references and do not preserve candidate identity by themselves."
        }
      ]
    },
    "gate": {
      "prompt": "The exact version matches, but the staging report does not include feature-schema validation. The change modified a feature column type. What is the appropriate next step?",
      "choices": [
        {
          "label": "Pause promotion and add a contract check for the changed feature, then rerun the relevant staging gate.",
          "verdict": "best",
          "outcome": "The missing risk evidence is tested before production changes.",
          "explain": "The changed column type can affect both lookup and model signature compatibility."
        },
        {
          "label": "Proceed because the candidate version is immutable.",
          "verdict": "avoid",
          "outcome": "Identity is established, but the changed contract remains untested.",
          "explain": "A precise artifact reference does not replace a gate for changed behavior."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using production as the test catalog.** Isolate temporary staging assets and restrict production writes.
- **Promoting “latest” without a version.** Pass the candidate URI or version explicitly between tasks.
- **Treating a model alias as validation.** Gate alias changes on metric, format, and policy checks.
- **Confusing code promotion with artifact promotion.** Document whether production retrains or deploys the tested artifact.
- **Testing only in a developer workspace.** Verify permissions and behavior with staging and production identities.
- **Forgetting batch and endpoint versions can differ.** Record and monitor each inference path.
:::

:::exam-lens Exam focus
- Map development, staging, validation, deployment, and monitoring to lifecycle responsibilities.
- Compare promotion of code with promotion of a model artifact.
- Identify what Unity Catalog model versions and aliases represent.
- Design validation gates that stop an unqualified candidate.
- Pass an explicit model version between pipeline stages and record production behavior.
:::

## Summary

- Development is for experiments; staging tests the integrated release; production applies controlled changes.
- Choose whether production retrains reviewed code or deploys the exact tested artifact.
- Validate a specific registered model version before changing its deployment state.
- Aliases organize lifecycle status but do not replace quality checks.
- Keep code, feature, model, and endpoint versions traceable across transitions.
- Separate permissions and data assets by environment.
