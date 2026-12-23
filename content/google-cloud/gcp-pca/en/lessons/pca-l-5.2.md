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
  - url: https://cloud.google.com/sdk/gcloud/reference/config/list
    title: "gcloud config list reference"
    checked: 2026-11-24
    expect: ["current Google Cloud project"]
  - url: https://cloud.google.com/docs/authentication/application-default-credentials
    title: "How Application Default Credentials works"
    checked: 2026-11-24
    expect: ["distinct from your gcloud credentials"]
  - url: https://cloud.google.com/docs/authentication/client-libraries
    title: "Authenticate with client libraries"
    checked: 2026-11-24
    expect: ["uses the credentials you have provided to ADC"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Automation script migrates from manual console clicks to gcloud and APIs
A startup's engineers each use Google Cloud differently: some click in the console, some keep shell scripts with hard-coded project IDs, one wrote a service that calls REST APIs with a downloaded service account key, and tests run against the shared development Pub/Sub topic, which breaks other engineers' work. The CTO asks the architect to standardize how engineers and code interact with Google Cloud: which tools, how to authenticate, how to test locally, and how to call APIs reliably.
:::

## Use gcloud CLI, REST/gRPC APIs, client libraries, and Terraform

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

The CLI and a program do not necessarily use the same credentials. `gcloud config list` shows the CLI account and defaults. A client library resolves ADC independently, following the environment's credential configuration. A safe preflight reports the resolved credential type and project, never a bearer token. If the principal or target differs from the deployment plan, stop and correct the identity and explicit project before running writes.

```oca-lab
{
  "id": "pca-l-5-2-gcloud-terminal",
  "type": "terminal",
  "title": "Separate gcloud context from application credentials",
  "prompt": "Before an automation rollout, inspect the CLI's active context and the ADC credentials that a client library in the same environment resolves. Do not print or copy tokens.",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud and gcloud are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "cwd": "/home/architect",
  "tasks": [
    {
      "id": "cfg",
      "prompt": "Check the active gcloud account, default project, and Compute region. The CLI should be pointed at the approved read-only production context.",
      "hint": "gcloud config list --format=\"yaml(core.account,core.project,compute.region)\"",
      "accept": [
        "^gcloud config list --format=\"yaml\\(core\\.account,core\\.project,compute\\.region\\)\"$"
      ],
      "success": "The gcloud CLI context is architect@example.com on prod-landing-01 in us-central1. This describes the CLI context only.",
      "output": "compute:\n  region: us-central1\ncore:\n  account: architect@example.com\n  project: prod-landing-01",
      "diagnostics": [
        {
          "match": "^gcloud auth list(?: .*)?$",
          "why": "This identifies gcloud CLI accounts, but it does not show the selected project and region. Check the active configuration too."
        }
      ]
    },
    {
      "id": "proj",
      "prompt": "A Python client running from this workstation will use ADC. Resolve the default credentials and inferred project without requesting or printing an access token.",
      "hint": "python -c 'import google.auth; c,p=google.auth.default(); print(\"credential_class=\"+type(c).__module__+\".\"+type(c).__name__); print(\"project=\"+str(p))'",
      "accept": [
        "^python -c 'import google\\.auth; c,p=google\\.auth\\.default\\(\\); print\\(\"credential_class=\"\\+type\\(c\\)\\.__module__\\+\"\\.\"\\+type\\(c\\)\\.__name__\\); print\\(\"project=\"\\+str\\(p\\)\\)'$"
      ],
      "success": "Python resolves user ADC and the explicit environment project acme-dev, while gcloud is configured for prod-landing-01. The credential type and project do not prove which principal is authenticated. Confirm the workload identity and pass the intended project explicitly before write automation.",
      "output": "credential_class=google.oauth2.credentials.Credentials\nproject=acme-dev",
      "diagnostics": [
        {
          "match": "^gcloud config list(?: .*)?$",
          "why": "This only inspects gcloud settings. Client libraries use ADC, which is a separate credential source. Run the safe ADC resolution check without printing a token."
        },
        {
          "match": "^gcloud auth application-default print-access-token.*$",
          "why": "That command prints a bearer token. Do not expose credentials in a terminal transcript. Inspect the ADC credential class and project through the client library instead."
        }
      ]
    }
  ],
  "promptText": "release-ops$",
  "hostTitle": "gcloud and Python credential preflight",
  "envBadge": "Google Cloud CLI simulation",
  "welcome": "Simulated Cloud Shell. The CLI has its production configuration active; the Python environment sets GOOGLE_CLOUD_PROJECT=acme-dev and has local user ADC.",
  "helpText": "Use Hint for the supported command. The displayed project and output are simulated."
}
```

## Automate authenticated, repeatable operations safely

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

Use `--project`, `--format`, and `--filter` flags explicitly in `gcloud` automation so scripts never accidentally query or modify the wrong environment.

:::predict Which authentication pattern is safest when calling Google Cloud APIs from a workload running on GKE?
Workload Identity maps Kubernetes service accounts to Google Cloud IAM service accounts with short-lived tokens and zero static key files.
:::

:::warning Avoid hard-coding credentials or broad service account keys in automation scripts
- **Hard-coded project IDs and regions in scripts.** They break across environments. Use configurations and variables.
- **Service account keys for local development.** Use user credentials with ADC or impersonation.
- **Integration tests against shared cloud resources.** Tests interfere with each other. Use emulators or per-test projects.
- **Raw REST calls without retries.** Transient errors become failures. Use client libraries with backoff.
- **Ignoring quotas until launch day.** Requests are throttled. Check and raise quotas early.
- **Console changes to Terraform-managed resources.** State drifts. Change through code.

- **Mixing up user and application credentials.** Scripts run with a person's broad rights. Use dedicated service accounts and impersonation for automation.
:::

:::exam-lens Choose the right programmatic interface for scripting, CI, and apps
- Choose gcloud, gcloud storage or gsutil, bq and kubectl for tasks.
- Use Cloud Shell, Cloud Shell Editor and Cloud Code for development.
- Use emulators for Pub/Sub, Firestore, Bigtable and Spanner in tests.
- Use client libraries with Application Default Credentials and avoid keys.
- Apply API best practices: retries with backoff, quotas, pagination, idempotency.

Key takeaways:

- gcloud, bq and kubectl cover command-line work; gcloud configurations separate environments.
- Cloud Shell and Cloud Code give ready-made development environments.
- Emulators make local tests fast and safe.
- Client libraries with ADC are the standard way for code to call Google APIs.
- Retries, quotas and idempotency make API use reliable.
:::
