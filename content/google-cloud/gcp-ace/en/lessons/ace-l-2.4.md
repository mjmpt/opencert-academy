---
id: ace-l-2.4
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.4]
lang: en
title: "Working with gcloud, Cloud Shell, APIs and automation"
summary: "Use gcloud effectively: configurations, output formatting, filters, scripting, authentication for automation and the Cloud Shell and Cloud Code tools."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sdk/docs/cheatsheet
    title: "gcloud CLI cheat sheet (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud"]
  - url: https://cloud.google.com/shell/docs
    title: "Cloud Shell documentation (Google Cloud)"
    checked: 2026-11-23
    expect: ["cloud shell"]
  - url: https://cloud.google.com/sdk/gcloud/reference/config/configurations/create
    title: "gcloud config configurations create (Google Cloud)"
    checked: 2026-11-23
    expect: ["configurations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
The operations team clicks through the console to find which VMs have no labels, and last week someone stopped the wrong VM because two browser tabs pointed at different projects. You are asked to give the team a repeatable, scriptable way to inspect and change resources, with safe defaults and a way to run jobs from a pipeline without a person signing in.
:::

## gcloud configurations, Cloud Shell and automation

### Tools for programmatic access

| Tool | Use |
|---|---|
| Google Cloud console | Visual exploration and one-off tasks |
| `gcloud` | Most services; scripts and interactive work |
| `gcloud storage` | Cloud Storage operations (replaces `gsutil` for most tasks) |
| `bq` | BigQuery |
| `kubectl` | Kubernetes objects in GKE |
| Cloud Shell | A browser terminal with the tools installed |
| Cloud Shell Editor and Cloud Code | Editing and debugging in the browser or in an IDE |
| Client libraries and REST APIs | Application code |
| Terraform | Declarative infrastructure (lesson 2.4b) |

### Authentication

On a workstation, `gcloud auth login` signs in a user, and `gcloud auth application-default login` creates **Application Default Credentials (ADC)** that libraries use. In Cloud Shell, you are already signed in. On a Google Cloud resource such as a VM or Cloud Run service, code uses the **attached service account** through the metadata server, with no files. Outside Google Cloud, prefer **Workload Identity Federation** from an external identity provider, such as GitHub Actions or an on-premises system, over downloaded key files (lesson 4.2b). **Service account impersonation** lets a person or system act as a service account without holding its key:

```bash
gcloud compute instances list --impersonate-service-account=ops-sa@ecom-web-prod-4821.iam.gserviceaccount.com
```

The caller needs `roles/iam.serviceAccountTokenCreator` on that service account.

### Configurations, output and filters

gcloud has a consistent grammar: `gcloud <service> <resource> <verb>`, for example `gcloud compute instances list`. Properties come from the active configuration or from flags such as `--project`. Output is controlled by `--format` (table, json, yaml, value, csv) and trimmed with `--filter`, which runs on the client after retrieval, and `--limit` and `--sort-by`.

## Script reliable multi-project queries

Make the right project impossible to confuse. Create a configuration per environment, and show it in the prompt:

```bash
gcloud config configurations create prod
gcloud config set project ecom-web-prod-4821
gcloud config set compute/region europe-west4
gcloud config configurations create dev
gcloud config set project ecom-web-dev-4822
gcloud config configurations list
CLOUDSDK_ACTIVE_CONFIG_NAME=prod gcloud compute instances list
```

The environment variable `CLOUDSDK_ACTIVE_CONFIG_NAME` selects a configuration for one command, which is handy in scripts.

Find VMs without a `team` label, and print their names and zones:

```bash
gcloud compute instances list \
  --filter="-labels.team:*" \
  --format="table(name,zone.basename(),status,machineType.basename())"
```

Add the missing label to every match (a dry check first by echoing):

```bash
for vm in $(gcloud compute instances list --filter="-labels.team:*" --format="value(name,zone.basename())" | tr '\t' ','); do
  name=${vm%,*}; zone=${vm#*,}
  gcloud compute instances add-labels "$name" --zone="$zone" --labels=team=unassigned
done
```

Stop the whole dev environment at night using filters and a scheduler. For instance, instance schedules can be attached as resource policies:

```bash
gcloud compute resource-policies create instance-schedule nightly-stop \
  --region=europe-west4 --vm-stop-schedule="0 19 * * 1-5" --timezone=Europe/Amsterdam
gcloud compute instances add-resource-policies web-dev-1 --zone=europe-west4-a --resource-policies=nightly-stop
```

Explore the API behind a command with `--log-http`, which prints requests and responses and shows the REST method that gcloud calls. Use `gcloud help` and `gcloud <command> --help` for the reference, and `gcloud cheat-sheet` for a summary.

Run a pipeline step with no human by using impersonation or federation, never a key file in the repository:

```bash
gcloud auth login --cred-file=./wif-config.json   # config from Workload Identity Federation
gcloud storage cp build/app.tar.gz gs://retail-releases-prod/
```

### Cloud Shell and Cloud Code

Cloud Shell has a small persistent home directory (5 GB) and a Cloud Shell Editor based on Code OSS, plus a **web preview** for apps listening on a port. Sessions end after inactivity, but files in the home directory remain. **Cloud Code** adds Google Cloud support to VS Code and JetBrains IDEs, with Kubernetes and Cloud Run tooling and local emulation. **Emulators** exist for Pub/Sub, Firestore, Bigtable and Spanner so that you can test without cloud resources.

### Building a repeatable operations script

A good operations script has the same traits whatever the tool. It names its target explicitly (`--project`, `--zone`), prints what it will do before doing it, supports a dry run, and stops on the first error. In shell, begin with `set -euo pipefail`, read the project from a variable, and echo the commands in a first pass. Make changes idempotent: `gcloud compute instances add-labels` can run twice with the same result, while a create command fails if the resource exists, so check with a `describe` or `list --filter` first.

For output, `--format=json` plus `jq` is flexible, and `--format="value(name)"` gives one value per line for loops. Remember that `--filter` expressions use dotted fields and operators such as `:` (contains or has), `=`, `~` (regular expression) and `-` for negation, as in `-labels.team:*` for "no team label". When a listing is large, request only the fields you need with `--format` projections, because the API still returns full objects but the client output stays small.

Quotas and rate limits also apply to API calls. A script that loops over hundreds of projects and calls the same API can hit the per-minute request quota. Add a short delay or batch the calls, and read the error message, which names the quota metric.

### Choosing automation targets

Decide early where an operation should live. A one-time fix belongs in a script you review and then throw away. A recurring task such as nightly VM shutdown belongs in a managed schedule like the instance schedule above, Cloud Scheduler or a Cloud Run job, not on someone's laptop crontab. A change to long-lived infrastructure belongs in Terraform so that the next apply does not undo it. Mixing these, for example editing a Terraform-managed VM with a script, is how drift begins.

```oca-lab
{
  "id": "ace-l-2-4-gcloud-cli",
  "type": "terminal",
  "title": "Manage gcloud configurations, filters, and formatting",
  "prompt": "List gcloud configurations, switch to prod, list running VMs using a filter, and print only instance names and zones.",
  "trademark": "Illustrative browser simulation based on Google Cloud documentation. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage, and Cloud IAM are trademarks of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google.",
  "promptText": "ops$",
  "hostTitle": "gcloud CLI automation lab",
  "envBadge": "gcloud CLI simulation",
  "welcome": "Practice multi-environment gcloud configurations and structured --filter/--format flags.",
  "helpText": "Use Hint for exact commands supported in this simulated console.",
  "commands": {
    "gcloud config configurations list": "NAME     IS_ACTIVE  ACCOUNT               PROJECT\ndefault  True       ops@retail.example    ecom-web-dev-4822\nprod     False      ops@retail.example    ecom-web-prod-4821",
    "gcloud config configurations activate prod": "Activated [prod].",
    "gcloud compute instances list --filter=\"status=RUNNING\"": "NAME       ZONE            MACHINE_TYPE   STATUS\nweb-eu-1   europe-west1-b  e2-medium      RUNNING\nweb-eu-2   europe-west1-c  e2-medium      RUNNING",
    "gcloud compute instances list --format=\"value(name,zone)\"": "web-eu-1\teurope-west1-b\nweb-eu-2\teurope-west1-c"
  },
  "tasks": [
    {
      "id": "cfgs",
      "prompt": "List available gcloud named configurations.",
      "hint": "gcloud config configurations list",
      "accept": [
        "^gcloud config configurations list$"
      ],
      "success": "Both default (dev) and prod configurations are listed."
    },
    {
      "id": "activate",
      "prompt": "Activate the prod gcloud configuration.",
      "hint": "gcloud config configurations activate prod",
      "accept": [
        "^gcloud config configurations activate prod$"
      ],
      "success": "Switched active context to prod (ecom-web-prod-4821)."
    },
    {
      "id": "filter",
      "prompt": "List running Compute Engine VMs with a status filter.",
      "hint": "gcloud compute instances list --filter=\"status=RUNNING\"",
      "accept": [
        "^gcloud compute instances list --filter=\"status=RUNNING\"$"
      ],
      "success": "Two running EU web VMs returned."
    },
    {
      "id": "fmt",
      "prompt": "Output only VM names and zones with --format=\"value(name,zone)\".",
      "hint": "gcloud compute instances list --format=\"value(name,zone)\"",
      "accept": [
        "^gcloud compute instances list --format=\"value\\(name,zone\\)\"$"
      ],
      "success": "Clean scriptable output ready for automation pipes."
    }
  ]
}
```

## Operational gotchas to watch for

- **Running scripts in whatever configuration happens to be active.** Set `--project` explicitly in scripts or use named configurations.
- **Using `--filter` and expecting server-side filtering.** It runs after the data comes back, so very large listings are still slow.
- **Storing user credentials on shared build machines.** Use attached service accounts or federation.
- **Creating service account key files for convenience.** Impersonation and federation avoid long-lived secrets.
- **Treating Cloud Shell as a server.** It is per-user, temporary compute with limited persistence.
- **Pasting commands without reading flags.** A missing `--zone` prompts or picks defaults you did not intend.

:::warning Always confirm active gcloud configuration before mutating resources
Running `gcloud compute instances delete` inside a forgotten production configuration can cause an immediate outage. Use named configurations (`gcloud config configurations activate <name>`) and pass `--project` explicitly inside shared scripts and runbooks.
:::

:::predict You need to run a quick `gcloud` check against 30 projects in an automated shell script without modifying your local active `gcloud` configuration. What flag keeps the command isolated?
Pass `--project=PROJECT_ID` (and `--format="value(name)"` for clean parsing) directly on each `gcloud` invocation rather than calling `gcloud config set project` repeatedly in the loop.
:::

Leverage **Cloud Shell** when working from a fresh laptop: it ships pre-authenticated with `gcloud`, `kubectl`, `terraform`, and a 5 GB persistent home directory, though remember its VM itself resets after inactivity.

Commit shared `gcloud` helper scripts alongside README usage examples so new engineers run read-only diagnostics reliably without accidentally targeting the wrong project or default zone.

Test every automation flag with `--dry-run` or read-only `list` filters first before piping resource IDs into state-changing `delete` or `update` commands.

:::exam-lens What the exam tests
- Choose the right tool for an interactive, scripted or application task.
- Select an authentication method for each environment: user, attached service account, federation or impersonation.
- Create and switch gcloud configurations safely.
- Use `--format` and `--filter` to answer operational questions.
- Know what Cloud Shell and Cloud Code provide.
:::
