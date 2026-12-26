---
id: ghadmin-l-036
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-5.2
lang: en
title: Collect diagnostics for a GitHub Support case
summary: Decide when an administrator should troubleshoot locally, when GitHub Support should investigate, and how
  to prepare diagnostics.
origin: ai-draft
status: draft
sources:
- url: https://docs.github.com/en/enterprise-server@3.22/admin/monitoring-and-managing-your-instance/monitoring-your-instance/about-support-bundles
  title: About support bundles for GitHub Enterprise Server
  checked: 2026-12-13
  expect:
  - GitHub Support may request a support bundle when investigating performance problems, service failures, authentication
    issues, or other operational problems.
  - Sensitive data such as passwords, tokens, and private keys are removed or obfuscated before collection.
- url: https://docs.github.com/en/enterprise-cloud@latest/support/contacting-github-support/creating-a-support-ticket
  title: Creating a support ticket
  checked: 2026-12-13
  expect:
  - Before you submit a ticket
  - include in your support ticket
---

:::brief Scenario
A regional engineering group reports that GitHub Enterprise Server pages are intermittently timing out after a storage maintenance window. The instance administrator can inspect capacity, health, and recent configuration changes, but cannot see GitHub's service-side telemetry. The team must decide which checks belong to the administrator, when to involve GitHub Support, and what diagnostic package can help without sending unnecessary data.
:::

## What you need to know

### Separate ownership by control and visibility

An administrator is responsible for configuration and operation within the enterprise they control. For Enterprise Server, that includes instance health, storage, networking, backup status, upgrades, and settings that the administrator can inspect. For Enterprise Cloud, administrators manage enterprise and organization settings, membership, policies, and client integrations. If a problem is caused by a setting or resource within that boundary, gather evidence and make a controlled correction.

GitHub Support is appropriate when the failure appears to involve GitHub-managed service behavior, a product defect, service-side investigation, or an issue that needs access unavailable to the customer administrator. Support can also guide investigation of Enterprise Server incidents, but the customer controls the instance and must provide the relevant details. Avoid opening a ticket before collecting basic facts that distinguish a broad outage from a local configuration problem. Conversely, do not spend hours changing production settings when the evidence points to service-side failure.

Triage begins with scope. Determine which users, repositories, organizations, or instances are affected. Compare a working and failing client, note exact timestamps and time zone, and capture the error text. Check the service status and the instance monitoring views available to the administrator. Review recent changes such as upgrades, storage modifications, proxy rules, identity-provider updates, and certificate renewals. A change that preceded the issue is a lead, not proof of cause.

### Diagnostics should answer a specific question

A diagnostic bundle is useful when a support investigation needs logs, configuration details, or system health information that cannot be conveyed in a ticket description. GitHub Enterprise Server support bundles are generated on the instance and can support investigation of performance, service failures, authentication, and related operational problems. Follow the documentation for the installed release, because commands, interfaces, and included data can vary by version.

Support bundles are not a substitute for incident notes. Record the instance version, topology relevant to the fault, impact, first observed time, recent changes, reproduction steps, and checks already performed. If support asks for a bundle, generate it as directed, associate it with the support ticket, transfer it through the approved channel, and limit access to the case team. The documentation describes sanitization of sensitive values, but administrators should still review handling requirements and avoid uploading unrelated files or repository data.

For Enterprise Cloud, the customer does not administer GitHub's underlying production hosts. Do not look for server shell access or try to create a server-side bundle. Open a support ticket with the affected enterprise or organization, precise timestamps, request or workflow identifiers where available, user impact, and safe reproduction steps. Include relevant audit events or request identifiers when they help support correlate the issue. Never put passwords, personal access tokens, private keys, or full secret values in the ticket.

### Build a useful escalation packet

A good escalation narrows the search space. State expected behavior, actual behavior, frequency, start time, and whether the issue is ongoing. Identify the product deployment, version if applicable, affected scope, and recent change window. Include one or two representative error messages with sensitive data removed. Explain which diagnostic steps were completed and what each showed. State whether a workaround exists and its operational impact.

Keep evidence separate from interpretation. For example, “the web request returned HTTP 502 at 09:14 UTC” is an observation. “The storage change caused the outage” is a hypothesis until the evidence supports it. A concise timeline helps support compare the customer's event sequence with service-side records. If the event affects security or data integrity, use the relevant incident response process and support priority guidance rather than placing credentials or exploit details into a general ticket.

