---
id: ghadmin-l-011
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-2.2
lang: en
title: Collect and handle Enterprise Server diagnostic data
summary: Collect and handle Enterprise Server diagnostic data. Learn the administration decisions through a concrete
  enterprise scenario.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-server@3.23/admin/monitoring-and-managing-your-instance/monitoring-your-instance/about-support-bundles
  title: About support bundles for GitHub Enterprise Server
  checked: '2026-12-13'
  expect:
  - a support bundle is a compressed archive of diagnostic data
- url: https://docs.github.com/en/enterprise-server@3.23/admin/administering-your-instance/administering-your-instance-from-the-command-line/command-line-utilities
  title: Command-line utilities
  checked: '2026-12-13'
  expect:
  - ghe-cluster-support-bundle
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
A healthcare software company runs GitHub Enterprise Server on a clustered appliance. Git operations became slow after a storage alert, and Support asks for diagnostic data. The administrator must choose the correct bundle method, protect the production service during collection, and associate the archive with the open case.
:::

## What you need to know

### What a support bundle contains
A GitHub Enterprise Server support bundle is a compressed archive of diagnostic information from the instance. Depending on version and configuration, it can include system and instance information, service and database logs, configuration data, metrics, and high availability or cluster details. It is intended to help GitHub Support investigate a specific problem. A bundle is not a general-purpose backup and should not be treated as a complete recovery copy.

The standard bundle is smaller and faster to generate. The extended bundle includes more historical material and can contain rotated logs, core dumps, disk usage reports, and older hotpatch logs. GitHub Support can advise which type fits the investigation. Do not collect the largest archive by habit. Large bundles may be hundreds of megabytes or several gigabytes, can take a long time to assemble, and use CPU, memory, disk I/O, and temporary storage.

### Match the collection method to the topology
For a standalone instance, administrators can use the Management Console or documented command-line utilities. A cluster or geo-replication configuration needs the cluster-aware collection command. A per-node bundle and a cluster bundle answer different questions. Ask Support which node or scope matters when the failure is localized. Collecting from one node when the problem spans replication can omit useful context.

The documented command-line examples use the administrative SSH port and can write an archive locally or upload it. An extended bundle requires the command-line utility. Before using support-bundle utilities, check the exact Enterprise Server release and patch level because GitHub documents minimum patch requirements. If the appliance is older than the listed required versions, contact Support for guidance rather than assuming a command is available or safe.

### Prepare the appliance and evidence
Check free space in `/data/user/tmp`, where support bundles are assembled, before generation. The uncompressed contents need room before compression. The standard command runs at low CPU and I/O priority, but this does not remove all production impact. Schedule collection during a quieter period when possible. A severe performance issue may require a maintenance decision, but maintenance mode changes service availability and should follow the organization’s incident procedure.

Open or identify the Support ticket first when the bundle is for an investigation. Record the ticket number, instance version, topology, collection time, command or console method, and any generation warnings. The ticket link lets Support associate the archive with the right case. A health check is another use of bundles, but that does not make the artifact harmless. Apply the same retention and access controls as other diagnostic data.

A bundle can reveal instance configuration and operational details. Limit access to the people handling the case. Use the approved upload method, avoid public repositories and general ticket attachments, and follow internal retention requirements. Do not edit the archive to hide data unless Support tells you how to provide a safe subset. If the organization must remove sensitive material, ask Support for an approved alternative before transmission.

## How it works in practice

The on-call admin confirms this is a cluster, checks the running GHES version against the command documentation, and opens a Support case describing the storage alert and latency. They check available space on the designated temporary path on the relevant nodes. Support requests a cluster bundle for the incident window. The admin schedules collection during lower traffic, records the ticket identifier and command output, and sends the bundle through the documented support mechanism.

For a standard standalone bundle, the current command documentation shows a pattern such as:

```sh
ssh -p 122 admin@HOSTNAME -- 'ghe-support-bundle -o' > support-bundle.tgz
```

For a cluster, use the cluster utility as directed by the matching release documentation and Support. Do not paste the standalone command into a cluster runbook unchanged. The command documentation also provides an extended-bundle option, but the additional logs and dumps increase size and collection cost. Use that option when the investigation needs the longer history or Support asks for it.

Before collection, record checks:

```text
Ticket: GHES-123456
Topology: cluster, three nodes
Version: confirmed against supported command docs
Temporary space: checked on target nodes
Collection type: cluster bundle, requested by Support
Window: low traffic, incident lead notified
Destination: approved support channel
```

After generation, verify that the archive exists and note its size and timestamp. Do not unpack it into a shared work area or attach it to a public issue. If generation fails, check free space and the documented utility requirements, then contact Support if the cause remains unclear. A smaller diagnostics file may be an alternative for some failed-collection situations, but it does not replace the requested bundle in every case.

### Decision comparison

| Collection choice | Appropriate use | Operational consideration |
|---|---|---|
| Standard bundle | Initial investigation when recent logs and core instance data are sufficient | Smaller and faster than extended collection |
| Extended bundle | Deeper investigation needing older or rotated material | Larger archive and greater storage and collection impact |
| Per-node bundle | Support is investigating a specific cluster node | May not explain cluster-wide replication behavior alone |
| Cluster bundle | Cluster or geo-replication symptoms need cross-node context | Follow version-specific command guidance and Support direction |
| `ghe-diagnostics` output | Smaller diagnostic alternative when bundle generation fails or is unsuitable | Confirm with Support whether it answers the case question |

The objective is to generate useful diagnostic data, not to maximize collection. Choose the narrowest bundle that answers the incident question, while preserving the data Support requested. For a production system, the collection plan belongs in the incident record because it may affect resource usage.

