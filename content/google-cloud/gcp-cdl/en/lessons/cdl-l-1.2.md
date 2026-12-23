---
id: cdl-l-1.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.2]
lang: en
title: "Cloud models and service models: private, hybrid, multicloud, IaaS, PaaS and SaaS"
summary: "When an organization picks private cloud, hybrid cloud or multicloud, and how IaaS, PaaS and SaaS split the work between customer and provider."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-hybrid-cloud
    title: "What is hybrid cloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["hybrid cloud"]
  - url: https://cloud.google.com/learn/what-is-multicloud
    title: "What is multicloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["multicloud"]
  - url: https://cloud.google.com/learn/paas-vs-iaas-vs-saas
    title: "PaaS vs IaaS vs SaaS vs CaaS (Google Cloud)"
    checked: 2026-11-24
    expect: ["Infrastructure as a service", "Platform as a service", "Software as a service"]
  - url: https://cloud.google.com/learn/what-is-cloud-computing
    title: "What is cloud computing? (Google Cloud)"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Encrypt Cloud Interconnect traffic", "HA VPN over Cloud Interconnect"]
  - url: https://cloud.google.com/sdk/gcloud/reference/compute/instances/describe
    title: "gcloud compute instances describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["describe a virtual machine instance"]
  - url: https://cloud.google.com/sdk/gcloud/reference/run/services/describe
    title: "gcloud run services describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["omitting metadata specific to this deployment and status info"]
  - url: https://cloud.google.com/run/docs/reference/rest/v1/namespaces.services
    title: "Cloud Run v1 Service resource (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["latestReadyRevisionName"]
  - url: https://cloud.google.com/run/docs/managing/revisions
    title: "Manage Cloud Run revisions (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["immutable revision"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "Cloud Run overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["fully managed application platform"]
  - url: https://cloud.google.com/compute/docs/reference/rest/v1/instances
    title: "Compute Engine v1 Instance resource (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["disks[].boot"]
  - url: https://cloud.google.com/run/docs/logging
    title: "Logging and viewing logs in Cloud Run (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Logs Explorer", "Cloud Run Revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Three deployment constraints inside one hospital group
A regional hospital group faces three simultaneous architecture realities. First, its core electronic health record (EHR) database must remain inside the hospital's own datacenter until an ongoing regulatory review closes. Second, the clinical analytics team wants to analyze de-identified cohorts using BigQuery and Google Cloud AI models. Third, the group recently acquired a smaller clinic chain running its scheduling platform on a different public cloud provider. The CIO opens an architecture ticket: "Clarify which cloud model describes our estate, and assign the best service model for every upcoming workload."
:::

## Deployment models: where workloads live

Two separate axes classify cloud architecture cleanly. **Cloud deployment models** describe *where* infrastructure runs and who shares it; **service models** describe *how much* of the software and hardware stack the provider operates on your behalf.

