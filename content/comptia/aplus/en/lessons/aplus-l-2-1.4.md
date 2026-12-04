---
id: aplus-l-2-1.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.4]
lang: en
title: "Control Panel utilities in Windows 10 and 11"
summary: "Which Control Panel applets are still used and why: Internet Options, Devices and Printers, Programs and Features, Network and Sharing Center, System, Windows Defender Firewall, Mail, Sound, User Accounts, Device Manager, Indexing Options, Administrative Tools, File Explorer Options, Power Options, Ease of Access."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/network-security/windows-firewall/
    title: "Windows Firewall overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows firewall"]
  - url: https://learn.microsoft.com/en-us/windows-server/storage/file-server/file-server-smb-overview
    title: "SMB overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["smb"]
  - url: https://www.comptia.org/en-us/certifications/a/core-2-v15/
    title: "CompTIA A+ Core 2 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1202"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A help desk technician gets four requests in one hour: a user wants hidden file extensions shown so she can spot a suspicious ".pdf.exe" attachment, another's laptop goes to sleep during long presentations, a third needs an old accounting add-in uninstalled, and a fourth reports that search no longer finds emails. Microsoft keeps moving settings into the Settings app, but many of these tasks are still quickest, or only possible, in **Control Panel**.

## What you need to know

### Opening Control Panel

Type `control` in Run (Win + R) or search for Control Panel. Switch **View by** to **Large icons** to see all applets. Many applets also have direct commands, such as `appwiz.cpl`, `ncpa.cpl` and `powercfg.cpl`.

### Applets and their use

| Applet | Command | Common tasks |
|---|---|---|
| Internet Options | `inetcpl.cpl` | Proxy settings, security zones, clearing cached data, certificates used by some apps |
| Devices and Printers | `control printers` | Add printers, set default printer, printer properties |
| Programs and Features | `appwiz.cpl` | Uninstall or repair programs, turn Windows features on or off |
| Network and Sharing Center | `control /name Microsoft.NetworkAndSharingCenter` | Network profile view, adapter settings, sharing options |
| Network Connections | `ncpa.cpl` | Adapter properties, static IP, disable/enable adapters |
| System | `sysdm.cpl` (System Properties) | Computer name, domain join, remote settings, performance, environment variables |
| Windows Defender Firewall | `firewall.cpl` | Allow apps, advanced rules |
| Mail | (Mail applet) | Outlook profiles |
| Sound | `mmsys.cpl` | Playback and recording devices, defaults |
| User Accounts | `control userpasswords2` or `netplwiz` | Local accounts, auto sign-in settings |
| Device Manager | `devmgmt.msc` | Drivers and devices |
| Indexing Options | `control srchadmin.dll` | Locations indexed, rebuild index |
| Administrative Tools | (Windows Tools) | Shortcuts to MMC tools |
| File Explorer Options | `control folders` | Show hidden files, file extensions, privacy settings |
| Power Options | `powercfg.cpl` | Power plans, sleep, lid close action, hibernate |
| Ease of Access / Accessibility | `control access.cpl` | Narrator, magnifier, high contrast, keyboard options |

### File Explorer Options

On the **View** tab: show **hidden files, folders and drives**, and clear **Hide extensions for known file types**. Showing extensions helps users spot dangerous double extensions. Showing protected operating system files is rarely needed and should be turned back off.

### Power Options

Power plans (Balanced, Power saver, High performance on some devices) set when the display turns off and when the PC sleeps. Advanced settings include **lid close action**, **USB selective suspend**, **hard disk turn-off time**, and the **power button** action. **Hibernate** saves memory to disk and powers off completely; **sleep** keeps memory powered; **Fast Startup** is a hybrid of shutdown and hibernate that can prevent some changes from applying until a full restart.

### Indexing Options

The search index covers selected locations and content such as email. If search results are missing, check the indexed locations and use **Advanced > Rebuild**. Rebuilding takes time and uses resources.

### Programs and Features

Uninstall and repair desktop programs. **Turn Windows features on or off** enables components such as Hyper-V, Windows Sandbox, SMB 1.0 (legacy, insecure; keep it off), .NET Framework versions and the Telnet client.

### System Properties in detail

`sysdm.cpl` opens **System Properties**, which a technician uses often. The **Computer Name** tab renames the PC and joins a domain or workgroup. **Hardware** links to Device Manager and device installation settings. **Advanced** holds **Performance** options (visual effects and virtual memory size), **User Profiles** (copy or delete profiles), **Startup and Recovery** (default OS, automatic restart on failure, memory dump settings) and **Environment Variables** such as PATH and TEMP. **System Protection** turns on restore points per drive and creates or uses them. **Remote** enables Remote Assistance and Remote Desktop and sets which users may connect. Knowing these tabs answers many "where do I change that" questions quickly.

## How it works in practice

```text
Request 1: show file extensions
  control folders > View > clear "Hide extensions for known file types" > OK
  Show the user that the attachment is "invoice.pdf.exe" -> report as phishing

Request 2: laptop sleeps during presentations
  powercfg.cpl > Change plan settings > Put the computer to sleep: Never (plugged in)
  Advanced: Lid close action (plugged in): Do nothing
  Alternatively, use Presentation settings where available

Request 3: remove old add-in
  appwiz.cpl > select "Ledger Add-in 2016" > Uninstall
  Check Outlook/Excel add-ins afterward; restart the app

Request 4: search does not find emails
  Indexing Options > Modify: Outlook is checked > Advanced > Rebuild
  Tell the user results will be incomplete for a while during indexing
```

From the command line, power settings can also be checked:

```text
C:\> powercfg /list
Power Scheme GUID: 381b4222-...  (Balanced) *
C:\> powercfg /a
The following sleep states are available on this system:
    Standby (S0 Low Power Idle) Network Connected
    Hibernate
```

### Control Panel versus Settings

Many tasks exist in both places. The Settings app is the long-term home, and some Control Panel applets now open the matching Settings page. When a guide or exam question names an applet, know where it lives in both. On managed PCs, some applets may be hidden or locked by policy, which is expected.

Write each change into the ticket with the applet name and the old and new values, so the user or the next technician can undo it if it causes a side effect later.

## Common pitfalls

- **Leaving hidden and protected system files visible.** Users may delete or move them.
- **Enabling SMB 1.0** to fix an old device. It is insecure; replace or update the device.
- **Rebuilding the index during the user's busiest hour.** Schedule it or warn the user.
- **Changing the High performance plan on laptops** without considering battery life and heat.
- **Uninstalling programs without checking dependencies** such as add-ins used by other teams.

## Exam focus

- Pick the right Control Panel applet for a task.
- Configure File Explorer Options (hidden files, extensions), Power Options (sleep, hibernate, lid, USB suspend, Fast Startup) and Indexing Options.
- Use Programs and Features to uninstall programs and turn Windows features on or off.
- Use Internet Options, Network and Sharing Center, Sound, Mail, User Accounts and Ease of Access.

## Summary

- Control Panel still holds many detailed settings; use Large icons view.
- File Explorer Options shows extensions and hidden files.
- Power Options controls sleep, hibernate and lid actions.
- Programs and Features removes apps and toggles Windows features.
- Indexing Options fixes missing search results.
