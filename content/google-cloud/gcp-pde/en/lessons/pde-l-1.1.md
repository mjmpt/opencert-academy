---
id: pde-l-1.1
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-1.1]
lang: en
title: "Security and compliance by design: identity, network boundaries and least privilege"
summary: "Design access from the workload backwards, one identity per job role. IAM decides who may act; VPC Service Controls also governs where data may go. Grant predefined roles at the lowest level that works, never by habit. Prefer attached service account identity over downloaded key files. Review bindings regularly, because standing privilege drifts upward."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "Identity and Access Management overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Identity and Access Management"]
  - url: https://cloud.google.com/vpc-service-controls/docs/overview
    title: "VPC Service Controls overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["VPC Service Controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retail analytics team stores a nightly extract of customer orders in Cloud Storage, transforms it with a Dataflow pipeline, and loads the result into BigQuery. During a security review the auditor finds that the pipeline runs with a broad project role, the storage bucket can be reached from any network, and three former contractors still hold read access. The lead data engineer must redesign access so each workload can do only its own job, sensitive projects sit behind a network perimeter, and nobody works through a personal account. The redesign must keep the nightly job running, because stores open on those numbers at 06:00.
:::

## What you need to know

### Start with identities, not networks

Every request in Google Cloud carries an identity: a user account, a group, or a service account used by a workload. Identity and Access Management (IAM) decides what that identity may do by binding roles to resources at the organization, folder, or project level, and occasionally at the resource level. A data engineer designs from the workload backwards. The Dataflow job needs permission to read one bucket, write to one dataset, and publish metrics. It does not need permission to manage projects, change IAM policy, or read unrelated buckets. Granting that narrow set to a dedicated service account, rather than to the developer who launched the job, keeps the job working after the developer leaves and makes audit logs readable, because the principal in the log entry is the workload itself. Human access follows the same rule at a smaller scale: analysts receive the dataset roles they need for their own domains, and standing owner or editor rights stay out of daily use. When a question describes a broad role held by a person who also runs jobs, the fix is usually a dedicated service account with a least privilege role set.

### Service accounts and short lived credentials

Workloads authenticate with service account credentials. The preferred pattern is to attach a service account identity to the compute resource or pipeline and let Google Cloud obtain short lived access tokens for it, instead of downloading long lived service account keys into code, scripts, or a laptop. Key files copied around are a frequent audit finding because they cannot be revoked selectively and they hide which person used them. Application Default Credentials is the client library mechanism that finds credentials in a standard order, from workload metadata when running on Google Cloud to a local authorized user account during development. The exam angle is the contrast between convenience in a lab and safety in production: a downloaded key that makes a test pass is still the wrong answer when the stem mentions production, sharing, or revocation. Where a key already exists, the remediation steps are to create the workload identity path, prove the job runs without the key, disable or delete the key, and add an organization policy or alerting control that discourages new keys where policy allows it.

### Network boundaries with VPC Service Controls

IAM answers who may act. VPC Service Controls answers from where data may be copied or exfiltrated. A service perimeter groups projects and services so that API calls from outside the perimeter cannot read data inside it, even with valid credentials, unless an ingress rule allows the call. Adding a project that holds customer data to a perimeter protects BigQuery, Cloud Storage, and other supported services against accidental or malicious copying to a personal project. A data design places sensitive datasets and the buckets that feed them inside a perimeter, and it places only the approved analyst access paths outside it, usually through ingress policies or through identity aware access to internal tools. VPC Service Controls does not replace IAM, because a caller inside the perimeter still needs permission, and it does not encrypt data, because it governs API access paths rather than storage media. Questions that mention a valid service account key used from the internet to copy a dataset are pointing at this layer: the credential was genuine, so the missing control was a perimeter, not a stronger password.

### Least privilege in day to day grants

Least privilege means each identity receives the smallest role set that still completes its job, at the lowest resource level that works. For pipelines, prefer predefined roles scoped to a dataset or bucket over project wide primitive roles. For people, prefer time bounded and condition based grants where the work is occasional, such as a support engineer who needs read access to one failing job during an incident window. IAM Conditions can further narrow a grant by time or by attribute, which is useful when a contractor must load files on weekdays only. Privilege also accumulates quietly: a developer who once administered a test project may retain editor rights in production because nobody removed them. Periodic access reviews against the list of bindings, plus alerting on policy changes in Cloud Audit Logs, catch that drift. In exam scenarios, look for the option that narrows scope, removes a primitive role, moves a workload to its own service account, or adds a condition, ahead of options that add monitoring only. Monitoring records a bad grant. It does not make the grant safe.

### Access reviews and the joiner mover leaver problem

