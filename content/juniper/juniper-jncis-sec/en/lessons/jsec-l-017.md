---
id: jsec-l-017
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-atp-1
lang: en
title: Selecting file types for ATP Cloud inspection
summary: Build file inspection profiles that match an organization's download risk and understand which file categories
  are available.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-user-guide/topics/concept/atp-cloud-device-profile-overview.html
  title: File Inspection Profiles Overview (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - "limited to only the executable file category"

- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-user-guide/topics/concept/atp-cloud-limit-file-scanning.html
  title: File Scanning Limits (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - "This limit applies to all files and protocols such as HTTP, IMAP and SMTP"
  - "When the limit is reached, the file submission process is paused"

review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional health network permits staff to download reports, installers, and scripts through an SRX perimeter firewall. An audit finds that its profile scans executables but excludes Java packages and scripts used by the operations team. The security lead asks you to map file extensions to ATP Cloud categories, then decide which profile is appropriate for the licensed service.
:::

## What you need to know

### Categories describe file families

Juniper ATP Cloud file inspection profiles group extensions into named categories. The profile gives administrators a way to specify what content the firewall submits for cloud inspection. The documented categories include Archive, Configuration, Document, Executable, ELF, Java, Library, Mobile, OS package, PDF, Rich Application, and Script. Categories are operational groupings, not verdicts. A file classified as an executable is not thereby malicious, and a document is not thereby safe.

The listed extensions are useful when reviewing a request. Archive includes `.zip`, `.rar`, `.tar`, and `.gzip`. Configuration includes `.inf`, `.ini`, `.lnk`, `.reg`, and `.plist`. The Document group includes formats such as `.doc`, `.docx`, `.html`, `.rtf`, `.txt`, `.xlsx`, and `.xml`, while PDFs are in their own PDF category. Executable includes `.bin`, `.com`, `.dat`, `.exe`, `.msi`, `.msm`, and `.mst`. Java covers `.class`, `.ear`, `.jar`, and `.war`. Library includes examples such as `.dll`, `.so`, `.ko`, and `.ocx`. Script includes `.bat`, `.js`, `.pl`, `.ps1`, `.py`, `.sh`, `.tcl`, and `.vbs`.

This grouping matters because the organization's risk may concentrate in a few file families. A software team may need executables, Java packages, and libraries inspected. A records team may care more about PDFs and office documents. The profile lets administrators select categories at the policy level rather than maintain a list of every extension in each firewall rule.

### Profile scope and service model

A profile can be associated with an eligible SRX firewall's advanced anti-malware policy. The firewall uses it to determine which file types are sent to the cloud. The administrator guide describes file inspection in download flows from server to client. Do not assume the same inspection path applies to uploads or every protocol direction.

Juniper documentation notes that the free or basic model is limited to the Executable category. That limitation changes the response to a request for broad document or script coverage. Confirm the licensed feature set before you design a profile around additional categories. Do not promise that adding a category in the portal enables it under a more limited service model.

A file profile also has size and scanning behavior choices. Juniper documents the option to set a maximum file size per category. Files outside that maximum are automatically downloaded to the client system rather than sent for inspection. This is a coverage boundary, not a clean verdict. If a team raises the maximum size, it should consider service capacity and the file submission limit for the device and license.

### Throughput limits affect coverage

The file scanning limits page states that device and license type determine the maximum daily submissions. The limit covers files and protocols such as HTTP, IMAP, and SMTP. When the threshold is reached, file submission pauses. A profile that selects many categories does not eliminate this daily cap. Operations teams should monitor submission behavior and avoid treating the configured profile as proof that every matching object was analyzed.

The limits use a sliding 24-hour time frame. This means the counter is not simply a calendar-day allowance that resets at midnight. When planning a change, check the device model and license against Juniper's current table. Avoid copying a number from another SRX model or assuming that a cluster's allowance is a shared pool unless documentation for that deployment says so.

### Category selection is a risk decision

Choose categories by combining threat exposure, business need, and the behavior of the application. An installer distribution point has a strong reason to inspect executable and OS package files. A scripting repository may make Script and Archive important. A user portal that serves invoices may need PDF and Document coverage. Include only categories that have a clear operational purpose, then validate that the associated license and policy support the intended inspection.

Do not infer file type from a filename alone. The extension list is how the profile describes categories, but an administrator should still investigate unexpected results with the file signature, source URL, and analysis record. If a download does not appear in the expected category, compare its actual format and transfer path with the supported documentation. A renamed file can create a mismatch between a ticket's description and what the inspection system processes.

### Comparison

| Category group | Examples | Typical review concern |
|---|---|---|
| Executable and OS package | `.exe`, `.msi`, `.deb`, `.dmg` | Software delivery and installation risk |
| Document and PDF | `.docx`, `.xlsx`, `.pdf`, `.mbox` | User supplied or externally sourced content |
| Java, library, and ELF | `.jar`, `.war`, `.so`, ELF files | Runtime components and executable code |
| Script and configuration | `.ps1`, `.py`, `.sh`, `.reg`, `.plist` | Automation, startup behavior, and configuration changes |
| Archive and mobile | `.zip`, `.tar`, `.apk`, `.ipa` | Nested or packaged payloads |

## How it works in practice

A change ticket asks to cover staff downloads of scripts, archives, and installers. First inventory the actual file formats in the service logs and ask the application owner which flows must be covered. Then compare those formats with the profile category table. In this example, the requirement maps to Script, Archive, Executable, and OS package. If Java-based installers are part of the workflow, include Java as a separate category rather than assuming it is covered by Executable.

Next confirm the service model. If the account is using the free or basic model, the documented category limit means this design cannot provide the requested multi-category selection. Escalate the license question before changing policy. If the appropriate license is active, create or update the profile in the ATP Cloud portal under the file inspection profile controls. Set the required categories and any documented size limits, then associate the profile with the appropriate advanced anti-malware policy on the SRX.

A Junos configuration can refer to an existing cloud profile by name. The exact policy syntax and supported protocol settings depend on the platform and release, so use the current Juniper CLI reference and the device's applicable configuration guide before entering a change. The following illustrates the relationship without inventing a complete policy stanza:

```text
set services advanced-anti-malware policy downloads http inspection-profile staff_downloads
```

The profile name in the command must match the name created in the portal. The command alone does not create the cloud profile or enroll the firewall. The device must be enrolled and communicating with ATP Cloud. Juniper's configuration overview says only firewalls listed in the management interface can send files to the cloud and receive results.

:::warning Common pitfalls
- **Treating a category as a malware verdict.** The category describes file type. Use the analysis verdict and policy threshold to determine enforcement.
- **Assuming the free or basic model scans every category.** Juniper documents a restriction to Executable for those models. Verify entitlement before designing broad coverage.
- **Confusing Document and PDF.** PDFs have a separate category. Select both when the use case requires each family.
- **Assuming an oversized file was scanned.** Juniper says a file outside the category maximum is downloaded to the client. Treat it as outside inspection coverage.
- **Ignoring the daily cap.** A profile does not override device and license submission limits. Monitor whether submissions pause.
- **Using extension names as a complete forensic conclusion.** Validate the observed file, transfer direction, and source when behavior differs from expectation.
:::

:::exam-lens Exam focus
- Recognize examples of extensions in Archive, Executable, Java, PDF, and Script categories.
- Explain what a file inspection profile controls on an SRX firewall.
- Distinguish category selection from a file's threat verdict.
- Identify the free or basic model's documented category restriction.
- Account for file-size and daily submission limits when evaluating coverage.
:::

```oca-lab
{
  "id": "jncis-sec-017-file-limit-branch",
  "type": "branch",
  "title": "Handle a file inspection limit",
  "prompt": "Resolve a stalled file submission using category and service-limit evidence.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "A branch profile is limited to executable inspection. A manager reports that a document was not submitted for analysis. What should the administrator establish first?",
      "choices": [
        {
          "label": "Check the configured file categories and supported profile scope, then confirm the document type is included before diagnosing submission failure.",
          "verdict": "best",
          "next": "limit",
          "outcome": "Coverage is separated from a transport or service fault",
          "explain": "The existing profile is documented as executable-only. A document outside that scope would not be submitted through this profile, regardless of cloud reachability."
        },
        {
          "label": "Assume the cloud service is unavailable because the document did not appear in the analysis history.",
          "verdict": "avoid",
          "outcome": "A scope limitation is mistaken for service disruption",
          "explain": "Absence from history is not enough to establish an outage. Confirm that the category is selected and supported before interpreting a missing submission as a delivery fault."
        }
      ]
    },
    "limit": {
      "prompt": "The file is an included executable, but the service reports that the submission limit has been reached and pauses submissions. What is the appropriate operational response?",
      "choices": [
        {
          "label": "Repeatedly resubmit the same file from several protocols to force it into the analysis queue.",
          "verdict": "avoid",
          "outcome": "Retries add load while the service is explicitly paused",
          "explain": "The service has paused file submission after reaching its limit. Repeated attempts do not restore capacity and make the evidence harder to interpret. Follow the documented operational recovery path."
        },
        {
          "label": "Record the paused state, inspect aggregate submission volume across the documented protocols, and coordinate service-limit recovery before retesting an authorized sample.",
          "verdict": "best",
          "outcome": "The shared limit is investigated without masking the condition",
          "explain": "The documented limit applies across files and protocols, and reaching it pauses submission. Review overall volume and service status rather than treating one endpoint as the sole cause."
        }
      ]
    }
  }
}
```

:::predict A branch has a working file-inspection profile for executable downloads. A request asks to add document categories, but the current profile is limited to the executable category. Is the profile evidence enough to conclude that all requested types are inspected?
No. The documented profile scope is limited to the executable file category, so its successful operation does not establish inspection of documents. Check the supported categories and the specific profile configuration before promising broader coverage. Record the gap for a reviewed configuration decision and validate the resulting behavior using authorized test files and service status.
:::

## Summary

- ATP Cloud profiles group supported extensions into file categories for inspection.
- The profile is used with an eligible SRX advanced anti-malware policy.
- Juniper documents the free or basic model as limited to Executable files.
- Oversized files and exhausted daily limits can leave files outside cloud inspection.
- Validate license, direction, category, size, and submission state when troubleshooting.
