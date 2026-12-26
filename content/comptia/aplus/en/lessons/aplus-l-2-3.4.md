---
id: aplus-l-2-3.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-3.4]
lang: en
title: "Troubleshooting mobile OS and application security issues"
summary: "How to spot and fix security problems on phones and tablets: apps from unofficial sources, rooted or jailbroken devices, high data use, unexpected permissions, fake security warnings, leaked personal data, and devices that fail MDM compliance."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/124/r2/final
    title: "NIST SP 800-124 Rev. 2 Guidelines for Managing the Security of Mobile Devices"
    checked: 2026-11-24
    expect: ["mobile devices"]
  - url: https://learn.microsoft.com/en-us/intune/intune-service/fundamentals/what-is-intune
    title: "What is Microsoft Intune (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["intune"]
  - url: https://source.android.com/docs/security/features/encryption
    title: "Android encryption (Android Open Source Project)"
    checked: 2026-11-24
    expect: ["encryption"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
The MDM dashboard flags two devices as non-compliant: an Android phone reported as "rooted" and an iPhone running an old OS. A third user says her phone has used 8 GB of mobile data in a week although she "barely uses it", and a fourth received a pop-up saying her phone is infected and she must install a cleaning app. Each case needs a security-focused response, not just a performance fix.
:::

## What you need to know

### Security concerns on mobile devices

| Concern | Description | Risk |
|---|---|---|
| Application spoofing | Fake apps copying real brand names and icons | Credential theft, malware |
| Apps from unofficial sources (sideloading, APK files) | Bypass store checks | Malware, spyware |
| Rooting (Android) / jailbreaking (iOS) | Removing OS restrictions | Breaks the security model; malware gets full access |
| Excessive permissions | Apps asking for SMS, contacts, accessibility or device admin rights they do not need | Data theft, account takeover |
| Developer mode / USB debugging enabled | Lets connected computers control the device | Data access if lost or connected to untrusted PCs |
| Outdated OS | Missing security patches | Known exploits |
| Bluetooth or NFC left open | Unexpected pairing or data exchange | Data exposure |

### Symptoms

- **High network data usage** with no explanation.
- **Sluggish response** and **battery drain** from background activity.
- **Limited or no internet** from malicious VPN or proxy settings.
- **Unexpected app behavior**, apps you did not install, or new device admin apps.
- **Fake security warnings** pushing app installs.
- **Leaked personal files or data**, unexpected account activity, unknown sign-in alerts.
- **High CPU or heat** from cryptomining or ad fraud apps.

### Investigation and fixes

1. Check **data and battery usage by app** in settings to find the culprit.
2. Check **installed apps** and **device admin apps** (Android: Settings > Security > Device admin apps); remove unknown ones.
3. Review **app permissions** and revoke those not needed.
4. Check **VPN and profiles** (iOS: Settings > General > VPN & Device Management) for unknown configuration profiles.
5. **Update** the OS and apps.
6. Run a mobile **threat defense** or anti-malware app where policy provides one.
7. **Reset passwords** for accounts used on the device if data may have leaked.
8. **Factory reset** and restore from a clean backup if the device is rooted, jailbroken or compromised. On corporate devices, wipe through MDM.

### MDM compliance

Compliance policies block access to company resources when a device is rooted or jailbroken, out of date, missing a passcode, or has a threat detected. The fix is to bring the device into compliance (update, remove root, set passcode) or replace it. Do not create exceptions for rooted devices.

### Checking app permissions regularly

Both Android and iOS have privacy dashboards that show which apps used the camera, microphone, location and other sensitive permissions recently. Reviewing this list with a user during a ticket often reveals apps that have more access than they need. Android also lets users grant permissions "only this time" or "only while using the app", and both systems can automatically remove permissions from apps that have not been used for months. Teach users to deny permissions that do not match an app's purpose, such as a flashlight app that wants contacts and SMS.

## How it works in practice

```text
Rooted Android (corporate):
  - MDM: jailbreak/root detected -> access to email and CRM blocked automatically
  - Contact user: device was rooted to install a modified game
  - Full wipe via MDM; reflash official firmware if needed; re-enroll; policy reminder

Old iPhone OS:
  - Compliance: OS below minimum; Settings > General > Software Update -> update
  - If device cannot update to a supported version: replace

8 GB data in a week:
  - Settings > Mobile data: "Flashlight Pro" used 7.4 GB
  - App installed from an ad, has permissions for contacts and SMS
  - Uninstall; revoke permissions; run threat defense scan; change account passwords;
    report the app to the store

Fake "phone infected" warning:
  - Pop-up came from a website, not the OS
  - Close the tab; clear site data; block notifications from that site; do not install the app
```

### Personal devices (BYOD)

On BYOD devices, the company manages only its apps and data. If a personal device is compromised, the right step is often a **selective wipe** of company data and blocking access until the user restores the device. Advise the user on cleaning their personal device, but respect that the device and personal data belong to them.

### Preventing repeat problems

Policies that block installs from unknown sources, enforce minimum OS versions, and require threat defense apps on Android stop most of these cases before they start. Short training for field staff on fake apps, permission prompts and fake warnings helps too. Track repeat incidents per user, and follow up with extra training when the same person is affected twice.

Record each case in the ticket system with the app name, how it was installed and what it accessed. If the same malicious app appears on several devices, report it to the app store and to the security team, who can block it in MDM for everyone. A short alert to staff with a screenshot of the fake app or warning helps others recognize it.

Review blocked-app lists and compliance rules every quarter so they keep up with new threats.

Keep the user informed throughout, and confirm with them once the device is clean and back in use.

:::warning Common pitfalls
- **Allowing an exception for a rooted device** "just this once".
- **Treating high data use as a billing issue** without checking which app used it.
- **Installing the "cleaner" app** the fake warning suggests.
- **Forgetting to reset passwords** after possible data theft.
- **Full wiping a personal device** when a selective wipe was appropriate.
:::

:::exam-lens Exam focus
- Identify security concerns: spoofed apps, sideloading, rooting and jailbreaking, excessive permissions, developer mode, outdated OS.
- Recognize symptoms: high data use, sluggishness, limited internet, unexpected apps, fake warnings, leaked data.
- Apply fixes: remove apps, revoke permissions, check profiles, update, scan, reset passwords, factory reset or MDM wipe.
:::

## Summary

- Rooted and jailbroken devices break the security model; wipe and re-enroll.
- Check data and battery use by app to find malicious apps.
- Fake security warnings come from websites; do not install the suggested app.
- Use MDM compliance to block risky devices automatically.
- Selective wipe for BYOD; full wipe for corporate devices.

## Worked diagnostic: unexplained mobile data use

A user reports unusually high data use and receives a full-screen warning that claims the phone is infected. Treat the warning as untrusted content. Do not install its suggested cleaner or call a number shown on screen. Ask whether it appeared in a browser or in a managed security app, and have the user close the page without following its links. Record the app or site name and the time. This avoids turning a scare message into an installation event.

Next, review the device's per-app data and battery usage with the user. Here, one unfamiliar flashlight app accounts for most of the reported data and requests contacts and SMS access that do not fit its stated purpose. The app came from an advertisement rather than the organization's approved channel. Those are relevant indicators, but they do not alone prove what information was transmitted. Preserve the app name, installation source, permission list, and usage evidence for the security contact. Follow the organization's process for removing the app and checking the device. Revoke unnecessary permissions, assess whether accounts used on the phone may be exposed, and reset credentials from a trusted device if the response team advises it.

Then check the management state. If the device is corporate owned, use the authorized management process to contain or wipe it when required. For a personally owned device, discuss a selective removal of company data and access block with the owner and follow BYOD policy. A full factory reset can erase personal information, so confirm scope and backup needs before anyone starts one. After remediation, verify the device's compliance state and confirm that the user can access approved work resources. A restored connection is not proof that the original app or its access has been fully understood.

:::predict Which evidence justifies treating the flashlight app as suspicious, and what does it not establish?
Evidence: the app came from an advertisement, used most of the reported mobile data, and requested contacts and SMS access unrelated to its purpose. This supports investigation and removal under policy, but does not prove which data left the device or identify a specific threat.
:::
