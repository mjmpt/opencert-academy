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
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html
    title: "AWS KMS keys (AWS)"
    checked: 2027-01-02
    expect:
      - "customer managed keys"
      - "a kms key represents a container for top-level key material"
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS)"
    checked: 2027-01-02
    expect:
      - "apply least-privilege permissions"
      - "use iam access analyzer to generate least-privilege policies based on access activity"
  - url: https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository
    title: "Removing sensitive data from a repository (GitHub Docs)"
    checked: 2027-01-02
    expect:
      - "first revoke or rotate the secret"
      - "you generally don't need to rewrite repository history"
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

## KMS key material stays in the managed service

Encryption at rest was enabled for the bucket, but that does not make an exposed access key harmless. The key may allow the operations granted to its identity, including reading objects. AWS KMS separates data keys from KMS keys: a KMS key protects a data key, and the KMS key material remains within the service. This is not a generic "root key" that every application must hold. Access policies still decide which principals can request cryptographic operations.

For this example, the bucket stores encrypted objects and the encrypted data key or service metadata needed for decryption, depending on the storage integration. The application requests the required operation from KMS rather than retrieving the KMS key material. IAM and key policies determine which principals may make that request. Encryption at rest does not make an over-permissioned storage identity safe.

## Least privilege is a policy file, not a promise

Least privilege means granting only the permissions a task requires, defined as specific actions on specific resources under specific conditions. The AWS IAM best practices recommend starting with broad policies while a workload is new, then narrowing toward least privilege using access activity, and reviewing and removing users, roles, permissions and credentials that nobody uses anymore.

Cartwell's delivery ingestion role illustrates the gap. The policy attached to it grants 46 distinct actions. The platform team generates a policy from the last 30 days of access activity and finds the role actually called nine:

```text
permissions_granted  = 46
permissions_used_30d = 9
reduction            = 46 minus 9 = 37 actions to review and remove
```

A condition tightens it further. The rewritten policy keeps the nine reviewed actions and adds a condition that requests must use TLS. The JSON below is an excerpt showing two of those actions, not the complete nine-action policy.

```json
{
  "Effect": "Allow",
  "Action": ["s3:GetObject", "s3:PutObject"],
  "Resource": "arn:aws:s3:::cartwell-manifests/ingest/*",
  "Condition": { "Bool": { "aws:SecureTransport": "true" } }
}
```

:::warning The hardcoded fallback that survives the fix

After the rotation, a developer leaves the old key in the code as a fallback "in case the secrets service is down". The fallback defeats the rotation: the disclosed value remains usable until the provider revokes it, whether or not a vault also stores the replacement. Treat disclosure as credential compromise. Revoke the exposed key or rotate it so the old value stops working. Update every dependent job or service to use the replacement, then make a controlled request with the old value and confirm authentication fails. Check logs for use during the exposure window and investigate unexpected calls. Remove the credential from tracked files and, where needed, repository history after invalidation. History cleanup cannot replace revocation. Add a secret scan to the pipeline and fail a build when a commit introduces a credential. Do not retain a live key as a fallback. Recovery code that contains a valid credential is still an active exposure.

:::

## Credentials that expire instead of leaking

The contractor's key was long-lived: issued once, valid until someone rotates it, and forgotten in a repository. The alternative is credentials that expire on their own.

| Credential type | How it is issued | How it stops working | Fits |
|---|---|---|---|
| Long-lived access key | Created once for a user or script | Manual rotation, often skipped | Systems that cannot assume roles, with scheduled rotation |
| Temporary role credentials | Assumed by a workload or person for a session | Expire automatically, no rotation step | Workloads on cloud compute and CI jobs |
| Federated identity | An identity provider asserts who the user is | Session ends, provider can revoke | Human access, per request |

Use multifactor authentication for human sign-ins where policy requires it, especially for privileged or remote access. The root account of a cloud platform should be protected like a master key: stored securely, rarely used and monitored. API security follows the same design. Management API requests carry credentials, so short-lived tokens, least-privilege scopes and audit trails for calls are important controls, with authorization and exposure reviewed for the specific API.

## Containers and buckets inherit the same rules

The tracking API runs as containers, and the cluster gives Cartwell the same two choices as everywhere else in this lesson. Kubernetes documents pod security standards as the way to make sure pods and their containers are isolated appropriately, and a cluster policy can reject images that run with more privilege than the workload needs. Running a container unprivileged by default, and granting file access permissions to specific volumes rather than to the whole host, is least privilege applied to the runtime.

Object storage takes the policy file approach from earlier: one bucket per data class, a policy that names which role reads and which writes, and versioning so a deleted object can be restored. File storage adds one trap. A file share mounted by many containers with wide permissions quietly becomes the new flat network: any workload that can mount it can read everything on it. Scope the mount, scope the identity, and review both at the same quarterly cycle as the benchmarks.

:::exam-lens Choosing the practice that answers the question

Objective 4.4 tests matching a scenario to the security practice that fixes it. The decision rule: identify what went wrong, then pick the control that owns it. A credential in source code is a secrets management problem: revoke or rotate the exposed value first, then store and use its replacement through a managed mechanism. Access granted by network location is a zero trust problem, and per-request authentication and authorization help address it. Broad permissions are a least privilege problem, and a policy narrowed with usage data plus owner review can reduce unnecessary access. The common wrong turn is picking an encryption control for a key handling problem, or a network control for an identity problem. Encryption at rest does not help when the attacker holds a valid key.

:::
