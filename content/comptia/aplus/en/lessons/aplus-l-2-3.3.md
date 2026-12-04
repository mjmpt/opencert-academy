---
id: aplus-l-2-3.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-3.3]
lang: en
title: "Troubleshooting mobile OS and application issues"
summary: "How to fix mobile apps that crash or do not load, slow devices, battery drain, update failures, connectivity problems, screen rotation, AirDrop or sharing problems, and synchronization failures on iOS, iPadOS and Android."
origin: ai-draft
sources:
  - url: https://support.apple.com/guide/iphone/welcome/ios
    title: "iPhone User Guide (Apple Support)"
    checked: 2026-11-24
    expect: ["iphone"]
  - url: https://support.google.com/android/answer/9059108
    title: "Share a mobile connection by hotspot or tethering on Android (Google)"
    checked: 2026-11-24
    expect: ["hotspot"]
  - url: https://learn.microsoft.com/en-us/intune/intune-service/fundamentals/what-is-intune
    title: "What is Microsoft Intune (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["intune"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

On Monday, several field staff report phone problems: the timesheet app closes as soon as it opens, one iPad will not rotate, an Android phone is slow and hot, an iPhone has not synced email since Friday, and a tablet says it cannot install the latest OS update. Most mobile software problems can be solved in minutes with a standard sequence of checks.

## What you need to know

### A standard sequence

1. **Restart** the app (force close it) and then the device.
2. **Check connectivity**: Wi-Fi or mobile data, airplane mode, VPN.
3. **Check storage**: full storage causes crashes, failed updates and sync problems.
4. **Update** the app and the OS.
5. **Check permissions and settings**: background refresh, mobile data access, notifications.
6. **Clear app cache or data** (Android), or **offload and reinstall** the app (iOS).
7. **Reset network settings** for connectivity problems.
8. **Factory reset** as a last resort, after backup.

### Common problems

| Problem | Likely causes | Fixes |
|---|---|---|
| App crashes or will not load | Outdated app, OS incompatibility, corrupted cache, low storage | Update app, clear cache, reinstall, free space |
| Slow device | Low storage, many background apps, old OS, heat | Free space, restart, update, close apps |
| Battery drains quickly | Apps running in background, poor signal, bright screen, old battery | Check battery usage by app, limit background activity, check battery health |
| OS update fails | Low storage, low battery, unsupported device, poor network | Free space, charge, use Wi-Fi, check device support |
| No rotation | Rotation lock on, app does not support rotation | Control Center or quick settings toggle |
| Email not syncing | Password changed, account needs re-auth, background refresh off, mobile data blocked | Re-enter credentials, check settings, MDM profile |
| Cannot connect to Wi-Fi | Wrong password, captive portal, saved network corrupted | Forget network and rejoin, accept portal |
| Bluetooth accessory does not connect | Stale pairing, low battery | Forget device and re-pair |
| AirDrop / Nearby Share not working | Wi-Fi or Bluetooth off, visibility settings, MDM restriction | Enable radios, set visibility, check policy |
| Random reboots | Faulty app, OS bug, battery health | Update, remove recent apps, check battery |

### Android versus iOS specifics

- **Android**: Settings > Apps > [app] > Storage > **Clear cache** or **Clear storage**; **Safe mode** (long-press power off) loads without third-party apps to test whether an app causes the problem.
- **iOS and iPadOS**: Settings > General > iPhone Storage > [app] > **Offload App** (keeps data) or **Delete App**; Settings > General > Transfer or Reset > **Reset Network Settings**.

### Managed devices

On MDM-managed devices, profiles control email, Wi-Fi and VPN. If a profile is missing or expired, re-sync the device with the MDM from the company portal app, or remove and re-enroll it. Compliance rules may block access if the OS is out of date.

### Escalation to the vendor

When an app fails for every user after an update, the problem is usually in the app or its back-end service, not the devices. Check the vendor's status page and release notes, collect the app version, OS version and the exact error, and open a vendor case. In the meantime, MDM can keep the previous app version on devices or delay the update. Tell affected users about the known issue and the workaround, so they stop reinstalling the app or resetting devices.

### Backups before resets

Before any reset, confirm what is backed up. On iPhones and iPads, iCloud Backup or a computer backup covers settings and app data; on Android, Google backup covers many settings and app data. Corporate data in managed apps usually lives in the cloud service, but local files in some apps may not. Check with the user, especially for photos, notes and two-factor authenticator apps, which may need to be moved to the new device first.

## How it works in practice

```text
Timesheet app crashes (Android):
  - App updated to v5 on Saturday; needs Android 13; phone runs Android 12 with no update
  - Short term: vendor provides previous version via MDM; long term: replace phone

iPad will not rotate:
  - Control Center: Rotation Lock on -> off; test in Photos

Android phone slow and hot:
  - Storage 98% full; Battery usage: a game uses 40% in background
  - Remove the game (not allowed by policy), free space, restart -> normal

iPhone email not syncing:
  - Settings shows "Account error: password required" after password change on Friday
  - Enter new password; email syncs; check other apps that use the same account

Tablet cannot install update:
  - 1.2 GB free; update needs 6 GB; offload unused apps and old videos; charge to 50%; retry on Wi-Fi
```

### Collecting information first

Ask users the same short questions: when did it start, what changed (updates, new apps, password change), does it happen on Wi-Fi and on mobile data, and does it affect only one app? Check the MDM console for the device's OS version, compliance state and last check-in. Many tickets are solved by the answer to "what changed", such as a password change on Friday, before you touch the device.

Close each ticket with the cause, not only the fix. A note such as "storage full, offloaded videos" helps spot patterns, for example devices with too little storage for the apps the team now uses.

Review those patterns monthly with the team lead, and feed them into the next device purchase decision.

Small notes like these, collected over months, turn into reliable evidence for budget requests and policy changes.

## Common pitfalls

- **Factory reset first.** Try the less disruptive steps first and back up before any reset.
- **Ignoring storage.** Full storage causes many crashes and update failures.
- **Clearing app storage instead of cache** on Android, which deletes local data.
- **Forgetting password changes** when email stops syncing.
- **Blocking OS updates** for long periods, leading to app incompatibility.

## Exam focus

- Troubleshoot apps that crash or do not load, slow performance, battery drain, update failures, rotation, connectivity and sync problems.
- Apply standard steps: restart, update, permissions, storage, cache, reinstall, network reset, factory reset.
- Know Android and iOS differences, and MDM profile effects.

## Summary

- Restart, check connectivity, storage and updates first.
- Clear cache (Android) or offload app (iOS) before reinstalling.
- Password changes break email sync until re-entered.
- Rotation lock causes most "screen does not rotate" tickets.
- Factory reset is the last step, after backup.
