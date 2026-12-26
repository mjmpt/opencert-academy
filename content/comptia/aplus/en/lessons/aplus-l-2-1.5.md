---
id: aplus-l-2-1.5
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.5]
lang: en
title: "Windows Settings app: the pages a technician uses"
summary: "How to use the Windows 10 and 11 Settings app for system, devices, network, personalization, apps, accounts, time and language, gaming, accessibility, privacy and security, and Windows Update, and how it maps to older tools."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/deployment/update/waas-quick-start
    title: "Windows Update quick start (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows update"]
  - url: https://learn.microsoft.com/en-us/windows/security/identity-protection/hello-for-business/
    title: "Windows Hello for Business (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows hello"]
  - url: https://learn.microsoft.com/en-us/windows/whats-new/windows-11-requirements
    title: "Windows 11 requirements (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows 11"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A new hire's Windows 11 laptop arrives with several issues on day one: the clock is an hour off, the keyboard types the wrong symbols, a large update is pending and keeps asking to restart during meetings, the camera does not work in the video app, and the user wants to sign in with her face. Every one of these is solved on a Settings page, and knowing where each setting lives saves time on every desk visit.
:::

## What you need to know

### Opening Settings

Press **Win + I**, or right-click Start and choose Settings. The search box at the top finds settings by name. Many links are also reachable with `ms-settings:` URIs, such as `ms-settings:windowsupdate`.

### Settings categories (Windows 11)

| Category | Key tasks |
|---|---|
| System | Display, sound, notifications, focus, power and battery, storage (Storage Sense), multitasking, activation, remote desktop, about |
| Bluetooth & devices | Pair devices, printers and scanners, mouse, touchpad, pen, AutoPlay, USB |
| Network & internet | Wi-Fi, Ethernet, VPN, mobile hotspot, proxy, airplane mode, advanced network settings (adapters, data usage, network reset) |
| Personalization | Background, colors, themes, lock screen, Start, taskbar |
| Apps | Installed apps, default apps, startup apps, optional features |
| Accounts | Your info, email accounts, sign-in options (PIN, Windows Hello face and fingerprint, security key), family, work or school access |
| Time & language | Date and time, time zone, language and region, keyboard layouts |
| Gaming | Game Mode, captures |
| Accessibility | Text size, magnifier, color filters, narrator, captions, keyboard and mouse options |
| Privacy & security | Windows Security, find my device, device encryption, app permissions (camera, microphone, location) |
| Windows Update | Check for updates, pause, active hours, update history, advanced options, Windows Insider |

Windows 10 groups some of these differently (for example **Update & Security** contains Windows Update and Windows Security), but the same settings exist.

### Windows Update settings

- **Active hours**: Windows avoids restarting during these hours.
- **Pause updates**: delay updates for a limited time.
- **Advanced options**: get updates for other Microsoft products, notify about restarts, delivery optimization, optional updates (including some driver updates).
- **Update history**: see installed updates and uninstall a problem update.

In organizations, update behavior is often managed by policy (Group Policy, Intune), and the page shows "Some settings are managed by your organization".

### Accounts and sign-in options

Windows Hello lets users sign in with a **PIN**, **facial recognition** (needs an IR camera) or **fingerprint**. The PIN is tied to the device, which makes it safer than reusing a password. **Access work or school** connects the device to Microsoft Entra ID or a domain-joined environment.

### Privacy permissions

Apps need permission to use the camera, microphone, location, contacts and other data. A camera that works in one app but not in another is often blocked by these settings. Some laptops also have a physical camera switch or shutter, or a function key that disables the camera.

### Default apps and optional features

**Apps > Default apps** decides which app opens each file type and link type, for example which browser opens web links or which app opens PDF files. Users often change these by accident when installing software. **System > Optional features** (Apps > Optional features in some versions) adds components such as additional fonts, language features, the OpenSSH client and server, and legacy tools. **Apps > Startup** lists apps that start at sign-in with an on and off switch. These pages, together with **Installed apps**, cover most application configuration tasks without opening Control Panel.

### Use search and page names instead of memorized paths

Settings is organized by category, but the technician's goal is to find the control, not memorize every version-specific route. Use the search box with a specific term such as **camera privacy**, **active hours**, or **keyboard layout**. Check the page title before changing the setting, because similarly named controls can affect different things. If the device is managed, a greyed-out control or a message that settings are managed is a reason to check policy, not to try a registry edit.

Windows 10 and Windows 11 arrange some pages differently. The lesson's category table uses Windows 11 labels, while Windows 10 may put related controls under **Update & Security** or use a different navigation path. When supporting both versions, record the OS version and use search rather than giving a path that only works on one build. A URI such as `ms-settings:windowsupdate` can open a known page, but confirm the page and current device state after it opens.

### Handle updates without surprising the user

