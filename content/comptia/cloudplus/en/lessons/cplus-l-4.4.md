---
id: cplus-l-4.4
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-4.4]
lang: en
title: "Zero trust, least privilege and secrets that do not sit in code"
summary: "Applies security best practices to a leaked credential: zero trust access decisions, benchmark driven hardening, managed key hierarchies and least privilege policies that keep secrets out of source files."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "Zero Trust Architecture (NIST SP 800-207)"
    checked: 2027-01-02
    expect:
      - "zero trust (zt) is the term for an evolving set of cybersecurity paradigms that move defenses from static, network-based perimeters to focus on users, assets, and resources."
      - "zero trust is a response to enterprise network trends that include remote users, bring your own device (byod), and cloud-based assets that are not located within an enterprise-owned network boundary."
  - url: https://www.cisecurity.org/cis-benchmarks
    title: "CIS Benchmarks (CIS)"
    checked: 2027-01-02
    expect:
      - "learn more want to learn more about how the cis benchmarks can help you harden your systems?"
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "What is AWS KMS (AWS)"
    checked: 2027-01-02
    expect:
      - "when you encrypt data, you need to protect your encryption key."
      - "if you encrypt your key, you need to protect its encryption key."
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS)"
    checked: 2027-01-02
    expect:
      - "apply least-privilege permissions"
      - "use iam access analyzer to generate least-privilege policies based on access activity"
  - url: https://kubernetes.io/docs/concepts/security/overview/
    title: "Overview of Cloud Native Security (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "workload protection enforce pod security standards to ensure that pods and their containers are isolated appropriately."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Cartwell Logistics and the key in the build log

Cartwell Logistics ships freight across three countries, and its two person platform team runs the tracking API on a managed Kubernetes cluster. On Monday a security scan of the continuous integration logs found a storage account access key, pasted into a configuration file by a contractor eight months ago. The key still works. The incident lead has three questions for the change window on Thursday: can access to the bucket be decided per request instead of per network, how should the key be replaced without an outage, and what stops the next contractor from doing the same thing. Each answer comes from a security practice, not from a product purchase.

:::

## Trust is decided per request, not per network

Cartwell's tracking API sits in a virtual network with one flat internal subnet. The team's habit has been perimeter thinking: anything inside the network is a colleague, anything outside is not. NIST SP 800-207 describes the alternative. Zero trust moves defenses away from static, network-based perimeters and toward users, assets and resources. No trust is granted just because a request comes from an internal address or a company owned device. Authentication and authorization happen for the user and the device before a session to a resource starts.

The reason the old habit fails is structural. Remote staff, personal devices, and cloud assets outside the company network boundary mean the perimeter no longer contains the things that matter. Zero trust protects resources: accounts, services, workflows and data. Location on the network is not the main part of the resource's security posture anymore.

For Cartwell this changes the Thursday agenda. Instead of arguing about which subnet is safe, the team lists which service calls which other service, what identity each one presents, and what the request must prove. A delivery scanner, a partner integration and a laptop in the warehouse each get their own answer, even though they all arrive from the same address range.

## Benchmarks turn hardening into a checklist

Hardening is the work of closing default settings: unused services, permissive shares, weak cipher choices, missing logging. Doing this from memory does not survive staff turnover. The CIS Benchmarks collect configuration advice for over 25 vendor product families, agreed by a consensus of security experts, and they cover operating systems, cloud providers and network devices. Each cloud platform also publishes benchmark guidance specific to its own services.

A workable routine for a two person team:

```text
quarterly hardening cycle
  1. pick the benchmark that matches each platform (OS, cloud account, cluster)
  2. score the current state against it, one control at a time
  3. schedule the failing controls into change windows, highest risk first
  4. re-score after the window and record what moved
```

Patching belongs in the same cycle. A benchmark score from last year describes a fleet that no longer exists; the score and the patch level move together.

## Root keys live in a managed service, not next to the data

Encryption at rest was on for the bucket, so the leaked key was the whole problem: it could decrypt everything. The AWS KMS overview explains why key handling has its own rules. A data key must itself be protected, and the key that wraps it needs the same care. The chain ends at a root key, and a managed key service exists to hold that one: keys are created inside the service, used there, and deleted there, and they never leave it in readable form.

