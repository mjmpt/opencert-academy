---
id: aplus-l-2-2.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.3]
lang: en
title: "Detecting, removing and preventing malware"
summary: "How common malware types behave, which tools detect and remove them, the step-by-step malware removal process, and how to prevent reinfection with updates, endpoint protection, least privilege and user training."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
    title: "NIST SP 800-83 Rev. 1 Guide to Malware Incident Prevention and Handling for Desktops and Laptops"
    checked: 2026-11-24
    expect: ["malware"]
  - url: https://learn.microsoft.com/en-us/defender-endpoint/microsoft-defender-antivirus-windows
    title: "Microsoft Defender Antivirus in Windows (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["microsoft defender antivirus"]
  - url: https://www.cisa.gov/stopransomware
    title: "StopRansomware (CISA)"
    checked: 2026-11-24
    expect: ["ransomware"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A receptionist calls: her browser home page changed, pop-ups appear every few minutes, the PC is slow, and colleagues received strange emails "from her" with a link. A week earlier, she installed a free PDF converter she found through a search ad. The PC is connected to the office network and has a mapped drive to the shared client folder. You need to contain the problem, remove the malware, check for spread and prevent it from happening again.
:::

## What you need to know

### Malware types

| Type | Behavior |
|---|---|
| Virus | Attaches to files or programs and spreads when they run |
| Worm | Spreads by itself across networks using vulnerabilities |
| Trojan | Pretends to be useful software, carries a hidden payload |
| Ransomware | Encrypts files and demands payment; often steals data first |
| Spyware | Collects information about the user without consent |
| Keylogger | Records keystrokes to capture passwords |
| Rootkit | Hides deep in the OS or firmware to conceal itself and other malware |
| Remote access Trojan (RAT) | Gives an attacker remote control |
| Adware and potentially unwanted programs | Show ads, change browser settings, slow the PC |
| Cryptominer | Uses the CPU or GPU to mine cryptocurrency |
| Boot sector virus | Infects the boot process and loads before the OS |
| Fileless malware | Runs in memory and uses built-in tools such as PowerShell |
| Stalkerware | Tracks a person's activity, often on phones |

### Signs of infection

Pop-ups, browser redirects and changed home pages, new toolbars or extensions, slow performance with high CPU from unknown processes, disabled security tools, files renamed or encrypted, ransom notes, unusual outbound network traffic, and emails sent from the user's account that the user did not send.

### Tools

- **Endpoint protection / antivirus**: Microsoft Defender Antivirus or another vendor's product; real-time protection, scheduled scans, cloud-delivered protection.
- **Endpoint detection and response (EDR)**: records process and network activity, alerts on suspicious behavior, can isolate a device.
- **Offline scans**: Microsoft Defender Offline scan restarts into a trusted environment to remove malware that hides while Windows runs.
- **Anti-malware second opinion** scanners from reputable vendors.
- **Recovery console / WinRE** and **reimaging** for severe infections.
- **Email security gateways** and **DNS filtering** to block delivery and command servers.

### The malware removal process

1. **Investigate and verify** the symptoms of malware.
2. **Quarantine** the infected system: disconnect it from the network (unplug Ethernet, turn off Wi-Fi) to stop spread.
3. **Disable System Restore** in Windows, so restore points that may contain malware are removed and cannot reintroduce it.
4. **Remediate** the infected system: update the anti-malware software, then scan and remove using the right techniques (safe mode, offline scan, removal tools). Reimage if the infection is severe or uncertain.
5. **Schedule scans and run updates** for the OS and security software.
6. **Re-enable System Restore** and create a new, clean restore point.
7. **Educate the end user** on how the infection happened and how to avoid it.

### Checking for persistence

Malware often sets itself up to return after removal. Check startup apps, scheduled tasks, services, browser extensions and run keys in the registry (Sysinternals Autoruns lists all of these in one view). Any item you cannot explain should be researched before you delete it.

## How it works in practice

```text
1 Verify: Task Manager shows "pdfconv_helper.exe" using 40% CPU; browser has unknown extension;
  sent items show phishing emails to 30 contacts
2 Quarantine: unplug Ethernet, Wi-Fi off; notify security team (emails sent = account compromise)
  -> From another device: reset the user's password, revoke sessions, check MFA methods
3 Disable System Restore: System Properties > System Protection > Configure > Disable
4 Remediate:
  - Update Defender definitions offline (from update package) or reconnect briefly in an isolated VLAN
  - Uninstall the PDF converter (Settings > Apps); remove the browser extension; reset browser settings
  - Microsoft Defender Offline scan -> removes Trojan and adware
  - Check scheduled tasks and startup items for leftovers (Task Scheduler, Startup apps)
  - Check mapped drive for encrypted or new suspicious files -> none found
5 Updates: Windows Update, browser and apps fully patched; schedule weekly full scans
6 Re-enable System Restore; create restore point "Clean after incident"
7 Educate: explain search-ad downloads; show approved software portal; report future pop-ups
```

If the EDR shows credential theft or a remote access tool, or the security team cannot confirm a clean state, **reimage** the PC rather than cleaning it. Afterward, warn the contacts who received the phishing emails.

### Ransomware specifics

If files are being encrypted, disconnect the device immediately and do not shut it down until the security team says so (memory evidence may help). Identify the affected shares and stop further damage. Restore from **backups** that the ransomware could not reach (offline or immutable copies), after cleaning or rebuilding systems. Report according to policy and law. Paying a ransom does not guarantee recovery and is discouraged by government guidance.

### Prevention

- Keep the OS, browsers and applications patched.
- Keep endpoint protection on with real-time and cloud protection; do not let users disable it.
- **Least privilege**: users without admin rights cannot install most malware.
- Application control and an approved software portal.
- Email and web filtering; block macros from the internet.
- MFA everywhere, so stolen passwords alone are not enough.
- Regular, tested, offline or immutable backups.
- User training on phishing, downloads and reporting.

Close the ticket only after a follow-up scan a few days later comes back clean.

### Worked example: respond to a suspected malware incident

The signs in the ticket cross several systems: an unknown browser extension, high CPU use by `pdfconv_helper.exe`, and phishing messages in Sent Items. Treat the endpoint and the user account as potentially affected, and notify the security team. Record the time, device, user, visible symptoms and first actions. Do not forward the suspicious message to colleagues or continue using the endpoint to investigate its links. Isolate the device from the network using the approved procedure so it cannot continue communicating or affect shared resources.

Because messages were sent to 30 contacts, account compromise is part of the incident. From a separate trusted device, reset the user's password, revoke sessions and review MFA methods. The security team should assess sign-in and mail evidence and coordinate warnings to recipients. Do not assume that cleaning the endpoint alone protects the mailbox. Preserve the relevant ticket details and let the incident owner decide what evidence must be retained.

Follow the documented malware-removal sequence. Verify the symptoms, quarantine the system, handle System Restore as the procedure specifies, remediate with approved tools, apply updates, restore the clean restore point if appropriate and educate the user. The example uses an offline Defender scan and checks scheduled tasks and startup entries for persistence. If EDR indicates credential theft or a remote access tool, or the security team cannot confirm a clean state, reimage rather than claim that a scan proves the system is safe. Coordinate the action with the security owner and retain the evidence needed for the incident record.

If files are actively being encrypted, isolate the device immediately and follow the security team's direction about power state and evidence. Identify affected shares and prevent further access. Restore only from backups the ransomware could not reach, after the affected system is cleaned or rebuilt. Confirm the restored files and business workflow with the owner before closing the ticket. A backup's existence is not enough; the restore must be usable. Do not make a payment or recovery decision as a desktop technician. Report under company policy and applicable law.

Close the incident only after follow-up checks show the endpoint is clean, required updates and protection are active, the account is secured, and users who received messages have been warned. If any part remains uncertain, state the gap and owner in the ticket. The goal is a supported recovery with evidence, not merely removal of a visible pop-up.

Use the incident ticket as the handoff point between desktop support and the security team. Record what the technician observed, what the security owner authorized, and what remains unknown. Do not copy sensitive artifacts into a general support note when the incident process provides a protected location for them.

:::predict The offline scan removes the detected items, but EDR still shows a remote access tool and the user sent phishing messages. Why is ordinary cleanup insufficient, and what must be coordinated next?
The remote access tool leaves the clean state uncertain, and sent phishing messages indicate possible account compromise. Coordinate reimaging with the security team, secure the account from a separate trusted device, revoke sessions, review MFA and warn affected recipients.
:::

```oca-lab
{
  "id": "aplus-l-2-2-3-malware-containment",
  "type": "branch",
  "title": "Choose a safe malware response",
  "prompt": "Use the incident evidence to decide what the technician should do next.",
  "trademark": "Windows and Microsoft Defender are trademarks of Microsoft Corporation. OpenCert Academy is independent of Microsoft.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "An offline scan removes detected malware, but EDR still reports a remote access tool. The endpoint sent phishing email to contacts. What is the safest next action?",
      "choices": [
        {"label": "Keep the endpoint isolated, notify the security team, secure the account from another trusted device, and coordinate reimaging.", "verdict": "best", "outcome": "Endpoint, account and recipients are handled as one incident.", "explain": "A remote access tool means the clean state is not confirmed, and sent messages point to account impact. Follow the incident process and reimage when directed by the security owner."},
        {"label": "Reconnect the endpoint because the scan removed the detected items.", "verdict": "avoid", "outcome": "The evidence still indicates unresolved persistence risk.", "explain": "A successful scan does not override the EDR finding or prove the system is clean. Keep isolation until the security team confirms the next step."},
        {"label": "Only reset the user's password from the affected endpoint and close the case.", "verdict": "avoid", "outcome": "The endpoint and active sessions remain unaddressed.", "explain": "Use a separate trusted device to secure the account, revoke sessions and review MFA. The endpoint needs a coordinated clean-state decision and recipients need a warning."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Leaving the infected PC on the network** while you investigate.
- **Skipping System Restore steps**, so the malware returns from an old restore point.
- **Cleaning a PC that showed signs of a RAT or rootkit** instead of reimaging it.
- **Forgetting the account.** Malware that sent emails means the account is compromised too.
- **No user education.** The same behavior leads to the next infection.
:::

:::exam-lens Exam focus
- Identify malware types from their behavior.
- Choose tools: endpoint protection, EDR, offline scans, recovery environment, reimaging, email and DNS filtering.
- Put the malware removal steps in the correct order.
- Recommend prevention measures.
:::

## Summary

- Recognize malware by symptoms: pop-ups, redirects, slowness, disabled security, encrypted files.
- Quarantine first, then disable System Restore, remediate, update, re-enable restore and educate.
- Reimage when the infection is severe or uncertain.
- Treat accounts as compromised when malware sends mail or steals credentials.
- Patching, least privilege, MFA, filtering and backups prevent most infections.
