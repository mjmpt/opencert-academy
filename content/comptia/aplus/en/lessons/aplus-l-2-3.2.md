---
id: aplus-l-2-3.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-3.2]
lang: en
title: "Troubleshooting PC security issues"
summary: "How to recognize and respond to signs of compromise on a PC: browser redirects, pop-ups, certificate warnings, disabled security tools, unexpected files and changes, desktop alerts, ransom notes, OS update failures and email signs of a hijacked account."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "NIST SP 800-61 Rev. 3 Incident Response Recommendations"
    checked: 2026-11-24
    expect: ["incident response"]
  - url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
    title: "NIST SP 800-83 Rev. 1 Guide to Malware Incident Prevention and Handling for Desktops and Laptops"
    checked: 2026-11-24
    expect: ["malware"]
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/virus-and-threat-protection/microsoft-defender-smartscreen/
    title: "Microsoft Defender SmartScreen (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["smartscreen"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A project manager calls because "something is wrong with my PC". The browser opens to a strange search page, Windows Security says protection is managed by an unknown app, files on her desktop have a new extension ".lockd", and colleagues say they got emails from her about an "overdue invoice". She asks if she should restart and carry on. Recognizing security symptoms quickly, and responding in the right order, limits the damage.
:::

## What you need to know

### Symptoms of compromise

| Symptom | What it may mean |
|---|---|
| Browser redirects, new home page or search engine | Browser hijacker, malicious extension, adware |
| Pop-ups and fake security alerts | Adware or scareware pushing fake "cleanup" tools or support scams |
| Certificate warnings on known sites | On-path interception, malware installing rogue certificates, wrong date/time |
| Security tools disabled or "managed by" an unknown app | Malware that turned off protection |
| Files renamed or with new extensions, ransom note | Ransomware |
| Unknown programs, accounts or scheduled tasks | Persistence by an attacker |
| Slow performance, high CPU or network use | Cryptominer, botnet activity |
| OS updates fail repeatedly | Malware blocking updates, or corrupted system |
| Emails sent that the user did not write, new mail rules | Account compromise |
| Desktop alerts from unknown apps, notifications from websites | Malicious browser notification permissions |
| Access denied to own files or settings | Permission changes, malware |

Some "symptoms" have innocent causes: certificate warnings can come from a wrong system clock; slow performance from a big update. Check quickly, but treat strong signs such as ransom notes and disabled security as incidents.

### Response priorities

1. **Contain**: disconnect the device from the network (Ethernet and Wi-Fi), but do not power it off if the security team may need memory evidence.
2. **Report**: follow the incident process; inform the security team.
3. **Protect accounts**: from a clean device, reset the user's password, revoke sessions, review MFA methods and mailbox rules.
4. **Identify scope**: which files, shares, accounts and other devices are affected.
5. **Remediate**: remove malware or reimage; restore files from clean backups.
6. **Recover and monitor**: return the device to use, watch for repeat signs.
7. **Learn**: user training, closing the entry point.

### Specific fixes

- **Browser hijack**: remove extensions, reset browser settings, scan, remove notification permissions for unknown sites.
- **Rogue certificates**: check the Trusted Root store (`certmgr.msc`) for unknown authorities; check system time.
- **Disabled security**: re-enable Defender, confirm tamper protection; run Defender Offline scan.
- **Ransomware**: isolate; preserve the ransom note; identify the variant; restore from backups; do not pay without leadership and legal guidance.
- **Hijacked email**: delete malicious inbox rules (forwarding to external addresses, moving replies to RSS folders), notify recipients.

### Evidence and communication

During a security incident, what you do and when matters later. Write down times, what you saw on screen (take photos of ransom notes and warnings with a phone), the actions you took and who you told. Avoid deleting files or logs before the security team says so, because they may need them to find the entry point and confirm what data was accessed. Talk to the user calmly: explain that disconnecting and reporting was the right move, that they should not use the device until IT returns it, and that they should not discuss details outside the response team until the scope is clear. If personal data may have been exposed, the organization may have legal duties to notify regulators or customers within set deadlines, so escalate promptly.

### Rogue antivirus and remote access scams

Some attacks install fake antivirus programs that show invented threats and demand payment. Others persuade users to install legitimate remote access tools for a fake "technician". In both cases, uninstall the program, check startup items and scheduled tasks, scan with the real endpoint protection, and review what the attacker could reach.

