---
id: sx-l-3.2
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.2]
lang: en
title: "Hardening enterprise endpoints and servers: MAC, baselines, and integrity"
summary: "Strengthen workstations and servers using mandatory access control, hardened configuration baselines, reduced attack surfaces, and file integrity monitoring."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/123/final
    title: "NIST SP 800-123, Guide to General Server Security"
    checked: 2026-12-22
    expect: ["Guide to General Server Security"]
  - url: https://www.cisecurity.org/cis-benchmarks
    title: "Center for Internet Security, CIS Benchmarks"
    checked: 2026-12-22
    expect: ["CIS Benchmarks"]
  - url: https://man7.org/linux/man-pages/man8/selinux.8.html
    title: "Linux manual pages, selinux(8)"
    checked: 2026-12-22
    expect: ["SELinux"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A logistics firm deploys forty new Linux application servers and refreshes two hundred field laptops in preparation for a regulatory audit. Post-deployment scans show SSH password authentication enabled, unused printing and file-sharing daemons listening on all interfaces, SELinux switched to permissive mode by an installer script, and inconsistent disk encryption across laptops. The security engineering team must define repeatable server and endpoint hardening baselines that pass the audit and resist unauthorized tampering without breaking operations.
:::

## What you need to know

### Secure configuration baselines and surface reduction

NIST SP 800-123 recommends securing every server from the operating system up before placing it into production. Start with a documented, testable baseline derived from vendor hardening guides, DISA STIGs, or CIS Benchmarks. Separate baseline tiers by role: a public-facing web server, an internal database host, and a field laptop share core protections while differing in allowed services and network exposure.

Surface reduction removes everything a host does not need to perform its business function:

- Uninstall unnecessary packages, compilers, legacy network clients, and demo applications.
- Disable unused daemons, listeners, scheduled tasks, and peripheral interfaces (for example, Bluetooth or unused USB storage on fixed servers).
- Restrict administrative interfaces such as SSH, WinRM, or RDP to dedicated management networks using key-based or certificate-based authentication and phishing-resistant MFA.
- Enforce host-based firewalls with default-deny inbound policies and controlled outbound access.

Store baselines as code (Ansible, Terraform, Group Policy Objects, or MDM profiles) so teams apply identical configurations to new builds and detect configuration drift continuously.

### Mandatory Access Control (MAC) on servers

Traditional Discretionary Access Control (DAC) relies on file owners setting Unix permission bits or Windows ACLs. If a service running as a user account or root is compromised, DAC alone rarely stops it from reading unrelated files owned by that user or accessible to root.

Mandatory Access Control (MAC) enforces system-wide policy defined by administrators inside the kernel, independent of file ownership. On Linux, two primary Linux Security Modules provide MAC:

- SELinux: attaches security context labels (`user:role:type:level`) to processes, files, sockets, and ports. Under targeted policy, network daemons run in confined domains; even a root-owned web worker cannot access SSH keys or database directories unless policy explicitly grants that type transition.
- AppArmor: applies path-based profiles that restrict specific binaries to approved files, capabilities, and network actions. Path-based rules are often faster to author for custom applications, though renaming or symlinking paths requires careful profile hygiene.

Never leave SELinux in `disabled` or permanent `permissive` mode simply to silence an application denial. Use audit logs to understand the exact missing permission or file label, adjust the label or targeted boolean appropriately, and keep enforcement active.

### Endpoint hardening and platform integrity

Corporate endpoints face physical loss, untrusted networks, and user interaction risks. Layer endpoint hardening across firmware, operating system, and local data:

- Full-disk encryption (BitLocker, FileVault, or LUKS) with recovery keys escrowed centrally inside an approved management platform.
- Secure Boot and measured boot backed by a Trusted Platform Module (TPM) to confirm bootloader and OS kernel integrity at startup.
- Least-privilege local accounts: remove routine users from local Administrator or broad `sudo` groups, using Just-In-Time (JIT) elevation for rare maintenance tasks.
- OS sandboxing, memory protection features (ASLR, DEP/NX, control-flow protections), and hardened browser policies that block risky legacy plugins or unapproved extensions.

### File Integrity Monitoring (FIM) and tamper visibility

File Integrity Monitoring records cryptographic hashes, permissions, ownership, and timestamps of critical files (for example, `/etc/passwd`, `/etc/ssh/sshd_config`, kernel modules, bootloader files, and Windows System32 binaries). Comparing live state against a known-good baseline surfaces unauthorized configuration edits, unexpected binary replacements, or tampered startup scripts.

Effective FIM requires change-window integration. Alert storms occur when legitimate patching triggers thousands of hash changes without corresponding ticket references. Suppress expected changes only when tied to approved deployment identifiers, and forward FIM alerts off-host to immutable centralized logging immediately so local root access cannot erase evidence.

### Endpoint and server hardening comparison

| Control | Primary problem addressed | Operational advantage | Maintenance consideration |
|---|---|---|---|
| CIS / STIG baseline as code | Inconsistent defaults and open ports | Repeatable builds and automated drift checks | Requires exception tracking for vendor apps |
| SELinux (label-based MAC) | Excessive process privileges after flaw | Kernel-enforced confinement independent of DAC | Must maintain file labels and custom booleans |
| AppArmor (path-based MAC) | Unconfined application binaries | Simpler readable profiles per binary path | Profile accuracy depends on canonical file paths |
| Full-disk encryption + TPM | Physical theft or offline disk tampering | Protects data at rest and boot chain integrity | Requires reliable key escrow and recovery drills |
| File Integrity Monitoring | Unauthorized file or config modification | Detects tampering on critical system paths | Must correlate alerts with planned patch windows |

## How it works in practice

The logistics team hardens a Linux application server using declarative configuration. First, they verify SELinux enforcement and inspect a custom SSH daemon configuration drop-in file (`/etc/ssh/sshd_config.d/10-hardening.conf`):

```ini
PermitRootLogin no
PasswordAuthentication no
KbdInteractiveAuthentication no
PubkeyAuthentication yes
AllowGroups ops-ssh
X11Forwarding no
AllowTcpForwarding no
MaxAuthTries 3
ClientAliveInterval 300
ClientAliveCountMax 2
```

Next, they restore SELinux to enforcing mode, apply persistent file-context labels for the custom application directory, and check `sshd` syntax plus active listeners during the change window:

```sh
# Validate SSH configuration before reloading
sudo sshd -t && sudo systemctl reload sshd

# Verify SELinux mode and restore proper contexts on web content
getenforce
sudo semanage fcontext -a -t httpd_sys_content_t "/srv/logistics(/.*)?"
sudo restorecon -Rv /srv/logistics

# Confirm only required TCP/UDP sockets are listening
ss -tulnp

# Initialize an AIDE file integrity baseline after approved hardening
sudo aide --init
sudo cp /var/lib/aide/aide.db.new.gz /var/lib/aide/aide.db.gz
```

Note that if the application requires a non-standard listening port (such as TCP 8443), the team registers that port with `semanage port` instead of disabling SELinux. Finally, they store the updated AIDE database digest off-host in the immutable logging system and schedule automated daily integrity checks linked to their change-management calendar.

:::predict A server baseline reports a changed system binary, while the approved maintenance ticket records a signed vendor update at the same time. The service remains healthy. Should the administrator immediately restore the old file?
First verify the installed package version, vendor signature, change record, and expected file hash for that update. A legitimate patch can explain the change, while unauthorized modification remains possible. Preserve the alert evidence and restore only if integrity checks fail or the change is not approved.
:::

```oca-lab
{
  "id": "sx32-integrity-baseline",
  "type": "branch",
  "title": "Resolve a file integrity alert",
  "prompt": "Separate an approved package update from an unexplained integrity change using administrative evidence.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "FIM reports a changed service binary during a maintenance window. The ticket names a vendor update, but the installed signature has not been checked. What should happen first?",
      "choices": [
        {
          "label": "Restore the prior binary immediately without preserving the alert details.",
          "verdict": "avoid",
          "outcome": "Control gap remains",
          "explain": "This can undo an approved update and discards useful evidence."
        },
        {
          "label": "Preserve the alert, verify package version and signature, and compare the file with the approved update record.",
          "verdict": "best",
          "outcome": "Controlled evidence-based decision",
          "explain": "Correlating integrity, provenance, and change evidence distinguishes expected maintenance from an unexplained change.",
          "next": "release"
        }
      ]
    },
    "release": {
      "prompt": "The signature and version match the approved package, but the baseline still reflects the old version. What is the appropriate closeout?",
      "choices": [
        {
          "label": "Disable file integrity monitoring on the server to prevent repeat alerts.",
          "verdict": "avoid",
          "outcome": "Control gap remains",
          "explain": "Disabling monitoring removes visibility and does not correct the stale baseline."
        },
        {
          "label": "Update the approved baseline after recording the package evidence and owner review.",
          "verdict": "best",
          "outcome": "Controlled evidence-based decision",
          "explain": "The baseline should reflect the verified authorized state and retain an auditable reason."
        }
      ]
    }
  },
  "trademark": "Illustrative defensive administration exercise. CompTIA and SecurityX are trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with or endorsed by CompTIA."
}
```

:::warning Common pitfalls
- Setting SELinux to `disabled` or leaving it `permissive` permanently when an application hits a denial. Diagnose the denied context with audit logs and create the narrowest policy or label fix.
- Applying hardening benchmarks blindly to production without staging tests. Aggressive ciphers, audit rules, or account-lockout thresholds can interrupt critical applications.
- Treating disk encryption as complete protection while a user is logged in. Full-disk encryption stops offline disk theft; MAC, least privilege, and runtime controls protect live sessions.
- Leaving standard workstation users in local administrator or passwordless `sudo` groups. Broad local rights undermine baselines, disable security agents, and speed up configuration drift.
- Storing FIM baselines solely on the monitored host. An administrator or compromised service with root access can modify both the system files and the local reference database.
- Hardening once at build time without continuous drift detection. Manual emergency edits quickly erode baseline compliance between audits.
:::

:::exam-lens Exam focus
- Apply surface reduction and configuration baselines (CIS Benchmarks, STIGs, NIST SP 800-123) tailored to server and endpoint roles.
- Differentiate DAC from MAC and choose or troubleshoot SELinux (label-based) and AppArmor (path-based) confinement.
- Combine disk encryption, Secure Boot, TPM attestation, least-privilege local accounts, and OS memory protections on endpoints.
- Design File Integrity Monitoring workflows that protect baselines off-host and correlate alerts with authorized change windows.
- Operationalize hardening as code with automated drift monitoring and documented, time-bound exceptions.
:::

## Summary

- Secure baselines reduce exposed services, enforce strong authentication, and standardize host configurations across environments.
- Mandatory Access Control confines processes inside the kernel even when traditional file permissions or root accounts are insufficient.
- Endpoint protection layers disk encryption, Secure Boot, TPM-backed integrity, least privilege, and memory defenses.
- File Integrity Monitoring detects unauthorized changes when reference baselines are stored securely off-host and aligned with change management.
- Manage baselines as code and monitor continuously so emergency edits do not quietly undo audit readiness.
