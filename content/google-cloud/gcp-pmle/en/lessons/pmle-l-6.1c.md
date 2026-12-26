---
id: pmle-l-6.1c
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-6.1]
lang: en
title: "Security and compliance controls for ML data, models and endpoints"
summary: "IAM scopes identities per ML workload. Derived artefacts inherit source sensitivity. Logs need minimisation, redaction and review. Audit evidence proves controls operated. Least privilege bounds incident blast radius."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["IAM overview"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/general/access-control
    title: "Gemini platform access control with IAM (Google Cloud)"
    checked: 2026-12-10
    expect: ["access control with IAM"]
  - url: https://docs.cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Logging overview"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A bank ML platform review finds training jobs running under broad project roles, feature buckets readable by every analyst and prediction logs containing full customer identifiers. The security lead orders a hardening pass: least privilege identities per workload, bucket and dataset access by role, log redaction, and audit evidence for who trained, deployed and called each model version. The ML lead must design controls that survive normal operations without pushing engineers back to shared credentials.
:::

## What you need to know

### Identities per workload, least privilege by default

IAM is the control plane for who can do what on Google Cloud resources, and the Agent Platform access control documentation applies that model to platform resources such as datasets, models and endpoints. Training jobs, pipelines, endpoints and notebooks should each run under dedicated service accounts scoped to their tasks. A training identity needs data read and artefact write permissions for its locations. An endpoint identity needs the permissions its serving path requires. Broad editor style roles on workloads disappear in this design, replaced by resource level grants reviewed with the data owners.

Human access follows the same principle through groups and roles. Analysts read the datasets their work needs. Approvers promote versions. Operators manage endpoints within their scope. Break glass access exists for incidents with logging and expiry expectations set by policy. The exam tests identity design by asking which identity runs a job and what it can reach. Shared powerful identities fail that test even when nothing has gone wrong yet, because the first misuse or compromise inherits the whole blast radius.

### Data and model protection in storage and transit

Buckets, datasets and artefact stores holding training data or models need access control aligned to classification, with naming and lifecycle conventions that keep production inputs distinguishable from experiments. Encryption options such as customer managed keys follow organisation policy where required, configured on resources rather than improvised per job. Network controls such as VPC Service Controls and private access patterns protect data movement for sensitive workloads according to the controls your organisation adopts. The design records which controls apply per data class, so engineers are not left guessing for each new bucket.

Derived artefacts inherit sensitivity. Feature tables, evaluation samples, prediction logs and explanation outputs can contain personal data even when raw sources are controlled. Classify derivatives with their sources and apply matching retention and access rules. Model artefacts themselves can memorise training patterns, so registry access deserves the same seriousness as dataset access. Security reviews that stop at source tables miss the copies where breaches actually surface.

### Logging, audit and evidence

Cloud Logging and audit records provide the evidence layer: who accessed datasets, who submitted training jobs, who promoted registry versions and who called endpoints, under your organisation retention and review policy. Prediction logs need redaction and minimisation rules before they become debugging assets, balancing incident diagnosis against privacy. Sampling reviews verify redaction works in practice rather than in policy documents. Alerts on unusual access patterns, such as bulk reads outside a job window, belong in the operating plan with named responders.

Compliance evidence assembles from these records. Data lineage shows where training data came from. Registry and deployment records show which version served which decisions. Access logs show who could reach each artefact. Retention records show disposal. The exam frames compliance questions around traceability: a control you cannot evidence is treated as a control you do not have. Build the evidence paths into the platform patterns so audits are queries, not expeditions.

## How it works in practice

The hardening plan lists identities per workload. The snippet shows the inventory shape the security lead reviews with engineering leads.

```text
Workload identities for the ML platform
trainer       reads training datasets, writes artefacts, logs runs
pipeline      reads features, registers versions, deploys slices
endpoint      serves predictions, reads serving features only
notebook      project data access by analyst group, no promotion rights
reviewer      reads registry, evaluations and audit logs
```

Walk the inventory with the security lead and challenge every permission that spans a row boundary. The trainer should not deploy. The endpoint should not read raw training history. Notebook identities should not promote versions. Reviewer read access supports audits without granting change rights. For each identity, name the granting owner and review date. Findings become hardening tickets with the same priority as model quality work, because a platform engineers route around will be routed around insecurely. Convenient secure paths, documented well, are the control that actually holds.

Evidence assembly for audits should be rehearsable on demand. The security lead runs a quarterly query set: which identities read each production dataset in the period, which versions were promoted by whom from which runs, which endpoints served in production and under which identities, and which log samples were reviewed for redaction. Gaps become tickets with owners, and repeated gaps become platform pattern fixes rather than admonitions. Break glass access reviews join the set, checking expiry and incident linkage for every elevation. Derived artefact inventories receive the same treatment: feature tables and score stores carry classification labels inherited from sources, and sampling verifies labels against content. Retention evidence completes the picture with disposal records for expired training snapshots and prediction logs. Engineers experience this system as access requests with clear approvers, documented secure defaults in templates and fast paths for reviewed patterns. Security that depends on heroics during audits fails under rotation and deadlines. Security embedded in identity templates, bucket defaults and pipeline roles produces evidence as a byproduct of normal operations, which is the only sustainable posture for a platform team accountable to regulators and customers alike.

### Comparison

| Asset | Control pattern | Evidence |
| --- | --- | --- |
| Training data | Role scoped dataset and bucket access | Access logs and grant reviews |
| Model artefacts | Registry access by role | Version and promotion records |
| Endpoints | Dedicated serving identity | Call logs by version |
| Prediction logs | Minimisation and redaction rules | Sampling audit results |
| Derived features | Sensitivity inherited from sources | Classification and retention records |

ML security is IAM discipline applied per workload plus evidence that survives audit. Dedicated identities bound blast radius, classified derivatives prevent quiet copies, and logs with redaction support both diagnosis and compliance. Engineers adopt controls that fit their workflows, so the secure path must also be the easy path.

:::predict A batch prediction job uses service account pm-batch-prod, which can read the training bucket, write predictions, and administer the model registry. The job only needs input reads and output writes; no registry change is in its run record. What should the administrator change?
Reduce the workload identity to the permissions required for input reads and prediction writes, using separate identities for registry administration. The run record shows no registry action, so the broad role is not justified by this workload. Verify the scheduled job after the change and retain audit evidence.

A permission review should compare the workload design with observed calls over a representative operating cycle. In one review, the nightly predictor had input reads and output writes in its job definition, while audit records showed no registry changes for 90 days. The platform owner argued that registry access was useful for future releases, but that explanation described a possible future job, not this identity’s current function. The team separated release automation into its own service account, tested the prediction schedule with scoped permissions, and checked both successful output writes and denied registry administration. A failed write would have indicated a missing destination grant, not a reason to restore broad registry authority. This evidence-based split preserves independent ownership and makes later audit records easier to interpret.

The identity boundary should follow the operational boundary. A prediction service that reads approved features and writes scores has a different purpose from a pipeline that registers or promotes a model. Combining both permissions makes a routine prediction process capable of changing the artefact it serves, and it obscures which job caused a registry event. A competing explanation for the broad grant is that an older deployment workflow still shares the account. Check scheduled jobs and audit records before removing access, then move that release action to a separately owned identity. Test prediction reads and writes after the change, and confirm the registry operation is denied for the batch identity. If the job fails on a specific output write, inspect that resource’s scoped permission. Do not treat every authorization error as evidence that the whole project role must be restored. Record the owner and review date for temporary exceptions.
:::

```oca-lab
{
  "id": "pmle-gcp-61c-workload-identity",
  "type": "branch",
  "title": "Review a prediction workload identity",
  "prompt": "Apply least privilege to the service account using the recorded job needs.",
  "start": "permissions",
  "nodes": {
    "permissions": {
      "prompt": "The nightly prediction job reads feature inputs and writes prediction outputs. Its audit record shows no registry operation, but its identity can administer the registry. What change fits the evidence?",
      "choices": [
        {
          "label": "Remove the registry administration grant and keep only the required input-read and output-write permissions.",
          "verdict": "best",
          "outcome": "Permissions now match recorded work",
          "explain": "The audit record and job design show no registry administration need. Narrow grants reduce the impact of an identity error while preserving the task.",
          "next": "decision"
        },
        {
          "label": "Keep the broad role because the same team owns the model registry.",
          "verdict": "avoid",
          "outcome": "Team ownership does not establish workload need",
          "explain": "A human team responsibility is not evidence that an automated prediction job needs administrative access."
        }
      ]
    },
    "decision": {
      "prompt": "After the role change, the job fails when writing outputs, while input reads still succeed. What should the administrator inspect?",
      "choices": [
        {
          "label": "Restore the registry administrator role to return the job to its previous state.",
          "verdict": "avoid",
          "outcome": "The failure is unrelated to registry access",
          "explain": "The denied output write should be resolved at the destination permission. Restoring an unrelated broad role would not explain the evidence."
        },
        {
          "label": "Check the exact output resource and required write permission, then grant only that scoped permission and rerun the job.",
          "verdict": "best",
          "outcome": "The failure identifies a narrow missing capability",
          "explain": "Successful reads separate input access from output authorization. Inspect the denied operation and scope the fix to the destination."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Shared broad identities running training, deployment and notebooks.
- Sensitive data copied into unclassified feature stores and logs.
- Prediction logs storing full identifiers for convenience.
- Controls with no audit evidence path for reviewers.
- Security patterns so awkward that engineers bypass them.
:::

:::exam-lens Exam focus
- Run workloads under dedicated least privilege identities.
- Classify and protect derived ML artefacts with sources.
- Apply redaction and retention to prediction logs.
- Evidence access, lineage and deployment decisions.
- Make the secure path the convenient path.
:::

## Summary

- IAM scopes identities per ML workload.
- Derived artefacts inherit source sensitivity.
- Logs need minimisation, redaction and review.
- Audit evidence proves controls operated.
- Least privilege bounds incident blast radius.
