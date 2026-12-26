---
id: aplus-l-2-1.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.1]
lang: en
title: "Windows editions: Home, Pro, Enterprise and Education compared"
summary: "What separates Windows 10 and 11 editions, which features need Pro or Enterprise (domain join, BitLocker, Group Policy, Remote Desktop host, Hyper-V), and how to plan upgrades and licensing for a business."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/whats-new/windows-11-requirements
    title: "Windows 11 requirements (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows 11"]
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/data-protection/bitlocker/
    title: "BitLocker overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["bitlocker"]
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
A small insurance broker bought five laptops from a retail store to save money. On setup day, the IT contractor cannot join them to the company domain, cannot turn on BitLocker from the usual menu, and cannot connect to them with Remote Desktop. All five run Windows 11 Home. The owner asks why "Windows is Windows" does not apply, and what it will cost to fix. This lesson explains the editions and how to choose.
:::

## What you need to know

### The main editions

- **Home**: for consumers. Includes the core desktop, Microsoft Defender, Windows Hello and device encryption on supported hardware. No domain join, no Group Policy editor, no BitLocker management, cannot host Remote Desktop.
- **Pro**: for small businesses and power users. Adds domain join and Microsoft Entra ID join, **BitLocker** with management options, **Group Policy** editor, **Remote Desktop host**, **Hyper-V**, Windows Sandbox and support for management tools.
- **Pro for Workstations**: Pro plus features for high-end hardware, such as support for more CPUs and memory, and the ReFS file system.
- **Enterprise**: for organizations with volume licensing. Adds advanced security and management features, such as more control over updates and application control, and long-term servicing options.
- **Education**: similar to Enterprise, licensed for schools.

### Feature comparison

| Feature | Home | Pro | Enterprise / Education |
|---|---|---|---|
| Join an Active Directory domain | No | Yes | Yes |
| Group Policy Editor (gpedit.msc) | No | Yes | Yes |
| BitLocker drive encryption (full management) | No (device encryption only on supported hardware) | Yes | Yes |
| Remote Desktop host (accept connections) | No | Yes | Yes |
| Hyper-V | No | Yes | Yes |
| Windows Sandbox | No | Yes | Yes |
| Advanced update and app control policies | Limited | Some | Full |

All editions can act as a Remote Desktop **client** (connect to other PCs). Only Pro and above can be the **host**.

### 32-bit and 64-bit

Windows 11 is 64-bit only. Windows 10 had 32-bit versions, which can use only about 4 GB of RAM. Upgrade paths from 32-bit to 64-bit require a clean install.

### Upgrade paths

- **Home to Pro**: an in-place upgrade by entering a Pro product key or buying the upgrade in **Settings > System > Activation**. No reinstall needed, and apps and data stay.
- **Windows 10 to Windows 11**: in-place upgrade if the hardware meets the requirements (TPM 2.0, UEFI with Secure Boot capable, supported CPU, 4 GB RAM, 64 GB storage).
- **Pro to Enterprise**: through volume licensing or subscription activation.

### Licensing

Windows licenses come as **retail** (transferable to another PC), **OEM** (tied to the device it shipped with) and **volume** licensing for organizations. Businesses should keep proof of licenses. Unlicensed copies show activation warnings and limit personalization.

### Feature updates and servicing

Windows receives monthly quality (security) updates and periodic feature updates. Each version has an end-of-servicing date. Running a version past its end of support means no security updates.

### Checking edition and version quickly

On any PC, run `winver` for a dialog with the edition, version and build, or open **Settings > System > About**. The build number tells you which feature update is installed, and Microsoft publishes the servicing timeline for each version. For many PCs, a management tool or a short PowerShell script that collects `Get-ComputerInfo` output saves hours of walking from desk to desk.

## How it works in practice

For the broker's five laptops:

```text
1. Check edition: Settings > System > About -> "Windows 11 Home"
   or: winver
2. Buy Windows 11 Pro upgrade licenses (or use volume licensing)
3. Settings > System > Activation > Change product key -> enter Pro key
4. Restart; confirm "Windows 11 Pro" in Settings > System > About
5. Join the domain: Settings > Accounts > Access work or school > Connect,
   or System Properties (sysdm.cpl) > Computer Name > Change
6. Enable BitLocker; store recovery keys in the directory
7. Enable Remote Desktop for IT support where policy allows
```

Check the edition from PowerShell:

```text
PS> Get-ComputerInfo | Select WindowsProductName, WindowsVersion, OsArchitecture
WindowsProductName  WindowsVersion  OsArchitecture
Windows 11 Pro      2009            64-bit
```

Add a note to the purchasing process: business PCs must come with Pro or be bought through a business channel.

### Choosing an edition for different users

| User | Suitable edition | Reason |
|---|---|---|
| Home user, family PC | Home | Simple, lower cost |
| Small business staff in a domain | Pro | Domain join, BitLocker, Group Policy |
| Large organization | Enterprise | Advanced security and management |
| School or university | Education | Enterprise-level features for education |
| Engineering workstation with many cores | Pro for Workstations | Hardware and file system support |

When you take over a new client, inventory the edition and version of every PC. Mixed editions are a common hidden cost: Home devices cannot be managed the same way as the rest and often slip outside backup and security policies.

