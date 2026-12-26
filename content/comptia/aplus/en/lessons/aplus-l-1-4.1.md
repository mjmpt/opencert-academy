---
id: aplus-l-1-4.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-4.1]
lang: en
title: "Cloud computing concepts for support technicians"
summary: "What makes a service \"cloud\", how IaaS, PaaS and SaaS split responsibilities, how public, private, hybrid and community clouds differ, and what elasticity, metered billing, file sync and VDI mean for daily support."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "NIST SP 800-145 The NIST Definition of Cloud Computing"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://learn.microsoft.com/en-us/intune/intune-service/fundamentals/what-is-intune
    title: "What is Microsoft Intune (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["intune"]
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A growing recruitment agency still runs its file server, mail server and an old HR application on two servers in a closet. The owner hears "move to the cloud" from every vendor and asks the help desk team lead to explain the options in plain terms: what would move where, what the agency would still have to manage, and why the monthly bill could go up or down. Users also complain that the shared drive is slow when working from home.
:::

## What you need to know

### What makes it cloud

NIST SP 800-145 defines five essential characteristics:

- **On-demand self-service**: customers provision resources themselves through a portal or API, without waiting for the provider's staff.
- **Broad network access**: services are reached over standard networks from many device types.
- **Resource pooling**: the provider serves many customers from shared, pooled resources (**multitenancy**).
- **Rapid elasticity**: capacity grows and shrinks quickly, sometimes automatically.
- **Measured service**: usage is metered, which supports pay-as-you-go billing.

A server in a hosting company's rack that you rent by the year, without self-service or metering, is hosting, not cloud.

### Service models

| Model | Provider manages | Customer manages | Example |
|---|---|---|---|
| IaaS (infrastructure as a service) | Hardware, network, virtualization | OS, apps, data, users | Virtual machines in a public cloud |
| PaaS (platform as a service) | Everything up to the runtime | Code, data, users | Managed web app or database service |
| SaaS (software as a service) | The whole application | Data, users, settings | Cloud email, CRM, office suites |

In every model, the customer keeps responsibility for its **data**, **user accounts** and **access settings**. This is the **shared responsibility model**.

### Deployment models

- **Public cloud**: shared provider infrastructure open to many customers.
- **Private cloud**: dedicated to one organization, on-premises or hosted.
- **Hybrid cloud**: a mix, for example on-premises servers plus public cloud services, connected and managed together.
- **Community cloud**: shared by organizations with common requirements, such as government agencies or hospitals.

### Cloud features support staff meet

- **Elasticity and scalability**: add capacity when needed, remove it when idle.
- **Metered utilization**: costs follow use; idle resources still cost money.
- **High availability**: services run across several data centers or zones.
- **Shared resources**: internal (within one organization) or external.
- **File synchronization**: cloud storage clients sync files between devices and the cloud, with version history and sharing links.
- **Virtual desktop infrastructure (VDI)**: desktops run in the cloud or a data center and users connect remotely; useful for contractors and remote staff.

### Costs and trade-offs

Cloud moves spending from buying hardware (capital expense) to monthly fees (operating expense). It removes hardware maintenance but adds subscription management, internet dependency and the need to manage identities and data sharing carefully. Bills rise when resources are left running or storage grows without control.

### Cloud identity and access

Moving to cloud services makes identity the main security boundary. Every user signs in to the cloud provider, so strong passwords, **multifactor authentication**, conditional access rules (for example blocking sign-ins from unmanaged devices) and quick removal of leavers' accounts matter more than the office firewall. Shared mailboxes and service accounts need owners and should not be used by several people with one password. Admin accounts should be separate from daily user accounts. When a user leaves, the checklist is: block sign-in, reset the password, revoke sessions, transfer files and mailbox data to the manager, remove licenses and wipe or return devices.

### Connectivity requirements

Cloud services rely on the internet connection. Check upload bandwidth before moving large file shares, because initial sync of many gigabytes can saturate a small office link for days. Schedule the first sync out of hours, or seed it in stages by team. Allow the provider's required domains and ports through the firewall and any web filter, using the list the provider publishes.

### Match responsibility to the service

A service label is a useful starting point, but it does not remove the need to check the actual agreement and settings. With SaaS email, the provider operates the application and its underlying service. The agency still decides who may sign in, what license each person receives, how shared mailboxes are assigned, and how long business records are retained. With an IaaS virtual machine, the provider operates the physical platform, but the agency also maintains the guest operating system, application, data, and user access. PaaS moves more of the platform work to the provider, while the customer still protects the code, data, and accounts it controls.

Use a responsibility list before migration. Name an owner for identity, endpoint enrollment, data retention, support escalation, and billing review. A provider's service health page can confirm a broad outage, but it cannot tell you whether one person's account, license, permission, or device policy is wrong. That division helps the help desk choose the right team and avoid changing a healthy network path when an account setting is the cause.

### Support remote desktops and shared files

VDI changes where the desktop runs, not what the user needs to accomplish. A user still needs a working sign-in, a permitted connection, an available desktop, and access to the files and applications assigned to that desktop. If a remote worker reports a blank or disconnected session, first ask whether other users are affected and whether the provider reports an incident. Then confirm the user's account and assignment, test the network path, and check the client status. Do not treat a VDI session as a backup of the user's files; verify where the organization stores and protects that data.

