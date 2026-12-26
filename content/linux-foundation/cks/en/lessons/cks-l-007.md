---
id: cks-l-007
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.4
lang: en
title: Keep workloads away from node metadata credentials
summary: Protect cloud node metadata endpoints and give workloads only the identity they need.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/eks/latest/best-practices/identity-and-access-management.html
  title: Identity and Access Management for Amazon EKS
  checked: '2026-12-13'
  expect:
  - Blocking access to instance metadata
  - http-put-response-hop-limit 1
- url: https://docs.cloud.google.com/kubernetes-engine/docs/how-to/protecting-cluster-metadata
  title: Protecting cluster metadata in GKE
  checked: '2026-12-13'
  expect:
  - metadata is potentially sensitive
  - metadata concealment only protects access to kube-env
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
A media company runs Kubernetes workers on cloud virtual machines. A review finds that application Pods can query the node metadata address and receive credentials attached to the worker. The team must keep required node agents working while preventing ordinary workloads from inheriting node permissions.
:::

## What you need to know

### Why node metadata matters

Cloud platforms expose a metadata service to a virtual machine. It can provide instance identity, configuration, and, depending on platform settings, temporary credentials for the machine's assigned identity. A process that can reach that service may obtain more authority than its application requires. If unrelated Pods share a node and all can query the same node identity, a compromise in one workload can cross an intended identity boundary.

Treat metadata access as an identity design issue. First inventory what the workload actually needs. A service that reads an object bucket needs a narrowly scoped workload identity, not the node's broad role. A node monitoring agent may need machine details. A storage driver may need information about attached devices. These cases should be documented separately and tested after restrictions change.

### AWS IMDS controls

On EC2, the Instance Metadata Service (IMDS) has settings for whether the endpoint is enabled, whether IMDSv2 tokens are required, and the response hop limit. Requiring IMDSv2 means clients must obtain a session token before requesting metadata. It raises the bar against simple request forgery paths, but it does not by itself decide which Pod should receive node credentials. A process with a path to IMDS can still use the required token flow.

The hop limit constrains how far the response to the token request can travel. A value of one is commonly used to prevent ordinary, non-host-network Pods from receiving the response through the container network path. AWS EKS guidance describes requiring IMDSv2 and setting the hop count to one to block Pod access to the node metadata service. This setting applies at the instance level, so increasing it to accommodate one component can broaden access for every Pod on that worker.

Do not disable metadata blindly. The node operating system and infrastructure agents may rely on metadata. Check the provider's EKS guidance and specific add-ons before changing instance options. If an application needs cloud API permissions, assign a workload identity such as IRSA or EKS Pod Identity and grant the smallest required IAM actions. This avoids making the node's role the default identity for every process.

### GKE metadata protection

GKE also uses VM metadata to configure nodes. Some metadata may be sensitive to workloads, including node configuration and identity data. GKE documents metadata protection controls and Workload Identity Federation as separate pieces of the security model. Workload Identity Federation lets Kubernetes workloads obtain cloud permissions through their Kubernetes service account identity rather than distributing a long-lived service-account key file.

The protection mechanism depends on cluster mode and configuration. Read current GKE documentation for the cluster version and mode in use. Do not assume a setting documented for an older metadata concealment mode applies to a new cluster. The desired outcome is stable: a Pod receives only the workload identity and metadata fields it needs, while node-only values remain unavailable to ordinary application containers.

### Control plane versus node metadata

Kubernetes API authorization and cloud VM metadata solve different problems. RBAC controls authenticated requests to the Kubernetes API. It does not automatically block HTTP requests from a Pod to a link-local address on the node. NetworkPolicy can restrict Pod traffic when the network plugin enforces it, but a policy's behavior toward node addresses and host-network Pods has important limits. Cloud instance settings, host firewall controls, and provider workload identity features may be needed alongside Kubernetes policy.

Use layers with clearly assigned responsibilities. The cloud setting limits access to node credentials. Workload identity grants application-specific cloud access. Kubernetes network controls restrict communication among Pods and selected destinations. Host controls protect node-local services. Validate each layer independently rather than treating one manifest as proof that metadata is inaccessible.

| Control | Main role | Important limit |
|---|---|---|
| Require IMDSv2 | Requires a token-based metadata request | Does not decide which Pod may obtain a token |
| Hop limit of one | Blocks common non-host-network Pod paths to IMDS responses | Instance-wide setting can affect required agents |
| Workload identity | Gives a Pod an assigned cloud identity | Permissions still need least-privilege review |
| Kubernetes NetworkPolicy | Restricts selected Pod traffic | Requires an enforcing plugin and has node/host-network caveats |
| Host firewall or platform control | Filters node-level paths | Must be maintained with node lifecycle and provider behavior |

## How it works in practice

A platform team has an EKS managed node group. The application previously used the worker role to read a storage bucket. The team replaces that dependency with a dedicated workload role, tests the SDK flow, then changes metadata options in a canary node group. The order matters: identify legitimate metadata consumers, establish their replacement identity path, and only then tighten node access.

For an EC2 launch template, the relevant options can be expressed as follows. Review the existing template and provider version before applying an update.

```hcl
metadata_options {
  http_endpoint               = "enabled"
  http_tokens                 = "required"
  http_put_response_hop_limit = 1
}
```

This keeps metadata available to the instance while requiring IMDSv2 and setting the response hop limit to one. It is not a universal drop-in setting. An add-on that genuinely requires IMDS may fail, and host-network Pods have different network visibility. The team checks AWS guidance for its node and add-on versions, then confirms that the application gets the intended role through workload identity.

