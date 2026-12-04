---
id: aplus-l-1-1.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-1.4]
lang: en
title: "Mobile connectivity and app support: cellular, hotspots, sync and MDM"
summary: "How phones and tablets connect to cellular and Wi-Fi networks, share connections, sync mail and data, and get managed through mobile device management."
origin: ai-draft
sources:
  - url: https://support.google.com/android/answer/9059108
    title: "Share a mobile connection by hotspot or tethering on Android (Google)"
    checked: 2026-11-24
    expect: ["hotspot"]
  - url: https://learn.microsoft.com/en-us/intune/intune-service/fundamentals/what-is-intune
    title: "What is Microsoft Intune (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["intune"]
  - url: https://support.apple.com/guide/iphone/welcome/ios
    title: "iPhone User Guide (Apple Support)"
    checked: 2026-11-24
    expect: ["iphone"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A logistics company issues new phones to 40 drivers. Each phone needs company email, a route app, a VPN to the dispatch system and the ability to share its data connection with a rugged tablet in the truck. Two drivers report that email works at the depot but not on the road, and one says his phone "says SOS only". The IT team also wants to wipe a phone remotely if it is lost. This lesson covers the connectivity and management settings behind all of these requests.

## What you need to know

### Cellular basics

Phones connect to mobile networks through a **SIM**, either a physical card or an **eSIM** profile downloaded to the device. Generations you will see:

- **4G LTE**: the common baseline for data and voice over LTE (VoLTE).
- **5G**: higher speeds and lower latency. Coverage and speed vary widely by band and location.

Key settings and terms:

- **Mobile data** on or off, and per-app mobile data permissions.
- **Data roaming**: using another carrier's network, often outside the home country, with extra charges. Usually off by default.
- **Airplane mode**: turns off all radios; Wi-Fi and Bluetooth can then be turned back on individually.
- **APN (Access Point Name)**: carrier settings that tell the phone how to reach the data network. Wrong APN settings mean voice works but data does not.
- **"SOS only" or "No service"**: the phone can reach emergency services but has no service from the carrier. Check the SIM, the account status and coverage.

### Sharing a connection: hotspot and tethering

A phone can share its mobile data:

- **Mobile hotspot**: the phone acts as a Wi-Fi access point. Set a strong WPA2 or WPA3 password.
- **USB tethering**: share data over the charging cable; also charges the phone.
- **Bluetooth tethering**: slower but uses less power.

Carriers may limit hotspot data or block tethering on some plans, which looks like "hotspot connects but no internet".

### Wi-Fi and location services

Phones prefer known Wi-Fi networks. Users can forget networks, set a network as metered, and turn on Wi-Fi calling. **Location services** use GPS, Wi-Fi and cell towers; route apps need location permission set to "while using the app" or "always".

### Synchronization

Mobile devices sync mail, contacts and calendars with services such as Microsoft Exchange Online, Google Workspace or iCloud. Protocols include **Exchange ActiveSync** and **IMAP/SMTP** for mail, plus vendor cloud sync. Sync needs a working account, correct server settings, network access and enough storage. If mail works on Wi-Fi but not on cellular, check per-app mobile data permissions and any data saver mode.

### Mobile device management (MDM)

Organizations manage phones with **MDM** or **unified endpoint management (UEM)** tools such as Microsoft Intune. MDM can:

- Enroll devices (corporate-owned or bring your own device).
- Push Wi-Fi, VPN and email profiles, and install required apps.
- Enforce a passcode, encryption and OS version.
- Remotely lock or wipe a lost device; on personal devices, a **selective wipe** removes only company data.
- Apply **app protection policies** that stop copying company data into personal apps.

**Corporate-owned** devices allow full control. **BYOD** uses lighter management, often with work profiles on Android or managed apps on iOS and iPadOS.

### Comparison: connection sharing

| Method | Speed | Battery use | Good for |
|---|---|---|---|
| Wi-Fi hotspot | High | High | Several devices, tablets, laptops |
| USB tethering | High | Charges the phone | One laptop at a desk or in a vehicle |
| Bluetooth tethering | Low | Low | Light data, saving power |

### Mobile apps and permissions

Business apps need the right permissions to work. Modern mobile operating systems ask the user to allow access to the camera, microphone, location, contacts, notifications and files, and the user can change these choices later in settings. A scanning app without camera permission fails silently, and a route app with location set to "never" cannot track a delivery. On managed devices, MDM can install apps silently from the vendor's app store, configure them with app configuration settings, and block apps from unknown sources. Updates matter too: an out-of-date app can stop syncing when the back-end service changes its API. When a user reports "the app does not work", the quick checklist is network access (Wi-Fi or mobile data allowed for the app), permissions, app version, OS version, storage space, and whether the user is signed in to the right account. Record each check in the ticket so the next technician does not repeat it.

## How it works in practice

Setting up the driver phones with MDM:

```text
1. In the MDM console, create a device group "Drivers"
2. Add configuration profiles:
   - Wi-Fi: depot network, WPA2-Enterprise
   - VPN: per-app VPN for the dispatch app
   - Email: Exchange account, managed mail app
3. Add compliance policy: 6-digit passcode, encryption on, OS at least a supported version
4. Assign required apps: route app, dispatch app, authenticator
5. Enroll each phone (corporate enrollment), confirm it shows as compliant
6. Test: mail on mobile data, VPN to dispatch, hotspot to tablet with WPA2 password
```

For the driver with email only at the depot, the fix is in **Settings > Mobile data** (iPhone: Settings > Cellular): the mail app had mobile data turned off. For "SOS only", reseat the SIM, check the eSIM profile and confirm with the carrier that the line is active.

On Android, the hotspot is under **Settings > Network & internet > Hotspot & tethering**. On iPhone it is **Settings > Personal Hotspot**.

## Common pitfalls

- **Leaving hotspot passwords weak or open.** Anyone nearby can use the data and reach connected devices.
- **Forgetting per-app mobile data settings.** Apps that work only on Wi-Fi usually have mobile data blocked.
- **Enabling data roaming by default.** It can create large bills.
- **Full wipe on a personal device.** Use selective wipe for BYOD so you do not erase personal photos.
- **Wrong APN after a carrier change.** Voice works, data does not.

## Exam focus

- Configure cellular data, roaming, airplane mode, hotspot and tethering.
- Explain synchronization of mail, calendars and contacts and fix common sync failures.
- Describe what MDM does: enrollment, profiles, compliance, remote lock and wipe.
- Compare corporate-owned and BYOD management choices.
- Configure location services and app permissions for business apps.

## Summary

- SIM or eSIM connects phones to 4G or 5G; APN settings control data access.
- Hotspot, USB and Bluetooth tethering share mobile data with different trade-offs.
- Sync failures usually come from account, network or permission problems.
- MDM pushes profiles, enforces policy and can lock or wipe lost devices.
- Use selective wipe for personal devices.
