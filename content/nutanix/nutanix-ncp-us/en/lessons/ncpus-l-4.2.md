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

## Scenario

Two urgent tickets land after overnight batch processing. First, your enterprise backup tool reports failed uploads to Nutanix Objects with `SignatureDoesNotMatch` and certificate trust warnings after a weekend host rebuild. Second, a DevOps team reports that an automated cleanup script receives `AccessDenied` when trying to purge old logs from a compliance bucket. Before relaxing permissions or regenerating every key in production, you need a methodical approach to diagnose Nutanix Objects health, S3 endpoints, TLS, NTP, IAM policies, WORM locks, and bucket growth.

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

## Common pitfalls

- **Regenerating access keys for a clock skew or TLS error.** Keys are innocent when NTP drift or untrusted certificates break requests.
- **Disabling TLS certificate verification in production scripts.** Turning off SSL checks hides expired certs and exposes credentials to interception.
- **Assuming WORM failures are IAM bugs.** WORM intentionally blocks deletion even for privileged accounts until the retention timer expires.
- **Forgetting to check non-current versions during capacity alerts.** A standard object listing only shows current versions, hiding terabytes of retained history.
- **Blaming Objects worker VMs for client-side network bottlenecks.** Always compare client upload path, proxy throughput, and DNS resolution alongside Prism Central metrics.

## Exam focus

- Interpret common S3 errors: `RequestTimeTooSkewed` (NTP drift), `SignatureDoesNotMatch` (keys/signing), TLS cert failures, and `AccessDenied` (IAM or WORM).
- Explain why WORM prevents deletion or overwrite even by privileged credentials until retention expires.
- Diagnose hidden bucket bloat caused by object versioning and incomplete multipart uploads.
- Apply a structured triage flow from client/DNS/TLS/NTP through IAM/WORM down to Objects worker VMs and AOS health.
- Recognize when scaling worker VMs or checking WAN bandwidth resolves slow S3 transfers or replication lag.

## Summary

Troubleshooting Nutanix Objects starts with reading client error messages precisely and isolating each layer: DNS/network, TLS trust, NTP clock sync, IAM access keys/policies, WORM retention locks, and Objects VM health. Many backup outages trace back to certificate trust or clock skew rather than broken storage, while unexpected delete blocks often reflect intended WORM compliance locks. Inspecting object versioning and incomplete multipart uploads solves hidden capacity bloat without unnecessary hardware purchases.
