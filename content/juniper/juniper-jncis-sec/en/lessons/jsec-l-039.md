---
id: jsec-l-039
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-sd-2
lang: en
title: Onboard SRX devices with an auditable handoff
summary: Prepare, add, discover, and verify an SRX device before assigning it to centralized management.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/sd-on-prem26.2.1/sd-on-prem-user-guide/user-guide/topics/concept/onboarding-overview.html
  title: Onboarding Overview, Security Director On-Prem
  checked: '2026-12-13'
  expect:
  - Onboard devices and assign subscriptions
  - Verify Configurations on Adopted Devices
- url: https://www.juniper.net/documentation/us/en/software/sd-cloud/sd-cloud-quick-start/index.html
  title: Onboarding Overview, Security Director Cloud
  checked: '2026-12-13'
  expect:
  - greenfield onboarding
  - brownfield onboarding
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
A regional bank is moving six existing SRX firewalls into centralized operations. The change ticket names device serials, sites, maintenance windows, and service owners, but the inventory also contains a retired lab firewall with a similar hostname. The network team needs to onboard only the production devices and prove each device is reachable and represented correctly before policy work begins.
:::

## What you need to know

### Onboarding is a sequence, not a single button

Security Director provides centralized management for supported SRX Series and vSRX firewalls. The product workflow is broader than registering a hostname. Operators prepare the deployment, deploy and access the management system, add subscriptions where applicable, onboard devices, and verify the resulting configurations. A successful entry in an inventory list is an intermediate result. It does not by itself prove that discovery completed, that the right device was selected, or that its configuration is ready for later management.

Treat the ticket as the authority for which devices are in scope. Compare serial number, model, site, management address, and owner with the approved inventory. A reused hostname is weak evidence because naming conventions drift. If two records disagree, pause the individual device and resolve the discrepancy with the service owner. Do not broaden an onboarding batch to make the count match a ticket. That can attach centralized management to an unrelated firewall.

### Choose the path that matches the device state

Juniper describes greenfield onboarding for new devices and brownfield onboarding for devices already in service in Security Director Cloud. The greenfield QR workflow is for cloud-ready SRX devices with a QR or claim code. Other supported devices may use manual CLI commands or Zero Touch Provisioning, according to the product workflow and device support. Brownfield onboarding starts from the portal, adopts the existing device, generates Junos OS CLI commands, and requires an operator to commit those commands on the firewall. The method differs because a live device already has configuration and a service role that must be preserved.

Security Director On-Prem has its own deployment and onboarding workflow. Its overview links preparation and installation choices to logging in, adding subscriptions, onboarding devices, and verification. Do not mix cloud portal instructions with an on-prem release. Confirm which product edition and software version the operations team runs before following a menu path. A procedure for the wrong edition may refer to a page or onboarding method that is absent from the installed system.

### Discovery and verification are operational checks

After a device is added or adopted, discovery collects information needed for management. The cloud guide describes a successful device as showing an Up management status and an In Sync inventory status after discovery. A failed discovery should be investigated through the product's job details. For on-prem deployments, use the verification procedure documented for that release to compare intended and device-side configuration. The exact status labels can differ by product edition, so record the actual result rather than assuming a cloud label exists on-prem.

Onboarding changes the management relationship. For an existing firewall, review generated commands before committing them, preserve an approved rollback path, and ensure the management plane can reach the required services. Use a maintenance window when changes could affect remote administration. Check that the selected organization, domain, subscription, and device identity match the change record. These checks reduce the chance of registering a device in the wrong administrative boundary.

### Ownership and evidence

A good handoff records the selected onboarding method, exact device identity, operator, approval, job result, and verification evidence. Keep credentials out of tickets and screenshots. Store command output according to the organization's handling rules because configuration may disclose addresses or account names. If a batch partially succeeds, separate successful devices from failures. Retry only after checking whether the previous job changed device state, so a second attempt does not create ambiguity.

For a remote site, include a local contact and a tested out-of-band access method in the maintenance plan. A management-plane mistake can otherwise remove the path needed to correct it. Confirm the contact can reach the console before the change starts, and record who will make the rollback decision. This preparation turns a failed adoption into a bounded service task instead of an improvised recovery.

## How it works in practice

For the bank's six existing firewalls, the engineer first filters the approved inventory to production serial numbers and checks each against the asset owner. The team confirms this is Security Director Cloud and that the devices use the brownfield path. The portal adoption workflow generates Junos OS commands for each target. The engineer compares each generated set with the device and ticket, then commits during the approved window. The commands are not pasted into every firewall as one unreviewed batch.

