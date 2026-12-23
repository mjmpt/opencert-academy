---
id: ace-l-2.4b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.4]
lang: en
title: "Infrastructure as code with Terraform and Infrastructure Manager"
summary: "Describe infrastructure in Terraform, run plan and apply safely with remote state, and know how Infrastructure Manager and Config Connector fit."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/terraform/get-started-with-terraform
    title: "Get started with Terraform on Google Cloud (Google Cloud)"
    checked: 2026-11-23
    expect: ["terraform"]
  - url: https://cloud.google.com/infrastructure-manager/docs/overview
    title: "Infrastructure Manager overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["infrastructure manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
Three environments were built by hand and drifted apart: staging has a firewall rule that production lacks, which hid a bug until release. You are asked to define the network, a VM and a bucket as code, review changes in pull requests, and apply the same definition to all three environments with different sizes.
:::

## Terraform workflows and Infrastructure Manager

### Why infrastructure as code

**Infrastructure as code (IaC)** keeps the desired state of resources in files under version control. Reviews, history, repeatability and the ability to rebuild an environment follow from that. Google Cloud supports several approaches.

| Tool | Notes |
|---|---|
| Terraform | Widely used, declarative, provider `hashicorp/google`; works across clouds |
| Infrastructure Manager | Google-managed service that runs Terraform configurations for you, keeps state and revisions |
| Config Connector | Manages Google Cloud resources as Kubernetes objects |
| Deployment Manager | Older Google service, no longer the recommended path |
| gcloud scripts | Imperative, quick, but no state or drift detection |

### The Terraform workflow

Terraform reads `.tf` files that declare **resources**, compares them with a **state** file that records what exists, and computes a plan.

1. `terraform init` downloads providers and configures the backend.
2. `terraform plan` shows what would change. Read it as a diff: plus for create, tilde for update in place, minus-plus for replace.
3. `terraform apply` makes the changes, usually after approval.
4. `terraform destroy` removes everything the configuration manages.

**State** must be stored remotely and locked, not on a laptop. A Cloud Storage bucket is the common backend, with object versioning on. State may contain sensitive values, so restrict access to the bucket. **Variables** parameterize environments, **outputs** expose values such as an IP address, and **modules** package reusable patterns.

Terraform authenticates with ADC. In pipelines, use Workload Identity Federation or impersonation so there are no key files.

### Infrastructure Manager

**Infrastructure Manager** takes a Terraform configuration from a Cloud Storage bucket or a Git repository, runs it with a service account you specify, and records the **deployment** with revisions and state. It gives a Google Cloud-native way to apply Terraform without running your own runner, and it supports previews.

## Plan, apply and review drift declaratively

A small configuration for one environment:

```hcl
terraform {
  required_providers {
    google = { source = "hashicorp/google", version = "~> 6.0" }
  }
  backend "gcs" {
    bucket = "retail-tfstate-prod"
    prefix = "network"
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

variable "project_id" {
  type = string
}

variable "region" {
  type    = string
  default = "europe-west4"
}

variable "machine_type" {
  type    = string
  default = "e2-small"
}

resource "google_compute_network" "vpc" {
  name                    = "retail-vpc"
  auto_create_subnetworks = false
}

resource "google_compute_subnetwork" "app" {
  name                     = "app"
  ip_cidr_range            = "10.20.0.0/20"
  network                  = google_compute_network.vpc.id
  private_ip_google_access = true
}

resource "google_compute_instance" "web" {
  name         = "web-1"
  machine_type = var.machine_type
  zone         = "${var.region}-a"
  boot_disk { initialize_params { image = "debian-cloud/debian-12" } }
  network_interface { subnetwork = google_compute_subnetwork.app.id }
}

resource "google_storage_bucket" "assets" {
  name                        = "${var.project_id}-assets"
  location                    = "EU"
  uniform_bucket_level_access = true
}

output "web_internal_ip" { value = google_compute_instance.web.network_interface[0].network_ip }
```

Run it for each environment with a variable file:

```bash
terraform init
terraform plan  -var-file=envs/prod.tfvars -out=prod.plan
terraform apply prod.plan
```

Create the state bucket first, outside this configuration, with versioning:

```bash
gcloud storage buckets create gs://retail-tfstate-prod --location=europe-west4 --uniform-bucket-level-access
gcloud storage buckets update gs://retail-tfstate-prod --versioning
```

To start managing a resource that already exists, import it, then confirm that `terraform plan` shows no change:

```bash
terraform import google_compute_instance.web projects/ecom-web-prod-4821/zones/europe-west4-a/instances/web-1
```

