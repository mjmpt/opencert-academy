---
id: aplus-l-2-1.7
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.7]
lang: en
title: "Installing and configuring applications on Windows"
summary: "How to check system requirements, choose installation sources and methods, handle 32-bit and 64-bit apps, licensing and permissions, and consider the effect of an install on the device, the network and the business."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/deployment/windows-deployment-scenarios-and-tools
    title: "Windows deployment scenarios and tools (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["deployment"]
  - url: https://learn.microsoft.com/en-us/intune/intune-service/fundamentals/what-is-intune
    title: "What is Microsoft Intune (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["intune"]
  - url: https://www.microsoft.com/en-us/licensing/default
    title: "Microsoft Licensing"
    checked: 2026-11-24
    expect: ["licensing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
The marketing team asks for a video editing suite on six laptops before a product launch next week. The vendor's page lists requirements: a 64-bit OS, 16 GB of RAM, a GPU with 4 GB of video memory, 50 GB of free disk space, and an internet connection for license activation. Two of the laptops have 8 GB of RAM, one has integrated graphics only, and the installer is a 12 GB download that six people would pull from the same office connection at once. You need to plan the install so it works and does not disrupt the office.
:::

## What you need to know

### System requirements

Before installing, compare the application's requirements with each device:

- **OS version and architecture**: 32-bit (x86) apps run on 64-bit Windows through a compatibility layer; 64-bit (x64) apps need 64-bit Windows. ARM-based Windows devices run ARM64 apps natively and emulate many x64 apps.
- **CPU**, **RAM** and **storage** (both install size and working space).
- **Graphics**: dedicated GPU, video memory and driver version for design and video apps.
- **External hardware tokens** or dongles for some licensed software.
- **Dependencies**: runtimes such as .NET or Visual C++ redistributables.

Check device details in **Settings > System > About**, Task Manager's Performance tab, or `msinfo32`.

### Installation sources

- **Microsoft Store**: managed, sandboxed for many apps, updates automatically.
- **Vendor installers**: `.exe` or `.msi` downloads from the vendor's site. Check digital signatures and download only from official sources.
- **Physical media or ISO files**: mount an ISO by double-clicking it in File Explorer.
- **Network shares** and **software distribution tools**: MDM/UEM, Configuration Manager or package managers such as `winget`.

### Installation methods

- **Interactive install**: run the installer and follow prompts.
- **Silent install**: command-line switches (for example `msiexec /i app.msi /qn`) for automation.
- **Managed deployment**: assign apps to device or user groups in the management tool; the agent installs them, reports success, and handles updates.

### Permissions and security

Most desktop installers need **administrator** rights. Standard users cannot install software that writes to Program Files or the registry machine hive, which protects the system. Use admin approval workflows, managed deployment or the Store instead of giving users admin rights. Check that the installer is signed by the vendor; unsigned or unexpected publishers are a red flag.

### Licensing

Applications use different license models: **per user**, **per device**, **concurrent** (a set number at the same time), **subscription**, and **open source** licenses with their own conditions. Track licenses and activation, and remove licenses when users leave or devices are retired.

### Impact considerations

| Area | Questions to ask |
|---|---|
| Device | Will performance drop? Disk space? Conflicts with existing apps or drivers? |
| Network | How large is the download? Will updates run at busy times? |
| Operation | Does the install need a restart or downtime? |
| Business | Is it approved, licensed and supported? Who owns it? |
| Security | Is the source trusted? What permissions and data access does it need? |

### Application compatibility options

Older applications sometimes fail on newer Windows versions. Try the vendor's current version first. If none exists, right-click the program and use **Properties > Compatibility** to run it in compatibility mode for an older Windows version, or to run it as administrator, which should be a last resort. For applications that need an old OS, consider a VM, a remote application hosted on a server, or a replacement product. Record the workaround in the knowledge base so the next technician does not repeat the research, and add the application to the list of risks to resolve at the next refresh.

### Testing before wide rollout

Install new applications and major updates on a small pilot group first: one or two users from the team that will use it most. Ask them to run their real daily tasks for a few days and report problems. A short pilot catches missing dependencies, file association changes and add-in conflicts before they reach everyone.

## How it works in practice

```text
1. Inventory the six laptops:
   PS> Get-CimInstance Win32_ComputerSystem | Select Name, TotalPhysicalMemory
   PS> Get-CimInstance Win32_VideoController | Select Name, AdapterRAM
   -> 3 meet requirements; 2 need RAM upgrades; 1 has integrated graphics only
2. Raise a change: purchase RAM for two laptops; replace or loan a laptop for the third
3. Download the installer once to the file server; verify its hash and signature
4. Deploy through the management tool to the "Marketing-Video" device group,
   outside business hours, with a restart deadline
5. Assign licenses to named users in the vendor portal
6. Test on one laptop first: open, render a sample project, check GPU use in Task Manager
7. Document: version, license count, owner (marketing manager), support contact
```

For a one-off install with `winget`:

```text
PS> winget search "video editor"
PS> winget install --id Vendor.VideoSuite --scope machine
```

### Diagnose installation and deployment failures

When an install fails, identify the stage before retrying. A download that never completes points first to source access or network capacity. An installer that starts and then reports a missing component calls for a dependency check. A permission error on a managed device should be handled through the approved deployment or admin-approval process, not by giving the user a permanent administrator account. Confirm that the package came from the vendor or the organization's distribution tool and that its signature is expected.

After deployment, verify more than the tool's success message. Check the installed version on the target device, launch the application with a standard user account, open a representative project, and confirm license activation. Review the management tool's device-level status to see which laptops failed and why. Keep a record of the package version, deployment group, restart requirement, and support owner. If a failure affects only one device, compare its OS version, available storage, RAM, graphics, and pending updates with a working pilot device before changing the package for everyone.

Treat compatibility mode as a documented exception. Test the actual business workflow, note the Windows setting used, and confirm the application owner accepts any reduced functionality. If the software needs an old operating system, use an isolated VM or an approved remote application only when the organization has a valid license and support plan. A compatibility workaround should not become an undocumented permanent dependency.

### Uninstalling and repairing

When an application misbehaves, try **Repair** or **Modify** in **Settings > Apps > Installed apps** (or Programs and Features) before reinstalling. Uninstall cleanly when an app is retired, and remove leftover licenses and shortcuts. For managed apps, uninstall from the management tool so it does not reinstall automatically.

### Reducing the network impact

Large installers and updates can saturate a branch office link. Options include downloading once to a local share, using **Delivery Optimization** so PCs share update content with each other, scheduling installs outside business hours, and using bandwidth limits in the deployment tool. Coordinate big rollouts with the network team.

Record the pilot results in the change ticket before approving the wider rollout.

```oca-lab
{
  "id": "aplus-l-2-1-7-app-rollout-branch",
  "type": "branch",
  "title": "Plan the video suite rollout",
  "prompt": "Use the device inventory and pilot evidence to choose a supported rollout path.",
  "start": "inventory",
  "nodes": {
    "inventory": {
      "prompt": "Six laptops need the video suite. Three meet the listed requirements, two need RAM upgrades, and one has integrated graphics only. What should the technician do before deploying?",
      "choices": [
        {
          "label": "Keep the three capable devices in the pilot, arrange RAM upgrades for two, and loan or replace the graphics-limited laptop before assigning the app.",
          "next": "rollout",
          "verdict": "best",
          "outcome": "Device readiness is handled before installation",
          "explain": "The published requirements do not match every device. Staging hardware changes and a suitable replacement prevents failed installs and avoids assigning the application to an unsupported laptop."
        },
        {
          "label": "Push the installer to all six laptops at once and let users find out which devices can run it.",
          "verdict": "avoid",
          "outcome": "Known requirements and network impact are ignored",
          "explain": "The inventory already identifies devices that do not meet requirements, and six large downloads can burden the office link. Use a pilot and resolve device gaps before wider deployment."
        }
      ]
    },
    "rollout": {
      "prompt": "The pilot opens and renders a sample project successfully. What is the next safe rollout step?",
      "choices": [
        {
          "label": "Verify license assignment and version, stage one signed installer on the local share, then deploy to the approved device group outside busy hours with a restart deadline.",
          "verdict": "best",
          "outcome": "The wider release is controlled and observable",
          "explain": "A successful pilot supports rollout, but license, package integrity, timing, and restart coordination still matter. The management tool can report which devices complete or fail."
        },
        {
          "label": "Ask each user to download the installer simultaneously during the workday and use a shared administrator password if prompted.",
          "verdict": "avoid",
          "outcome": "Bandwidth and account controls are weakened",
          "explain": "Simultaneous downloads can saturate the office link, and a shared admin password removes accountability. Use managed deployment and approved elevation instead."
        }
      ]
    }
  },
  "trademark": "Illustrative application deployment exercise. Windows is a trademark of Microsoft Corporation. OpenCert Academy is not affiliated with or endorsed by Microsoft or CompTIA."
}
```

:::warning Common pitfalls
- **Skipping the requirements check.** Underpowered devices lead to slow, crashing apps and new tickets.
- **Giving users permanent admin rights** to install software.
- **Downloading from unofficial mirrors.** Installers may be modified with malware.
- **Ignoring licensing.** Unlicensed installs create legal and financial risk.
- **Six simultaneous large downloads** over a small office link during working hours.
- **Installing a 32-bit build when a 64-bit build is needed** for memory-heavy work.
:::

:::predict A signed application installs on a pilot laptop but fails for a standard user because the installer needs to write to Program Files. The other pilot checks passed. Should you make that user a local administrator permanently?
No. Use the approved admin-approval workflow or deploy the application through the managed tool with the required permissions. Then test launch, license activation, and the user's real task under a standard account. Record the deployment result and remove any temporary elevation. Permanent administrator rights exceed what this install requires and weaken the device's security boundary.
:::

:::exam-lens Exam focus
- Check system requirements: OS, 32/64-bit, CPU, RAM, storage, graphics, dongles.
- Choose installation sources and methods, including ISO mounting and managed deployment.
- Consider permissions, licensing and security of installers.
- Assess impact on the device, network, operations and business.
:::

## Summary

- Check requirements on every target device before installing.
- Use trusted, signed sources; mount ISOs or deploy through management tools.
- Avoid giving users admin rights; use managed installs.
- Track licenses and owners.
- Plan downloads and restarts to limit network and business impact.
