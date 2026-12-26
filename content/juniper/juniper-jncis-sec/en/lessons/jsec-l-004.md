---
id: jsec-l-004
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-idp-2
lang: en
title: Troubleshoot IDP signature package retrieval
summary: Diagnose version, proxy, cluster, and offline package update failures without confusing transport with
  installation.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/cli-reference/topics/ref/command/request-security-idp-security-package-download.html
  title: request security idp security-package download (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - check-server
  - does not download security package files
- url: https://www.juniper.net/documentation/us/en/software/junos/idp-policy/topics/topic-map/security-idp-signature-database.html
  title: IDP Signature Database (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - Multiple proxy profiles are not supported
  - Verify IDP Signature Download Status
- url: https://www.juniper.net/documentation/us/en/software/junos/cli-reference/topics/ref/command/request-security-idp-security-package-offline-download.html
  title: request security idp security-package offline-download (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - when the JUNOS SRX Series Firewall does not have an Internet connection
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
A managed services team receives an alert that an SRX firewall has not advanced its IDP signature version after a scheduled maintenance window. The device uses an explicit web proxy, and the operations report says the download command returned without a clear error. You need to determine whether there is actually an update to retrieve, whether the proxy path works, and whether a downloaded package was installed.
:::

## What you need to know

### Diagnose the stage that failed

IDP package maintenance has distinct stages: identify the server version, retrieve package files, install those files, and verify the resulting database. Troubleshooting becomes unreliable when all four stages are called “the update.” Start by asking which evidence exists. A `check-server` response demonstrates that the device can retrieve remote version information. A completed download status demonstrates package retrieval. An install status and local signature database output demonstrate later stages.

An ordinary download may return without transferring data when the installed package version is already the same as the server version. That outcome is not automatically a failure. Compare the remote version from `request security idp security-package download check-server` with the local version shown by the device. If they match, there may be no newer package. The download command reference documents that matching versions are not downloaded by the standard request. The `full-update` form explicitly requests the latest full package irrespective of the device and server version comparison.

Use full update only when its purpose is understood. It requests a full set of attack signature tables and can use more bandwidth than the default delta set. It may help restore a complete table when the change process calls for that action, but it does not fix a broken proxy, an invalid license, or a failed install. A forceful retrieval can obscure the original diagnostic question if used as the first response to an ambiguous status.

### Check the network and proxy path

The signature package server is reached from the firewall. A restricted management segment may require an explicit web proxy. Juniper documents configuring a proxy profile with its protocol, host, and port, then associating that profile under the IDP security-package hierarchy. The IDP process uses the configured proxy profile instead of connecting directly to the signature server.

Juniper documents that multiple proxy profiles are not supported for simultaneous IDP use. If a team has several profiles for other services, do not assume IDP will rotate among them. Identify the one profile attached to the IDP package configuration and test that route. Proxy authentication may also be configured in the profile. Confirm the configured host, port, authentication, and egress rules through the organization's approved access process.

The `request security idp security-package download check-server` command is a useful first test. If it cannot retrieve remote version information, investigate DNS resolution, route, proxy configuration, access control, and license. If it succeeds but package retrieval fails, compare the exact download status and investigate package transfer and storage conditions. A successful check does not prove that the package download or installation has completed.

### Understand online and offline workflows

An SRX without direct Internet connectivity can use an offline package workflow. An operator downloads the package through an authorized connected system, transfers the compressed package to the firewall, and invokes `request security idp security-package offline-download package-path <path>`. The command extracts package files into the staging directory. The regular security-package installation process follows afterward.

Offline handling introduces a custody and provenance question. Record the approved source, package version, transfer path, and destination. Keep the offline package within the organization's malware-handling and change-control procedures. The device command stages files; it is not a statement that the attack database is installed. The installation process is still required, followed by installation status and local version verification.

### Cluster behavior and evidence

On a chassis cluster, Juniper's documentation directs operators to download the package on the primary node. The status output can confirm that the package is synchronized to the backup node. This avoids treating each node as an unrelated standalone firewall. Inspect the cluster-specific status and verify the installed version on the system after completion. If synchronization is not reported, keep the maintenance ticket open and diagnose the cluster state before declaring both nodes current.

Asynchronous jobs require patience and explicit polling. The download and install commands may return that processing will continue in the background. Run the corresponding status command and retain the output. Do not repeatedly start jobs merely because the initial command returned before work finished. Repeated requests make it harder to associate a status result with the intended package version.

| Symptom | Evidence to collect | Next diagnostic step |
|---|---|---|
| Server check cannot retrieve version | Check-server output and management path | Verify DNS, route, proxy, access policy, and license |
| Server version equals local version | Remote version and `show security idp` output | Confirm whether an update is expected; avoid treating no transfer as an error |
| Download started but no completion | Download status output | Wait for completion, then inspect the reported failure stage |
| Download succeeded but local version is unchanged | Download and install statuses | Run the install step and inspect install status |
| Cluster backup lacks synchronized package | Cluster download status and node versions | Confirm primary-node workflow and cluster synchronization |
| Device has no direct Internet path | Offline package provenance and path | Stage via offline-download, then install and verify |

## How it works in practice

The engineer begins with observations, not a forced update. First collect remote version information, local database information, and the most recent download and install statuses:

```text
user@edge> request security idp security-package download check-server
user@edge> show security idp
user@edge> request security idp security-package download status
user@edge> request security idp security-package install status
```

Suppose the remote version is newer, but the check succeeds only after the proxy profile is corrected. The engineer verifies the configured proxy details using the documented operational command:

```text
user@edge> show security idp security-package proxy-profile
```

The output identifies the IDP proxy profile and proxy address. The administrator compares these details with the approved egress design. If needed, a configuration change associates the intended proxy profile with the package configuration. The profile setup itself uses the `services proxy profile` hierarchy, while the IDP package hierarchy references its name. Apply a reviewed change and commit it before testing retrieval again.

Once check-server reports the remote version and retrieval is expected, run the ordinary download and poll status:

```text
user@edge> request security idp security-package download
user@edge> request security idp security-package download status
```

After the download status confirms completion, install the staged package:

```text
user@edge> request security idp security-package install
user@edge> request security idp security-package install status
```

The install status is where the operator checks the attack database update and detector information. Then run `show security idp` and compare the installed database with the planned target. If a cluster is involved, inspect status for synchronization to the backup node and verify the cluster's expected state before closure.

For an offline site, the operator obtains a package from Juniper's security engineering portal through the approved download station and places it at an approved firewall path. The syntax takes the package path as an argument:

```text
user@edge> request security idp security-package offline-download package-path /var/tmp/idp-package.tgz
user@edge> request security idp security-package offline-download status
user@edge> request security idp security-package install
user@edge> request security idp security-package install status
```

The example path is illustrative and must match the actual transferred filename and location. The offline-download command stages the package. Complete the same install verification as for an online retrieval. Keep the package hash and transfer record in the organization's controlled change evidence if its process requires them.

At closeout, the engineer records the remote version, downloaded package result, installed database result, detector information, and cluster synchronization state where applicable. If there was no newer remote version, record that comparison and the time of the check. This makes a no-op distinguishable from a failed update and gives the next shift a useful baseline.

```oca-lab
{
  "id": "jsec-l-004-package-retrieval-triage",
  "type": "branch",
  "title": "Triage an IDP package update",
  "prompt": "Use the recorded configuration and runtime evidence to select a safe administrative next step.",
  "start": "versions",
  "nodes": {
    "versions": {
      "prompt": "Remote version check succeeds and reports the same package version as the firewall. Normal download reports no new package. What should the administrator do?",
      "choices": [
        {
          "label": "Force a full update immediately, then investigate only if the command fails.",
          "verdict": "avoid",
          "outcome": "Version evidence is ignored",
          "explain": "Matching versions can explain why normal request transfers no files. Full update adds transfer work and does not test the original hypothesis."
        },
        {
          "label": "Record matching versions and inspect status; investigate proxy, license, and egress if other evidence shows a retrieval fault.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The next check follows observed evidence",
          "explain": "Successful check and matching versions support the no-update explanation. Connectivity checks matter when evidence identifies a transfer fault."
        }
      ]
    },
    "verify": {
      "prompt": "A later check finds a newer remote version and download status reports success, but local database version is unchanged. What closes the gap?",
      "choices": [
        {
          "label": "Mark the update complete because download status is successful.",
          "verdict": "avoid",
          "outcome": "Staged content is mistaken for active content",
          "explain": "The local database still reports the earlier version. Installation and post-install verification remain outstanding."
        },
        {
          "label": "Install staged package, poll install status, and verify database version locally.",
          "verdict": "best",
          "outcome": "The package is verified through activation",
          "explain": "Download success proves retrieval, not installation. Install status and local database output close the change."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Calling a matching version a failed download.** Compare remote and installed versions first. The ordinary command can correctly skip an identical package.
- **Using `full-update` to solve every problem.** It changes the requested package scope, not the network path, license, or install state.
- **Assuming a successful check-server means installation succeeded.** It only supplies reachability and remote version evidence.
- **Skipping the install after offline-download.** Offline retrieval stages the package. The normal install step remains necessary.
- **Configuring several IDP proxy profiles and expecting failover.** Juniper documents support for only one IDP proxy profile at a time.
- **Ignoring cluster synchronization details.** Download on the primary node and confirm reported synchronization before closing the cluster update.
:::

:::predict A firewall check-server operation returns the current remote version, which matches the local version. The job log contains no new package files, and an operator suspects the proxy failed. What should be checked before forcing a full update?
Compare remote and installed versions and inspect download status. Matching versions can explain why a normal download retrieves nothing. If evidence still points to transfer failure, inspect the configured IDP proxy profile, license, and egress path; a full update does not repair connectivity.
:::

:::exam-lens Exam focus
- Select the right command stage when a signature version has not advanced.
- Interpret an unchanged version as a possible no-op rather than an automatic fault.
- Distinguish check-server, download status, install status, and database display.
- Explain the IDP proxy profile constraint and its role in package retrieval.
- Describe offline staging and the subsequent install requirement.
- Recognize primary-node download and synchronization evidence in a chassis cluster.
:::

## Summary

- Diagnose by collecting remote version, local database, download, and install evidence separately.
- The ordinary request can skip a package when the installed version already matches the server.
- A proxy profile can provide the outbound path, and IDP uses only one profile at a time.
- Offline-download stages transferred package files; installation and verification still follow.
- Cluster status should confirm synchronization before the maintenance record says the update is complete.
