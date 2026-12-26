---
id: sx-l-4.4
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-4.4]
lang: en
title: "Incident evidence preservation, chain of custody, and forensic readiness"
summary: "Prepare hybrid environments to preserve trustworthy evidence, follow order-of-volatility principles, and maintain legally defensible chain-of-custody records."
origin: ai-draft
sources:
  - url: https://www.comptia.org/en-us/certifications/securityx/
    title: "CompTIA SecurityX certification page"
    checked: 2026-12-22
    expect: ["SecurityX (V5) exam objectives summary"]
  - url: https://www.rfc-editor.org/rfc/rfc3227
    title: "RFC 3227, Guidelines for Evidence Collection and Archiving"
    checked: 2026-12-22
    expect: ["RFC 3227"]
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "NIST SP 800-86, Guide to Integrating Forensic Techniques into Incident Response"
    checked: 2026-12-22
    expect: ["forensic"]
  - url: https://csrc.nist.gov/glossary/term/chain_of_custody
    title: "Chain of custody (NIST CSRC glossary)"
    checked: 2026-12-22
    expect: ["chain of custody"]
  - url: https://csrc.nist.gov/pubs/sp/800/92/final
    title: "NIST SP 800-92, Guide to Computer Security Log Management"
    checked: 2026-12-22
    expect: ["log management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional payment processor detects unauthorized administrative changes on a production Linux application server and two ephemeral cloud containers. An eager operations engineer immediately suggests rebooting the Linux host to clear suspicious sessions and deleting the containers to restore capacity. Legal counsel warns that the incident could trigger regulatory reporting and contractual disputes, requiring defensible evidence that remains intact from collection through external review. You must direct evidence preservation in the proper order, enforce unbroken chain of custody, and establish forensic readiness across both traditional and cloud workloads.
:::

## What you need to know

### Forensic readiness before an incident occurs

Forensic readiness is the capability to maximize the availability and credibility of digital evidence while minimizing the cost and disruption of collecting it during an incident. It cannot be improvised at two in the morning during an outage. Readiness requires five foundational elements: centralized, synchronized, tamper-evident logging; documented legal and privacy boundaries clarifying what teams may collect across jurisdictions; pre-positioned isolated evidence storage with restricted IAM access and immutable retention locks; standardized collection scripts tested on staging hosts; and trained responders who know when to preserve state versus restore service immediately.

Cloud and container environments demand special preparation because workloads disappear routinely during autoscaling or crash loops. Configure cloud accounts so critical VPC flow logs, API audit trails, identity sign-in events, and container runtime outputs stream off-host immediately. Pre-authorize isolated forensic accounts or snapshots so responders can copy disks or capture telemetry without storing evidence inside the compromised account.

### Order of volatility and preserving fragile artifacts

Digital evidence vanishes at sharply different speeds. RFC 3227 establishes the order of volatility: collect the most fleeting artifacts first before moving toward durable storage. In general, prioritize volatile runtime state such as CPU registers, cache, routing tables, active network connections, process lists, and physical memory (RAM) before capturing persistent disk volumes, system logs, remote backups, and archival records.

Every action taken on a live system changes some aspect of its state. Running noisy diagnostic tools or rebooting a host destroys RAM contents, open sockets, decrypted ephemeral data, and active session details. When legal or investigative value outweighs immediate service risk, capture memory and lightweight volatile state first using pre-staged, trusted tools stored on read-only or verified media. Document every command executed on the affected host, its exact UTC timestamp, and the identity of the operator performing collection.

Never perform investigative examination directly on original evidence. Always work from verified forensic copies (snapshots, disk images, or exported log archives) while storing original captures sealed inside write-protected or WORM-locked repositories.

### Legal hold and chain of custody

Chain of custody is the unbroken chronological record documenting who collected, accessed, copied, transferred, stored, or disposed of each piece of evidence. A complete record ensures opposing counsel, auditors, or regulators can trust that artifacts were not altered, fabricated, or confused with unrelated files.

Each entry should capture a unique evidence identifier, source host or cloud resource ID, exact description, collection UTC timestamp, collecting responder identity, acquisition tool and version, cryptographic hash digest (such as SHA-256), storage location, every transfer timestamp with releasing and receiving signatures, and final authorized disposition. Generate the cryptographic hash immediately at collection and re-verify it after every copy, transfer, or restoration. Any unexplained hash mismatch invalidates trust in that copy and must be logged transparently rather than ignored.

When legal counsel issues a legal hold, suspend automatic log rotation, snapshot lifecycle deletion, and account wiping routines for all named systems, mailboxes, and storage buckets until written release arrives.

### Privacy, cross-border scope, and evidence minimization

Evidence preservation operates under legal and contractual obligations. Collect only data strictly relevant to investigating and scoping the incident rather than scooping up unrelated personal employee or customer files unnecessarily. Coordinate early with legal counsel, privacy officers, and human resources when incidents span multiple jurisdictions where data residency, worker monitoring rules, or breach notification statutes differ sharply.

### Comparison of evidence sources by volatility and cloud equivalent

| Evidence layer | Volatility | Traditional host example | Cloud or container equivalent |
|---|---|---|---|
| Volatile runtime state | Highest (lost on reboot or termination) | System RAM, active sockets, process table | Running pod metadata, container inspection snapshot |
| Temporary state and caches | High (overwritten rapidly) | Temp filesystems, ARP/DNS caches | Ephemeral volume overlay, short-lived API tokens |
| Persistent volumes | Moderate (persists across reboots) | Block disk image with hardware write-blocker | Immutable disk/EBS snapshot copied to isolated vault |
| Centralized telemetry | Lower (when forwarded off-host) | Remote syslog, firewall, and DNS records | Cloud API audit trails, IAM logs, storage data-plane logs |
| Cold archives and backups | Lowest (retained by policy) | Offline backup tapes or WORM libraries | Cross-account object-locked archive buckets |

## How it works in practice

The payment processor pauses the planned reboot and container deletion, places the affected Linux node into network quarantine to preserve memory and limit spread, and initiates documented evidence acquisition into an isolated forensic evidence vault.

First, the responder logs exact UTC metadata, copies volatile configuration and connection summaries without altering services, and computes SHA-256 hashes immediately upon writing each output file:

```sh
EVID_DIR="/mnt/forensic-vault/INC-2026-0419/app-node-03"
mkdir -p "$EVID_DIR"

date -u +"%Y-%m-%dT%H:%M:%SZ" > "$EVID_DIR/collection_start_utc.txt"
ss -tunap > "$EVID_DIR/active_sockets.txt"
ps -efww > "$EVID_DIR/process_list.txt"
ip addr show > "$EVID_DIR/network_interfaces.txt"
ip route show > "$EVID_DIR/routing_table.txt"
journalctl --since "2026-12-22 00:00:00 UTC" --output=short-iso-precise > "$EVID_DIR/journal_export.txt"

sha256sum "$EVID_DIR"/*.txt > "$EVID_DIR/manifest.sha256"
```

Note that memory acquisition using a pre-vetted, organization-approved acquisition tool should precede heavy disk operations when legal requirements demand full RAM capture. On cloud platforms, engineers simultaneously snapshot the attached block volumes and copy those snapshots into a separate, KMS-encrypted forensic account governed by strict role separation and object-lock retention.

Second, every collected artifact receives a structured chain-of-custody entry stored inside the locked case management system:

```json
{
  "case_id": "INC-2026-0419",
  "evidence_id": "EVD-0012",
  "asset_id": "app-node-03.prod",
  "description": "Volatile network, process, and journal export bundle",
  "collected_utc": "2026-12-22T15:42:18Z",
  "collected_by": "ir-lead-02",
  "storage_vault": "s3://org-forensic-vault-locked/INC-2026-0419/",
  "hash_algorithm": "SHA-256",
  "manifest_sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
  "legal_hold_active": true,
  "transfers": [
    {
      "timestamp_utc": "2026-12-22T15:50:02Z",
      "released_by": "ir-lead-02",
      "received_by": "external-counsel-vault",
      "verified_hash_match": true
    }
  ]
}
```

Whenever a forensic analyst opens the bundle, they retrieve a read-only working copy, recalculate the SHA-256 manifest before inspection, confirm the digest matches `EVD-0012`, and append an access entry to the transfer history.

:::predict A cloud disk snapshot completed at 15:20 UTC, but the affected workload is still running and its short-lived runtime records expire at 15:30. The service owner requests immediate termination to restore capacity. What should the incident lead do?
The snapshot preserves persistent disk state but does not capture all volatile runtime evidence. Under the approved response and legal authority, coordinate a quick, documented capture of the relevant volatile state before termination if that can be done safely. Record the snapshot and capture times, collectors, asset identity, commands or tools used, and hashes where applicable. If business or safety needs require immediate termination, document the decision and the evidence that will be lost. Do not describe the disk snapshot as a complete capture of the running workload.
:::

```oca-lab
{
  "id": "securityx-44-evidence-preservation-gate",
  "type": "branch",
  "title": "Preserve evidence before workload retirement",
  "start": "preserve",
  "nodes": {
    "preserve": {
      "prompt": "A disk snapshot completed at 15:20 UTC. Runtime records expire at 15:30, and the service owner requests termination. What should the incident lead do?",
      "choices": [
        {
          "label": "Under approved authority, coordinate a focused volatile capture, record timestamps and handlers, and document any business reason that requires earlier termination.",
          "verdict": "best",
          "next": "verify",
          "outcome": "Fragile evidence and operational needs are both addressed",
          "explain": "The ten-minute expiry makes runtime evidence time-sensitive. A controlled capture and contemporaneous decision record preserve context while allowing the owner to raise urgent service needs."
        },
        {
          "label": "Treat the disk snapshot as complete evidence and terminate immediately without recording the decision.",
          "verdict": "avoid",
          "outcome": "Volatile evidence and decision context are lost",
          "explain": "A persistent disk snapshot does not preserve all running state. The missing record also leaves later reviewers unable to determine why termination occurred before runtime collection."
        }
      ]
    },
    "verify": {
      "prompt": "The team captured a runtime summary and exported the disk snapshot to the evidence vault. What check should happen before analysis begins?",
      "choices": [
        {
          "label": "Verify the recorded asset and collection times, calculate or confirm hashes, log custody transfers, and analyze a verified working copy.",
          "verdict": "best",
          "outcome": "The evidence can be traced and checked for integrity",
          "explain": "Clear identity, timestamps, hashes, and transfer records support later validation. Analysis on a working copy protects the preserved original."
        },
        {
          "label": "Edit the original snapshot metadata to make the two collection times match, then let each analyst download it directly.",
          "verdict": "avoid",
          "outcome": "The record is altered and custody becomes unclear",
          "explain": "Different capture times are meaningful evidence and should be recorded accurately. Editing originals and uncontrolled downloads weaken integrity and transfer accountability."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Rebooting a compromised server or terminating containers immediately during triage, permanently destroying volatile memory, open sockets, and transient runtime evidence. Isolate network access first while preserving state whenever safe and authorized.
- Conducting analysis directly against original disks or uncopied log exports. Always hash originals immediately and inspect verified working copies instead.
- Leaving gaps in chain-of-custody logs, such as emailing unhashed archives between engineers or omitting transfer timestamps. Store evidence in controlled vaults with automated access logs.
- Failing to pause automated log rotation, lifecycle deletion, or endpoint reimaging during an active legal hold. Trigger hold workflows across cloud, mail, SIEM, and backup teams simultaneously.
- Storing forensic snapshots inside the same cloud account where the incident occurred, risking tampering by a compromised account administrator. Replicate evidence cross-account with independent KMS keys.
- Waiting until a major breach occurs to verify collection permissions, legal boundaries, or storage capacity. Test forensic readiness scripts regularly during scheduled exercises.
:::

:::exam-lens Exam focus
- Explain the elements of forensic readiness across traditional data-center, cloud, and ephemeral container architectures.
- Apply RFC 3227 order-of-volatility principles when deciding what artifacts to collect first during live response.
- Construct complete chain-of-custody documentation including unique IDs, UTC timestamps, handlers, transfers, legal holds, and SHA-256 verification.
- Separate original preserved evidence from working analysis copies and isolate evidence storage from compromised environments.
- Coordinate legal hold, privacy, and cross-border considerations with counsel during evidence preservation.
:::

## Summary

- Forensic readiness prepares logging, isolated storage, legal authority, and tested collection scripts before incidents happen.
- Follow order of volatility (RFC 3227) by preserving fragile runtime memory, connections, and process state before durable disk and archival sources.
- Unbroken chain of custody records every collector, timestamp, transfer, hash check, and storage action from capture through disposition.
- Verify cryptographic hashes at collection and every subsequent copy, and examine only working copies rather than originals.
- Cross-account cloud snapshots, off-host immutable logging, and active legal holds protect ephemeral and regulated evidence reliably.