## How it works in practice

```text
1. Tell the user: do not restart, unplug the network cable now; turn off Wi-Fi
2. Open a security incident; call the security team
3. From an admin workstation:
   - Disable sign-in / reset password; revoke sessions
   - Mailbox: remove rule "Forward all to invoices.payments@external.example"
   - Message trace: 120 phishing emails sent; recall or delete from internal mailboxes
4. Scope:
   - Mapped share \\fs01\projects: files renamed .lockd since 10:42 -> stop: disable the
     user's access to the share; snapshot the share
5. Remediate:
   - Reimage the PC (ransomware = do not trust a cleanup)
   - Restore share files from last night's backup; compare with snapshot
6. Recover:
   - New password and MFA; device enrolled again; user trained
7. Document timeline, indicators (file extension, sender addresses) and actions
```

### Fake support and scareware

Pop-ups that claim "Your PC is infected, call this number" are scams. The browser page often goes full screen and plays audio. Close the browser with Task Manager if needed, clear site permissions for notifications, and never call the number. If the user already called and allowed remote access, treat the PC as compromised: disconnect it, remove the remote access tool, scan or reimage, and reset passwords the user typed during the session. If they paid by card, they should contact their bank.

When the incident is closed, hold a short review with the security team: how the attacker got in, which control should have stopped it, and what will change.

Record the agreed changes, each with an owner and a due date, and check them at the next team meeting so the lessons actually lead to fixes.

Share a short, non-technical summary with staff afterward.

:::warning Common pitfalls
- **Restarting or "carrying on"** after ransomware signs.
- **Cleaning instead of reimaging** a PC with ransomware or remote access tools.
- **Forgetting the user's cloud account and mailbox rules.**
- **Ignoring the shares** a compromised account could reach.
- **Treating every certificate warning as an attack** without checking the clock first.
:::

:::exam-lens Exam focus
- Recognize symptoms: redirects, pop-ups, certificate warnings, disabled security, renamed files, ransom notes, update failures, hijacked email, desktop alerts.
- Respond in the right order: contain, report, protect accounts, scope, remediate, recover, learn.
- Apply specific fixes for browser hijacks, rogue certificates, disabled protection, ransomware and email compromise.
:::

## Summary

- Some security symptoms have innocent causes; check, but act fast on strong signs.
- Disconnect first; report through the incident process.
- Protect accounts from a clean device.
- Reimage after ransomware or remote access compromise.
- Restore from clean backups and train the user.

## Worked incident: correlate the endpoint and account evidence

The project manager's report has several independent indicators: an unfamiliar browser search page, protection controlled by an unknown app, renamed files, and messages she did not send. The renamed files and mail activity make this an incident even if the browser change alone could have been an unwanted extension. Ask the user to stop interacting with the PC. Follow the organization's containment process, isolate its network connection, and contact the security team. Record the time the changes were first noticed and preserve the ransom note and visible error details. Do not delete the renamed files or run an improvised cleanup that could destroy evidence.

The mail activity means the investigation must include the identity account, not only the endpoint. From a clean administrative device, authorized responders should review active sessions and mailbox rules, then protect the account according to the incident procedure. Check whether the account sent messages to internal or external recipients and whether shared folders were reachable. If files on a network share also changed, note the share and first observed time, then coordinate containment with its owner. The objective is to stop continued harm while preserving enough information to determine scope.

For this scenario, the evidence is consistent with endpoint compromise plus possible account misuse. It does not by itself identify the initial entry point or prove which files were accessed. Do not label a specific malware family from a filename extension. The security team can use preserved logs, endpoint records, and account activity to establish those facts. The help-desk ticket should state what was observed, what action was taken, who received the escalation, and what remains unknown. After containment, the organization can decide whether to reimage, restore clean data, and notify affected people. Do not return the PC to service merely because the desktop appears normal.

:::predict Which evidence makes this ticket an incident requiring escalation even before the cause is known?
Evidence: files have a new extension, the user did not send the observed messages, and protection is controlled by an unfamiliar app. These independent signs indicate possible file and account compromise. Preserve the details and follow incident containment; they do not prove a particular attacker or malware family.
:::
