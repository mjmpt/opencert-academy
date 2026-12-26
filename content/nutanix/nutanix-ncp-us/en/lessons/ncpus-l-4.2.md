---
id: ncpus-l-4.2
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-4.2]
lang: en
title: "Troubleshoot issues related to Objects"
summary: "Diagnose S3 connectivity, TLS certificate errors, Signature V4 clock skew, IAM access denials, WORM delete blocks, multipart upload bloat, and worker VM bottlenecks."
scenario: "A nightly backup job targeting Nutanix Objects suddenly fails with TLS and authentication errors, while another application cannot delete expired log files from a bucket. You must isolate the root cause across networking, certificates, IAM, WORM, and Objects VM health."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/objects
    title: "Nutanix Objects Storage"
    checked: 2026-12-18
    expect: ["amazon s3 rest api", "write-once read-many (worm) policies", "object versioning for deeper storage protection"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS) datasheet"
    checked: 2026-12-18
    expect: ["geo-federated global namespaces", "consolidates file, object, and block storage", "nutanix unified storage has two licenses: starter and pro"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Two urgent tickets land after overnight batch processing. First, your enterprise backup tool reports failed uploads to Nutanix Objects with `SignatureDoesNotMatch` and certificate trust warnings after a weekend host rebuild. Second, a DevOps team reports that an automated cleanup script receives `AccessDenied` when trying to purge old logs from a compliance bucket. Before relaxing permissions or regenerating every key in production, you need a methodical approach to diagnose Nutanix Objects health, S3 endpoints, TLS, NTP, IAM policies, WORM locks, and bucket growth.
:::

## What you need to know

### Layered troubleshooting for Nutanix Objects

Treat every S3 incident systematically from the client down to AOS storage:

1. **Client and network path:** Can the application resolve the object store FQDN via DNS and reach the public endpoint IP over HTTPS (TCP 443)? Are firewalls, proxies, or load balancers dropping traffic?
2. **TLS certificate trust:** Is the endpoint certificate expired, missing intermediate chains, or mismatched to the requested hostname?
3. **Time synchronization (Signature V4):** Are clocks on the client, Prism Central, and Objects VMs synchronized via NTP? S3 Signature V4 rejects requests if clocks diverge noticeably.
4. **Authentication and authorization:** Are the access key and secret key valid and active? Does the bucket policy allow the exact operation (`PUT`, `GET`, `LIST`, `DELETE`) on the target bucket?
5. **Retention and versioning locks:** Is **WORM** blocking deletion or overwrite until retention expires? Are old object versions or incomplete multipart uploads consuming space?
6. **Objects service and AOS health:** Are all Objects worker VMs, internal services, and underlying AOS storage components healthy with adequate CPU/memory headroom?

### Explaining common S3 error symptoms

S3 REST API error messages point directly to the layer at fault when read carefully:

- **`RequestTimeTooSkewed`:** Almost always indicates NTP drift between the S3 client and the Nutanix Objects cluster. Fix clock sync rather than disabling HTTPS or regenerating keys.
- **`SignatureDoesNotMatch` / `InvalidAccessKeyId`:** Caused by a mistyped secret key, expired/revoked key, wrong endpoint/region string, or proxy modifying request headers.
- **`AccessDenied` on DELETE:** Often caused by least-privilege bucket policies lacking delete rights, **or** by an active **WORM policy** protecting the object from premature deletion.
- **Certificate verification failed:** Occurs after a certificate rotates without updating the client trust store, or when an endpoint cert expires.

### Diagnosing unexpected bucket capacity growth

When a bucket consumes far more TiB than current visible objects justify, check two hidden culprits:

- **Non-current object versions:** With **object versioning** enabled, overwriting or deleting objects preserves previous copies until lifecycle expiration rules clean them up.
- **Incomplete multipart uploads:** Interrupted large uploads (common with backups and analytics jobs) leave orphaned object parts hidden from standard listings until aborted by a lifecycle rule.

### Replication and worker VM bottlenecks

For high-throughput workloads experiencing slow uploads or replication lag:

- Check Objects worker VM CPU, memory, and network saturation in Prism Central.
- Verify WAN bandwidth and latency if **geo-distributed redundancy** or cross-site replication is behind schedule.
- Check whether underlying AOS cluster disks are experiencing rebuilds or high contention from co-located VMs.

| Symptom / error | Most likely cause | First remediation step |
|---|---|---|
| `RequestTimeTooSkewed` | NTP drift between client and Objects | Sync NTP on client and Objects/AOS cluster |
| `SignatureDoesNotMatch` | Wrong secret key, header rewrite, or stale key | Verify key pair, proxy behavior, and endpoint URL |
| TLS trust / expired cert | Expired cert or missing CA chain | Renew cert in Prism Central; update client CA bundle |
| `AccessDenied` on delete | WORM retention lock or IAM policy | Check bucket WORM retention timer and policy JSON |
| Bucket larger than live files | Old versions or incomplete multipart uploads | Inspect versions and add lifecycle cleanup rules |
| Slow S3 PUT/GET latency | Worker VM saturation or disk contention | Check worker VM CPU/RAM and AOS cluster health |

## How it works in practice

Work through both overnight tickets step by step:

1. **Confirm Objects store health in Prism Central:** Verify all Objects VMs report healthy and check for active alerts involving storage capacity, load balancer VIPs, or replication failures.
2. **Verify DNS and HTTPS reachability from the rebuilt backup host:** Resolve the object store FQDN and check TCP 443 connectivity. Inspect the presented TLS certificate expiration date, Subject Alternative Name (SAN), and issuer chain.
3. **Fix certificate trust and check NTP (Ticket 1):** Install the organization's root/intermediate CA bundle on the rebuilt backup host so it trusts the Objects certificate. Compare the system clock on the backup host against the NTP servers used by Objects.
4. **Test credentials with a minimal S3 client:** Confirm the backup job's access key ID is still active in Prism Central. Test a simple `LIST` and `PUT` to a verification prefix using the exact endpoint URL and verify no proxy alters the signed headers.
5. **Investigate the DevOps delete failure (Ticket 2):** Inspect the bucket settings in Prism Central. Confirm whether **WORM** is enabled and check the retention expiration date of the target log objects. If WORM is active, explain that the lock intentionally prevents deletion until retention expires; do not attempt to bypass compliance controls.
6. **Review bucket policy and versioning:** If WORM is not enabled, verify the service account's IAM policy includes delete permissions for that bucket prefix. Check whether versioning is enabled and whether the script is leaving delete markers while retaining non-current versions.
7. **Audit capacity and multipart hygiene:** While inside the bucket view, confirm lifecycle rules exist to expire old versions and abort incomplete multipart uploads.
8. **Document and validate:** Re-run a small backup verification job and confirm Ticket 1 clears. Close Ticket 2 with documented retention dates and updated cleanup expectations.

:::predict The Objects endpoint presents a certificate that the rebuilt backup host does not trust. The job reports a TLS warning before its S3 request returns a signature result. What should the administrator verify first?
Verify that the job uses the expected endpoint name and that the certificate chain presented to the rebuilt host is current and trusted by its configured certificate authorities. The failure occurs at TLS establishment, before bucket policy or a signature can be evaluated normally. Do not disable certificate validation or rotate access keys until the trust path is confirmed.
:::

:::warning Common pitfalls
- **Regenerating access keys for a clock skew or TLS error.** Keys are innocent when NTP drift or untrusted certificates break requests.
- **Disabling TLS certificate verification in production scripts.** Turning off SSL checks hides expired certs and exposes credentials to interception.
- **Assuming WORM failures are IAM bugs.** WORM intentionally blocks deletion even for privileged accounts until the retention timer expires.
- **Forgetting to check non-current versions during capacity alerts.** A standard object listing only shows current versions, hiding terabytes of retained history.
- **Blaming Objects worker VMs for client-side network bottlenecks.** Always compare client upload path, proxy throughput, and DNS resolution alongside Prism Central metrics.
:::

:::exam-lens Exam focus
- Interpret common S3 errors: `RequestTimeTooSkewed` (NTP drift), `SignatureDoesNotMatch` (keys/signing), TLS cert failures, and `AccessDenied` (IAM or WORM).
- Explain why WORM prevents deletion or overwrite even by privileged credentials until retention expires.
- Diagnose hidden bucket bloat caused by object versioning and incomplete multipart uploads.
- Apply a structured triage flow from client/DNS/TLS/NTP through IAM/WORM down to Objects worker VMs and AOS health.
- Recognize when scaling worker VMs or checking WAN bandwidth resolves slow S3 transfers or replication lag.
:::

### Read the failure at the layer that produced it

Capture the exact endpoint, bucket, operation, client time, response code, and request timestamp from the failed backup. A TLS trust warning occurs before the service can make a normal bucket authorization decision. Check that the client connects to the expected endpoint name and that the presented certificate is current and trusted by that client. A recent host rebuild makes a missing internal certificate authority chain plausible, but it does not prove the Objects certificate is wrong. Compare the certificate chain seen by the client with the approved endpoint configuration. Avoid disabling certificate validation as a diagnostic shortcut because that removes protection from the connection.

A signature error has several competing explanations. A secret may be stale, the request may use a different key than the operator expects, the canonical request may differ because of endpoint or path handling, or client time may be outside the accepted range. Establish whether the TLS session succeeds first. Then compare a controlled request from the same client with a known-good client configuration, checking the configured key identifier without exposing secret values in the ticket. Verify client time synchronization and record the offset. If correcting time resolves the request while credentials remain unchanged, that evidence favors a signing-time issue over a rotated key. If only one application fails and a supported client succeeds with the same account, review that application's endpoint and signing configuration before rotating credentials.

For the cleanup job, split “AccessDenied” into identity, policy, and retention questions. Confirm which access key identifier the job uses, which principal it maps to, and whether that principal has the required action on the exact bucket and object scope. Inspect the effective policy and any applicable bucket controls. Do not grant broad bucket administration to test a narrow delete failure. If reads and uploads succeed but deletion fails only for objects under a compliance retention rule, a WORM protection is a stronger explanation than a broken key. Check retention dates and legal holds through the approved administrative view. A protected object should remain protected until its configured condition expires; an error is not permission to weaken retention.

### Distinguish workload pressure from storage growth

A rise in bucket usage may reflect retained object versions, incomplete multipart uploads, or the expected data set. Compare the growth interval with job logs and the bucket's versioning and retention configuration. An incomplete multipart upload is not equivalent to a completed object and should be handled using the supported lifecycle or cleanup process. Confirm ownership and age before removing anything. A sudden latency rise across unrelated clients points toward service or worker resource pressure, while one slow backup stream with healthy peer requests may be limited by its client or network path. Use timestamps and operation latency to distinguish those scopes.

Document the sequence of checks so another administrator can reproduce the diagnosis without receiving secret material. Record endpoint names, certificate status, time offset, key identifier, policy decision, retention evidence, and service health. Keep access keys out of logs and screenshots. After a narrow correction, repeat the same operation and verify both its response and the resulting object state. For a delete test, use a disposable object outside protected production data. This prevents a successful test from becoming an irreversible data change.

## Summary

Troubleshooting Nutanix Objects starts with reading client error messages precisely and isolating each layer: DNS/network, TLS trust, NTP clock sync, IAM access keys/policies, WORM retention locks, and Objects VM health. Many backup outages trace back to certificate trust or clock skew rather than broken storage, while unexpected delete blocks often reflect intended WORM compliance locks. Inspecting object versioning and incomplete multipart uploads solves hidden capacity bloat without unnecessary hardware purchases.