- **Private cloud**: dedicated single-tenant cloud-style infrastructure operated solely for one organization, either on premises or inside a hosted facility. It offers automation and self-service alongside maximum control, though the organization keeps hardware capital expenditure, capacity planning, and patch burden.
- **Hybrid cloud**: combines on-premises or private cloud systems with a **public cloud**, so workloads can use services from both environments. The hospital keeping EHR records locally while analyzing copies in Google Cloud operates a classic **hybrid** environment.
- **Multicloud**: consumes services from **two or more public cloud providers** simultaneously. Organizations adopt multicloud to select best-of-breed capabilities, satisfy regional regulations, avoid single-vendor lock-in, or absorb acquisitions (like the hospital's newly acquired clinic chain).

| Deployment model | Where workloads run | Common business driver | Core operational trade-off |
|---|---|---|---|
| Private cloud | Dedicated to one organization | Strict compliance, legacy coupling, steady load | Capacity, hardware cost, and upkeep remain internal |
| Hybrid cloud | On premises plus connected public cloud | Gradual migration, local data residency, bursting | Two environments to secure, monitor, and link |
| Multicloud | Two or more public cloud providers | Best-of-breed tools, mergers, vendor resilience | Broader skills required, cross-cloud governance |

Hybrid and multicloud are **not mutually exclusive**. Large regulated enterprises routinely operate both simultaneously, using standards such as OCI container images and tools such as Kubernetes to improve portability.

## Service models: balancing control against operational effort

Service models determine how responsibility shifts between the customer and Google Cloud across every layer of the technology stack:

- **Infrastructure as a service (IaaS)**: Google manages physical facilities, networking hardware, storage arrays, servers, and virtualization. The customer manages guest operating systems, patches, runtimes, applications, and data (**Compute Engine** virtual machines). Choose IaaS for maximum OS control or legacy vendor software certified only on specific kernel builds.
- **Platform as a service (PaaS)**: Google manages the platform and scaling. Developers supply code or a container image and configure the service, for example in **Cloud Run** or **App Engine**. A team that supplies its own image maintains the dependencies in it.
- **Software as a service (SaaS)**: Google delivers a complete, ready-to-use application accessed over the browser (**Google Workspace**, **Looker**). Customers manage user provisioning, access policies, and business data while shedding almost all infrastructure maintenance.

| Stack layer | On premises | IaaS | PaaS | SaaS |
|---|---|---|---|---|
| Business data and user access | Customer | Customer | Customer | Customer |
| Application code and logic | Customer | Customer | Customer | Provider |
| Host OS or managed runtime upkeep | Customer | Customer | Provider | Provider |
| Virtualization, servers, storage | Customer | Provider | Provider | Provider |
| Physical datacenter and power | Customer | Provider | Provider | Provider |

## Inspect a Compute Engine VM and a Cloud Run service

Two teams share responsibility for the hospital’s systems. Infrastructure needs to identify the radiology VM’s boot disk before patching its guest OS. The application team just deployed a referrals API to Cloud Run and must confirm which revision handles requests. Record both findings in the change ticket.

The terminal uses the Google commands for [describing a Compute Engine instance](https://cloud.google.com/sdk/gcloud/reference/compute/instances/describe#EXAMPLES) and [inspecting a Cloud Run service](https://cloud.google.com/sdk/gcloud/reference/run/services/describe#EXAMPLES). Resource names, the image, and outputs are simulated. The VM is in zone `us-central1-a` and the Cloud Run service is in region `us-central1`. Use **Hint** to get the full command with the project and location for each task.

```oca-lab
{
  "id": "cdl-l-1-2-gcloud-service-responsibility",
  "type": "terminal",
  "title": "Identify the boot disk and the Cloud Run revision serving traffic",
  "prompt": "Inspect the radiology VM, export the API configuration, and verify which revision receives traffic.",
  "promptText": "cloud-review$",
  "hostTitle": "Google Cloud CLI",
  "envBadge": "Simulation",
  "welcome": "Google Cloud CLI simulation. Output is abbreviated. All commands are read-only.",
  "helpText": "Use Hint to see the documented command for the current task. Run it here to inspect the simulated resource.",
  "trademark": "Google Cloud, Compute Engine and Cloud Run are trademarks of Google LLC. OpenCert Academy is independent.",
  "commands": {
    "gcloud compute instances describe radiology-viewer --project=oca-hospital-review --zone=us-central1-a --format=yaml": "disks:\n- boot: true\n  deviceName: radiology-viewer\n  mode: READ_WRITE\n  source: https://www.googleapis.com/compute/v1/projects/oca-hospital-review/zones/us-central1-a/disks/radiology-viewer\n  type: PERSISTENT\nname: radiology-viewer\nstatus: RUNNING",
    "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=export": "apiVersion: serving.knative.dev/v1\nkind: Service\nmetadata:\n  name: referrals-api\nspec:\n  template:\n    spec:\n      containers:\n      - image: us-central1-docker.pkg.dev/oca-hospital-review/apps/referrals-api:2026-12-23\n  traffic:\n  - latestRevision: true\n    percent: 100",
    "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=yaml": "apiVersion: serving.knative.dev/v1\nkind: Service\nmetadata:\n  name: referrals-api\nspec:\n  template:\n    spec:\n      containers:\n      - image: us-central1-docker.pkg.dev/oca-hospital-review/apps/referrals-api:2026-12-23\n  traffic:\n  - latestRevision: true\n    percent: 100\nstatus:\n  latestCreatedRevisionName: referrals-api-00007-j7m\n  latestReadyRevisionName: referrals-api-00006-z3t\n  traffic:\n  - percent: 100\n    revisionName: referrals-api-00006-z3t"
  },
  "tasks": [
    {
      "id": "identify-vm-boot-disk",
      "prompt": "Inspect the VM in us-central1-a. Find the disk with boot: true.",
      "hint": "gcloud compute instances describe radiology-viewer --project=oca-hospital-review --zone=us-central1-a --format=yaml",
      "accept": [
        "^gcloud\\s+compute\\s+instances\\s+describe\\s+radiology\\-viewer\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-zone=us\\-central1\\-a\\s+\\-\\-format=yaml$"
      ],
      "success": "The radiology-viewer VM is RUNNING. The persistent disk of the same name is its boot disk."
    },
    {
      "id": "export-service-config",
      "prompt": "Export the Cloud Run service configuration in us-central1. Find the configured image.",
      "hint": "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=export",
      "accept": [
        "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=export$"
      ],
      "success": "The configuration specifies the referrals-api image in Artifact Registry."
    },
    {
      "id": "read-serving-revision",
      "prompt": "Read the Cloud Run service with its status. Compare the latest created revision with the revision receiving traffic.",
      "hint": "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=yaml",
      "accept": [
        "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=yaml$"
      ],
      "success": "Revision 00007 was created most recently. Revision 00006 is ready and still receives 100% of traffic.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=export$",
          "why": "The export format omits service status. Use --format=yaml to see the ready revision and traffic."
        }
      ]
    }
  ]
}
```

### What to record in the change ticket

- **Radiology VM.** The `disks[].boot` field identifies the boot disk. `status: RUNNING` confirms the VM is up. Infrastructure checks the guest OS release and installed patches separately before scheduling maintenance.
- **API configuration.** The `spec.template.spec.containers[].image` field shows the configured image. Attach the export to the change review. The application team keeps the dependencies in that image up to date.
- **API traffic.** The `status.latestCreatedRevisionName` field identifies the newest revision. `status.traffic` shows that requests still reach the previous one. In [Logs Explorer](https://cloud.google.com/run/docs/logging#viewing-logs-cloud-logging), select **Cloud Run Revision** and filter for `referrals-api-00007-j7m`. Check the new revision’s events before closing the change.

## Mapping the hospital group's workloads cleanly

Applying both axes turns vague debate into a crisp, defensible portfolio table:

```text
Workload                     Deployment model   Service model          Rationale
---------------------------  -----------------  ---------------------  ---------------------------------------
Core EHR database            Private / on-prem  On-premises (retain)   Open regulatory review pending
Cohort research analytics    Hybrid             PaaS (BigQuery)        Query de-identified cloud copies
Clinic booking platform      Multicloud         SaaS (acquired vendor) Inherited during clinic acquisition
New patient web portal       Public cloud       PaaS (Cloud Run)       Small team needs managed scaling
Legacy radiology imaging     Public cloud       IaaS (Compute Engine)  Vendor certifies custom OS image only
Staff email and documents    Public cloud       SaaS (Workspace)       Commodity workload; zero server value
```

Notice that **selecting a service model is reversible over time**. Once the regulator signs off, the hospital may migrate EHR databases to managed services; later, engineering may refactor the radiology server into containers running on GKE or Cloud Run to shed OS patching completely.

## Governance, identity, and cost trade-offs across models

Moving from a single private datacenter to **hybrid** or **multicloud** changes daily operating habits far beyond server hosting:

- **Consistent identity and access**: maintaining separate user directories for on premises, Google Cloud, and a second cloud provider creates orphaned accounts and audit gaps. Centralizing single sign-on (SSO) and federating roles through Cloud IAM keeps offboarding uniform across every environment.
- **Networking and latency**: plan a connection between on-premises systems and the cloud VPC. Cloud VPN encrypts traffic. Cloud Interconnect provides private connectivity, with encryption configured separately, for example through HA VPN over Cloud Interconnect. Keep chatty application tiers close to their primary databases to avoid slow cross-datacenter round trips.
- **Skills and tooling overhead**: running two public clouds means engineers must understand distinct IAM grammars, billing dashboards, monitoring consoles, and networking constructs. Agreeing on a common container platform and SQL standards can make it easier for staff to work across environments. Provider-specific networking and IAM still need separate testing.
- **Shared responsibility drift**: in IaaS, teams must keep patching schedules, host firewalls, and backup drills running just as strictly as on premises. In PaaS and SaaS, operational focus shifts upward to configuration hygiene, IAM least privilege, DLP rules, and monitoring audit logs.

## Evaluating when private cloud still makes sense

Although public cloud wins for elastic demand, managed AI, and global reach, **private cloud** remains appropriate in narrower scenarios: strict national sovereignty laws forbidding external hosting, highly steady predictable workloads already running on depreciated hardware, or real-time factory systems requiring ultra-low local latency inside an isolated plant. Review those assumptions annually as cloud providers launch new regional boundaries, sovereign controls, and local edge appliances. Document every exception with an owner, compliance justification, and revisit date so temporary on-premises retentions never turn into permanent unmanaged islands slowing down analytics, disaster recovery, or new customer product launches across the hospital group.

Tracking each workload's **service model tier** inside a central architecture catalog lets leadership see where engineering hours actually go. Teams migrating steadily from IaaS virtual machines toward managed PaaS and SaaS platforms consistently reclaim maintenance hours for faster feature delivery, stronger default security posture, and lower unexpected downtime.

:::predict A clinic manager says "We bought SaaS email, so Google Cloud is now responsible if an employee shares patient spreadsheets publicly or falls for phishing." Is that correct?
**No.** In **every** cloud model (including SaaS), the **customer remains responsible** for user identities, MFA enforcement, access permissions, data classification, and external sharing policies. Moving toward SaaS offloads hardware and patching, never data governance.
:::

:::warning Avoid picking IaaS out of habit or mislabeling hybrid as multicloud
A Compute Engine migration keeps guest OS maintenance with your team. Consider Cloud Run for an application you can run in a managed container, and assign an owner for the application’s dependencies. For deployment models, a datacenter linked to one public provider is hybrid. An estate using services from multiple public providers is multicloud.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-1.2
Distinguish **private**, **hybrid**, and **multicloud** deployments using clues like local data residency, burst workloads, or acquisitions. Match workloads to **IaaS**, **PaaS**, or **SaaS** by balancing **control** against **operational effort**, and remember that **customer data, users, and access decisions stay with the customer in every single model**.
:::
