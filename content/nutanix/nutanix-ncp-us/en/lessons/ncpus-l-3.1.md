---
id: ncpus-l-3.1
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-3.1]
lang: en
title: "Utilize File Analytics and Data Lens for data security"
summary: "Use File Analytics and Nutanix Data Lens to audit access, detect ransomware signatures and anomalies, block threats automatically, and recover clean snapshots."
scenario: "A security operations alert flags unusual mass file renames inside a finance share after business hours. You need to investigate with File Analytics and Data Lens, block the offending client or user, verify audit trails, and restore affected data from the last good snapshot."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/data-lens
    title: "Nutanix Data Lens"
    checked: 2026-12-18
    expect: ["over 65,000 known ransomware signatures", "real-time threat monitoring", "instant data restore with 1-click recovery"]
  - url: https://www.nutanix.com/products/files
    title: "Nutanix Files Storage"
    checked: 2026-12-18
    expect: ["audit file access, usage and modifications", "detect ransomware and other security threats", "policy-driven remediation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
At 2:14 AM, your SOC receives an automated alert indicating rapid file modification and unknown file extension writes on a departmental SMB share hosted on Nutanix Files. A single compromised workstation could encrypt shared folders within minutes if left unchecked. Your incident ticket asks you to inspect the active alert in Nutanix Data Lens, identify the user account and client IP address responsible, confirm whether automated blocking halted the attack, gather audit trails for forensics, and execute rapid recovery using the last clean snapshot.
:::

## What you need to know

### Active data defense beyond perimeter security

Firewalls and endpoint agents cannot stop every compromised credential or insider threat. **File Analytics** and **Nutanix Data Lens (NDL)** add active data security directly at the unstructured storage layer, giving administrators visibility into who accesses, creates, modifies, deletes, or changes permissions on files and objects.

Data Lens supports two flexible deployment models:

- **SaaS deployment:** Recommended for most environments. Simple to deploy, scalable, and always current; metadata is processed and stored in Nutanix-managed cloud infrastructure. Supports Nutanix Files, Objects, and Amazon S3.
- **On-premises deployment:** Built for environments with strict data residency mandates or **dark sites** that cannot connect to cloud services. All analytics metadata stays 100% inside the datacenter, and administrators control upgrade schedules. Supports Nutanix Files and Objects deployed on-premises.

### Signature-based and behavioral ransomware detection

Data Lens combines two complementary detection layers to stop both known and zero-day threats:

1. **Signature-based threat detection:** Blocks suspicious writes matching **over 65,000 known ransomware signatures**. Known ransomware extensions and patterns are blocked immediately before they can spread across a share.
2. **Behavioral anomaly detection:** Monitors **client IP, user account details, and file activity patterns** (such as sudden spikes in file renames, reads, or deletes) to flag unknown ransomware strains or insider exfiltration attempts.

Real-time threat monitoring and alerting operate within a **20-minute window** for automated alerting so SOC and storage teams receive timely notification around the clock.

### Policy-driven remediation and automated blocking

Detection alone is not enough during an after-hours incident. Administrators configure **alert and blocking policies** defining which events trigger alerts, which anomalous behaviors automatically block a client IP or user session, and which teams receive notifications. When a policy fires, the alert captures the offending user identity, source IP, impacted folders, and exact event timestamps so responders can isolate the endpoint without guessing.

### Actionable audit trails and compliance reporting

Security and compliance teams rely on immutable visibility into data access:

- **Detailed audit trails:** Track file creation, access, movement, deletion, and permission modifications. Filter logs by event type, user, file path, or time range during investigations.
- **Permissions visualization and risk scoring:** Quantitatively visualize overly permissive shares (such as broad `Everyone` access) and track relative risk score trends over time.
- **Regulatory alignment:** Customizable reporting supports frameworks such as **GDPR, HIPAA, and SOX**, and can integrate with SOC platforms (such as CrowdStrike Falcon NGSIEM) for centralized incident response.

### 1-click snapshot recovery

When ransomware or a destructive script alters files before manual containment, Data Lens provides **instant data restore with 1-click recovery** using the **last good snapshot**. Instead of manually hunting through thousands of encrypted files or waiting hours for tape restores, operators restore the share cleanly to a verified point in time before the anomaly began.

| Security capability | Mechanism | Incident response value |
|---|---|---|
| Known ransomware blocking | Over 65,000 known signatures | Stops known threats before widespread encryption |
| Anomaly detection | Client IP, user, and file activity markers | Catches unknown ransomware and insider exfiltration |
| Automated alerting | Real-time threat monitoring (20 min window) | Wakes responders with actionable context |
| Actionable audit trails | Event logs + permission visualization | Supports forensics, GDPR, HIPAA, and SOX audits |
| 1-click recovery | Last good snapshot restore | Cuts downtime when files are corrupted |

## How it works in practice

During the 2:14 AM ransomware incident, execute this response sequence:

1. **Open the threat alert in Data Lens:** Review the summary panel to verify the timestamp, affected file server, impacted share names, detection trigger (signature vs behavioral anomaly), user account, and client IP address.
2. **Confirm automated blocking status:** Check whether the active policy already blocked the suspicious user or client IP. If the event triggered an alert-only policy, immediately block access from the offending IP or disable the compromised account in Active Directory.
3. **Notify SOC and isolate the endpoint:** Share the client IP and username with the security team so they can quarantine the workstation and investigate initial compromise.
4. **Pull audit trail evidence:** Filter audit logs for the impacted share around the incident window. Export records of renamed, modified, deleted, or permission-changed files for forensic documentation.
5. **Identify the last good snapshot:** Use the Data Lens timeline to locate the most recent snapshot taken prior to the start of anomalous activity. Confirm the snapshot itself shows no signs of suspicious writes.
6. **Execute 1-click recovery:** Coordinate with the share owner to initiate recovery from the last good snapshot. Verify sample files open normally with intact permissions.
7. **Harden permissions post-incident:** Review permissions visualization reports to remove overly broad share rights and convert alert-only ransomware policies to automated blocking where appropriate.
8. **Close out documentation:** Attach the audit export, blocked IP record, recovery timestamp, and lessons learned to the security incident ticket.

:::predict The finance share alert records unknown extensions from client 10.24.8.31 at 02:14, while the approved export runs as svc-finance from 02:00 to 02:10. What should the operator verify before treating the activity as routine?
Compare the alert’s identity, client, paths, and event times with the approved export record, and verify whether the blocking policy acted on 10.24.8.31. The different client and later activity are material discrepancies. Preserve the audit trail and continue the incident response until the owner and security team resolve them.
:::

:::warning Common pitfalls
- **Running ransomware policies in alert-only mode permanently.** Alerts notify staff, but automated blocking stops rapid encryption during nights and weekends when response times are slower.
- **Forgetting about dark-site requirements.** Choosing Data Lens SaaS for an air-gapped or strict data-residency site violates policy; deploy Data Lens on-premises instead.
- **Skipping permissions reviews after containment.** Overly permissive folders magnify the blast radius of any single compromised user account.
- **Restoring the newest snapshot blindly.** Always verify the snapshot timestamp precedes the first anomalous event so you do not restore partially encrypted files.
- **Treating Data Lens as a replacement for endpoint security or WORM.** Use defense in depth: endpoint protection, Data Lens detection/blocking, clean snapshots, and WORM archives together.
:::

:::exam-lens Exam focus
- Distinguish Data Lens SaaS vs On-Premises deployment models (including dark sites and metadata location).
- Recall signature-based blocking (over 65,000 known ransomware signatures) versus behavioral anomaly detection.
- Explain real-time threat monitoring and automated alerting (20-minute window).
- Describe actionable audit trails, permissions visualization, and compliance reporting (GDPR, HIPAA, SOX).
- Explain how 1-click recovery uses the last good snapshot to restore impacted shares rapidly.
:::

### Establishing the incident timeline

For the finance share alert, preserve the original event window before changing policy. Record the first unusual rename, first unknown extension, affected paths, user identity, client address, and policy action. These details let the storage administrator, identity team, and endpoint responder compare one timeline. If the alert says a client was blocked, verify the policy result and check for later writes from another address or identity. A successful block event is evidence about one session, not proof that every affected path is clean.

Several explanations can produce a burst of file activity. A scheduled finance export may create and rename many files. A backup or antivirus scan may increase reads. Ransomware can also produce rapid renames and unfamiliar extensions. Compare the observed paths and time with the approved job schedule, then inspect whether the activity matches the documented process and expected account. If the account, client, or file pattern differs, keep the incident open and escalate through the established response process. Do not suppress a signal solely because the timestamp is near a scheduled job.

Snapshot choice requires a second timeline. Find the first confirmed suspicious write, then identify a recovery point before it. Confirm that the candidate snapshot is available and that representative restored files open with expected permissions. Coordinate recovery with the share owner because a restore can replace legitimate changes made after that point. Capture audit evidence before remediation where policy permits, and record the selected recovery point and validation result in the ticket. Endpoint containment and storage recovery address different parts of the incident; neither substitutes for the other.

## Summary

File Analytics and Nutanix Data Lens add active, storage-layer security to Nutanix Unified Storage. By pairing over 65,000 ransomware signatures with behavioral anomaly detection, automated blocking, and real-time alerting, teams can contain threats before entire shares are encrypted. Detailed audit trails and permissions visualization support insider-threat investigations and GDPR, HIPAA, and SOX compliance, while 1-click recovery from the last good snapshot restores operations quickly when corruption occurs.
