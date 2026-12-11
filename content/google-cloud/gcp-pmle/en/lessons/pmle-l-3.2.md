---
id: pmle-l-3.2
exam: gcp-pmle
exam_version: "English exam guide PDF at professional_machine_learning_engineer_exam_guide_english.pdf (PDF metadata created 2026-06-25; no version number printed). The certification page also links an older guide, professional_machine_learning_engineer_exam_guide_english_3.1_final.pdf (PDF metadata 2024-09-20, Vertex AI wording, different weights): which one applies to the live exam is to confirm."
objective_ids: [pmle-3.2]
lang: en
title: "Custom training jobs on the Agent Platform"
summary: "['Custom jobs run bespoke training as managed runs.', 'Staging buckets hold code and artefacts.', 'Service accounts follow least privilege.', 'Experiment linkage preserves the run record.', 'Registration gates deployment of outputs.']"
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/training/overview
    title: "Serverless training overview (Gemini platform)"
    checked: 2026-12-10
    expect: ["Serverless training overview"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/experiments/run-training-job-experiments
    title: "Run training job with experiment tracking (Google Cloud)"
    checked: 2026-12-10
    expect: ["Run training job with experiment tracking"]
  - url: https://docs.cloud.google.com/storage/docs/buckets
    title: "About Cloud Storage buckets (Google Cloud)"
    checked: 2026-12-10
    expect: ["About Cloud Storage buckets"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A speech analytics team needs a model architecture BigQuery ML and AutoML do not offer. Their training script expects files in Cloud Storage, writes checkpoints to a staging bucket and logs metrics to experiments. The platform engineer must run it as a custom training job with the right identity, staging location and experiment linkage, then hand the trained model to the registry team without a manual file shuffle.

## What you need to know

### Custom jobs as managed training runs

Serverless training on the platform runs your script or container as a managed custom job, handling worker provisioning and job lifecycle around your entry point. The pattern from the documentation centres on a CustomJob built from a local script or a container image, with a staging bucket for code and outputs, a display name for operators, and execution under a service account you choose. That managed frame removes cluster administration while keeping your training code intact. It suits models whose architecture, features or losses do not fit the low code paths.

Inputs and outputs move through Cloud Storage locations the job identity can reach. The script reads training data from the staging and data locations you configure, writes checkpoints and the final model artefact to locations the registry step can consume, and prints or logs metrics for experiment tracking. Name those locations in the job configuration rather than burying bucket names in code, so operators can audit access and rerun the job with different data. A custom job is still an accountable production process, with an owner, a schedule or trigger, and a failure path.

### Identity, staging and reproducibility

The service account for the job needs only the permissions the run requires: read training data, write artefacts and checkpoints, and log to experiments. Granting broad project roles to training jobs is a common audit finding and an avoidable risk. Staging buckets hold the script package and intermediate outputs, so apply the same naming, lifecycle and access discipline as any production bucket. Customer managed encryption and perimeter controls follow your organisation policy for the data involved, configured on the resources rather than improvised in the notebook.

Reproducibility for custom jobs means pinning the script version, container image, dependency versions and data identifiers. The experiment run record carries those identifiers plus parameters and metrics, so a rerun can be compared honestly with the original. Seed behaviour and hardware choices also belong in the record when they affect results. Teams that treat the job definition as code, reviewed and versioned, debug failures in minutes. Teams that assemble jobs by hand in a console session debug by archaeology.

### From job output to registered model

A finished custom job produces an artefact, not a deployment. The artefact is imported or registered into Model Registry under a version identity, evaluated on held out data, and only then deployed to an endpoint or used for batch scoring. Keep the path from job output location to registry version explicit in the pipeline or runbook. Manual downloads to a laptop and reuploads break that chain and are a frequent source of wrong version deployments.

Failure handling closes the design. Define what happens on preemption, code errors and data validation failures: retry policy inside the job, alerting to the owner, and retention of logs for diagnosis. Checkpoints let long jobs resume or at least preserve progress for analysis, when the framework supports them. The exam presents custom training as the answer when architecture or feature logic must be bespoke, and presents the surrounding managed job, identity and registry path as the production grade way to run it.

## How it works in practice

The snippet builds a custom job from a local script with experiment linkage. The staging bucket, entry script and service account are explicit; the run call binds the job to the experiment record.

```python
import aiplatform

aiplatform.init(
    project="speech-project",
    location="us-central1",
    staging_bucket="gs://speech-training-staging",
    experiment="speech-architecture-v2",
)
job = aiplatform.CustomJob.from_local_script(
    display_name="speech-train-2026-10",
    script_path="training/train.py",
    container_uri="us-docker.pkg.dev/speech-project/training/python:3.11",
)
job.run(
    service_account="trainer@speech-project.iam.gserviceaccount.com",
    experiment="speech-architecture-v2",
    experiment_run="custom-job-baseline",
)
```

Review the job definition before submission. The staging bucket holds the packaged script and outputs, the container reference pins the environment image the team builds, and the service account carries only the training permissions. The experiment and run names link the managed job back to the tracking record, where parameters and metrics land for comparison with AutoML runs. After completion, register the artefact written by the job as a new model version, evaluate it on the held out set, and proceed through the normal promotion gate. If the job fails, the experiment record and job logs together show whether data, code or permissions caused the failure.

Failure evidence from custom jobs deserves the same design attention as success paths. When a long training run fails at hour nine, operators need the job logs, the experiment record up to failure, the checkpoint state and the data identifiers in one place. The runbook therefore names the log locations, the checkpoint prefix and the rerun procedure that resumes from the last checkpoint under the same configuration. Configuration identity matters here: a resumed run with a changed container image or a new data snapshot becomes a different experiment and should receive a new run record rather than overwriting the failed attempt history. Cost control follows from the same records, because repeated failures at the same stage indicate a code or data fault whose fix costs less than another nine hour attempt. Alerting thresholds on job duration and failure counts turn silent stalls into owned incidents. Teams that design only the happy path discover these needs during the first expensive failure. Teams that write the failure section into the job definition review treat custom training as an operated production process, which is exactly the standard the platform patterns support.

### Comparison

| Job element | Purpose | Common fault |
| --- | --- | --- |
| Entry script or container | Your training code and environment | Unpinned dependencies drifting |
| Staging bucket | Code package and outputs | Broad access or no lifecycle |
| Service account | Least privilege job identity | Project wide roles granted |
| Experiment linkage | Run record for the job | Metrics lost after completion |
| Output artefact | Registered after evaluation | Manual download breaks lineage |

A custom job is a managed production run with identity, staging and tracking attached. The architecture inside the script can be bespoke. The frame around it should be standard, reviewed and identical across teams so operators learn one pattern well.

## Common pitfalls

- Granting broad project roles to the training service account.
- Burying bucket names and data paths inside training code only.
- Unpinned container images and dependencies between reruns.
- Downloading artefacts to a laptop and losing lineage to the job.
- No failure alerts or log retention for long training runs.

## Exam focus

- Use custom jobs when architecture or features must be bespoke.
- Configure staging bucket, entry point and service account explicitly.
- Link jobs to experiment tracking records.
- Register job outputs before deployment.
- Apply least privilege to training identities.

## Summary

- Custom jobs run bespoke training as managed runs.
- Staging buckets hold code and artefacts.
- Service accounts follow least privilege.
- Experiment linkage preserves the run record.
- Registration gates deployment of outputs.