| Work item | Administrator owns | GitHub Support may help with |
| --- | --- | --- |
| Enterprise settings and membership | Verify and correct configuration within the granted role | Explain product behavior or investigate a suspected service defect |
| Enterprise Server host health | Monitor the instance, collect supported diagnostics, maintain backups | Analyze provided support bundle and advise on product-level failure |
| Enterprise Cloud service availability | Confirm scope, collect timestamps and client evidence | Investigate service-side telemetry unavailable to the customer |
| Integration errors | Validate credentials, permissions, endpoints, and retries without exposing secrets | Clarify documented product behavior or investigate an unexplained service response |

## How it works in practice

For the Enterprise Server timeout, the administrator opens an incident record and records the first failure time in UTC. They check whether all users or only a network segment are affected. Monitoring shows higher storage latency beginning after the maintenance window, while the instance remains reachable. They review the approved change record and current health indicators, capture representative application errors, and confirm backup status before making changes.

The administrator then consults the support-bundle instructions for the installed Enterprise Server release. They open a support ticket with the impact, timeline, instance version, and troubleshooting already completed. After support requests diagnostics, they generate the bundle using the documented procedure, associate it with the case number, and transfer it through the support portal. They do not attach database files, repository copies, or unrelated system archives. They restrict the evidence to incident responders and remove local temporary copies when the retention policy permits.

A Cloud administrator follows a different path. If users across unrelated networks see a consistent service error and enterprise settings appear unchanged, the administrator records affected organizations, representative timestamps, request IDs, and error responses. They check the service-status information and then create a support ticket. They do not attempt to gather host logs from infrastructure GitHub operates. They continue to monitor the impact and communicate a safe workaround while support investigates.

A support ticket should enable another engineer to reproduce or correlate the issue. A practical format is:

```text
Product and deployment: GitHub Enterprise Server, version noted from instance
Impact: 3 organizations, web interface timeouts, git access still available
First observed: 2026-12-13 09:14 UTC
Recent change: storage maintenance completed 2026-12-13 08:45 UTC
Observed error: HTTP 502 on selected repository pages
Checks completed: health indicators reviewed, backup status confirmed
Diagnostics: support bundle attached at support request, ticket reference included
Sensitive values: removed from example errors and attachments
```

This is an incident note format, not a required GitHub ticket schema. Keep credentials and personal information out of example output. Provide additional evidence only when it is relevant and requested through an approved channel. If support asks for more diagnostics, confirm the requested scope and storage method before uploading them.

:::predict After a storage maintenance window, several Enterprise Server pages time out for users in two regions. The administrator's local checks show instance health warnings and higher storage latency than usual, while authentication works and the issue persists across browsers. A support bundle has not yet been collected. What should the case include before escalation?
Include the affected instance and timeframe, user-visible symptoms, the maintenance window, the local health and storage observations, and the checks already completed. Those details let Support relate the report to the operational change without assuming that storage is the only cause. Because the issue spans regions and survives browser changes, a client-specific explanation is less likely, but the evidence does not diagnose the service-side cause. Follow the documented support-bundle process if requested, and review the bundle handling requirements before sharing it. State whether the impact is ongoing and identify a contact who can reproduce or confirm recovery. Avoid attaching unrelated logs or credentials. The package should answer the support question while limiting disclosure to the operational evidence relevant to the incident.
:::

:::warning Common pitfalls
- Escalating without a clear impact window or representative error. Provide exact times, affected scope, and reproduction details.
- Treating every failure as a GitHub service incident. First check customer-controlled configuration and the deployment's health indicators.
- Trying to troubleshoot Cloud hosts as if they were Enterprise Server. Use the support path for service-side evidence unavailable to customers.
- Uploading a support bundle without a ticket reference or approved transfer route. Follow the current release documentation and case instructions.
- Assuming sanitized diagnostics contain no sensitive information. Apply the organization's evidence handling and access controls.
- Changing several production settings before collecting a baseline. Preserve useful evidence and make controlled, reversible changes.
:::

:::exam-lens Exam focus
- Assign tasks according to who controls the setting, instance, or service telemetry.
- Distinguish an administrator's configuration and health checks from Support's service-side investigation.
- Identify when a support bundle is relevant to Enterprise Server and how to associate it with a ticket.
- Prepare a concise ticket with scope, timestamps, version, impact, recent changes, and diagnostic results.
- Keep secrets out of support requests and transfer diagnostic data through an approved channel.
:::

## Summary

- Administrators investigate customer-controlled settings, integrations, and Enterprise Server health.
- GitHub Support can investigate product behavior and service-side evidence unavailable to customers.
- Establish impact, scope, timestamps, and recent changes before choosing the escalation path.
- Generate a support bundle when appropriate to the deployment and support case.
- Follow version-specific instructions and use the case reference and approved transfer method.
- Treat diagnostic material as controlled evidence, even when sanitization is documented.
