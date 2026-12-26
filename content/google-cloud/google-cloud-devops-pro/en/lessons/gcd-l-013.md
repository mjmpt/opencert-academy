---
id: gcd-l-013
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.5
lang: en
title: Standardize secure cloud development workstations
summary: Design Cloud Workstations configurations that give teams reproducible tools while retaining suitable network
  and access boundaries.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/workstations/docs/overview
  title: Cloud Workstations overview
  checked: '2026-12-13'
  expect:
  - managed development environments on Google Cloud
  - Workstation configurations act as templates
- url: https://docs.cloud.google.com/workstations/docs/quickstart-set-up-workstations-console
  title: Set up workstations
  checked: '2026-12-13'
  expect:
  - Create a workstation cluster
  - Create a workstation configuration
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
A financial software team has developers working from unmanaged laptops with different compiler versions and locally stored credentials. A production audit also found that workstation setup steps vary between teams. The platform group needs consistent development environments, controlled network placement, and a way to update the baseline without treating developer workstations as production runtimes.
:::

## What you need to know

### The resource model

Cloud Workstations provides managed development environments hosted on Google Cloud. The platform team defines a workstation configuration, and developers create individual workstations from it. A cluster groups workstations in a region and attaches them to a VPC network. A cluster is a Cloud Workstations resource, not a Google Kubernetes Engine cluster. This distinction matters when someone sees the word cluster in a diagram and assumes Kubernetes scheduling or node-pool behavior.

The configuration is the reusable template. It specifies aspects such as the VM type, persistent storage, container image, editor, and access settings. Teams can maintain separate configurations for different trust levels or toolchains. A workstation is the developer’s running environment created from a selected configuration. The separation lets administrators manage the baseline while granting developers access to their own workstations.

### Lifecycle and persistence

Workstation VMs are ephemeral. When a workstation stops, the VM and runtime data on it are removed. A configuration can include a persistent home directory, backed by a persistent disk, for files that must remain between sessions. This gives a useful boundary: installed runtime state can be recreated, while selected user data persists. The administrator should tell developers which paths persist before rollout. Do not assume that every file on a workstation is durable.

Administrators can configure idle and running timeouts. These help stop abandoned sessions and bound how long a workstation can continue running. Configuration changes apply when associated workstations restart. A changed machine type or image therefore does not necessarily interrupt a currently running session immediately. A controlled rollout can notify developers, allow them to save work to persistent storage, and then require a restart by a stated date.

### Access and network placement

The workstation configuration and cluster contribute different controls. The cluster determines regional and VPC placement. IAM policies determine who can administer configurations or access workstations. The image and configuration provide a repeatable software baseline. Use these controls together. A secure container image does not compensate for an overly broad access policy, and a restricted IAM policy does not make an untrusted build image safe.

Cloud Workstations supports browser access, supported local editors, and SSH. Select the connection methods that fit the organization’s endpoint policy. When a team needs private access, design the cluster and network path before inviting developers. Check required routes, DNS, firewall policy, and access to source repositories and package services. Avoid using a shared workstation identity for unrelated users because it weakens attribution and separation.

### AI assistance and MCP

Cloud Workstations can use Gemini Code Assist when the Base Editor is selected in the workstation configuration. Gemini Code Assist agent mode can use configured Model Context Protocol (MCP) servers to access additional tools. An MCP server may run code with the permissions available to the user account, so the server’s source, runtime identity, and allowed operations are security review items. Treat agent-generated changes as proposals: inspect the diff, run normal checks, and keep human approval for changes that affect production.

An AI assistant does not replace repository permissions or the organization’s review process. Do not provide it with secrets or broad credentials merely to make a task easier. Prefer a narrowly scoped development identity, reviewed tool configuration, and non-production test resources. The objective asks you to choose a managed development environment and govern AI assistance, not to assume the assistant is an autonomous deployment controller.

### Compare workstation components