### Evidence review: storage pressure during collection

Consider a ticket from a three node Enterprise Server cluster. At 09:10 UTC, users report slow page loads. The monitoring record shows low free space under `/data/user/tmp` on one node, while the other nodes have more room. The service owner reports that the slowdown began before the support bundle was requested. Support asks for diagnostic data covering the cluster, and the incident lead has approved a collection window after the morning deployment finishes. These facts point to a real operational constraint, but they do not prove that the low space caused the original slowdown.

The admin compares three explanations. First, the bundle may fail because its temporary working area lacks space. Second, collection may add enough I/O pressure to worsen an existing slowdown. Third, the slowdown may have another cause, such as a service or database condition that the requested diagnostics can help investigate. A standard bundle might use fewer resources, but choosing it would conflict with Support’s request for cluster wide evidence. An extended bundle might provide more historical material, yet it also adds collection cost and should not be selected simply because it sounds more complete.

The resolution is to preserve the requested scope while controlling timing and verifying prerequisites. The administrator checks the exact release and topology specific command guidance, confirms available temporary space on the relevant nodes, and asks Support whether the requested cluster bundle needs a particular option. The incident lead coordinates the lower traffic window. The admin records the command or console method, start time, completion result, archive size, ticket association, and destination. If space is still insufficient, collection pauses while the incident lead and Support decide how to proceed. The admin does not delete unrelated files or change production settings to make the bundle fit without an approved plan.

This evidence changes what can be claimed. The low temporary space is an observed risk to collection, not proof of the service outage. A successful bundle means the requested archive was generated, not that the root cause was found. The incident report should distinguish the service symptoms, the per node space observation, the collection outcome, and any warnings. This separation helps Support interpret the material and prevents a diagnostic action from being mistaken for a remediation.

:::predict ghadmin-l-011-predict What should the administrator verify before starting the requested cluster bundle, given low temporary space on one node and a slowdown that predates collection?
The administrator should confirm the release specific cluster collection procedure and usable temporary space on the relevant nodes, then coordinate the approved low traffic window with the incident lead and Support. The space finding threatens bundle generation, while the earlier onset means the collection cannot explain the original slowdown. Preserve the requested cluster scope unless Support changes it, and record any collection limitation.
:::

```oca-lab
{
  "id": "github-admin-011-support-bundle-decision",
  "type": "branch",
  "title": "Resolve a constrained cluster diagnostic request",
  "prompt": "Use the supplied support request, topology, and capacity evidence to choose the next administrative action.",
  "start": "capacity",
  "nodes": {
    "capacity": {
      "prompt": "Support requests a cluster bundle for a three node GHES cluster. One node has low free space in /data/user/tmp, and the slowdown began before collection. What is the best next step?",
      "choices": [
        {
          "label": "Run the standalone standard bundle immediately on the node with the most free space and report that the cluster was captured.",
          "verdict": "avoid",
          "outcome": "The requested scope is not captured",
          "explain": "A standalone bundle is not equivalent to the cluster collection Support requested. Choosing a node for convenience can omit cluster evidence and does not resolve the temporary space risk on the relevant nodes."
        },
        {
          "label": "Check the release specific cluster procedure and temporary space on the relevant nodes, then coordinate a collection window with Support and the incident lead.",
          "next": "scope",
          "verdict": "best",
          "outcome": "Collection prerequisites and outage timing are separated",
          "explain": "The topology and release determine the supported procedure. Low temporary space can prevent collection, and the earlier slowdown means collection is not the initiating cause. Confirm capacity and timing before proceeding."
        }
      ]
    },
    "scope": {
      "prompt": "The documented cluster procedure is confirmed, but the constrained node still lacks enough temporary space. What should the administrator do?",
      "choices": [
        {
          "label": "Tell the incident lead and Support that the prerequisite is unmet, preserve the current evidence, and agree on an approved next step before collection.",
          "verdict": "best",
          "outcome": "The collection limitation is explicit and reviewable",
          "explain": "The admin should not silently change scope or remove files. Support and the incident lead can decide whether capacity can be safely restored or whether another approved collection plan is appropriate."
        },
        {
          "label": "Delete old files from the temporary area and retry until the archive completes.",
          "verdict": "avoid",
          "outcome": "Unapproved cleanup could affect evidence or operations",
          "explain": "The available evidence does not establish that the files are disposable. Removing them without an approved plan risks operational impact and weakens evidence handling."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Running a standalone bundle command on a cluster. Use the cluster-aware utility for cluster or geo-replication configurations.
- Generating an extended bundle before checking disk space. Confirm capacity in `/data/user/tmp` first.
- Assuming the utility exists on every patch release. Verify the release-specific minimum patch requirements.
- Collecting the biggest archive without a diagnostic reason. Ask Support which period and type they need.
- Treating low-priority collection as zero impact. Schedule appropriately and monitor production health.
- Placing the archive in a broadly accessible folder. Limit access and use the approved support channel.
:::

:::exam-lens Exam focus
- Explain what information a GHES support bundle can contain and why it is collected.
- Distinguish standard and extended bundles by diagnostic coverage and operational cost.
- Choose cluster-aware collection for cluster or geo-replication deployments.
- Check version requirements and temporary disk capacity before generation.
- Associate the requested diagnostics with the correct Support ticket and protect the artifact.
:::

## Summary

- A support bundle is diagnostic data, not a backup.
- Standard and extended bundles differ in historical log coverage and included material.
- Cluster topology determines whether cluster-aware collection is required.
- Version and available temporary disk space affect whether collection can succeed.
- Bundles can be large and contain operational details, so collection and handling need controls.