Before changing Windows Update settings, ask whether the issue is a failed update, a restart at a bad time, or a request to pause maintenance. These are different tasks. Active hours can reduce inconvenient restarts, but they do not mean updates are installed at a guaranteed time. A pause is temporary and should have an owner and a review date. Optional updates can include drivers; check the device symptom and vendor guidance before installing one as a guess.

After an update, verify the installed update in Update history and test the original problem. If a recent update is suspected, collect the failure message, timing, and affected devices before uninstalling it. Removing an update can restore a symptom or reduce protection, so follow the organization's change process and document the reason. On a managed computer, update rings and policy may control what the local Settings page permits.

### Distinguish account, permission, and hardware failures

A camera that works in one application but not another points first to that application's permission or selection, not automatically to a driver failure. Check the global camera permission, the per-app setting, the correct camera device, and any physical shutter or function-key control. Test in a second approved application. Apply the same separation to microphone and location reports: the global permission, individual app permission, and physical or app-level state are separate checks.

Sign-in choices also have prerequisites. Windows Hello face sign-in needs compatible hardware such as an IR camera; a standard webcam is not enough. A PIN is a device sign-in method and should not be treated as a password to share or copy into a ticket. **Access work or school** manages the connection to organizational resources; it is not the same as adding an ordinary personal email account. Check the organization's enrollment instructions before disconnecting a work account or changing sign-in methods.

### Treat resets as changes with side effects

Storage Sense can remove temporary files and items the user may expect to keep. Review its settings and explain what will be cleaned before enabling it. For a Network reset, list the effects first: adapters are reinstalled, network components return to defaults, saved Wi-Fi networks may be removed, and VPN software can need repair or reinstall. Confirm the user has the needed network and VPN details and a way to reconnect before starting. After the reset, test the network, VPN, and affected application separately; a successful Wi-Fi connection does not prove that the corporate route or application works.

## How it works in practice

```text
1. Time off by an hour
   Settings > Time & language > Date & time: Set time zone automatically ON
   (or select the correct zone); Sync now
2. Wrong keyboard symbols
   Time & language > Language & region > Preferred languages > options:
   add the correct keyboard layout, remove the wrong one
3. Updates restarting during meetings
   Windows Update > Advanced options > Active hours: 08:00 to 18:00
   Install now and restart at lunch; check Update history afterward
4. Camera not working in the video app
   Privacy & security > Camera: Camera access ON, Let apps access your camera ON,
   video app ON; check the physical privacy shutter
5. Face sign-in
   Accounts > Sign-in options > Facial recognition (Windows Hello) > Set up
```

### Storage and Network reset

Two Settings pages solve many tickets. **System > Storage** shows what uses disk space and can turn on **Storage Sense**, which removes temporary files and old Recycle Bin items automatically, and offers cleanup recommendations. **Network & internet > Advanced network settings > Network reset** removes and reinstalls network adapters and resets networking components to defaults. It fixes stubborn connectivity problems, but it also removes VPN clients' virtual adapters and saved Wi-Fi networks, so warn the user and note the VPN may need reinstalling.

### Settings and management

On managed PCs, some pages are greyed out with a note that they are managed by the organization. That is expected; change the policy in the management tool, not on the device. When you change a setting on one PC to fix a problem, ask whether it should become a policy so every PC gets the same fix.

Confirm each fix with the user before you leave the desk, and note any settings you changed in the ticket so the device build checklist can be updated for the next new hire.

:::warning Common pitfalls
- **Searching Control Panel for settings that moved.** Use the Settings search box.
- **Pausing updates indefinitely.** Updates resume automatically after the pause, and long pauses leave PCs unpatched.
- **Forgetting app permissions** when a device works in one app but not another.
- **Running Network reset without warning.** VPN adapters and saved networks are removed.
- **Changing managed settings locally.** Policy will change them back.
:::

:::predict A video app cannot use the camera. Windows camera access is on, the camera works in the built-in Camera app, and the affected app is off in the per-app camera list. Should you reinstall the camera driver first?
No. The hardware and system-level permission already work in another approved app. Enable camera access for the affected app if organizational policy permits it, confirm the physical shutter is open, and retest. If it still fails, inspect the app's selected camera and its own permissions before changing the driver.
:::

:::exam-lens Exam focus
- Navigate the Settings categories to configure system, devices, network, personalization, apps, accounts, time and language, gaming, accessibility, privacy and security, and updates.
- Configure Windows Update options: active hours, pause, history, optional updates.
- Configure sign-in options including Windows Hello and PIN.
- Fix app permission problems for camera, microphone and location.
:::

## Summary

- Win + I opens Settings; search finds pages fast.
- Windows Update offers active hours, pause, history and uninstall.
- Accounts > Sign-in options sets up PIN, face and fingerprint.
- Privacy & security controls app access to camera, microphone and location.
- Storage Sense frees space; Network reset fixes stubborn network issues with side effects.