The operator watches discovery and records the result against each serial number. A device that reaches Up and In Sync is ready for the next operational review. A failed job stays out of the policy deployment batch until its cause is understood. If one firewall is unreachable, the other five can be documented separately, provided the approved change permits partial completion. The failed unit receives a new maintenance plan rather than an undocumented retry.

```text
Change record
  edition: Security Director Cloud
  device: SRX-branch-03, serial checked against asset inventory
  method: brownfield adoption
  evidence: generated commands reviewed, commit completed
  discovery: Up
  inventory: In Sync
  disposition: eligible for policy review
```

For a new cloud-ready appliance, the team instead checks its QR or claim code and follows the guided greenfield path. For a device without that code, they use a supported manual or ZTP process. In all cases, they verify the identity and organization before approving device admission. A correct workflow prevents accidental enrollment of a neighboring device whose label resembles the intended hostname.

### Compare onboarding approaches

| Situation | Suitable path | Key control |
|---|---|---|
| New cloud-ready SRX with QR or claim code | Greenfield guided onboarding | Match claim identity and organization to the deployment ticket |
| Existing firewall already serving traffic | Brownfield adoption | Review generated commands and commit in an approved window |
| Device has no QR or claim code | Supported manual commands or ZTP | Confirm model support and verify discovery result |
| Central management runs on-premises | On-prem onboarding workflow | Follow the installed release guide and its verification steps |

:::predict Five production SRX devices show Up and In Sync after discovery, while the sixth job failed and its hostname resembles a retired lab unit. Can the handoff mark the six-device onboarding complete?
No. Match the failed record against serial number, model, site, and asset owner, and inspect its job details before retrying. Hostname similarity is insufficient to identify the target, and a failed job may have changed partial state. Record five verified successes separately and keep the sixth outside subsequent policy work until its identity and discovery state are resolved. If it is the intended production unit, plan a supported retry with the service owner and approved access path. This preserves an auditable partial result instead of hiding an unresolved device in a group-level success statement.
:::

```oca-lab
{
  "id": "jsec039-device-onboarding-handoff",
  "type": "branch",
  "title": "Resolve the partial onboarding batch",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "Five devices are Up and In Sync. One failed and resembles a retired lab unit. Before retry?",
      "choices": [
        {
          "label": "Match serial, model, site, and owner, then inspect the failed job for partial state.",
          "next": "handoff",
          "verdict": "best",
          "outcome": "identity choice 1: Evidence isolates the decision.",
          "explain": "Hostname is weak evidence. Inventory matching and job review prevent wrong-device adoption or unsafe repetition."
        },
        {
          "label": "Retry the whole batch because five successes prove the sixth identity.",
          "verdict": "avoid",
          "outcome": "identity choice 2: The proposed shortcut lacks support.",
          "explain": "The ambiguous hostname remains unresolved, and replay can affect successful devices."
        }
      ]
    },
    "handoff": {
      "prompt": "The failed unit is production but has partial state and remains down. Handoff?",
      "choices": [
        {
          "label": "Mark all six complete and let policy deployment reveal the missing device.",
          "verdict": "avoid",
          "outcome": "handoff choice 2: The alternative exceeds or ignores the evidence.",
          "explain": "A failed discovery does not establish readiness; this overstates completion."
        },
        {
          "label": "Record five verified completions, isolate the sixth, and plan recovery before policy assignment.",
          "verdict": "best",
          "outcome": "handoff choice 1: The next action is bounded and verifiable.",
          "explain": "Per-device status is auditable and the unresolved firewall stays out of later work."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a listed device as fully ready.** Check discovery and configuration verification before policy assignment.
- **Choosing a path from the device age alone.** Confirm the edition, readiness, and documented onboarding method.
- **Matching only on hostname.** Verify serial number and site against the approved inventory.
- **Committing brownfield commands without review.** Inspect the generated change and preserve an approved rollback plan.
- **Retrying a failed batch blindly.** Review job details and determine which devices changed before retrying.
:::

:::exam-lens Exam focus
- Distinguish greenfield onboarding from adoption of an in-service device.
- Identify preparation, deployment, subscription, onboarding, and verification as separate workflow steps.
- Select a method based on device readiness and the Security Director edition.
- Explain why discovery status and inventory synchronization matter after onboarding.
:::

## Summary

- Onboarding establishes centralized management, while discovery and verification confirm the device is usable.
- Greenfield and brownfield workflows address different device conditions.
- On-prem and cloud instructions are edition-specific.
- Serial number, site, and organization checks reduce wrong-device enrollment.
- Record partial results and investigate failed jobs before retrying.