Run the same code through Infrastructure Manager from a Git repository:

```bash
gcloud infra-manager deployments apply projects/ecom-web-prod-4821/locations/europe-west4/deployments/network \
  --service-account=projects/ecom-web-prod-4821/serviceAccounts/tf-deployer@ecom-web-prod-4821.iam.gserviceaccount.com \
  --git-source-repo=https://github.com/retail/infra.git --git-source-directory=network --git-source-ref=main \
  --input-values=project_id=ecom-web-prod-4821
```

Drift is found when `plan` shows a change that nobody made in code. Decide whether to revert the manual change by applying, or accept it by editing the code.

### Review habits

Run `terraform fmt` and `terraform validate` in CI, post the plan on every pull request, require approval before apply, and use separate state per environment. Treat any `-/+` replacement of a stateful resource, such as a database, as a stop sign that needs a human check.

### Structuring code for several environments

Two patterns dominate. In the first, one configuration directory is applied with different variable files and separate backends (`envs/dev.tfvars`, `envs/prod.tfvars`). It is simple and keeps the code in one place. In the second, a shared **module** holds the pattern, and each environment has a small root configuration that calls the module with its own inputs and its own state. This costs a little more structure and gives each environment an independent plan and blast radius, which is better when production must change on a different schedule from development.

Version modules and providers. Pin the provider to a major version range, commit the `.terraform.lock.hcl` file, and promote a module change through dev, staging and production in that order. When a plan in production differs from the one reviewed in staging, find out why before approving.

### Policy and safety checks

Add automated checks to the pipeline. `terraform validate` catches syntax problems, a linter can enforce naming and labels, and policy-as-code tools can reject a plan that opens a firewall to `0.0.0.0/0` or creates a bucket without uniform access. Organization policy (lesson 1.1) provides the cloud-side guardrail even if a check is missed. For destructive risk, set `lifecycle { prevent_destroy = true }` on databases and state buckets, and use deletion protection settings that the resources themselves provide, such as `deletion_protection` on Cloud SQL and on VM instances.

### Using the Google-provided modules

Google publishes the **Cloud Foundation Toolkit** modules, for example for projects, VPCs and GKE. They encode recommended settings and save writing everything from scratch. Read a module's inputs and defaults before use, since a default may not match your policy. When you only need one resource, a plain resource block is clearer than a module.

## Operational gotchas to watch for

- **Keeping state on a laptop.** Use a remote, locked backend with restricted access.
- **Editing resources in the console after Terraform created them.** That creates drift.
- **One huge state for everything.** A mistake affects all environments. Split by environment and layer.
- **Storing secrets in variables or files.** Reference Secret Manager and keep state locked down.
- **Applying without reading the plan.** Replacement of a database or disk can destroy data.
- **Using broad owner credentials for the pipeline.** Give the deployer only the roles it needs.

:::warning Protect Terraform state like production credentials
Terraform state files can contain sensitive metadata, resource IDs, and even generated secrets. Store state remotely in a **versioned, encrypted Cloud Storage bucket** with restricted IAM access and state locking enabled, never inside a local laptop folder or a public Git repository.
:::

:::predict Two engineers run `terraform apply` at the same time against a local state file, creating duplicate subnets and drifting state. What Google Cloud feature prevents this in team workflows?
Use a **remote GCS backend** (or **Infrastructure Manager** managed execution) with locking enabled so concurrent applies serialize cleanly and everyone plans against one single source of truth.
:::

Always run `terraform plan` (or Infrastructure Manager preview) inside pull request checks before applying in production, and treat unexpected destroy-and-recreate actions on stateful resources (Cloud SQL instances, VPC subnets, KMS key rings) as hard stop reviews.

Document clear module ownership, backend bucket naming, and version pinning across Terraform configurations so upgrades to the Google provider happen predictably in pull requests rather than breaking production runs. Compare `terraform plan` output against console state regularly to catch out-of-band manual console edits before they compound into hard-to-reverse drift.

Pin Terraform required_version and provider constraints in every root module so CI runners and developer workstations evaluate identical resource schemas during reviews. Store read-only plan artifacts inside the pull request log so approvers verify exact additions, updates, and deletions before merge.

:::exam-lens What the exam tests
- Explain the init, plan, apply workflow and the role of state.
- Choose Terraform or Infrastructure Manager for repeatable provisioning rather than ad hoc scripts.
- Read a plan for replacements and drift.
- Keep state remote and credentials keyless.
- Recognize Config Connector as the Kubernetes-style option.
:::