Least privilege decays because organisations move faster than grant cleanup. A joiner receives access for a first project, a mover keeps the old project rights after changing teams, and a leaver retains entitlements through a missed offboarding step. A sound design treats identity lifecycle as a pipeline of its own. Provisioning grants the minimum for the new role, transfers revoke rights tied to the old role, and deprovisioning disables accounts and removes group memberships on the last working day. Group based grants help because membership follows human resources events, yet groups themselves need owners who review membership quarterly. Break glass access exists for genuine emergencies, with alarming on use and a mandatory review afterwards, because an unmonitored emergency role becomes a standing back door. Exam stems often hide the lifecycle fault inside a timeline: an employee changed teams in March and misused March access in June. The answer that reviews movers and leavers, rather than tightening one role, addresses the actual mechanism. Data engineers share this duty with identity administrators, because pipeline service accounts also join, move, and retire as systems change.

## How it works in practice

The engineer rewrites the nightly flow with three identities: a loader service account for the extract job, a transformer service account for Dataflow, and an analyst group with read access to one curated dataset. The commands below create the loader identity, grant it one bucket role, and add the project to a perimeter. Project and bucket names are placeholders a reader replaces with real values.

```bash
gcloud iam service-accounts create orders-loader \
  --project=data-prod-01 \
  --display-name="Orders loader for nightly extract"
gcloud storage buckets add-iam-policy-binding gs://orders-raw-01 \
  --member=serviceAccount:orders-loader@data-prod-01.iam.gserviceaccount.com \
  --role=roles/storage.objectViewer
gcloud access-context-manager perimeters update orders_perimeter \
  --add-resources=projects/123456789012 \
  --add-restricted-services=storage.googleapis.com,bigquery.googleapis.com
```

The transformer keeps a separate identity because its permissions differ: it writes transformed rows and reads the raw bucket, while the loader only reads the source system and lands files. Separating the two means a compromise of the loader cannot rewrite curated tables, and a library bug in the transformer cannot reach the source credential. The 06:00 store opening still works because analysts keep dataset read access through their group, while copies to personal projects now fail at the perimeter even if a credential leaks. The auditor receives three artifacts: the binding list per identity, the perimeter membership list, and a test record showing a denied copy attempt from outside the perimeter.

In the following week the engineer runs a first review comparing bindings against the workload inventory. Two dormant personal grants and one contractor membership surface, are removed, and the removal events appear in Admin Activity logs with the ticket references attached. The team then schedules the same comparison monthly, with differences routed to dataset owners for approval or removal. New joiners receive group memberships from their manager approved request, and the loader service account inventory gets an owner who certifies its roles each quarter. The auditor accepts the review records as evidence that privilege is governed continuously, not inspected once under pressure.

### Comparison

| Control | Question it answers | Typical failure it prevents |
| --- | --- | --- |
| IAM bindings | Who may call this API on this resource? | A broad role lets a workload read unrelated data |
| Service account identity | Which workload is acting? | Jobs run as a person and survive staff changes poorly |
| VPC Service Controls | From where may data leave the perimeter? | Valid credentials copy data to a personal project |
| IAM Conditions | When and under what attributes may access happen? | Standing access is used outside its intended window |

Read a stem in this order: identify the actor, then the resource, then the path. Most wrong options fix only one of the three layers while the stem describes a failure in another.

:::predict An analyst can query the production orders dataset, but the access review shows the role was inherited from a project-wide group. The analyst only needs a daily aggregate in one dataset. What is the smallest defensible change?
Remove the analyst from the broad group if no other work requires it, then grant a narrowly scoped dataset role that supports the aggregate task. Confirm the effective permissions and record the owner and review date. The successful query proves the current path works, not that project-wide access is justified. Preserve required service identities and test the reporting workflow after narrowing access.
:::

:::warning Common pitfalls
- Running production pipelines under a developer personal account because the job was launched from a laptop.
- Granting a primitive project role when a dataset or bucket role would complete the job.
- Treating a service perimeter as encryption, or treating encryption as access control.
- Downloading service account keys for a workload that runs on Google Cloud and could use attached identity.
- Adding a project to a perimeter without testing legitimate ingress paths, then breaking partner feeds.
:::

:::exam-lens Exam focus
- Choose the narrowest role and resource scope that still lets the workload finish.
- Distinguish identity decisions in IAM from exfiltration controls in VPC Service Controls.
- Prefer attached workload identity over downloaded keys for jobs running on Google Cloud.
- Use conditions and access reviews to stop privilege accumulating over time.
:::

## Summary

- Design access from the workload backwards, one identity per job role.
- IAM decides who may act; VPC Service Controls also governs where data may go.
- Grant predefined roles at the lowest level that works, never by habit.
- Prefer attached service account identity over downloaded key files.
- Review bindings regularly, because standing privilege drifts upward.
