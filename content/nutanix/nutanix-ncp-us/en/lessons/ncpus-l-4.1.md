---
id: ncpus-l-4.1
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-4.1]
lang: en
title: "Troubleshoot issues related to Files"
summary: "Diagnose SMB and NFS access failures, Kerberos/AD authentication errors, quota blocks, FSVM resource contention, and tiering issues in Nutanix Files."
scenario: "Help desk tickets suddenly spike because Windows users cannot open home directories and a Linux batch job receives permission denied on a multiprotocol share. You need a structured triage workflow to isolate DNS, AD, quota, FSVM, and permission causes."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/files
    title: "Nutanix Files Storage"
    checked: 2026-12-18
    expect: ["virtual file server controllers are deployed across nodes", "per-user file storage quotas", "intelligent tiering, erasure coding and compression"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS) datasheet"
    checked: 2026-12-18
    expect: ["consolidates file, object, and block storage", "smart sync simplifies the sync of edge data into the core", "native migration of data from both nfs and smb shares"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

During a busy Tuesday morning, three separate tickets escalate to your queue: (1) Windows users report "Access Denied" or password prompts when mapping an SMB home directory, (2) a Linux compute script fails to write output to a multiprotocol share, and (3) one engineering team complains that saving any new file fails even though Prism shows terabytes of free cluster space. Jumping straight to rebooting FSVMs would disrupt healthy users. Instead, you must follow a systematic troubleshooting flow spanning client connectivity, DNS/NTP, Active Directory, quotas, multiprotocol identity mapping, and FSVM health.

## What you need to know

### Start by isolating the failure layer

Every Nutanix Files incident belongs to one of five layers. Identify the layer before changing any setting:

1. **Cluster and FSVM health layer:** Are all FSVMs powered on, healthy, and evenly balanced across nodes? Are there active AOS storage or network alerts?
2. **Network and DNS layer:** Can the client reach the FSVM client IP over SMB (TCP 445) or NFS ports? Does forward and reverse DNS match the file server FQDN?
3. **Authentication and time layer:** Is NTP synchronized across clients, FSVMs, CVMs, and Active Directory? Are Kerberos tickets valid, and is the file server computer object healthy in AD?
4. **Authorization, mapping, and quota layer:** Do NTFS ACLs, POSIX permissions, or multiprotocol SID-to-UID/GID mappings match the user? Has a hard per-user or share quota been hit?
5. **Performance and tiering layer:** Are FSVMs CPU/memory saturated, or is a remote S3 tiering target unreachable during recall of cold files?

### Common SMB and Active Directory issues

Most sudden Windows access failures trace back to identity or name resolution:

- **Clock skew (Kerberos failure):** If time drifts between FSVMs and domain controllers, Kerberos fails and clients get repeated credential prompts or fall back to denied access.
- **Accessing by IP instead of FQDN:** Connecting via IP breaks Kerberos authentication when environments restrict NTLM fallback.
- **Stale DNS or firewall blocks:** Missing DNS records or newly tightened firewalls blocking LDAP/Kerberos/SMB ports break domain join health and share mounting.

### Common NFS and multiprotocol issues

Linux and cross-platform shares fail most often on exports and identity mapping:

- **Export client restrictions:** Confirm the Linux client IP or subnet is permitted in the NFS export allowlist.
- **Squashing settings:** Verify root squash settings are not unintentionally blocking an administrative script running as root.
- **Broken SID-to-UID/GID mapping:** In multiprotocol shares, an unmapped Windows or UNIX user resolves to an anonymous/fallback identity, producing sudden permission denied errors on files created from the other OS.

### Quota exhaustion and tiering recalls

When users see "disk full" or "out of space" despite free cluster capacity:

- Check **per-user hard quotas** and **share-level quotas** immediately. A single runaway script or forgotten mailbox export often hits a hard ceiling long before the cluster runs out of TiB.
- For shares using **intelligent tiering**, verify the target S3 endpoint (Nutanix Objects or public cloud) is reachable and credentials remain valid if only older/cold files fail to open.

| Symptom | Most likely root cause | First diagnostic check |
|---|---|---|
| Windows prompt loop / Access Denied | Kerberos clock skew, AD trust, or IP access | Check NTP sync, FQDN resolution, AD object health |
| "Disk full" while cluster has free TB | Hard per-user quota or share quota hit | Check Files quota usage and notifications in Prism |
| Linux NFS mount timeout | Firewall, routing, or export allowlist | Test network reachability and NFS export client rule |
| Cross-OS permission denied on files | Missing/wrong multiprotocol user mapping | Verify native protocol and SID-to-UID/GID mapping |
| Slow SMB/NFS response on one share | Hot FSVM on standard share or high CPU | Compare FSVM CPU/RAM and connection count in Prism |
| Old files fail to open; new files work | Tiering target outage or expired S3 key | Check intelligent tiering target health and creds |

## How it works in practice

Work through the three Tuesday morning tickets in order using this diagnostic runbook:

1. **Triage FSVM and cluster health:** Open Prism, check the Files dashboard, confirm all FSVMs are online and healthy, and verify there are no active storage or NIC alerts on host nodes.
2. **Diagnose Ticket 1 (Windows SMB prompts):** Confirm affected users connect via the file server FQDN, not raw IP. Check forward/reverse DNS lookup and verify NTP offsets between FSVMs and AD domain controllers. Test domain join status and verify SMB ACLs for one affected user.
3. **Diagnose Ticket 2 (Linux multiprotocol write denied):** Confirm the Linux host IP is allowed on the NFS export and verify mount options. Inspect the file ownership and native protocol setting, then check the multiprotocol mapping entry translating that Linux UID/GID to its Active Directory counterpart.
4. **Diagnose Ticket 3 (Engineering write failures):** Open the share's quota view in Prism. Identify whether the user or share reached a hard quota ceiling. Coordinate with the team to remove obsolete output files or raise the approved quota threshold rather than blindly disabling quotas.
5. **Check performance and logs if unresolved:** If access fails intermittently under load, inspect FSVM CPU, memory, and connection distribution. Collect relevant diagnostic logs before opening a support case so Nutanix Support has exact timestamps and client IPs.
6. **Verify resolution from affected clients:** Ask one user from each group to repeat the exact failing action (map share, write test file, save engineering output).
7. **Document root cause and prevention:** Record the findings, fix applied, and follow-up action (for example, adding NTP monitoring or switching a heavy folder to a distributed share) in each ticket.

## Common pitfalls

- **Rebooting FSVMs as the first troubleshooting step.** Rebooting healthy FSVMs disrupts unaffected users and erases transient diagnostic evidence.
- **Disabling quotas permanently to clear a ticket.** Clear the offending files or approve a justified quota increase so a single user cannot exhaust cluster space later.
- **Connecting to SMB shares by IP address during testing.** Always test using the FQDN so Kerberos behaves the same way it does for end users.
- **Ignoring NTP drift on one node or FSVM.** Subtle clock drift breaks Kerberos intermittently depending on which FSVM handles the client session.
- **Assuming free cluster TiB rules out a full share.** Share-level and per-user hard quotas report disk-full errors independently of cluster free space.

## Exam focus

- Apply a layered triage process: FSVM/cluster health, network/DNS, NTP/AD authentication, permissions/mapping/quotas, and performance/tiering.
- Explain why clock skew or accessing by IP breaks Kerberos authentication on SMB shares.
- Identify why "disk full" errors occur when cluster free capacity is high (hard per-user or share quotas).
- Diagnose multiprotocol permission failures caused by missing or incorrect SID-to-UID/GID user mapping.
- Recognize when tiering target outages or expired credentials block opening cold files while hot files still work.

## Summary

Troubleshooting Nutanix Files effectively depends on isolating the failing layer before making changes. Check FSVM and cluster health first, then confirm DNS, NTP, and Active Directory status for SMB authentication failures. For NFS and multiprotocol shares, inspect export rules, native protocol settings, and SID-to-UID/GID mapping. Always check per-user and share-level hard quotas when users report out-of-space errors despite healthy cluster capacity, and verify tiering target connectivity if only cold files fail to open.
