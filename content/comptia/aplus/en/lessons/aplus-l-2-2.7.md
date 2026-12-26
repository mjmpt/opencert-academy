---
id: aplus-l-2-2.7
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.7]
lang: en
title: "Securing mobile and embedded devices"
summary: "How to protect phones, tablets and IoT devices: screen locks and biometrics, encryption, remote wipe and locate, OS and app updates, MDM policies for corporate and BYOD devices, and the limits of embedded and IoT security."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/124/r2/final
    title: "NIST SP 800-124 Rev. 2 Guidelines for Managing the Security of Mobile Devices"
    checked: 2026-11-24
    expect: ["mobile devices"]
  - url: https://source.android.com/docs/security/features/encryption
    title: "Android encryption (Android Open Source Project)"
    checked: 2026-11-24
    expect: ["encryption"]
  - url: https://learn.microsoft.com/en-us/intune/intune-service/fundamentals/what-is-intune
    title: "What is Microsoft Intune (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["intune"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A sales manager leaves her phone in a taxi. It holds company email, the CRM app, client contacts and saved Wi-Fi credentials. The same week, the facilities team installs smart thermostats and IP cameras that "just need the office Wi-Fi password". The security lead asks the help desk what can be done for the lost phone right now, and what rules should apply to phones and smart devices from now on.
:::

## What you need to know

### Screen locks and authentication

Every mobile device should require a lock. Options, from weakest to strongest in common use: **swipe** (no protection), **pattern**, **PIN**, **password**, **biometrics** (fingerprint, face) backed by a PIN or password. Set a short **auto-lock** time and limit failed attempts; many devices can **erase data after a number of failed attempts**.

### Encryption

Modern iOS and Android devices encrypt storage by default when a passcode is set. Without a passcode, encryption keys are not well protected. External storage such as SD cards may need encryption enabled separately.

### Locate, lock and wipe

- **Locator applications** (Find My on Apple devices, Find Hub or Find My Device on Android) show the device on a map, play a sound, lock it and display a message.
- **Remote wipe** erases the device. With MDM, a **full wipe** resets a corporate device; a **selective wipe** (retire) removes only company apps and data from a personal device.
- **Activation lock** ties the device to the owner's account, so a thief cannot reset and reuse it.

### Updates

Install **OS updates** and **app updates** promptly. Devices that no longer receive updates should be replaced. MDM compliance rules can block access to company data from out-of-date devices.

### Mobile device management (MDM)

MDM or UEM tools enforce:

- Passcode rules, encryption, auto-lock.
- Minimum OS versions and blocked jailbroken or rooted devices (jailbreaking/rooting removes OS protections).
- App management: required apps, blocked apps, managed app stores.
- **App protection policies**: block copy and paste from company apps to personal apps, require app PINs.
- VPN, Wi-Fi and email profiles.
- Remote lock and wipe, and location for corporate devices (with privacy considerations).

### Corporate versus BYOD

| Area | Corporate-owned | Bring your own device (BYOD) |
|---|---|---|
| Ownership | Company | Employee |
| Management | Full device management | Work profile or managed apps only |
| Wipe | Full wipe allowed | Selective wipe of company data |
| Privacy | Company can see device inventory | Personal apps and data kept private |
| Policy | Device use policy | Acceptable use and consent agreement |

### Other mobile security controls

- **Antivirus/anti-malware** apps on Android where policy requires; iOS relies on platform controls.
- **Firewalls** and **VPN** apps for untrusted networks.
- **Disable Bluetooth and NFC** when not needed; turn off auto-join to open Wi-Fi.
- **Backups** of corporate data to managed cloud storage.
- **Profile security requirements**: certificates and settings delivered only through MDM.

### Embedded and IoT devices

Smart thermostats, cameras, TVs, door controllers and printers run embedded software that is often hard to update and may ship with weak defaults. Controls:

- Change default passwords and update firmware.
- Put IoT devices on a **separate network or VLAN**, never the staff network.
- Block their internet access except what the vendor service needs.
- Buy from vendors with a security update policy.
- Inventory every device with its owner and support end date.

### Mobile threats to recognize

Mobile users face their own attacks: **smishing** links in text messages, fake apps that copy well-known brands, malicious QR codes, rogue Wi-Fi hotspots and **SIM swapping**, where an attacker convinces the carrier to move the victim's number to a new SIM and then receives their SMS codes. Defenses include app store-only installs, authenticator apps or passkeys instead of SMS codes, a carrier account PIN, VPNs on public Wi-Fi and quick reporting of suspicious messages. MDM threat defense apps can also detect risky configurations and known malicious apps and report them to the compliance system.

## How it works in practice

**The lost phone (corporate-owned, enrolled in MDM):**

