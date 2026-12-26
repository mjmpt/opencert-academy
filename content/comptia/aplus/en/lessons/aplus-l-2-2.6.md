---
id: aplus-l-2-2.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.6]
lang: en
title: "Workstation security best practices"
summary: "How to harden a workstation: data-at-rest encryption, strong password and account policies, screen locks, disabling AutoRun, removing default accounts, patching, endpoint protection and the end-user habits that keep a PC secure."
origin: ai-draft
sources:
  - url: https://www.cisecurity.org/controls
    title: "CIS Critical Security Controls"
    checked: 2026-11-24
    expect: ["cis controls"]
  - url: https://www.cisa.gov/secure-our-world/use-strong-passwords
    title: "Use strong passwords (CISA)"
    checked: 2026-11-24
    expect: ["password"]
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "NIST SP 800-63-4 Digital Identity Guidelines"
    checked: 2026-11-24
    expect: ["digital identity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A nonprofit receives a grant that requires "workstation security in line with good practice" within 60 days. Their 25 PCs have no screen lock, a shared "office" account on three reception PCs, passwords on sticky notes, AutoPlay on, and several PCs that have not had updates in months. The director asks you for a checklist that you can apply to every PC and explain to staff. This lesson builds that checklist.
:::

## What you need to know

### Data protection

- **Encrypt data at rest**: BitLocker (Windows), FileVault (macOS), device encryption on mobile devices. Store recovery keys centrally.
- **Back up** important data to managed storage, not only the local disk.
- Keep sensitive files out of personal folders that are not backed up.

### Accounts and passwords

- **One account per person**: no shared accounts, so actions are traceable.
- **Password best practices**: long passphrases (length matters more than complexity), unique per service, stored in a password manager. Do not write passwords on notes. Use **MFA** wherever possible.
- **Password policies**: minimum length, block common or breached passwords, account lockout after repeated failures. Current guidance discourages forced periodic changes unless a compromise is suspected.
- **Change default passwords** on all devices and applications.
- **Disable or rename default accounts** (Guest disabled; built-in Administrator disabled or renamed with a strong password managed by a tool such as LAPS).
- **Least privilege**: daily accounts are standard users.
- **Restrict sign-in times** for accounts that should only work office hours, where appropriate.
- **Account expiration** for temporary staff and contractors.

### Session security

- **Screen lock** after a short idle time (for example 5 to 10 minutes) and **lock on leave** with **Win + L**.
- **Screensaver password** or lock screen requiring sign-in on wake.
- **Timeouts** for remote and web sessions.

### Device settings

- **Disable AutoRun/AutoPlay** for removable media so inserted drives cannot launch programs automatically.
- **Disable unused services and ports** (for example SMB 1.0, Telnet client, remote services that are not needed).
- **Firewall on** for all profiles.
- **Endpoint protection** with real-time protection.
- **Patch management**: OS, browsers, drivers and applications updated on a schedule.
- **Firmware updates** and **firmware passwords** where physical access is a risk.
- **Block USB storage** where policy requires it.

### Comparison: risky defaults versus hardened settings

| Area | Risky default or habit | Hardened setting |
|---|---|---|
| Sign-in | Shared account, sticky notes | Individual accounts, password manager, MFA |
| Idle PC | Stays signed in and open | Lock after 5 to 10 minutes; Win + L |
| Removable media | AutoPlay runs content | AutoPlay off; USB storage controlled |
| Updates | Manual, irregular | Automatic, monitored |
| Admin rights | Users are admins | Standard users; managed admin passwords |
| Data | Unencrypted local files | BitLocker; files on managed storage |

### Physical security of the workstation

Hardening includes the desk. Use **cable locks** for laptops in shared spaces, **privacy screens** for staff who work with sensitive data in public or open-plan areas, and a **clean desk policy** that keeps papers and removable media locked away at the end of the day. Position screens so visitors cannot read them. Set a **firmware password** on devices in places where people could boot from USB, and disable booting from external media in firmware where policy allows.

### Removing what is not needed

Every installed program and running service is something that can be attacked. Remove trial software and old utilities that came with the PC, uninstall browser toolbars and plugins that nobody needs, and turn off Windows features that are not used. A smaller set of software is easier to patch and to support, and it reduces the number of vendors whose updates you have to track.

## How it works in practice

Apply the baseline to the nonprofit's PCs:

```text
Policy (domain GPO or MDM profile):
  - Password: minimum 14 characters, breached-password check where available, lockout 10 attempts
  - Interactive logon: machine inactivity limit 600 seconds
  - AutoPlay: turned off for all drives
  - Windows Update: automatic, deadline 7 days, restart outside active hours
  - BitLocker: required; keys escrowed
  - Defender: real-time on, tamper protection on
  - Local admin password managed by LAPS; Guest disabled
Reception PCs:
  - Replace the shared "office" account with named accounts and fast user switching
  - Offer Windows Hello PIN for quick sign-in
Staff:
  - Password manager rollout; remove sticky notes during a desk walk
  - 15-minute session: Win + L, phishing reporting, why sharing accounts is risky
```

Check settings on one PC:

```text
PS> Get-BitLockerVolume | Select MountPoint, ProtectionStatus
PS> Get-MpComputerStatus | Select RealTimeProtectionEnabled, IsTamperProtected
PS> Get-LocalUser | Select Name, Enabled
```

### Measuring progress

A grant requirement or audit needs evidence. Use the management tool's compliance reports to show the percentage of PCs encrypted, patched within the target time, and protected by endpoint security, and keep screenshots or exports with dates. Recheck monthly: new PCs and exceptions slowly erode a baseline that nobody measures. Benchmarks such as the **CIS Controls** and CIS Benchmarks give a recognized list to compare against.

Write the checklist as a one-page document, attach it to the grant report, and use it again each time a new PC joins the organization. A checklist that lives only in a technician's head disappears when that person leaves, and the next audit then starts from the beginning.

Review the checklist once a year against current guidance, such as the CIS Benchmarks for the Windows version in use, and update it when the organization adopts new tools, for example a new password manager or MDM product.

Keep each yearly version so changes can be traced.

:::warning Common pitfalls
- **Shared accounts at reception or shop counters.** Use named accounts with quick switching.
- **Long screen lock times "for convenience".** Unattended PCs left signed in are easy targets.
- **Forced 30-day password changes** that lead to predictable patterns. Prefer long passphrases plus MFA.
- **Local admin password identical on all PCs.** One leak opens every machine; use LAPS.
- **Hardening without telling users.** Explain changes, or users find workarounds.
:::

:::exam-lens Exam focus
- Apply data-at-rest encryption and backup practices.
- Configure password policies, account lockout, MFA, default account changes and least privilege.
- Configure screen locks, timeouts and AutoRun/AutoPlay settings.
- Keep systems patched, protected and with unnecessary services disabled.
:::

## Summary

- Encrypt every workstation and escrow keys.
- One person, one account; standard users; MFA.
- Lock screens quickly; teach Win + L.
- Turn off AutoPlay and unused services.
- Patch on a schedule and measure compliance.

## Make the baseline repeatable

Start with an inventory that identifies each device, assigned user, operating system, management method, and business purpose. Similar systems can share a baseline, but exceptions need evidence. A reception PC may need a shared workflow, yet that does not require a shared identity. Give each staff member a named account and use an approved role or managed sign-in method for the reception task. A named account makes troubleshooting and review possible.

Set an owner for each baseline item. The endpoint administrator owns update and protection status, the user confirms that business tasks still work, and the manager approves exceptions that affect workflow. Keep exceptions specific: describe the device, setting, reason, compensating measure, owner, and review date. “The app needs it” is not enough detail to justify leaving AutoPlay enabled or delaying updates indefinitely. Ask which app, which workflow, and what evidence supports the request. If vendor instructions require a setting, record that reference and limit the exception to affected devices.

Patching needs a staged process. Identify available updates, apply them to a representative group, and check sign-in, printing, network access, and essential applications. Then schedule wider deployment and track devices that missed the window. A device that is offline is not compliant merely because a deployment was sent. Follow up with its assigned user and confirm the installed state. If an update causes a failure, capture the device, update, symptoms, and recovery action for the responsible administrator. Avoid disabling update controls as a quick fix.

Screen locking and user habits belong in the plan. Configure automatic locking through the supported management method, explain how to lock a screen when stepping away, and show staff how to report a lost device or suspected password exposure. Teach people to use unique credentials in the approved password manager and avoid shared accounts. If a password may have been exposed, follow account recovery procedure and review sign-in activity as directed by the security team. Never ask a user to send a password in a ticket.

### Worked diagnostic: delayed updates

The inventory shows three PCs with old update dates. Two have been powered off during scheduled maintenance. The third is in use daily, but its user reports repeated restart prompts and a bookkeeping application that failed after the last update. The evidence supports different next steps. Contact the two absent users and arrange a supported update window, then verify the installed state. For the third PC, capture update history and the application's exact symptom, check for a documented compatibility issue, and coordinate a test or remediation. Do not label all three devices “update blocked” or disable updates across the fleet. Track the third as an exception only with an owner, evidence, and review date.

Review the baseline after material changes such as a new device type, application, or management platform. Compare actual endpoint reports with expected state. A report that a policy was assigned is not the same as a report that it applied. Sample a device directly when management data is unclear. Close the review with counts, unresolved devices, and named follow-up owners. Aggregate success percentages can hide a few endpoints that never checked in.

:::predict Three PCs missed updates. Two were powered off during rollout, while one has an application failure after an update. Why should the technician track them as separate cases?
The first two need a supported maintenance window and an installed-state check. The third needs evidence-based compatibility troubleshooting with the application owner. Treating every case as one update failure hides the different cause and next action.
:::