Finally, plan upgrades before end of support, not after. Make a list of PCs whose hardware cannot run the next supported version, budget for their replacement, and agree a date with the business. Mixed fleets of supported and unsupported PCs are harder to secure and to support, and auditors and cyber insurers increasingly ask for evidence that all endpoints receive security updates.

Keep that replacement list in the asset system and review it with the owner every quarter until it is empty.

### Worked example: resolve the five-laptop edition gap

The broker's request has three separate requirements: join the company domain, use BitLocker management, and accept Remote Desktop support. Confirm each requirement before quoting an upgrade. Start by recording the edition and version from Settings > System > About or `winver` for all five devices. The starting edition is Windows 11 Home on each laptop. The evidence matters because a support request that only needs an outbound Remote Desktop client would not, by itself, require the device to host Remote Desktop. Here the broker explicitly needs domain join, BitLocker management and inbound support, which match the Pro features listed above.

Next, check the procurement record. A product key is not a substitute for proof of the license channel, and an OEM license is tied to the device it shipped with. Ask the owner or reseller to confirm the upgrade license and retain the receipt or volume licensing record with the asset. Do not promise Enterprise features or volume rights from a retail Pro key. If the broker needs Enterprise-level controls, confirm the applicable organizational licensing path before planning that change. For this five-device case, the stated need is met by Pro, so the support plan is to purchase five eligible Pro upgrades and retain evidence for each device.

Use one laptop as the pilot. Record its current edition, user, asset tag and important business data. Apply the Pro key through Settings > System > Activation > Change product key, restart, and verify Windows 11 Pro in Settings > System > About. Then validate domain join, the approved BitLocker configuration and the permitted Remote Desktop host setting. Keep recovery keys in the directory as the operating procedure requires. Only after the owner accepts the pilot should the same documented sequence be scheduled for the other four laptops. If activation or a required feature fails, stop and compare the license record, edition and device policy instead of repeating the same key entry across the fleet.

For handover, update the asset record with the previous and current edition, license evidence, date, technician and test result. Include whether the device can host Remote Desktop, not just whether the client can connect out. Keep the output of `winver` or the About page as evidence, but do not place a product key or BitLocker recovery key in an ordinary ticket. The owner can then see the cost, the five-device rollout status and which endpoint still needs action.

:::predict The pilot now shows Windows 11 Pro, but the technician has not tested domain join or Remote Desktop host access. What evidence is still missing before the owner can approve the remaining four upgrades?
Record successful domain join and an approved inbound Remote Desktop host test, plus the required BitLocker management check and the license evidence for the pilot. The edition label alone does not prove those operating requirements were completed.
:::

```oca-lab
{
  "id": "aplus-l-2-1-1-edition-decision",
  "type": "branch",
  "title": "Choose the edition from the ticket evidence",
  "prompt": "Select the edition and next check that fit the user's stated requirements.",
  "trademark": "Windows is a trademark of Microsoft Corporation. OpenCert Academy is independent of Microsoft.",
  "start": "requirements",
  "nodes": {
    "requirements": {
      "prompt": "A business laptop must join the company domain, be managed with BitLocker, and accept Remote Desktop support. It currently runs Windows 11 Home. What should the technician recommend?",
      "choices": [
        {"label": "Plan an eligible in-place upgrade to Windows 11 Pro, verify the license record, then test each required feature on a pilot.", "verdict": "best", "outcome": "The recommendation matches the listed Pro capabilities and includes an evidence check.", "explain": "The lesson identifies domain join, BitLocker management and Remote Desktop host as Pro features. Confirm the upgrade license and test the pilot before scheduling the remaining devices."},
        {"label": "Leave Home installed because every Windows edition can host Remote Desktop.", "verdict": "avoid", "outcome": "The selected edition does not meet the stated host requirement.", "explain": "Home can act as a Remote Desktop client but cannot accept host connections. It also lacks the listed domain join and full BitLocker management features."},
        {"label": "Buy Enterprise immediately without checking the organization's licensing path.", "verdict": "avoid", "outcome": "The recommendation skips the required licensing evidence.", "explain": "Enterprise uses an organizational licensing path. Confirm that path and the actual feature requirement before quoting an edition."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Buying consumer PCs with Home for a business domain.** They cannot join and need an upgrade.
- **Confusing Remote Desktop client and host.** Home can connect out, not accept connections.
- **Upgrading 32-bit to 64-bit in place.** It requires a clean install.
- **Ignoring end-of-support dates.** Unsupported versions get no security patches.
- **Losing license records.** Keep proof of purchase and keys in a secure system.
:::

:::exam-lens Exam focus
- Identify which features belong to Home, Pro, Pro for Workstations, Enterprise and Education.
- Choose an edition for a business scenario (domain join, BitLocker, Group Policy, RDP host).
- Explain upgrade paths and licensing types (retail, OEM, volume).
- Know the 32-bit versus 64-bit limits and Windows 11 requirements.
:::

## Summary

- Home lacks domain join, Group Policy, full BitLocker and RDP host.
- Pro is the minimum for most businesses.
- Home to Pro is an in-place key upgrade.
- Windows 11 requires 64-bit, TPM 2.0 and UEFI Secure Boot capability.
- Track licenses and end-of-support dates.
