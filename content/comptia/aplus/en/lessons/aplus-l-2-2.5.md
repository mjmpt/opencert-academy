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

:::brief Scenario
An audit of a small law office's Windows PCs found: three users with local administrator rights "to install printers", BitLocker off on two laptops, Defender real-time protection turned off on one PC "because it was slow", a firewall rule allowing all inbound traffic, and a shared folder where "Everyone" has Full Control. You have a day to fix these findings without breaking anyone's work.
:::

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

:::warning Common pitfalls
- **Giving users admin rights to solve one task.** Fix the task instead.
- **Turning off antivirus for performance.** Use documented exclusions sparingly.
- **"Allow all" firewall rules.** Open only specific ports for specific sources.
- **Using Deny permissions widely.** They override group Allows and confuse access.
- **Enabling BitLocker without saving the recovery key.**
- **Assuming copied files keep their permissions.**
:::

:::exam-lens Exam focus
- Configure Defender Antivirus, firewall and Windows Security features.
- Manage local users and groups, UAC and Run as administrator.
- Apply NTFS and share permissions and work out effective access, inheritance and move versus copy behavior.
- Use BitLocker, BitLocker To Go and EFS; know AD basics (domain, OU, GPO, folder redirection).
:::

## Summary

- Keep Defender and tamper protection on; use exclusions sparingly.
- Users should be standard users; UAC stays on.
- Effective network access = most restrictive of share and NTFS permissions.
- BitLocker encrypts volumes; EFS encrypts files; save recovery keys.
- Group Policy enforces settings across domain PCs.

## Diagnose the law office findings

Treat the audit as a set of related symptoms, not as six unrelated clicks. First establish which device and account are affected, whether the setting is locally managed or enforced by policy, and whether a change could interrupt work. Record the current state before changing it. For example, an inbound firewall rule may support a business application, even if its broad scope is unsafe. Identify the owning application and test an approved narrow replacement before removing the rule.

For the users in the Administrators group, ask what printer task requires elevation. If users only need to print, deploy the printer through an approved method and return those users to standard accounts. Verify that printing works after sign-out and sign-in. Do not retain local admin membership as a convenience. For the shared folder, record the business owner and intended readers and editors. Replace broad access with role groups, then test with a representative account. NTFS and share permissions both matter for network access, so inspect both layers. If the test user still cannot open a needed file, investigate group membership and inheritance before adding an individual exception.

BitLocker status should be checked on each affected volume, and recovery-key storage must be confirmed before or during enablement according to the organization's procedure. A status report that says protection is off is evidence of exposure, not proof that encryption can be enabled without preparation. Check device readiness, backup destination, and user impact. After encryption is enabled, verify reported protection status and confirm the recovery key is available to authorized support staff. Keep the key out of the ticket notes.

The Defender performance complaint also needs diagnosis. Check whether the slowdown is limited to one application, occurs during scans, or affects the whole workstation. Review the current protection state and recent change history. Do not assume that turning protection off solved the cause. Restore protection, then use approved diagnostic steps and vendor guidance. Any exclusion should be narrow, justified, assigned an owner, and reviewed. An exclusion that covers a whole drive can hide unrelated files from scanning.

### Worked diagnostic: inbound firewall exposure

The ticket contains this evidence: `Firewall rule: Allow all inbound`, `Profile: Public`, `Remote address: Any`, and the user reports that a case application needs access to a shared folder. These facts do not show that the application needs every inbound connection. They show that a broad rule exists on a network profile where the workstation may be less trusted. The requested shared folder is ordinarily accessed as a client connection, so do not infer that the broad inbound rule is required from the user's report alone.

Ask the application owner which host or service is involved and reproduce the work task with the current rule documented. Coordinate a change window if the application has a server component. Replace the broad rule only with an approved, narrowly scoped rule when its required traffic is known; otherwise remove the unnecessary rule and test the application. Confirm the Public profile remains protected, review the rule list for similar broad entries, and record the before and after state. If printing or the case application fails, restore only the documented prior configuration while investigating. Do not open a wider range as a guess.

:::predict Which finding should you validate with a representative user account before closing the access change, and what two permission layers can affect access to a network share?
Test that the intended user can perform the required file task after the broad `Everyone` grant is removed. Network access is constrained by the share permissions and the NTFS permissions; the more restrictive effective result governs.
:::

### Guided decision practice

Use the decision tree to choose a safe first response to an access complaint during the audit. It models process choices only. It does not change Windows settings.

```oca-lab
{
  "id": "aplus-2-2-5-permission-triage",
  "type": "branch",
  "start": "complaint",
  "nodes": {
    "complaint": {
      "prompt": "A user cannot edit a shared case file after the access review. What do you check first?",
      "choices": [
        {
          "label": "Confirm the user, file path, and intended role, then inspect group membership and both permission layers",
          "next": "inspect",
          "outcome": "Compare the user's need with group-based share and NTFS access before changing anything.",
          "verdict": "best",
          "explain": "This gathers the scope and evidence needed to diagnose effective access."
        },
        {
          "label": "Restore Everyone Full Control so work can continue",
          "outcome": "Broad access returns, but the audit finding remains and exposure increases.",
          "verdict": "avoid",
          "explain": "Do not solve a scoped access issue by restoring unrestricted permissions."
        }
      ]
    },
    "inspect": {
      "prompt": "The user is in the correct role group. Share access permits Change, but NTFS grants Read only. What follows?",
      "choices": [
        {
          "label": "Grant Full Control at the share only",
          "outcome": "The user still cannot edit the file.",
          "explain": "NTFS still limits access to Read. The broader share permission also exceeds the request.",
          "verdict": "avoid"
        },
        {
          "label": "Ask the data owner to confirm the required edit role, then adjust the appropriate group permission and retest",
          "outcome": "The approved role receives only the access needed, and the task is verified.",
          "verdict": "best",
          "explain": "Effective network access is limited by the more restrictive share or NTFS permission."
        }
      ]
    }
  },
  "title": "Trace shared file access"
}
```