| Component | Defines | Operational decision |
|---|---|---|
| Cluster | Region and VPC attachment | Place workstations near approved network paths |
| Configuration | VM, storage, image, editor and settings | Publish and update a repeatable team baseline |
| Workstation | A developer environment created from a configuration | Grant access per user and manage its lifecycle |
| Persistent home | User files retained across sessions | Document what survives a stop and restart |

## How it works in practice

A platform engineer first creates a cluster in the approved region and attaches it to the development VPC. Before enabling user access, the engineer verifies that the cluster can reach the source host and approved package mirrors, and that it cannot reach production control planes unless the role requires it. The team then creates a configuration using a maintained container image, an approved editor, a suitable machine type, and a persistent home directory only when needed.

The administrator grants access to the developer group through IAM and keeps configuration administration in a smaller platform group. Developers create their own workstations from the published configuration. The team tests the full first-login path with a representative developer account, including repository checkout, dependency installation, and editor startup. This catches missing network routes and permissions before the configuration becomes the default.

When a base image update is ready, the platform team updates the configuration and tests a new workstation. The configuration change applies to existing workstations when they restart. The team communicates the restart window and asks users to save durable work in their persistent home directory or version control. The platform team can use timeouts to reduce unattended runtime, while checking that the selected values fit the workflow.

For an AI-assisted code change, configure only the MCP server needed for the development task. Review its documentation and permissions. Test it using a non-production account and a repository without credentials. Developers inspect generated code and run the same tests and review process as for manually written code. Deployment credentials remain in the delivery pipeline, outside the workstation session.

:::warning Common pitfalls
- **Confusing Workstations clusters with GKE clusters.** They are separate resources with different purposes. Design network placement using the Workstations cluster model.
- **Assuming the whole workstation persists.** Runtime VMs are ephemeral. Confirm which home-directory data is retained.
- **Expecting configuration edits to change a live session immediately.** Changes apply after restart. Plan a clear restart process.
- **Giving every developer configuration-admin access.** Separate platform ownership from individual workstation access.
- **Treating an MCP server as harmless editor metadata.** It can run with user permissions. Review code, identity, and allowed operations.
- **Placing development workstations on production networks by convenience.** Approve explicit paths and restrict access to the minimum needed services.
:::

:::exam-lens Exam focus
- Distinguish clusters, configurations, workstations, and persistent home storage.
- Select Cloud Workstations when teams need managed, repeatable development environments.
- Recognize that configuration changes take effect when workstations restart.
- Apply IAM and network boundaries to developer environments.
- Treat Gemini Code Assist and MCP integrations as governed tools with reviewed permissions.
:::

### Workstation network diagnosis

One developer workstation cannot fetch dependencies while peers can. The shared workstation configuration is suspected, but comparison shows the failing instance is attached to a different cluster and restricted subnet. DNS resolves, yet a fresh connection times out at the egress boundary. A stale package cache is another plausible explanation because existing dependencies still work. Testing a new dependency rules that out as the primary cause: only uncached downloads fail. The team checks the approved route and egress policy with the network owner, then corrects the intended attachment rather than weakening network restrictions for every workstation. A configuration is a reusable template; an individual workstation also depends on its cluster and network. Capture configuration revision, cluster, region, network attachment, creation time, endpoint, and error category. Do not copy credentials into the ticket. Compare a clean session on a working peer. If the defect follows a template revision across clusters, inspect the baseline. If it follows one cluster, investigate connectivity. Reproducible tools do not imply identical connectivity when environments attach to different surrounding infrastructure. Verify a fresh download after the correction, not only a cached build.

:::predict One workstation fails only on uncached downloads; DNS works, egress times out, and a peer on another cluster succeeds. What is the strongest next step?
Treat cluster egress as the leading cause. Confirm the approved route and policy with the network owner, then test a fresh download after correcting the intended path.
:::

## Summary

- A configuration is the template from which a developer creates a workstation.
- A cluster provides regional and VPC placement for a group of workstations.
- Workstation VMs are ephemeral, while configured persistent home data can survive sessions.
- Restart behavior is part of configuration rollout planning.
- AI assistance and MCP tools require least-privilege access and normal code review.