For file sync, distinguish a local file from a file confirmed in the cloud. A green or current client status, the correct signed-in account, an allowed file name and path, available local disk space, and remaining cloud quota are separate checks. If the file exists in version history, recover the needed version through the approved service process. If the same path or name repeatedly fails, record the exact error and correct the cause before users create duplicate copies. During a migration, keep the old and new locations clearly identified so staff do not edit two competing versions.

## How it works in practice

A sensible plan for the agency:

```text
Mail server       -> SaaS email (provider runs servers; agency manages users, MFA, retention)
File server       -> SaaS file sync and share (sync client on laptops; permissions by team)
HR application    -> Vendor's SaaS version if available; otherwise IaaS VM in a public cloud
Identity          -> Cloud identity with MFA; device management through an MDM/UEM service
Closet servers    -> Retire after migration and data verification; wipe drives
```

Support changes after the move:

- New users are created in the cloud admin portal, with licenses assigned.
- Laptops are enrolled in device management and get policies and apps automatically.
- File problems become sync problems: check the sync client status, storage quota and file path length.
- Outages may be provider-side; check the provider's service health page before troubleshooting locally.

```oca-lab
{
  "id": "aplus-l-1-4-1-cloud-support-branch",
  "type": "branch",
  "title": "Plan the HR move and triage a sync report",
  "prompt": "Choose a service model, assign the remaining responsibilities, and use the support evidence before changing the environment.",
  "start": "hr",
  "nodes": {
    "hr": {
      "prompt": "The HR application vendor offers a SaaS version. The agency wants less server maintenance but still needs to manage employee accounts and records. What is the best first recommendation?",
      "choices": [
        {
          "label": "Evaluate the vendor's SaaS service and agreement, map account, data, retention, and access responsibilities, and test the required HR workflows before migration.",
          "next": "sync",
          "verdict": "best",
          "outcome": "Provider operations and agency responsibilities are separated",
          "explain": "SaaS moves operation of the application to the provider, but the agency still manages its data, users, settings, and access. Confirm the service and workflow fit before moving records."
        },
        {
          "label": "Move the existing application to a public-cloud VM immediately because the provider will then manage the operating system and application.",
          "verdict": "avoid",
          "outcome": "The IaaS responsibility boundary is misunderstood",
          "explain": "An IaaS provider manages the physical infrastructure and virtualization. The customer remains responsible for the guest OS, application, data, and access. A VM does not by itself remove server administration."
        }
      ]
    },
    "sync": {
      "prompt": "After a file migration, one recruiter can sign in but reports that a spreadsheet is missing from the shared drive. The sync client shows a quota warning. What should support check next?",
      "choices": [
        {
          "label": "Confirm the assigned quota and retention process, resolve the capacity issue through an approved change, and verify the file appears in the intended shared location.",
          "verdict": "best",
          "outcome": "The observed sync evidence guides the fix",
          "explain": "Successful sign-in makes a password reset a poor first step. The client reports a specific quota limit, so check capacity and then verify synchronization and the shared path."
        },
        {
          "label": "Reset the password and make a permanent duplicate copy in a personal folder without checking the sync status.",
          "verdict": "avoid",
          "outcome": "The reported cause and shared-data controls are bypassed",
          "explain": "The account already signs in, and the client shows a quota warning. A duplicate can create conflicting versions and does not resolve the shared storage limit."
        }
      ]
    }
  },
  "trademark": "Illustrative support exercise based on general cloud service models. OpenCert Academy is not affiliated with or endorsed by NIST, Microsoft, or CompTIA."
}
```

### Checking a sync problem

When a user says "my file did not save to the shared drive", check the sync client icon for errors, confirm the user is signed in, look for files with names or paths the service does not allow, check free disk space and quota, and use the version history to recover a previous copy if needed. Document the cause so recurring issues can be fixed with training or settings.

Before switching off the closet servers, run old and new systems side by side for a short period, confirm that users can find all their files and mail in the new services, and keep a final backup of the old servers in case something was missed. Record the migration date and the location of that final backup in the documentation, and set a review date to delete it once the retention period ends.

:::warning Common pitfalls
- **Assuming the provider backs up everything.** Many SaaS services keep deleted items only for a limited time; check retention and consider a backup service.
- **Leaving test VMs running.** Metered billing charges for idle resources.
- **Forgetting identity security.** Cloud accounts without MFA are prime targets.
- **Ignoring the internet link.** All work depends on it; plan a backup connection.
- **Calling every hosted server "cloud".** Check for self-service, elasticity and metering.
:::

:::predict A recruiter can open the cloud portal, but a newly saved spreadsheet does not appear on the shared drive. The sync client reports that the account has reached its storage quota. Should you reset the user's password or reinstall the client first?
No. The account can sign in, and the client identifies a quota limit. Confirm the user's assigned storage and the organization's retention process, then free or increase capacity through an approved change. Afterward, verify that the file syncs and that the user is working in the intended shared location. Record the result; do not make a second copy the permanent fix.
:::

:::exam-lens Exam focus
- Explain the cloud characteristics: on-demand self-service, broad access, pooling, elasticity, measured service.
- Compare IaaS, PaaS and SaaS and who manages what.
- Compare public, private, hybrid and community clouds.
- Describe file synchronization, VDI, shared resources and high availability.
:::

## Summary

- Cloud means self-service, pooled, elastic and metered resources over the network.
- IaaS, PaaS and SaaS shift more management to the provider in that order.
- Customers always own data, users and access settings.
- Hybrid mixes on-premises and cloud; community clouds serve shared interests.
- Watch costs, backups and identity security after migration.
