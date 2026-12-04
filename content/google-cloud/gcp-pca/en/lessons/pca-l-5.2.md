---
id: pca-l-5.2
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-5.2]
lang: en
title: "Interacting with Google Cloud programmatically"
summary: "How to work with Google Cloud from code and the command line: Cloud Shell and Cloud Code, gcloud, gsutil and bq, emulators, Terraform, client libraries, authentication with Application Default Credentials, and API best practices such as retries and quotas."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sdk/gcloud
    title: "gcloud CLI overview"
    checked: 2026-11-24
    expect: ["gcloud"]
  - url: https://cloud.google.com/shell/docs/overview
    title: "Cloud Shell overview"
    checked: 2026-11-24
    expect: ["cloud shell"]
  - url: https://cloud.google.com/sdk/gcloud/reference/beta/emulators
    title: "gcloud beta emulators"
    checked: 2026-11-24
    expect: ["emulators"]
  - url: https://cloud.google.com/apis/docs/client-libraries-explained
    title: "Client libraries explained"
    checked: 2026-11-24
    expect: ["client libraries"]
  - url: https://cloud.google.com/docs/terraform/terraform-overview
    title: "Terraform on Google Cloud"
    checked: 2026-11-24
    expect: ["terraform"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A startup's engineers each use Google Cloud differently: some click in the console, some keep shell scripts with hard-coded project IDs, one wrote a service that calls REST APIs with a downloaded service account key, and tests run against the shared development Pub/Sub topic, which breaks other engineers' work. The CTO asks the architect to standardize how engineers and code interact with Google Cloud: which tools, how to authenticate, how to test locally, and how to call APIs reliably.

## What you need to know

### Command-line tools

- **gcloud** is the main CLI for most services: `gcloud compute`, `gcloud run`, `gcloud container`, `gcloud iam`, `gcloud storage` and many more. Configurations (`gcloud config configurations`) store project, account and region per context.
- **gcloud storage** is the current command group for Cloud Storage; the older **gsutil** tool still exists and many scripts use it.
- **bq** works with BigQuery: queries, loads, tables and datasets.
- **kubectl** for GKE, authenticated through the gcloud credential plugin.

### Cloud Shell and Cloud Code

**Cloud Shell** is a browser-based shell with gcloud, kubectl, Terraform and other tools preinstalled, authenticated as the signed-in user, with a persistent home directory. The **Cloud Shell Editor** adds a code editor. **Cloud Code** extensions for VS Code and JetBrains IDEs help develop, run and debug applications for Cloud Run and GKE, with YAML support and local development tools. These remove the "it works on my machine" setup problems.

### Emulators

Emulators let you test locally without touching shared cloud resources: `gcloud beta emulators` starts local emulators for **Pub/Sub**, **Firestore**, **Bigtable**, **Spanner** (and Datastore). Client libraries connect to them when environment variables such as `PUBSUB_EMULATOR_HOST` are set. Emulators speed up tests and avoid side effects, but some behaviors (IAM, quotas, exact performance) differ from the real services, so keep some tests against a test project.

### Infrastructure as code

**Terraform** with the Google provider manages resources declaratively; state is stored remotely (for example in a Cloud Storage bucket with versioning) and changes go through `plan` and review before `apply`. **Infrastructure Manager** runs Terraform as a managed service. Prefer Terraform over scripts for anything that should exist long term.

### Client libraries and authentication

- **Cloud Client Libraries** (for Python, Java, Go, Node.js, C#, Ruby, PHP and others) are the recommended way to call Google APIs from code; they handle authentication, retries for many errors, pagination and idiomatic types.
- **Application Default Credentials (ADC)** find credentials automatically: on Google Cloud, the attached service account; on a developer machine, the user's credentials from `gcloud auth application-default login`; outside Google Cloud, Workload Identity Federation configuration. Code does not need to change between environments.
- Avoid **service account keys**; use attached service accounts, impersonation or federation.

### API best practices

- Use **exponential backoff with jitter** for retryable errors (429, 503, some 500s); client libraries implement this for many calls.
- Respect **quotas**: check them in the console, request increases ahead of launches, and design batch jobs to stay within limits.
- Use **pagination** for list calls, **batch** APIs where offered, and **field masks** or partial responses to fetch only what you need.
- Make write operations **idempotent** where possible (request IDs), so retries do not duplicate work.
- Use **regional endpoints** where required for data residency.

### Authentication options compared

On Google Cloud, attach a service account to the resource and let ADC find it. On a developer laptop, use `gcloud auth application-default login` and impersonate service accounts for higher-privilege tasks. In CI systems and other clouds, use Workload Identity Federation. Service account keys are the last resort for systems that support nothing else, with short rotation and tight scope.

## How it works in practice

The architect's standards:

1. **Engineers** use Cloud Shell or Cloud Code; each has gcloud configurations for `dev`, `staging` and `prod` (prod read-only by default), and uses impersonation for higher-privilege tasks:

```bash
gcloud config configurations create dev
gcloud config set project acme-dev
gcloud config set compute/region europe-west1
gcloud auth application-default login
# Temporary elevated action in staging, logged as impersonation:
gcloud run services list --project=acme-staging \
  --impersonate-service-account=ops-staging@acme-staging.iam.gserviceaccount.com
```

2. **Scripts** are replaced by Terraform modules for long-lived resources; operational scripts read the project from configuration, never hard-code it.
3. **Services** use client libraries with ADC; the REST client with a key is rewritten and the key deleted:

```python
from google.cloud import pubsub_v1
publisher = pubsub_v1.PublisherClient()   # uses ADC: attached SA in Cloud Run, user creds locally
topic = publisher.topic_path("acme-dev", "orders")
future = publisher.publish(topic, b'{"order_id": "A123"}', origin="checkout")
print(future.result(timeout=30))
```

4. **Tests** use the Pub/Sub and Firestore emulators in CI and on laptops:

```bash
gcloud beta emulators pubsub start --project=test-project &
$(gcloud beta emulators pubsub env-init)
pytest tests/integration
```

5. **Quotas** for launch: the team checks Cloud Run, Pub/Sub and API quotas two weeks before a marketing campaign and requests increases.

### Choosing the right interface

Use the **console** for exploration and one-off views, **gcloud and bq** for interactive administration and short scripts, **Terraform** for resources that must exist consistently over time, **client libraries** inside applications, and **REST or gRPC directly** only when no library exists for a language. Keeping to this rule makes it clear where the source of truth for each resource is, and avoids drift between what Terraform declares and what someone changed by hand.

## Common pitfalls

- **Hard-coded project IDs and regions in scripts.** They break across environments. Use configurations and variables.
- **Service account keys for local development.** Use user credentials with ADC or impersonation.
- **Integration tests against shared cloud resources.** Tests interfere with each other. Use emulators or per-test projects.
- **Raw REST calls without retries.** Transient errors become failures. Use client libraries with backoff.
- **Ignoring quotas until launch day.** Requests are throttled. Check and raise quotas early.
- **Console changes to Terraform-managed resources.** State drifts. Change through code.

- **Mixing up user and application credentials.** Scripts run with a person's broad rights. Use dedicated service accounts and impersonation for automation.

## Exam focus

- Choose gcloud, gcloud storage or gsutil, bq and kubectl for tasks.
- Use Cloud Shell, Cloud Shell Editor and Cloud Code for development.
- Use emulators for Pub/Sub, Firestore, Bigtable and Spanner in tests.
- Use client libraries with Application Default Credentials and avoid keys.
- Apply API best practices: retries with backoff, quotas, pagination, idempotency.

## Summary

- gcloud, bq and kubectl cover command-line work; gcloud configurations separate environments.
- Cloud Shell and Cloud Code give ready-made development environments.
- Emulators make local tests fast and safe.
- Client libraries with ADC are the standard way for code to call Google APIs.
- Retries, quotas and idempotency make API use reliable.
