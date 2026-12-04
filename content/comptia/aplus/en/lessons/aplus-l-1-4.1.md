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

## Scenario

A growing recruitment agency still runs its file server, mail server and an old HR application on two servers in a closet. The owner hears "move to the cloud" from every vendor and asks the help desk team lead to explain the options in plain terms: what would move where, what the agency would still have to manage, and why the monthly bill could go up or down. Users also complain that the shared drive is slow when working from home.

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

### Checking a sync problem

When a user says "my file did not save to the shared drive", check the sync client icon for errors, confirm the user is signed in, look for files with names or paths the service does not allow, check free disk space and quota, and use the version history to recover a previous copy if needed. Document the cause so recurring issues can be fixed with training or settings.

Before switching off the closet servers, run old and new systems side by side for a short period, confirm that users can find all their files and mail in the new services, and keep a final backup of the old servers in case something was missed. Record the migration date and the location of that final backup in the documentation, and set a review date to delete it once the retention period ends.

## Common pitfalls

- **Assuming the provider backs up everything.** Many SaaS services keep deleted items only for a limited time; check retention and consider a backup service.
- **Leaving test VMs running.** Metered billing charges for idle resources.
- **Forgetting identity security.** Cloud accounts without MFA are prime targets.
- **Ignoring the internet link.** All work depends on it; plan a backup connection.
- **Calling every hosted server "cloud".** Check for self-service, elasticity and metering.

## Exam focus

- Explain the cloud characteristics: on-demand self-service, broad access, pooling, elasticity, measured service.
- Compare IaaS, PaaS and SaaS and who manages what.
- Compare public, private, hybrid and community clouds.
- Describe file synchronization, VDI, shared resources and high availability.

## Summary

- Cloud means self-service, pooled, elastic and metered resources over the network.
- IaaS, PaaS and SaaS shift more management to the provider in that order.
- Customers always own data, users and access settings.
- Hybrid mixes on-premises and cloud; community clouds serve shared interests.
- Watch costs, backups and identity security after migration.