The verification plan uses a disposable diagnostic Pod with the same network mode and node placement as the application. The operator tests actual metadata paths without printing tokens or sensitive response bodies into terminal logs. A denied request is recorded as a status and timestamp. Then the application calls its required cloud API and the audit log confirms the expected workload principal. A successful metadata denial alone is insufficient if the application has silently fallen back to a node role or static credential.

For GKE, the team checks whether Workload Identity Federation is enabled and whether each Kubernetes service account is mapped to only the cloud roles it requires. They inspect current metadata-protection configuration and verify behavior from a test workload. They also check that the application does not mount a key file from a Secret or image. The test records the Kubernetes namespace, service account, node pool, and cluster mode because metadata behavior can differ across configurations.

For either platform, roll out to a small node pool first. Watch node agents, CSI components, autoscaling integrations, and application errors. If a necessary system component fails, identify its documented requirement and grant a specific path or identity. Do not raise a worker-wide exposure setting simply to make one component pass without evaluating the effect on all Pods on that node. Record each exception with an owner and review date.

### Change verification checklist

Compare effective cloud configuration with the intended launch template or node-pool configuration. Confirm newly created nodes inherit the setting, and separately inspect existing nodes if the provider does not retrofit them automatically. Test workloads that should have no cloud permissions, workloads with a specific role, and node agents that have a documented need. Confirm the test does not leak metadata values into shell history, CI output, or incident tickets.

:::warning Common pitfalls
- **Treating IMDSv2 as a Pod authorization system.** It changes request flow, but a reachable client may still request metadata. Add access boundaries and workload identities.
- **Raising the hop limit for one add-on without assessing shared nodes.** The setting can change access for every ordinary Pod on the instance. Prefer the provider's specific integration guidance.
- **Removing metadata without checking node dependencies.** Some infrastructure components depend on it. Inventory and test them in a canary pool.
- **Assuming the node role is a safe application identity.** The role often serves multiple node functions. Assign a narrow workload identity instead.
- **Assuming GKE metadata controls are identical across cluster modes.** Match the documented control to the deployed cluster and version.
:::

:::exam-lens Exam focus
- Explain why node metadata can expose credentials beyond a workload's intended permissions.
- Distinguish metadata request hardening from workload identity assignment.
- Choose an instance-level control that blocks ordinary Pod access while accounting for node agents.
- Verify the workload's effective cloud principal after changing metadata access.
:::

## Case evidence and resolution

A workload's successful request to a metadata address is a high-priority observation, but it does not by itself identify the credential returned or prove that every Pod has the same path. Record the workload identity, node, network mode, metadata endpoint, response status, and cloud audit evidence using the provider's approved method. Do not copy credential tokens into logs or tickets. Compare the result from a workload that should have a dedicated identity with an approved control workload. Check the provider's documented metadata protection setting and the identity binding attached to the workload. A node role may explain why credentials are available, while an application bug may explain why the endpoint was contacted. Both can be true. The corrective action should remove unnecessary node credential exposure and grant the workload only its required identity permissions, then verify that expected cloud operations still work.

:::predict A Pod can reach the metadata endpoint, but the application team says it uses a dedicated workload identity. What must be established before closing the finding?
Verify the provider's workload identity binding and metadata protection configuration, then use an approved non-secret test to confirm the workload receives only its intended identity and that required operations succeed. Never record returned tokens.
:::

```oca-lab
{
  "id": "cks-l-007-metadata-identity-branch",
  "type": "branch",
  "title": "Protect workload identity",
  "prompt": "Use the case evidence to choose a controlled administrative response.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "A workload can reach the metadata endpoint, although its owner expects dedicated workload identity.",
      "choices": [
        {
          "label": "Record Pod and node context, inspect the approved identity binding and metadata protection, and do not collect token data.",
          "next": "verify",
          "verdict": "best",
          "outcome": "You document the identity boundary safely.",
          "explain": "Endpoint reachability alone cannot identify the principal used for a cloud operation. Inspect binding and isolation evidence."
        },
        {
          "label": "Request a metadata token and paste the response into the incident ticket.",
          "verdict": "avoid",
          "outcome": "The ticket may expose a credential.",
          "explain": "A shared incident record needs a redacted identity reference and timestamp. Credential contents are unnecessary."
        }
      ]
    },
    "verify": {
      "prompt": "The binding is corrected. What confirms the fix safely?",
      "choices": [
        {
          "label": "Remove all cloud permissions and stop when metadata access fails.",
          "verdict": "avoid",
          "outcome": "The workload may lose required service access.",
          "explain": "Removing all permissions can break the approved operation without changing network isolation."
        },
        {
          "label": "Use an approved non-secret identity check, verify the required operation, and confirm unintended metadata access is blocked.",
          "verdict": "best",
          "outcome": "The approved application path still works.",
          "explain": "Verify the intended principal and required operation alongside the isolation check. A blocked endpoint proves only one condition."
        }
      ]
    }
  },
  "trademark": "Kubernetes is a registered trademark of The Linux Foundation in the United States and other countries. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

## Summary

- Node metadata can expose machine identity and credentials to processes that can reach it.
- IMDSv2 token requirements and response hop limits address different parts of the access path.
- Workload identity gives applications a narrower cloud identity than the worker role.
- Check provider-specific metadata behavior and system components before rollout.
- Validate new and existing nodes, workload behavior, and audit identity after the change.
