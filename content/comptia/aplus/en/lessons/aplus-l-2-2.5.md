---
id: aplus-l-2-2.5
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.5]
lang: en
title: "Windows security settings: Defender, firewall, accounts, permissions and encryption"
summary: "How to configure Windows Security (Defender Antivirus, firewall), users and groups, NTFS and share permissions, UAC, run as administrator, BitLocker and EFS, and Active Directory basics for a secure Windows workstation."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/defender-endpoint/microsoft-defender-antivirus-windows
    title: "Microsoft Defender Antivirus in Windows (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["microsoft defender antivirus"]
  - url: https://learn.microsoft.com/en-us/windows/security/application-security/application-control/user-account-control/
    title: "User Account Control (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["user account control"]
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/data-protection/bitlocker/
    title: "BitLocker overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["bitlocker"]
  - url: https://learn.microsoft.com/en-us/windows/win32/fileio/file-security-and-access-rights
    title: "File security and access rights (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["access rights"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An audit of a small law office's Windows PCs found: three users with local administrator rights "to install printers", BitLocker off on two laptops, Defender real-time protection turned off on one PC "because it was slow", a firewall rule allowing all inbound traffic, and a shared folder where "Everyone" has Full Control. You have a day to fix these findings without breaking anyone's work.

## What you need to know

### Windows Security app

**Windows Security** brings together:

- **Virus & threat protection**: Microsoft Defender Antivirus with real-time protection, cloud-delivered protection, automatic sample submission, scans (quick, full, custom, Defender Offline) and **tamper protection**, which stops apps and users from turning protection off. **Controlled folder access** protects folders from ransomware by blocking untrusted apps from changing files.
- **Firewall & network protection**: Windows Defender Firewall per profile (Domain, Private, Public).
- **App & browser control**: SmartScreen reputation checks for apps, files and websites.
- **Device security**: core isolation (memory integrity), security processor (TPM), Secure Boot.

In organizations, these settings are usually controlled by Group Policy or MDM.

### Users and groups

- **Local accounts** exist on one PC; **domain** or **cloud accounts** come from a directory.
- Built-in groups: **Administrators** (full control), **Users** (standard), **Guests** (limited; Guest account disabled by default), **Power Users** (legacy, no extra rights in modern Windows).
- Standard users cannot install most software or change system settings; this limits malware.

### User Account Control (UAC)

UAC runs even administrators with standard rights until elevation is needed, then asks for consent (admins) or credentials (standard users). **Run as administrator** gives a single program administrator rights. Do not disable UAC.

### Permissions

- **NTFS permissions**: Full Control, Modify, Read & Execute, List Folder Contents, Read, Write. Inherited from parent folders unless inheritance is broken. Explicit Deny overrides Allow.
- **Share permissions**: Full Control, Change, Read; apply only over the network.
- The **effective** permission over the network is the more restrictive of share and NTFS.
- Moving a file within the same NTFS volume keeps its permissions; copying, or moving to another volume, inherits the destination's permissions.

### Encryption

- **BitLocker** encrypts entire volumes, using the TPM to protect keys. Store the **recovery key** in the directory or cloud. **BitLocker To Go** encrypts removable drives.
- **Encrypting File System (EFS)** encrypts individual files and folders for a specific user on NTFS. Losing the user's certificate means losing access; back up keys.

### Active Directory basics

Domain controllers hold users, groups and computers in **organizational units (OUs)**. **Group Policy Objects (GPOs)** linked to OUs push settings, such as password rules, firewall configuration and drive mappings. Users can sign in on any domain PC with their domain account, and **folder redirection** or roaming profiles keep their files available.

### Auditing and reviewing settings

Security settings drift as people make exceptions. Turn on auditing for sign-in events and for access to sensitive folders, and review the Security event log or the SIEM regularly. Useful event IDs include 4624 (successful sign-in), 4625 (failed sign-in) and 4732 (member added to a security-enabled local group). Schedule a quarterly review of local Administrators group membership, firewall rule changes and BitLocker status across all PCs, using the management tool's reports. Every exception, such as a Defender exclusion, should have an owner, a reason and a review date recorded in the ticket system.

### Local versus Microsoft and work accounts

Windows supports local accounts, Microsoft accounts (personal cloud accounts) and work or school accounts from Microsoft Entra ID or a domain. Company PCs should use work accounts so policies, MFA and account removal are controlled centrally. Personal Microsoft accounts on company PCs can sync data to personal cloud storage, which may break data protection rules.

## How it works in practice

Fix the audit findings:

```text
1 Local admin rights
  - Remove the three users from Administrators:
    PS> Remove-LocalGroupMember -Group "Administrators" -Member "LAWOFFICE\jdoe"
  - Deploy printers by policy so users do not need admin rights
2 BitLocker off
  - Settings > Privacy & security > Device encryption (or Control Panel > BitLocker)
  - Turn on, back up recovery key to the directory:
    PS> manage-bde -status C:
3 Defender real-time protection off
  - Turn it on; enable tamper protection
  - Investigate "slow": add a narrowly scoped exclusion for the case-management database
    folder only if the vendor documents it
4 Firewall rule allowing all inbound
  - wf.msc > Inbound rules: delete "Allow all"; keep specific rules (RDP from IT subnet only)
5 Share with Everyone: Full Control
  - Share permissions: Authenticated Users: Change
  - NTFS: Partners: Modify; Associates: Modify; Reception: Read
  - Remove Everyone; check effective access for a test user
```

Afterward, confirm with each affected user that their daily tasks still work.

### Account and password settings

Local security policy (`secpol.msc`) or Group Policy sets **password length and complexity**, **account lockout** after failed attempts, and **lockout duration**. Modern guidance favors long passphrases and MFA over frequent forced changes. Rename or disable unused built-in accounts, and disable the Guest account. **Windows Hello** with a PIN or biometrics gives users a sign-in that is tied to the device and harder to phish than a password.

Finally, document the new baseline for the office: who is in the Administrators group and why, which firewall rules exist, which folders have which groups, and where BitLocker recovery keys are stored. A short, current baseline makes the next audit quick and lets any technician spot an unexpected change.

Store that baseline with the network documentation and update it in the same change ticket whenever a setting is changed on purpose.

Share it with the office manager too.

## Common pitfalls

- **Giving users admin rights to solve one task.** Fix the task instead.
- **Turning off antivirus for performance.** Use documented exclusions sparingly.
- **"Allow all" firewall rules.** Open only specific ports for specific sources.
- **Using Deny permissions widely.** They override group Allows and confuse access.
- **Enabling BitLocker without saving the recovery key.**
- **Assuming copied files keep their permissions.**

## Exam focus

- Configure Defender Antivirus, firewall and Windows Security features.
- Manage local users and groups, UAC and Run as administrator.
- Apply NTFS and share permissions and work out effective access, inheritance and move versus copy behavior.
- Use BitLocker, BitLocker To Go and EFS; know AD basics (domain, OU, GPO, folder redirection).

## Summary

- Keep Defender and tamper protection on; use exclusions sparingly.
- Users should be standard users; UAC stays on.
- Effective network access = most restrictive of share and NTFS permissions.
- BitLocker encrypts volumes; EFS encrypts files; save recovery keys.
- Group Policy enforces settings across domain PCs.