```text
1. User reports loss; help desk verifies identity through a known channel
2. MDM console: locate device (last seen 12 minutes ago, moving)
3. Remote lock with message "Lost phone, call +44 ... reward"; enable lost mode
4. Revoke sign-in sessions for email and CRM; reset the user's password
5. If not recovered in 24 hours (or immediately if policy says), full wipe
6. Remove the device's certificates; change any shared Wi-Fi PSK it knew
7. Issue replacement; enroll; restore data from managed backup
8. Record IMEI and serial in the incident ticket; report to carrier if needed
```

**The smart thermostats and cameras:**

```text
- Create an IoT SSID on VLAN 60 with WPA3/WPA2 and its own passphrase
- Firewall: allow VLAN 60 to the vendor cloud only; block access to staff VLANs
- Change default admin passwords; update firmware; record models and support end dates
```

### Policies users must know

Mobile security depends on user behavior: report lost devices immediately, do not jailbreak or root company devices, install apps only from approved stores, do not hand a signed-in device to anyone else, and keep the device updated. Put these points in a short acceptable use policy that users sign at enrollment.

Review the MDM compliance report weekly. It lists devices that are out of date, missing a passcode, jailbroken or not checked in recently, and each one is either a reminder to the user or a device to block until it is fixed. Devices that have not checked in for weeks may be lost without anyone reporting it.

:::warning Common pitfalls
- **Devices without passcodes.** Encryption keys are then poorly protected.
- **Full wipe on a personal device.** Use selective wipe for BYOD.
- **Waiting days before acting on a lost device.** Lock and revoke access at once.
- **IoT devices on the staff Wi-Fi.** Isolate them on their own network.
- **Allowing jailbroken or rooted devices.** Block them through compliance rules.
:::

:::exam-lens Exam focus
- Configure screen locks, biometrics, failed-attempt limits and encryption on mobile devices.
- Use locator apps, remote lock, remote wipe and activation lock.
- Apply MDM policies, including corporate versus BYOD differences.
- Secure embedded and IoT devices with updates, segmentation and inventory.
:::

## Summary

- Require a passcode and biometrics; encryption depends on it.
- Lock, locate and wipe lost devices quickly through MDM.
- Corporate devices get full management; BYOD gets work profiles and selective wipe.
- Keep OS and apps updated; block jailbroken devices.
- Isolate IoT devices and change their defaults.

## Mobile device response and ongoing controls

For a lost phone, establish the facts before choosing a response: who owns it, whether it is personally or organization owned, when it was last seen, what data and accounts it can reach, and whether it is enrolled in device management. Ask the user to report the loss through the approved channel. Notify the responsible security or management team promptly, because the user may not have authority to remove company data or sessions. Record the device identifier and timeline in the ticket, but avoid putting sensitive client details there.

The next step depends on ownership and available management controls. A company-owned phone may support a full wipe under policy. A personally owned phone may support removal of a managed work profile or company applications while preserving personal data. Confirm enrollment and policy before issuing a wipe action. If location is available, use it only through the approved service and follow organizational privacy rules. A location result can be stale or imprecise, so treat it as response evidence, not a reason to confront someone.

Protect accounts as well as the handset. The organization may revoke sessions, remove the device from trusted access, or require new authentication. Follow its identity process and consider which email, CRM, VPN, and Wi-Fi credentials were stored or accessible. Do not assume remote wipe completes instantly while a device is offline. Track the command state and confirm the management console reports completion when possible. If it remains pending, keep the incident open and use approved account-side protections. Explain how the user can enroll a replacement and restore managed data.

For newly installed thermostats and cameras, separate convenience from authorization. Devices should not receive staff Wi-Fi credentials just because that is the fastest setup. Ask the facilities owner for an inventory, vendor support requirements, and intended network access. Place the devices on an appropriate guest or IoT network when supported. Confirm they cannot access staff workstations or shared files. Change default credentials, update firmware through the supported process, and document who owns maintenance. If the router cannot provide separation, record the limitation and plan a supported improvement. A different SSID alone does not prove isolation.

### Worked diagnostic: lost sales phone

The ticket says the manager lost a phone in a taxi at 09:10. The device is enrolled in management, last checked in at 08:42, and is personally owned with a managed work profile. The manager confirms company email and CRM use, and that personal photos are also on the device. These details indicate that a full wipe could affect personal data. Follow the BYOD response policy, notify the designated security contact, use supported selective removal or profile retirement if authorized, and request relevant account session protections. The check-in time does not prove the device is online now. Track pending management action and verify resulting status. Tell the manager how to report the loss under policy without delaying company account protections.

After the incident, review whether the phone had a strong screen lock, current encryption status, and supported management enrollment. Use the review to improve training and configuration, not to blame the user. Confirm that replacement and access removal steps are documented. An after-action note should identify the timeline, controls applied, unresolved status, and follow-up owner.

:::predict A lost phone is personally owned, has a managed work profile, and contains personal photos. What evidence should determine whether support requests a full wipe or selective company-data removal?
Check ownership, enrollment, organizational policy, and available management options. The managed profile and personal data make authorized selective removal a safer fit when policy and tooling support it. Do not assume a full wipe is acceptable.
:::
