---
id: sscp-l-7.3
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-7.3]
lang: en
title: "Mobile device management and administration"
summary: "Mobile fleets need enrolment, ownership models, policy baselines and lifecycle control. Container separation protects organisational data on personal devices used for work. Encryption, passcodes and remote wipe address loss, while app controls limit data leakage. Network access for mobile devices needs certificate authentication and scoped reachability. Leaver and role change processes must remove organisational access promptly."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/124/r2/final
    title: "NIST SP 800-124 Rev. 2, Guidelines for Managing Mobile Device Security (NIST)"
    checked: 2026-12-10
    expect: ["Guidelines for Managing the Security of Mobile Devices in the Enterprise"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://www.cisecurity.org/controls/v8
    title: "CIS Critical Security Controls Version 8 (CIS)"
    checked: 2026-12-10
    expect: ["CIS Critical Security Controls Version 8"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Advisers use personal phones for email, documents and client calls, while the firm has no clear line between private photos and client files. One adviser leaves to join a competitor, and nobody knows whether company documents remain on the phone or which accounts still accept sessions from it. This lesson covers mobile administration that respects ownership models: corporate devices under full control, personal devices with a managed work container, and lifecycle steps that remove organisational access cleanly at leaving.
:::

## What you need to know

### Ownership models and enrolment

Mobile administration starts by naming who owns the device and the data. Fully managed corporate devices accept the strongest controls: enrolment before issue, device encryption, passcode policy, app deployment and remote wipe of the whole device. Personal devices used for work, often called bring your own device arrangements, accept a managed container holding work email, documents and apps, while private areas stay outside organisational control. Shared devices such as warehouse scanners need kiosk profiles and shift handover procedures. Enrolment binds device certificates to users and records ownership model, which decides what administrators may inspect or erase. Unenrolled access to sensitive systems should fail closed. Exam stems signal ownership with personal phones and client data. Respect the container boundary on personal devices, require enrolment for corporate data, and never pretend a private phone is fully managed by policy wording alone.

### Policy baselines and container protection

Managed baselines address the threats mobile devices actually face. Device encryption and strong passcodes protect lost hardware. Operating system and app update enforcement closes known flaws while exceptions are dated. Jailbreak or root detection restricts compromised devices from sensitive access. Work containers separate corporate documents and credentials, block copying to personal apps where policy requires, apply per app VPN for scoped network reach, and wipe only the container at leaving or compromise. Application vetting controls which business apps may handle data, and unmanaged app sharing paths are blocked for regulated content. Location services need purpose limits and privacy notice honesty. Exam answers should pair device health checks with container duties. A passcode rule on an unmanaged personal phone protects little, while a managed container with health based access protects the data the firm actually owns.

### Authentication and network reach

Mobile access should authenticate the user, the device certificate and the app session together. Modern identity providers issue short lived tokens conditioned on device compliance, adding phishing resistant factors for sensitive actions. Per app VPN tunnels carry only managed application traffic into scoped networks, instead of extending the office LAN to a phone on public wireless. Conditional access can step up challenges or deny when patch age, jailbreak state or encryption checks fail. Lost device procedures revoke tokens and certificates faster than wiping hardware that may be offline. Help desk reset paths for mobile enrolment need the same identity proofing rigour as desktop resets. Exam stems about phones reaching finance systems from coffee shop wireless point to overbroad network trust. Scope mobile reachability by application, verify device health continuously, and revoke sessions at compromise or leaving.

### Lifecycle, privacy limits and retirement

Mobile fleets change daily through replacements, role moves and departures. Joiners enrol before sensitive access, movers keep only the containers and apps their new role needs, and leavers lose container data, certificates and sessions on the leaving date with confirmation recorded. Repairs and replacements transfer enrolment carefully so factory reset devices do not rejoin as unknown hardware. Privacy limits are operational controls, not courtesies: personal device management must state what inventory and location data administrators can see, especially under employment law and works council rules in some jurisdictions. Retirement of corporate devices removes enrolment, accounts and data with sanitisation evidence before resale or disposal. Exam answers should sequence enrolment, health based access, container wipe on leaving for personal devices, and full wipe plus sanitisation for corporate retirement. Ownership honesty makes those steps lawful and effective.

## How it works in practice

The advisory firm separates corporate and personal models. The extract below shows enrolment records and leaver actions for personal devices.

```text
Mobile enrolment extract, advisory firm
Ownership models in use:
  Corporate tablets for advisers on client sites, fully managed profile
  Personal phones for email and calendar, managed work container only
Baseline checks before sensitive access:
  Device encryption on, passcode present, operating system within support window
  Jailbreak check passed, managed apps only for client documents
  Device certificate valid and bound to the enrolled user
Leaver actions for personal phones:
  Work container wiped, certificates revoked, sessions ended, confirmation logged
  Private photos and personal accounts untouched by design
  Help desk confirms no client documents remain outside the container in managed apps
```

Ownership clarity made every later control possible. Corporate tablets accepted full management, personal phones accepted container duties with private areas respected, and leaver handling wiped firm data without touching personal content. Health based access tied tokens to encryption, patch state and jailbreak checks instead of trusting enrolment day forever. For the exam, name the ownership model first, then apply container, authentication and lifecycle duties that model permits. Policies written for corporate hardware fail on personal devices, and vice versa. Data protection follows the container and certificates, not intentions. Help desk scripts should follow the same ownership logic during support calls. Advisers on personal devices receive container fixes and enrolment help, never instructions that require surrendering the private side of the phone. Advisers on corporate tablets receive full device support including updates and remote diagnostics within the stated policy. Recording which model produced each ticket surge helps management improve enrolment guidance where failures cluster. Support quality and privacy honesty reinforce each other when scripts respect the boundary from the first question.

### Comparison

| Ownership model | Administrator reach | Leaver action |
| --- | --- | --- |
| Fully managed corporate | Whole device policy, apps and wipe | Full wipe, account removal and sanitisation record |
| Personal with work container | Managed apps and container data only | Container wipe with private areas untouched |
| Shared operational device | Kiosk profile and role based apps | Session end, data clear and handover check |
| Unmanaged personal | No organisational controls | No sensitive access, remove accounts manually at leaving |
| Lost corporate device | Remote lock and wipe when reachable | Revoke certificates and sessions immediately regardless |

Match control strength to ownership honestly. Container wipe protects firm data on personal phones, while corporate retirement needs full sanitisation evidence.

:::predict An employee reports a lost personal phone enrolled for work email. The management console shows a separate work profile and the device is offline. Can the team report that all work data has been removed?
Follow the approved lost-device procedure to revoke work access and request the permitted management action. Record its pending status until confirmation arrives. A queued command provides no evidence of delivery. Respect the scope of the personal-device agreement and distinguish server-side access revocation from data removal on the phone.
:::

:::warning Common pitfalls
- Demanding full device wipe rights over personal phones the firm does not own.
- Letting unenrolled personal devices reach sensitive systems on trust and passwords.
- Checking device health only at enrolment while patches and jailbreaks drift later.
- Leaving containers, certificates and sessions active after an adviser leaves.
- Inspecting private device areas beyond the stated and lawful management scope.
:::

:::exam-lens Exam focus
- Classify corporate, personal container and shared device ownership models.
- Enforce encryption, passcodes, updates and health checks before sensitive access.
- Separate work data in managed containers with controlled sharing paths.
- Scope mobile network reach by application with device certificate authentication.
- Remove containers, certificates and sessions promptly at leaving or compromise.
:::

## Summary

- Mobile fleets need enrolment, ownership models, policy baselines and lifecycle control.
- Container separation protects organisational data on personal devices used for work.
- Encryption, passcodes and remote wipe address loss, while app controls limit data leakage.
- Network access for mobile devices needs certificate authentication and scoped reachability.
- Leaver and role change processes must remove organisational access promptly.