The practical consequence for Cartwell is that the storage bucket should hold encrypted data plus a reference to a key identifier, never the key material itself. Applications call the key service at runtime. Access to the root key is governed by a key policy that names the roles allowed to decrypt, so a leaked application configuration no longer equals a leak of data.

## Least privilege is a policy file, not a promise

Least privilege means granting only the permissions a task requires, defined as specific actions on specific resources under specific conditions. The AWS IAM best practices recommend starting with broad policies while a workload is new, then narrowing toward least privilege using access activity, and reviewing and removing users, roles, permissions and credentials that nobody uses anymore.

Cartwell's delivery ingestion role illustrates the gap. The policy attached to it grants 46 distinct actions. The platform team generates a policy from the last 30 days of access activity and finds the role actually called nine:

```text
permissions_granted  = 46
permissions_used_30d = 9
reduction            = 46 minus 9 = 37 actions to review and remove
```

A condition tightens it further. The rewritten policy keeps the nine actions and adds a condition that requests must arrive over TLS, so the remaining permission cannot be exercised over an unencrypted channel.

```json
{
  "Effect": "Allow",
  "Action": ["s3:GetObject", "s3:PutObject"],
  "Resource": "arn:aws:s3:::cartwell-manifests/ingest/*",
  "Condition": { "Bool": { "aws:SecureTransport": "true" } }
}
```

:::warning The hardcoded fallback that survives the fix

After the rotation, a developer leaves the old key in the code as a fallback "in case the secrets service is down". The fallback defeats the rotation: the leaked value still works, and nobody sees it because the happy path never touches it. Delete the credential from the repository history, add a secret scan to the pipeline, and fail the build when a commit adds a key shaped string. Recovery code that contains a live credential is an incident waiting for a calendar slot.

:::

## Credentials that expire instead of leaking

The contractor's key was long-lived: issued once, valid until someone rotates it, and forgotten in a repository. The alternative is credentials that expire on their own.

| Credential type | How it is issued | How it stops working | Fits |
|---|---|---|---|
| Long-lived access key | Created once for a user or script | Manual rotation, often skipped | Systems that cannot assume roles, with scheduled rotation |
| Temporary role credentials | Assumed by a workload or person for a session | Expire automatically, no rotation step | Workloads on cloud compute and CI jobs |
| Federated identity | An identity provider asserts who the user is | Session ends, provider can revoke | Human access, per request |

Multifactor authentication belongs in the same picture for any human sign-in that cannot be federated, and the root account of a cloud platform should be protected the way a master key is: stored away, rarely used, monitored. API security follows from the same design. Requests to a management API carry credentials, so short-lived tokens, least privilege scopes and audit trails of every call are the controls that make an API safe to expose.

## Containers and buckets inherit the same rules

The tracking API runs as containers, and the cluster gives Cartwell the same two choices as everywhere else in this lesson. Kubernetes documents pod security standards as the way to make sure pods and their containers are isolated appropriately, and a cluster policy can reject images that run with more privilege than the workload needs. Running a container unprivileged by default, and granting file access permissions to specific volumes rather than to the whole host, is least privilege applied to the runtime.

Object storage takes the policy file approach from earlier: one bucket per data class, a policy that names which role reads and which writes, and versioning so a deleted object can be restored. File storage adds one trap. A file share mounted by many containers with wide permissions quietly becomes the new flat network: any workload that can mount it can read everything on it. Scope the mount, scope the identity, and review both at the same quarterly cycle as the benchmarks.

:::exam-lens Choosing the practice that answers the question

Objective 4.4 tests matching a scenario to the security practice that fixes it. The decision rule: identify what went wrong, then pick the control that owns it. A credential in source code is a secrets management problem, and rotating it or moving it to a managed store fixes it. Access granted by network location is a zero trust problem, and per request authentication fixes it. Broad permissions are a least privilege problem, and a policy scoped to observed activity fixes it. The common wrong turn is picking an encryption control for a key handling problem, or a network control for an identity problem. Encryption at rest does not help when the attacker holds a valid key.

:::
