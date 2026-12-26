---
id: jsec-l-003
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-idp-2
lang: en
title: Schedule IDP signature package updates
summary: Plan routine IDP package downloads, installs, and operational verification on an SRX firewall.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/idp-policy/topics/topic-map/updatesigndb.html
  title: Update IDP Signature Database (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - 'Example: Update the Signature Database Automatically'
  - Verify the IDP Signature Database
- url: https://www.juniper.net/documentation/us/en/software/junos/idp-policy/topics/topic-map/security-idp-basic-configuration.html
  title: IDP Basic Configuration (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - You need a valid license to retrieve updates
  - Check the security package download status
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
A regional retailer has IDP inspection enabled on its SRX edge firewalls, but the security team finds that one site has an older attack database than the others. The change ticket asks for a repeatable update schedule and evidence that each package became active. You need to distinguish retrieval from installation so the maintenance record does not mistake a downloaded file for a deployed database.
:::

## What you need to know

### What the security package contains

Juniper distributes IDP content as a security package. It can include attack objects, groups of related objects, application objects, detector engine updates, and policy templates. These components serve different purposes. Attack objects match patterns, groups make related objects easier to use in policy, and application objects identify traffic types. Detector updates improve the engine that evaluates traffic. Templates are optional starting points for policy configuration.

The device stages downloaded package content before installation. This separation is operationally important. A successful download says that the device retrieved package data. It does not by itself establish that the database has been installed and made available to the configured policy. Treat download and install status as separate evidence in the change record.

Juniper's documentation states that a valid license is needed to retrieve the daily signature updates. Before creating an update schedule, verify licensing and reachability from the firewall to the configured signature server. A schedule cannot compensate for a failed route, a blocked outbound connection, or an expired entitlement. Check the management path and any egress policy used by the SRX itself.

### Automatic and operator initiated updates

Junos supports automatic retrieval and update at configured intervals, as well as manual operational commands. Automatic updates reduce reliance on an operator remembering each cycle. They still need monitoring, an owner, and an escalation path. Manual updates give an operator more direct control over when to retrieve and install content, which can suit a controlled maintenance window or a device with restricted connectivity.

Do not confuse the two steps in the manual flow. `request security idp security-package download` retrieves components to staging. `request security idp security-package install` installs the staged package, updates the attack database, recompiles the existing running policy, and pushes the recompiled policy to the data plane. Installation may run asynchronously. Use its status command and confirm the resulting database version.

By default, the download command requests a delta set of attack signatures and also downloads IDP, IPS, and application package signatures. The `full-update` option requests the latest package with the full set of attack signature tables. A full update can take longer and transfer more data. Choose it for an explicit recovery or synchronization need, not as a substitute for checking why an ordinary delta failed.

The server check operation is useful before a planned change because it retrieves remote version information. Compare that information with local state to see whether an update is available. If the installed package already matches the server, the ordinary download command does not download the package files. A forced full update has different behavior and requests the latest package regardless of matching versions.

### Policy compatibility and commit checks

An update changes the predefined objects available to policies. Juniper notes that if an attack referenced by a policy has been removed from the new signature database, the configuration commit check can fail. The lesson for operations is to evaluate update results in the context of the active policy, rather than treating a package number as the only success criterion.

Plan a controlled update procedure. Record the current installed version, identify the maintenance owner, perform the download, inspect asynchronous status, install, inspect install status, and then verify the database shown by the device. If a later commit check identifies a reference to a removed attack, investigate the policy reference and the relevant vendor release information. Do not delete policy terms blindly to make a check pass. Determine whether the rule can be updated to a supported object or whether a reviewed policy change is required.

### Choosing an update pattern

| Pattern | Appropriate use | Operational evidence |
|---|---|---|
| Automatic scheduled update | Connected devices with stable egress and an established monitoring process | Scheduled configuration, download status, installed version |
| Manual download and install | Change-window control or a site where an operator approves each update | Download and install status captured during the ticket |
| Offline package workflow | Device cannot reach the signature service directly | Approved package provenance, offline-download status, install status |
| Full update | Explicit need for the complete attack signature table | Full-update request and resulting version verification |

Automatic behavior is not equivalent to unattended assurance. Alerting should detect when the expected version does not advance or when a scheduled retrieval reports failure. The exact schedule must fit the organization's change controls and connectivity. Avoid claiming a universal update interval unless the deployment configuration and policy specify one.

## How it works in practice

The retailer's change owner first checks the signature server from the SRX operational CLI. The example below uses Juniper's documented operational commands. The server check is an observation step. It does not install an update.

```text
user@edge> request security idp security-package download check-server
```

The result reports whether the remote service was reached and provides version information. The engineer records that version and compares it with the installed database shown by `show security idp`. If the remote version is newer, the engineer starts the regular download.

```text
user@edge> request security idp security-package download
user@edge> request security idp security-package download status
```

The download can be processed asynchronously. The first command may return before the transfer finishes, so the operator does not immediately assume failure or success. The status command is the evidence for the retrieval result. If the output reports an error, investigate name resolution, route, proxy configuration, license, and outbound access before repeating the request.

After a successful retrieval, install the staged package and poll its status:

```text
user@edge> request security idp security-package install
user@edge> request security idp security-package install status
user@edge> show security idp
```

Installation may take time depending on package size. The install status provides the attack database update information, including its update number and detector version in the documented output. The `show security idp` command displays the IDP signature database. Save the relevant version evidence in the ticket and compare it with the intended package.

If the organization has chosen automatic updating, configure the security package URL and interval in the Junos configuration hierarchy, then commit that configuration during its normal review process. One representative starting point is:

```text
[edit]
set security idp security-package url https://signatures.juniper.net/cgi-bin/index.cgi
```

The actual interval and schedule are deployment decisions. Review the vendor's automatic-update procedure for the supported hierarchy and syntax for the target Junos release before entering those values. After committing, verify that the automatic process is producing successful download and install evidence. A configuration stanza alone does not establish that the schedule can reach the service.

The site has two SRX nodes in a chassis cluster. Perform the download from the primary node as described by Juniper's IDP signature documentation. Download status can report synchronization to the backup node. Inspect the status output rather than running independent update procedures on both nodes without a documented reason. The cluster result and the installed version on the nodes should agree before closing the change.

If the site cannot access the service directly, use a controlled offline workflow. Obtain the Juniper package through an authorized connected system, transfer it to an approved location on the firewall, and use the offline-download command with the package path. Then follow the normal installation and status checks. Offline installation is a separate transport path, not a bypass for package verification or change control.

:::warning Common pitfalls
- **Closing the ticket after download succeeds.** Downloaded content is staged. Run installation and inspect its completion status.
- **Treating a server check as an update.** It reports remote version and reachability. It does not retrieve or install the package.
- **Assuming the update is synchronous.** Both download and install can run asynchronously. Poll the matching status command.
- **Ignoring license or egress requirements.** Verify entitlement and firewall management connectivity before relying on a schedule.
- **Forcing full updates for every transient error.** Diagnose the normal download path first. A full update intentionally requests the complete signature table.
- **Ignoring policy references after a database change.** A removed attack object can affect a commit check. Review the specific policy reference and make a deliberate correction.
:::

:::predict The SRX reports a newer remote signature version and download status says retrieval completed, but show security idp still shows the previous database version. The ticket was marked complete after download returned. What is the next administrative step?
Install the staged package, poll request security idp security-package install status, then verify the local database with show security idp. Retrieval and installation are separate stages. Keep the ticket open until installed version evidence matches the intended update.
:::

:::exam-lens Exam focus
- Separate package download, package installation, and database verification.
- Explain when the regular delta request differs from a full update.
- Identify license and network access as prerequisites for retrieving updates.
- Recognize asynchronous status commands as part of operational verification.
- Connect database changes to policy object availability and commit checks.
:::

## Summary

- The IDP security package can carry attack objects, application objects, detector updates, and templates.
- A download stages content; installation makes the package available to the active IDP configuration.
- Use separate status commands to verify retrieval and installation.
- The ordinary request uses a delta signature set, while `full-update` requests the complete table.
- Validate license, connectivity, installed version, and policy compatibility as part of the change record.
